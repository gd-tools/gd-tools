package transport

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func testSSHKey(t *testing.T) (ssh.PublicKey, []byte) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(private, "test")
	if err != nil {
		t.Fatal(err)
	}
	return key, pem.EncodeToMemory(block)
}

func testKnownHostsPath(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".ssh")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	originalDial := sshDial
	t.Cleanup(func() { sshDial = originalDial })
	return filepath.Join(dir, "known_hosts")
}

func TestDialSSHChecksHostKey(t *testing.T) {
	const host = "server.example.test"
	const standardAddr = host + ":22"
	const customAddr = host + ":2222"
	key, private := testSSHKey(t)
	otherKey, _ := testSSHKey(t)
	line := func(addr string) string { return knownhosts.Line([]string{addr}, key) }

	for _, tc := range []struct {
		name, contents, addr, want string
		port                       int
		presented                  ssh.PublicKey
	}{
		{name: "default port", contents: line(standardAddr), addr: standardAddr, presented: key},
		{name: "custom port", contents: line(customAddr), addr: customAddr, port: 2222, presented: key},
		{name: "different port", contents: line(standardAddr), addr: customAddr, port: 2222, presented: key, want: "manually verify the server fingerprint"},
		{name: "unknown host", contents: line("other.example.test:22"), addr: standardAddr, presented: key, want: "manually verify the server fingerprint"},
		{name: "changed key", contents: line(standardAddr), addr: standardAddr, presented: otherKey, want: "host key mismatch"},
		{name: "revoked key", contents: line(standardAddr) + "\n@revoked " + line(standardAddr), addr: standardAddr, presented: key, want: "host key is revoked"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := testKnownHostsPath(t)
			if err := os.WriteFile(path, []byte(tc.contents+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			wantClient := &ssh.Client{}
			sshDial = func(network, addr string, cfg *ssh.ClientConfig) (*ssh.Client, error) {
				if network != "tcp" || addr != tc.addr || cfg.User != "root" || cfg.HostKeyCallback == nil {
					t.Fatalf("unexpected SSH configuration for %s %s", network, addr)
				}
				remote := &net.TCPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 22}
				if tc.port != 0 {
					remote.Port = tc.port
				}
				if err := cfg.HostKeyCallback(addr, remote, tc.presented); err != nil {
					return nil, fmt.Errorf("ssh: handshake failed: %w", err)
				}
				return wantClient, nil
			}

			client, err := DialSSH(host, tc.port, private)
			if tc.want == "" {
				if err != nil || client != wantClient {
					t.Fatalf("DialSSH = %v, %v, want successful connection", client, err)
				}
				return
			}
			if client != nil || err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), tc.addr) {
				t.Fatalf("DialSSH = %v, %v, want %q for %s", client, err, tc.want, tc.addr)
			}
		})
	}
}

