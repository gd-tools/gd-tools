package agent

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

// NewBootstrapCommand creates the bootstrap subcommand.
const bootstrapDescribe = `Install or update the gd-tools agent service.

The command uses the prepared bootstrap bundle and starts the service
through systemd.`

func NewBootstrapCommand(lyt *layout.Layout) *cobra.Command {
	return &cobra.Command{
		Use:   "bootstrap",
		Short: "Install or update the gd-tools systemd service",
		Long:  bootstrapDescribe,
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return RunBootstrap(lyt)
		},
	}
}

// RunBootstrap installs the gd-tools systemd unit and starts the agent.
func RunBootstrap(lyt *layout.Layout) error {
	if lyt == nil {
		lyt = layout.Prod()
	}

	content, err := loadServiceFile(lyt)
	if err != nil {
		return err
	}

	servicePath := lyt.ServicePath("gd-tools.service")
	reload, err := ensureFile(lyt, servicePath, content)
	if err != nil {
		return err
	}
	if reload {
		if err := lyt.RunCommand("systemctl", "daemon-reload"); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %w", err)
		}
	}

	if err := lyt.RunCommand("systemctl", "enable", "gd-tools"); err != nil {
		return fmt.Errorf("systemctl enable gd-tools: %w", err)
	}

	if err := lyt.RunCommand("systemctl", "restart", "gd-tools"); err != nil {
		return fmt.Errorf("systemctl restart gd-tools: %w", err)
	}

	return nil
}

// loadServiceFile extracts the systemd service file from the corresponding archive.
func loadServiceFile(lyt *layout.Layout) ([]byte, error) {
	archivePath := lyt.BootstrapArchive()

	f, err := lyt.FS.Open(archivePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", archivePath, err)
	}
	defer f.Close()

	tr := tar.NewReader(f)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", archivePath, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if filepath.Base(hdr.Name) != "gd-tools.service" {
			continue
		}

		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, fmt.Errorf("read %s from %s: %w", hdr.Name, archivePath, err)
		}

		if len(data) == 0 {
			return nil, fmt.Errorf("empty gd-tools.service in %s", archivePath)
		}

		return data, nil
	}

	return nil, fmt.Errorf("missing gd-tools.service in %s", archivePath)
}

// ensureFile writes a systemd service file if its content differs.
func ensureFile(lyt *layout.Layout, path string, content []byte) (bool, error) {
	current, err := afero.ReadFile(lyt.FS, path)
	if err == nil {
		if bytes.Equal(current, content) {
			return false, nil
		}
	} else if !os.IsNotExist(err) {
		return false, fmt.Errorf("read %s: %w", path, err)
	}

	if err := lyt.FS.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, fmt.Errorf("create parent dir for %s: %w", path, err)
	}

	if err := afero.WriteFile(lyt.FS, path, content, 0o644); err != nil {
		return false, fmt.Errorf("write %s: %w", path, err)
	}

	return true, nil
}
