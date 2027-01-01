package deploy

import (
	"archive/tar"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"path/filepath"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/gd-tools/gd-tools/version"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const (
	ReadyForSystem = "agent is ready for system deployment"
	ReadyForEmail  = "agent is ready for email deployment"
	ReadyForApps   = "agent is ready for application deployment"
)

//go:embed artifacts/gd-tools-linux-amd64
var embeddedAgent []byte

// Hook for SFTP client creation.
var newSFTPClient = func(client *ssh.Client) (*sftp.Client, error) {
	return sftp.NewClient(client)
}

var (
	dialSSH = transport.DialSSH
)

// DeployPrepare uses the agent when its version matches and otherwise bootstraps it over SSH.
func DeployPrepare(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server

	ui.Verified(fmt.Sprintf("deploying to server %s (%s)", srv.FQDN(), srv.IPv4Addr))

	if err := VerifyServerPTR(ctx, dctx); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("uploading remote gd-tools agent")
		dctx.SystemOK = true // pretend to be application ready
		dctx.EmailOK = true
		return nil
	}

	// Best case: agent is already running with the expected version.
	if err := SendHello(ctx, dctx); err == nil {
		displayReadiness(dctx)
		return nil
	}

	// Use SSH to upload or verify the agent.
	ui.Action("no compatible agent found - installation/update required")
	client, err := dialSSH(srv.FQDN(), srv.IPv4Addr, srv.SSHPort, []byte(org.DeployPrivate))
	if err != nil {
		return err
	}
	defer client.Close()

	// Before uploading, the directory mus be present.
	bootstrapDir := filepath.Dir(lyt.BootstrapBinary())
	if _, err := transport.RunRemote(client, "mkdir -p "+bootstrapDir); err != nil {
		return fmt.Errorf("create bootstrap directory %s: %w", bootstrapDir, err)
	}

	execBinary := lyt.BootstrapBinary()
	uploadBinary := execBinary

	// This compares the build date, so is version independent.
	ok, err := transport.RemoteCmdExists(client, execBinary)
	if err != nil {
		return err
	}
	if ok {
		ui.Verified("compatible agent already present, skip uploading")
		uploadBinary = ""
	}

	remoteArchive := lyt.BootstrapArchive()
	if err := uploadFiles(lyt, srv, client, uploadBinary, remoteArchive); err != nil {
		return err
	}

	ui.Action("installing and preparing gd-tools agent")
	if _, err := transport.RunRemote(client, execBinary+" bootstrap"); err != nil {
		return err
	}

	if err := waitForAgent(ctx, dctx, 10, 500*time.Millisecond); err != nil {
		return err
	}

	return nil
}

// waitForAgent retries the version handshake while the agent starts.
func waitForAgent(ctx context.Context, dctx *DeployContext, attempts int, delay time.Duration) error {
	var lastErr error

	for i := 1; i <= attempts; i++ {
		if err := SendHello(ctx, dctx); err == nil {
			displayReadiness(dctx)
			return nil
		} else {
			lastErr = err
		}

		if i < attempts {
			time.Sleep(delay)
		}
	}

	return fmt.Errorf("agent did not become ready: %w", lastErr)
}

func displayReadiness(dctx *DeployContext) {
	org := dctx.Organization
	srv := dctx.Server

	if srv.FQDN() == org.MailFQDN() {
		if dctx.EmailOK {
			ui.Verified(ReadyForApps)
		} else if dctx.SystemOK {
			ui.Verified(ReadyForEmail)
		} else {
			ui.Verified(ReadyForApps)
		}
	} else {
		if dctx.SystemOK {
			ui.Verified(ReadyForApps)
			dctx.EmailOK = true
		} else {
			ui.Verified(ReadyForSystem)
		}
	}
}

func uploadFiles(lyt *layout.Layout, srv *resource.Server, client *ssh.Client, remoteBinary, remoteArchive string) error {
	fs, err := newSFTPClient(client)
	if err != nil {
		return fmt.Errorf("failed to create sftp client: %w", err)
	}
	defer fs.Close()

	if remoteBinary != "" {
		ui.Action(fmt.Sprintf("uploading bootstrap installer (%s)", version.GetVersion()))
		if err := transport.WriteRemoteFile(fs, remoteBinary, embeddedAgent, 0o755); err != nil {
			return fmt.Errorf("failed to upload %s: %w", remoteBinary, err)
		}
	}

	if remoteArchive != "" {
		ui.Action("uploading mTLS credentials and service file")
		mtlsData, err := archiveData(lyt, srv)
		if err != nil {
			return err
		}

		if err := transport.WriteRemoteFile(fs, remoteArchive, mtlsData, 0o600); err != nil {
			return fmt.Errorf("failed to upload %s: %w", remoteArchive, err)
		}
	}

	return nil
}

// archiveData collects mTLS files and the service description.
func archiveData(lyt *layout.Layout, srv *resource.Server) ([]byte, error) {
	serviceVars := struct {
		Path string
		Port int
	}{
		Path: lyt.BootstrapBinary(),
		Port: srv.TLSPort,
	}
	serviceData := render.Parse("system/gd-tools.service", serviceVars)

	files := []struct {
		data []byte
		name string
		mode int64
	}{
		{
			data: serviceData,
			name: "gd-tools.service",
			mode: 0o644,
		},
		{
			data: []byte(srv.Transport.CACrt),
			name: transport.FileCACrt,
			mode: 0o644,
		},
		{
			data: []byte(srv.Transport.AgentKey),
			name: transport.FileAgentKey,
			mode: 0o600,
		},
		{
			data: []byte(srv.Transport.AgentCrt),
			name: transport.FileAgentCrt,
			mode: 0o644,
		},
	}

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	for _, file := range files {
		if file.data == nil {
			return nil, fmt.Errorf("missing data for %s", file.name)
		}

		hdr := &tar.Header{
			Name: file.name,
			Mode: file.mode,
			Size: int64(len(file.data)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			_ = tw.Close()
			return nil, fmt.Errorf("failed to write tar header %s: %w", file.name, err)
		}

		if _, err := tw.Write(file.data); err != nil {
			_ = tw.Close()
			return nil, fmt.Errorf("failed to write tar data %s: %w", file.name, err)
		}
	}

	if err := tw.Close(); err != nil {
		return nil, fmt.Errorf("failed to close tar writer: %w", err)
	}

	return buf.Bytes(), nil
}
