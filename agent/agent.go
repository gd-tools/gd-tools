package agent

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"sync/atomic"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/spf13/cobra"
)

var (
	tlsListen = tls.Listen
	debugFlag atomic.Bool
)

func SetDebugFlag(flag bool) {
	debugFlag.Store(flag)
}

func GetDebugFlag() bool {
	return debugFlag.Load()
}

const agentDescribe = `Run the deployment agent and accept authenticated requests over mutual TLS.`

// NewAgentCommand creates the agent subcommand.
func NewAgentCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Run the gd-tools mTLS agent",
		Long:  agentDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunAgent(lyt, cmd)
		},
	}

	cmd.Flags().Bool("debug", false, "print debug output")
	cmd.Flags().Int("port", transport.DefaultTLSPort, "port for the mTLS phase")

	return cmd
}

func RunAgent(lyt *layout.Layout, cmd *cobra.Command) error {
	if cmd == nil {
		return fmt.Errorf("missing cobra command")
	}

	debug, err := cmd.Flags().GetBool("debug")
	if err != nil {
		return err
	}
	SetDebugFlag(debug)

	port, err := cmd.Flags().GetInt("port")
	if err != nil {
		return err
	}

	if lyt == nil {
		lyt = layout.Prod()
	}

	tlsCfg, err := transport.LoadAgentTLSConfig(lyt)
	if err != nil {
		return err
	}

	address := fmt.Sprintf(":%d", port)
	listener, err := tlsListen("tcp", address, tlsCfg)
	if err != nil {
		return fmt.Errorf("failed to listen on address %s: %w", address, err)
	}
	defer listener.Close()

	log.Printf("agent listening on address %s", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("accept agent connection: %w", err)
		}

		go func(conn net.Conn) {
			defer conn.Close()

			remote := conn.RemoteAddr().String()

			tlsConn, ok := conn.(*tls.Conn)
			if !ok {
				log.Printf("ERROR: non-TLS connection from %s", remote)
				return
			}

			if err := tlsConn.Handshake(); err != nil {
				log.Printf("TLS handshake rejected from %s: %v", remote, err)
				return
			}

			log.Printf("mTLS connection accepted from %s", remote)
			handleRequest(lyt, tlsConn)
		}(conn)
	}
}

func handleRequest(lyt *layout.Layout, conn net.Conn) (retErr error) {
	var req protocol.Request
	var resp protocol.Response

	defer func() {
		if rec := recover(); rec != nil {
			retErr = fmt.Errorf("panic in handler: %v", rec)
		}
		EncodeResponse(conn, &resp, retErr)
	}()

	raw, err := protocol.DecodeMessage(conn, &req)
	if GetDebugFlag() {
		log.Printf("request: %d bytes", len(raw))
	}
	if err != nil {
		return fmt.Errorf("failed to decode command: %w", err)
	}

	if len(req.Reload.Services) > 0 {
		return HandleReload(lyt, &req, &resp)
	}

	for _, service := range req.Services.Lines() {
		resp.Services.Ensure(service)
	}

	if err := Dispatch(lyt, &req, &resp); err != nil {
		return err
	}

	if GetDebugFlag() {
		for _, line := range resp.InfoLines.Lines() {
			log.Printf("--> resp.Line = %q", line)
		}
	}

	return nil
}

func EncodeResponse(w io.Writer, resp *protocol.Response, err error) {
	if resp == nil {
		resp = &protocol.Response{}
	}

	if err != nil {
		resp.Error = err.Error()
	} else if GetDebugFlag() {
		log.Printf("response: %+v", resp)
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("ERROR: failed to encode response: %v", err)
	}
}
