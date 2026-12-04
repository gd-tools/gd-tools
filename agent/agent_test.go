package agent

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestHandleRequest(t *testing.T) {
	for _, tc := range []struct {
		name string
		send func(net.Conn) error
		want string
	}{
		{"hello", func(c net.Conn) error { return protocol.EncodeMessage(c, &protocol.Request{Hello: "hello"}) }, ""},
		{"invalid JSON", func(c net.Conn) error {
			_, err := c.Write([]byte("00000001:{"))
			return err
		}, "failed to decode command"},
		{"handler error", func(c net.Conn) error {
			return protocol.EncodeMessage(c, &protocol.Request{Files: []protocol.File{{Task: "unsupported"}}})
		}, "unsupported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer client.Close()
			if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
				server.Close()
				t.Fatal(err)
			}
			lyt := layout.Test(t.TempDir())
			done := make(chan error, 1)
			go func() {
				defer server.Close()
				done <- handleRequest(lyt, server)
			}()

			if err := tc.send(client); err != nil {
				t.Fatal(err)
			}
			var response protocol.Response
			if err := json.NewDecoder(client).Decode(&response); err != nil {
				t.Fatal(err)
			}
			err := <-done
			if tc.want == "" {
				if err != nil || response.Error != "" || response.Version != foundation.Version || response.AppReady {
					t.Fatalf("unexpected hello response: %+v, handler error %v", response, err)
				}
			} else if err == nil || response.Error != err.Error() || !strings.Contains(response.Error, tc.want) {
				t.Fatalf("wire error = %q, handler error = %v, want %q", response.Error, err, tc.want)
			}
		})
	}
}
