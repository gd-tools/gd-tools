package transport

import (
	"errors"
	"os"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

type shellTestConn struct {
	ssh.Conn
	channel ssh.Channel
	err     error
}

func (c shellTestConn) OpenChannel(name string, _ []byte) (ssh.Channel, <-chan *ssh.Request, error) {
	if name != "session" || c.err != nil {
		return nil, nil, c.err
	}
	requests := make(chan *ssh.Request)
	close(requests)
	return c.channel, requests, nil
}

type shellTestChannel struct {
	ssh.Channel
	closed bool
}

func (c *shellTestChannel) Close() error {
	c.closed = true
	return nil
}

func TestOpenShellReportsSessionFailure(t *testing.T) {
	cause := errors.New("session refused")
	client := &ssh.Client{Conn: shellTestConn{err: cause}}
	if err := OpenShell(client); !errors.Is(err, cause) || !strings.Contains(err.Error(), "open new ssh session") {
		t.Errorf("OpenShell error = %v", err)
	}
}

func TestOpenShellRejectsNonTerminalAndClosesSession(t *testing.T) {
	input, output, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer output.Close()
	original := os.Stdin
	t.Cleanup(func() { os.Stdin = original })
	os.Stdin = input

	channel := &shellTestChannel{}
	client := &ssh.Client{Conn: shellTestConn{channel: channel}}
	if err := OpenShell(client); err == nil || !strings.Contains(err.Error(), "stdin is not a terminal") {
		t.Errorf("OpenShell error = %v", err)
	}
	if !channel.closed {
		t.Error("SSH session remained open")
	}
}
