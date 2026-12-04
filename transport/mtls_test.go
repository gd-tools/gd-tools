package transport

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

func TestLoadClientTLSConfig(t *testing.T) {
	const fqdn = "server.example.com"

	mtls, err := Generate(fqdn)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadClientTLSConfig(*mtls, fqdn)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.MinVersion != tls.VersionTLS13 {
		t.Errorf("MinVersion = %d, want TLS 1.3", cfg.MinVersion)
	}

	if cfg.ServerName != fqdn {
		t.Errorf("ServerName = %q, want %q", cfg.ServerName, fqdn)
	}

	if len(cfg.Certificates) != 1 {
		t.Fatalf("Certificates = %d, want 1", len(cfg.Certificates))
	}

	if cfg.RootCAs == nil {
		t.Fatal("RootCAs is nil")
	}

	if len(cfg.Certificates[0].Certificate) == 0 {
		t.Fatal("client certificate is empty")
	}
}

func writeAgentTLSArchive(t *testing.T, lyt *layout.Layout, entries map[string]string) {
	t.Helper()
	path := lyt.BootstrapArchive()
	if err := lyt.FS.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for name, value := range entries {
		if err := tw.WriteHeader(&tar.Header{Name: "CA/" + name, Mode: 0o600, Size: int64(len(value))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tw, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := afero.WriteFile(lyt.FS, path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMutualTLSHandshake(t *testing.T) {
	const host = "server.example.test"
	keys, err := Generate(host)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := Generate(host)
	if err != nil {
		t.Fatal(err)
	}
	lyt := layout.Test(t.TempDir())
	writeAgentTLSArchive(t, lyt, map[string]string{FileAgentCrt: keys.AgentCrt, FileAgentKey: keys.AgentKey, FileCACrt: keys.CACrt})
	server, err := LoadAgentTLSConfig(lyt)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		serverName string
		credential string
		want       string
	}{
		{"trusted", host, "trusted", ""},
		{"wrong hostname", "other.example.test", "trusted", "certificate is valid for"},
		{"missing client certificate", host, "none", "client didn't provide a certificate"},
		{"foreign client certificate", host, "foreign", "certificate signed by unknown authority"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := LoadClientTLSConfig(*keys, tc.serverName)
			if err != nil {
				t.Fatal(err)
			}
			switch tc.credential {
			case "none":
				client.Certificates = nil
			case "foreign":
				pair, err := tls.X509KeyPair([]byte(foreign.ClientCrt), []byte(foreign.ClientKey))
				if err != nil {
					t.Fatal(err)
				}
				client.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) { return &pair, nil }
			}
			clientPipe, serverPipe := net.Pipe()
			defer clientPipe.Close()
			defer serverPipe.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			serverDone := make(chan error, 1)
			go func() {
				defer serverPipe.Close()
				serverDone <- tls.Server(serverPipe, server).HandshakeContext(ctx)
			}()
			conn := tls.Client(clientPipe, client)
			clientErr := conn.HandshakeContext(ctx)
			if clientErr == nil && tc.want != "" {
				// A TLS 1.3 client can finish before the server rejects its certificate.
				// Read the alert so the server can complete its write on net.Pipe.
				if err := clientPipe.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
					t.Fatal(err)
				}
				var alert [1]byte
				_, clientErr = conn.Read(alert[:])
			}
			serverErr := <-serverDone
			if tc.want == "" {
				if clientErr != nil || serverErr != nil {
					t.Errorf("mTLS handshake failed: client=%v server=%v", clientErr, serverErr)
				}
			} else if !strings.Contains(fmt.Sprint(clientErr, serverErr), tc.want) {
				t.Errorf("client=%v server=%v, want %q", clientErr, serverErr, tc.want)
			}
		})
	}
}

func TestLoadAgentTLSConfigRejectsInvalidArchive(t *testing.T) {
	keys, err := Generate("server.example.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		entries map[string]string
		want    string
	}{
		{"missing archive", nil, "open "},
		{"missing agent certificate", map[string]string{}, "missing agent.crt"},
		{"missing agent key", map[string]string{FileAgentCrt: keys.AgentCrt}, "missing agent.key"},
		{"missing CA", map[string]string{FileAgentCrt: keys.AgentCrt, FileAgentKey: keys.AgentKey}, "missing ca.crt"},
		{"invalid private key", map[string]string{FileAgentCrt: keys.AgentCrt, FileAgentKey: "invalid", FileCACrt: keys.CACrt}, "load agent key pair"},
		{"invalid CA", map[string]string{FileAgentCrt: keys.AgentCrt, FileAgentKey: keys.AgentKey, FileCACrt: "invalid"}, "append ca certificate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			if tc.entries != nil {
				writeAgentTLSArchive(t, lyt, tc.entries)
			}
			if cfg, err := LoadAgentTLSConfig(lyt); cfg != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("LoadAgentTLSConfig = %v, want %q", err, tc.want)
			}
		})
	}
}
