package agent

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/transport"
)

func TestAgentLocalLifecycle(t *testing.T) {
	const host = "apps.example.test"
	keys, err := transport.Generate(host)
	if err != nil {
		t.Fatal(err)
	}
	lyt := layout.Test(t.TempDir())
	writeTestBootstrapArchive(t, lyt, map[string]string{
		transport.FileCACrt:    keys.CACrt,
		transport.FileAgentCrt: keys.AgentCrt,
		transport.FileAgentKey: keys.AgentKey,
	})
	config, err := transport.LoadClientTLSConfig(*keys, host)
	if err != nil {
		t.Fatal(err)
	}

	for _, stop := range []string{"cancel context", "close listener"} {
		t.Run(stop, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			started := make(chan net.Listener, 1)
			originalListen, originalDebug := tlsListen, GetDebugFlag()
			t.Cleanup(func() {
				tlsListen = originalListen
				SetDebugFlag(originalDebug)
			})
			tlsListen = func(_, _ string, config *tls.Config) (net.Listener, error) {
				listener, err := tls.Listen("tcp4", "127.0.0.1:0", config)
				if err == nil {
					started <- listener
				}
				return listener, err
			}

			cmd := NewAgentCommand(lyt)
			cmd.SetArgs([]string{})
			result := make(chan error, 1)
			go func() { result <- cmd.ExecuteContext(ctx) }()

			var listener net.Listener
			select {
			case listener = <-started:
			case err := <-result:
				t.Fatalf("agent stopped before listening: %v", err)
			case <-ctx.Done():
				t.Fatal("agent did not start")
			}
			defer listener.Close()

			dialer := tls.Dialer{Config: config}
			conn, err := dialer.DialContext(ctx, "tcp", listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			deadline, _ := ctx.Deadline()
			if err := conn.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			if err := protocol.EncodeMessage(conn, &protocol.Request{Hello: "hello"}); err != nil {
				t.Fatal(err)
			}
			var response protocol.Response
			if err := json.NewDecoder(conn).Decode(&response); err != nil {
				t.Fatal(err)
			}
			if response.Version != foundation.Version || response.Error != "" {
				t.Fatalf("unexpected agent response: %+v", response)
			}

			idle, err := dialer.DialContext(ctx, "tcp", listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			defer idle.Close()

			if stop == "cancel context" {
				cancel()
			} else if err := listener.Close(); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-result:
				if (stop == "cancel context" && err != nil) || (stop == "close listener" && !errors.Is(err, net.ErrClosed)) {
					t.Fatalf("unexpected shutdown error: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("agent did not stop")
			}
			if err := idle.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
				t.Fatal(err)
			}
			var firstByte [1]byte
			if _, err := idle.Read(firstByte[:]); err == nil {
				t.Fatal("idle client received data after shutdown")
			} else if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				t.Fatal("agent left an idle TLS connection open")
			}

			var socket net.Dialer
			dialCtx, stopDial := context.WithTimeout(t.Context(), time.Second)
			defer stopDial()
			if conn, err := socket.DialContext(dialCtx, "tcp", listener.Addr().String()); err == nil {
				conn.Close()
				t.Fatal("listener still accepts connections after shutdown")
			}
		})
	}
}
