package login

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
	"golang.org/x/crypto/ssh"

	"github.com/gd-tools/gd-tools/layout"
)

func runLogin(t *testing.T, args ...string) error {
	t.Helper()
	cmd := LoginCommand(layout.Test(t.TempDir()))
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	return cmd.Execute()
}

func preserveLoginState(t *testing.T) {
	t.Helper()
	org := resource.GetCurrentOrganization()
	originalDial, originalShell := dialSSH, openShell
	t.Cleanup(func() {
		resource.SetCurrentOrganization(org)
		dialSSH, openShell = originalDial, originalShell
	})
}

func TestLoginRejectsInvalidSelection(t *testing.T) {
	for _, tt := range []struct {
		name string
		org  *resource.Organization
		args []string
		want string
	}{
		{name: "extra argument", args: []string{"unexpected"}, want: "unexpected"},
		{name: "missing organization", want: "missing organization"},
		{name: "missing server selection", org: &resource.Organization{}, want: "no current server - run 'gdt create server' to add one"},
		{
			name: "stale server selection",
			org:  &resource.Organization{CurrentServer: "missing.example.test"},
			want: `could not find current server "missing.example.test"`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			preserveLoginState(t)
			resource.SetCurrentOrganization(tt.org)
			dialSSH = func(string, int, []byte) (*ssh.Client, error) {
				t.Fatal("SSH dial called for invalid login")
				return nil, nil
			}

			err := runLogin(t, tt.args...)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("login error = %v, want %q", err, tt.want)
			}
		})
	}
}

type loginTestConn struct {
	ssh.Conn
	calls *[]string
}

func (conn loginTestConn) Close() error {
	*conn.calls = append(*conn.calls, "close")
	return nil
}

func TestLoginSSH(t *testing.T) {
	dialErr := errors.New("dial failed")
	shellErr := errors.New("shell failed")
	for _, tt := range []struct {
		name     string
		dialErr  error
		shellErr error
		wantErr  error
		calls    []string
	}{
		{name: "success", calls: []string{"dial", "shell", "close"}},
		{name: "dial failure", dialErr: dialErr, wantErr: dialErr, calls: []string{"dial"}},
		{name: "shell failure", shellErr: shellErr, wantErr: shellErr, calls: []string{"dial", "shell", "close"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			preserveLoginState(t)
			const host = "apps.example.test"
			const privateKey = "synthetic-deployment-key"
			const port = 2222
			resource.SetCurrentOrganization(&resource.Organization{
				CurrentServer: host,
				Servers:       []resource.Server{{HostName: "apps", DomainName: "example.test", SSHPort: port}},
				DeployPrivate: privateKey,
			})
			var calls []string
			client := &ssh.Client{Conn: loginTestConn{calls: &calls}}
			dialSSH = func(gotHost string, gotPort int, key []byte) (*ssh.Client, error) {
				calls = append(calls, "dial")
				if gotHost != host || gotPort != port || string(key) != privateKey {
					t.Errorf("SSH dial target = %s:%d, deployment key matches = %t", gotHost, gotPort, string(key) == privateKey)
				}
				if tt.dialErr != nil {
					return nil, tt.dialErr
				}
				return client, nil
			}
			openShell = func(got *ssh.Client) error {
				calls = append(calls, "shell")
				if got != client {
					t.Error("shell received a different SSH client")
				}
				return tt.shellErr
			}

			if err := runLogin(t); !errors.Is(err, tt.wantErr) {
				t.Errorf("login error = %v, want %v", err, tt.wantErr)
			}
			if !slices.Equal(calls, tt.calls) {
				t.Errorf("SSH calls = %v, want %v", calls, tt.calls)
			}
		})
	}
}
