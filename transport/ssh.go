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
	"time"

	"github.com/gd-tools/gd-tools/ui"
	"github.com/pkg/sftp"
	skeemaknownhosts "github.com/skeema/knownhosts"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

const (
	DefaultSSHPort    = 22
	DefaultSSHTimeout = 30 * time.Second
)

var (
	parseSSHKey      = ssh.ParsePrivateKey
	sshDialTimeout   = net.DialTimeout
	sshNewClientConn = ssh.NewClientConn
)

// DialSSH connects to the configured IPv4 address as root using the
// deployment key and verifies the server key against the FQDN in
// the user's known_hosts.
func DialSSH(fqdn, ipv4 string, port int, privateKey []byte) (*ssh.Client, error) {
	if fqdn == "" {
		panic("missing FQDN in DialSSH()")
	}
	if ipv4 == "" {
		panic("missing IPv4 address in DialSSH()")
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

	// Use Skeema for algorithm lookup and the original callback
	// for strict verification.
	db, err := skeemaknownhosts.NewDB(knownHostsPath)
	if err != nil {
		return nil, fmt.Errorf("load SSH host key algorithms from %q: %w", knownHostsPath, err)
	}

	// The TCP endpoint is an IP address, but the SSH host key
	// identifies the server by name.
	identity := net.JoinHostPort(fqdn, strconv.Itoa(port))
	target := net.JoinHostPort(ipv4, strconv.Itoa(port))

	known := db.HostKeyAlgorithms(identity)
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
		ui.Debug("connecting to %s via %s", identity, target)
	}

	cfg := &ssh.ClientConfig{
		User:              "root",
		Auth:              []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback:   hostKeyCheck,
		HostKeyAlgorithms: algorithms,
	}

	// Apply a single timeout to both the TCP connection and
	// the subsequent SSH handshake.
	deadline := time.Now().Add(DefaultSSHTimeout)

	rawConn, err := sshDialTimeout("tcp", target, DefaultSSHTimeout)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", target, err)
	}

	if err := rawConn.SetDeadline(deadline); err != nil {
		rawConn.Close()
		return nil, fmt.Errorf("set SSH deadline for %s: %w", target, err)
	}

	conn, chans, reqs, err := sshNewClientConn(rawConn, identity, cfg)
	if err != nil {
		rawConn.Close()

		var keyErr *knownhosts.KeyError
		if errors.As(err, &keyErr) {
			if len(keyErr.Want) == 0 {
				return nil, fmt.Errorf("unknown SSH host %s: first connect with regular SSH and manually verify the server fingerprint: %w", identity, err)
			}
			return nil, fmt.Errorf("SSH host key mismatch for %s: %w", identity, err)
		}

		var revokedErr *knownhosts.RevokedError
		if errors.As(err, &revokedErr) {
			return nil, fmt.Errorf("SSH host key is revoked for %s: %w", identity, err)
		}

		return nil, fmt.Errorf("SSH handshake with %s via %s failed: %w", identity, target, err)
	}

	// The timeout applies only to connection establishment.
	// Remote commands and file transfers may take longer.
	if err := rawConn.SetDeadline(time.Time{}); err != nil {
		conn.Close()
		return nil, fmt.Errorf("clear SSH deadline for %s: %w", identity, err)
	}

	return ssh.NewClient(conn, chans, reqs), nil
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

// RemoteCmdExists checks whether a remote path is executable.
// A negative shell test returns false with no error.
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

// WriteRemoteFile replaces a remote file over SFTP and applies
// the requested permissions after writing.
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