func TestDialSSHRejectsUnavailableKnownHosts(t *testing.T) {
	_, private := testSSHKey(t)
	for _, name := range []string{"missing", "malformed"} {
		t.Run(name, func(t *testing.T) {
			path := testKnownHostsPath(t)
			if name == "malformed" {
				if err := os.WriteFile(path, []byte("invalid known hosts entry\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			sshDial = func(string, string, *ssh.ClientConfig) (*ssh.Client, error) {
				t.Fatal("attempted SSH dial with unavailable known_hosts")
				return nil, nil
			}
			client, err := DialSSH("server.example.test", 22, private)
			if client != nil || err == nil || !strings.Contains(err.Error(), "load SSH known hosts file") || !strings.Contains(err.Error(), path) {
				t.Fatalf("DialSSH = %v, %v, want known_hosts error for %s", client, err, path)
			}
			if name == "missing" && !errors.Is(err, os.ErrNotExist) {
				t.Errorf("error = %v, want file-not-found cause", err)
			}
		})
	}
}

func TestSSHCommandsReportSessionFailure(t *testing.T) {
	cause := errors.New("session refused")
	client := &ssh.Client{Conn: shellTestConn{err: cause}}
	if out, err := RunRemote(client, "example"); out != "" || !errors.Is(err, cause) {
		t.Errorf("RunRemote = %q, %v", out, err)
	}
	if exists, err := RemoteCmdExists(client, "/example"); exists || !errors.Is(err, cause) {
		t.Errorf("RemoteCmdExists = %t, %v", exists, err)
	}
}

func TestDialSSHRejectsMissingOrInvalidPrivateKey(t *testing.T) {
	for _, tc := range []struct {
		key  []byte
		want string
	}{
		{nil, "missing SSH private key"},
		{[]byte("invalid"), "parse SSH private key"},
	} {
		if client, err := DialSSH("server.example.test", 22, tc.key); client != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("DialSSH error = %v, want %q", err, tc.want)
		}
	}
}

type remoteCommandTestConn struct {
	ssh.Conn
	channel *remoteCommandTestChannel
	status  uint32
}

func (c remoteCommandTestConn) OpenChannel(_ string, _ []byte) (ssh.Channel, <-chan *ssh.Request, error) {
	requests := make(chan *ssh.Request, 1)
	requests <- &ssh.Request{Type: "exit-status", Payload: ssh.Marshal(struct{ Status uint32 }{c.status})}
	close(requests)
	return c.channel, requests, nil
}

type remoteCommandTestChannel struct {
	ssh.Channel
	stdout  *strings.Reader
	stderr  *strings.Reader
	command string
}

func (c *remoteCommandTestChannel) Read(p []byte) (int, error) { return c.stdout.Read(p) }
func (c *remoteCommandTestChannel) Close() error               { return nil }
func (c *remoteCommandTestChannel) CloseWrite() error          { return nil }
func (c *remoteCommandTestChannel) Stderr() io.ReadWriter {
	return struct {
		io.Reader
		io.Writer
	}{c.stderr, io.Discard}
}
func (c *remoteCommandTestChannel) SendRequest(name string, _ bool, payload []byte) (bool, error) {
	if name != "exec" {
		return false, fmt.Errorf("unexpected request %q", name)
	}
	var request struct{ Command string }
	if err := ssh.Unmarshal(payload, &request); err != nil {
		return false, err
	}
	c.command = request.Command
	return true, nil
}

func TestRunRemoteCombinesOutputOnFailure(t *testing.T) {
	channel := &remoteCommandTestChannel{
		stdout: strings.NewReader("stdout\n"),
		stderr: strings.NewReader("stderr\n"),
	}
	client := &ssh.Client{Conn: remoteCommandTestConn{channel: channel, status: 2}}
	out, err := RunRemote(client, "example")
	var exitErr *ssh.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitStatus() != 2 {
		t.Fatalf("RunRemote returned %v, want exit status 2", err)
	}
	if out != "stdout\nstderr\n" && out != "stderr\nstdout\n" {
		t.Errorf("combined output = %q", out)
	}
	if channel.command != "example" {
		t.Errorf("SSH command = %q", channel.command)
	}
}

func TestRemoteCmdExistsQuotesPathAndHandlesExitStatus(t *testing.T) {
	for _, tc := range []struct {
		status uint32
		exists bool
		fails  bool
	}{
		{0, true, false},
		{1, false, false},
		{2, false, true},
	} {
		channel := &remoteCommandTestChannel{stdout: strings.NewReader(""), stderr: strings.NewReader("")}
		client := &ssh.Client{Conn: remoteCommandTestConn{channel: channel, status: tc.status}}
		exists, err := RemoteCmdExists(client, "/example/it's executable")
		if exists != tc.exists || (err != nil) != tc.fails {
			t.Errorf("exit status %d gave %t, %v", tc.status, exists, err)
		}
		if want := `test -x '/example/it'"'"'s executable'`; channel.command != want {
			t.Errorf("SSH command = %q, want %q", channel.command, want)
		}
	}
}

func TestDialSSHNegotiatesKnownHostKey(t *testing.T) {
	edKey, edPrivate := testSSHKey(t)
	edSigner, err := ssh.ParsePrivateKey(edPrivate)
	if err != nil {
		t.Fatal(err)
	}
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rsaSigner, err := ssh.NewSignerFromKey(rsaKey)
	if err != nil {
		t.Fatal(err)
	}
	ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecdsaSigner, err := ssh.NewSignerFromKey(ecdsaKey)
	if err != nil {
		t.Fatal(err)
	}
	changedKey, _ := testSSHKey(t)
	replacementRSA, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	changedRSA, err := ssh.NewPublicKey(&replacementRSA.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	clientKey, private := testSSHKey(t)
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if !bytes.Equal(key.Marshal(), clientKey.Marshal()) {
				return nil, errors.New("unexpected test client key")
			}
			return nil, nil
		},
	}
	config.AddHostKey(rsaSigner)
	config.AddHostKey(ecdsaSigner)
	config.AddHostKey(edSigner)

	for _, tc := range []struct {
		name    string
		trusted ssh.PublicKey
		want    string
	}{
		{"only ED25519 trusted", edKey, ""},
		{"only RSA trusted", rsaSigner.PublicKey(), ""},
		{"only ECDSA trusted", ecdsaSigner.PublicKey(), ""},
		{"changed ED25519 key", changedKey, "host key mismatch"},
		{"changed RSA key", changedRSA, "host key mismatch"},
		{"unknown host", nil, "manually verify the server fingerprint"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := testKnownHostsPath(t)
			listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			deadline := time.Now().Add(5 * time.Second)
			if err := listener.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			target := listener.Addr().(*net.TCPAddr)
			entry := ""
			if tc.trusted != nil {
				entry = knownhosts.Line([]string{target.String()}, tc.trusted) + "\n"
			}
			if err := os.WriteFile(path, []byte(entry), 0o600); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				conn, err := listener.Accept()
				if err != nil {
					done <- err
					return
				}
				defer conn.Close()
				if err := conn.SetDeadline(deadline); err != nil {
					done <- err
					return
				}
				_, _, _, err = ssh.NewServerConn(conn, config)
				done <- err
			}()
			client, dialErr := DialSSH(target.IP.String(), target.Port, private)
			if client != nil {
				client.Close()
			}
			listener.Close()
			serverErr := <-done
			if tc.want == "" {
				if dialErr != nil || serverErr != nil || client == nil {
					t.Fatalf("handshake client error = %v, server error = %v", dialErr, serverErr)
				}
			} else if client != nil || dialErr == nil || !strings.Contains(dialErr.Error(), tc.want) {
				t.Fatalf("handshake error = %v, want %q", dialErr, tc.want)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != entry {
				t.Fatalf("known_hosts changed during the handshake: %v", err)
			}
		})
	}
}
