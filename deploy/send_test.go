package deploy

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
)

func TestSendHelloOverLocalMTLS(t *testing.T) {
	const fqdn = "apps.example.test"
	keys, err := transport.Generate(fqdn)
	if err != nil {
		t.Fatal(err)
	}
	srv := resource.Server{HostName: "apps", DomainName: "example.test", IPv4Addr: "127.0.0.1", TLSPort: 5320, Transport: *keys}
	lyt := layout.Test(t.TempDir())
	archive, err := archiveData(lyt, &srv)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resource.SaveFile(lyt.FS, lyt.BootstrapArchive(), archive); err != nil {
		t.Fatal(err)
	}
	config, err := transport.LoadAgentTLSConfig(lyt)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		host      string
		version   string
		wantError string
	}{
		{"compatible agent", "apps", foundation.Version, ""},
		{"wrong version", "apps", foundation.Version + "-other", "invalid version"},
		{"wrong hostname", "other", foundation.Version, "tls handshake"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := tls.Listen("tcp4", "127.0.0.1:0", config)
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()

			agentResult := make(chan error, 1)
			go func() {
				agentResult <- answerTestHello(listener, tc.version)
			}()

			target := srv
			target.HostName = tc.host
			target.TLSPort = listener.Addr().(*net.TCPAddr).Port
			dctx := &DeployContext{Server: &target, Timeout: 5}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			err = SendHello(ctx, dctx)

			_ = listener.Close()
			agentErr := <-agentResult
			if tc.wantError == "" {
				if err != nil || agentErr != nil {
					t.Fatalf("authenticated hello failed: client %v, agent %v", err, agentErr)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("hello = %v, want %q", err, tc.wantError)
			}
		})
	}
}

func answerTestHello(listener net.Listener, version string) error {
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	var request protocol.Request
	if _, err := protocol.DecodeMessage(conn, &request); err != nil {
		return err
	}
	if request.Hello != "hello" {
		return fmt.Errorf("unexpected hello request %q", request.Hello)
	}
	return json.NewEncoder(conn).Encode(protocol.Response{Version: version, AppReady: true})
}
