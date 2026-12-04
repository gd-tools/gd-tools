package transport

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/gd-tools/gd-tools/ui"
	"github.com/pkg/sftp"
	skeemaknownhosts "github.com/skeema/knownhosts"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

const (
	DefaultSSHPort = 22
)

var (
	parseSSHKey = ssh.ParsePrivateKey
	sshDial     = ssh.Dial
)

// DialSSH connects as root using the deployment key and verifies the server key against the user's known_hosts.
func DialSSH(host string, port int, privateKey []byte) (*ssh.Client, error) {
	if host == "" {
		panic("missing host in DialSSH()")
	}
	if len(privateKey) == 0 {
		return nil, fmt.Errorf("missing SSH private key in DialSSH()")
	}
	if port == 0 {
		port = DefaultSSHPort
	}

	signer, err := parseSSHKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("parse SSH private key: %w", err)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("locate home directory for SSH known_hosts: %w", err)
	}
	knownHostsPath := filepath.Join(home, ".ssh", "known_hosts")
	hostKeyCheck, err := knownhosts.New(knownHostsPath)
	if err != nil {
		return nil, fmt.Errorf("load SSH known hosts file %q: %w", knownHostsPath, err)
	}

	// Use Skeema for algorithm lookup and the original callback for strict verification.
	db, err := skeemaknownhosts.NewDB(knownHostsPath)
	if err != nil {
		return nil, fmt.Errorf("load SSH host key algorithms from %q: %w", knownHostsPath, err)
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	known := db.HostKeyAlgorithms(addr)
	algorithms := ssh.SupportedAlgorithms().HostKeys
	// Prefer trusted key types. Keep the other secure algorithms available
	// so the callback can still distinguish an unknown host or a changed key.
	slices.SortStableFunc(algorithms, func(a, b string) int {
		aKnown, bKnown := slices.Contains(known, a), slices.Contains(known, b)
		if aKnown == bKnown {
			return 0
		}
		if aKnown {
			return -1
		}
		return 1
	})
	if ui.Verbose() {
		ui.Debug("connecting to address %s", addr)
	}

	cfg := &ssh.ClientConfig{
		User:              "root",
		Auth:              []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback:   hostKeyCheck,
		HostKeyAlgorithms: algorithms,
	}

	client, err := sshDial("tcp", addr, cfg)
	if err != nil {
		var keyErr *knownhosts.KeyError
		if errors.As(err, &keyErr) {
			if len(keyErr.Want) == 0 {
				return nil, fmt.Errorf("unknown SSH host %s: first connect with regular SSH and manually verify the server fingerprint: %w", addr, err)
			}
			return nil, fmt.Errorf("SSH host key mismatch for %s: %w", addr, err)
		}
		var revokedErr *knownhosts.RevokedError
		if errors.As(err, &revokedErr) {
			return nil, fmt.Errorf("SSH host key is revoked for %s: %w", addr, err)
		}
		return nil, fmt.Errorf("ssh dial %s: %w", addr, err)
	}

	return client, nil
}

// RunRemote executes a remote command and returns its combined output.
func RunRemote(client *ssh.Client, command string) (string, error) {
	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("new ssh session: %w", err)
	}
	defer session.Close()

	output, err := session.CombinedOutput(command)
	if err != nil {
		return string(output), fmt.Errorf("run %q: %w", command, err)
	}
	return string(output), nil
}

// RemoteCmdExists checks whether a remote path is executable. A negative shell test returns false with no error.
func RemoteCmdExists(client *ssh.Client, path string) (bool, error) {
	session, err := client.NewSession()
	if err != nil {
		return false, fmt.Errorf("new ssh session: %w", err)
	}
	defer session.Close()

	quotedPath := "'" + strings.ReplaceAll(path, "'", "'\"'\"'") + "'"
	if err := session.Run("test -x " + quotedPath); err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok && exitErr.ExitStatus() == 1 {
			return false, nil
		}
		return false, fmt.Errorf("check %s: %w", path, err)
	}

	return true, nil
}

// WriteRemoteFile replaces a remote file over SFTP and applies the requested permissions after writing.
func WriteRemoteFile(fs *sftp.Client, path string, data []byte, mode fs.FileMode) error {
	f, err := fs.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Chmod(mode); err != nil {
		return err
	}

	return nil
}
