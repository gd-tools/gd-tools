package deploy

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/gd-tools/gd-tools/ui"
)

// SendHello verifies that the remote agent is reachable and matches the local build version.
func SendHello(ctx context.Context, dctx *DeployContext) error {
	duration := time.Duration(dctx.Timeout) * time.Second

	helloCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	req := protocol.Request{
		Hello: "hello",
	}

	resp, err := Send(helloCtx, dctx, &req)
	if err != nil {
		return err
	}

	if resp.Version != foundation.Version {
		return fmt.Errorf("invalid version from 'hello': %q", resp.Version)
	}

	return nil
}

// Send performs one complete mTLS roundtrip:
//
//   - dial
//   - TLS handshake
//   - send request
//   - read response
//   - close connection
func Send(ctx context.Context, dctx *DeployContext, req *protocol.Request) (*protocol.Response, error) {
	if dctx == nil {
		panic("missing Server in Send()")
	}
	if dctx.Server == nil {
		panic("missing Server in Send()")
	}
	if req == nil {
		panic("missing Request in Send()")
	}

	if ui.Dry() {
		return nil, fmt.Errorf("cannot send an agent request during a dry run")
	}

	// Leave room for Compose startup and the agent's failure diagnosis.
	// An explicit caller deadline still takes precedence.
	switch {
	case req.Compose != nil && req.Compose.FQDN != "":
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, protocol.AppComposeRequestTimeout)
		defer cancel()
	case req.WordPress != nil:
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, protocol.WordPressReadinessTimeout+15*time.Second)
		defer cancel()
	case req.Seafile != nil && req.Seafile.VerifyHTTPS:
		var cancel context.CancelFunc
		timeout := protocol.SeafileHTTPSTimeout + 15*time.Second
		if req.Seafile.HasResources() {
			timeout += protocol.SeafileResourcesTimeout
		}
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	case req.Seafile != nil:
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, protocol.SeafileRequestTimeout)
		defer cancel()
	case req.Nextcloud != nil:
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, protocol.NextcloudReconcileTimeout+15*time.Second)
		defer cancel()
	}

	var resp protocol.Response

	conn, err := dialTLS(ctx, dctx.Server)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	if err := protocol.EncodeMessage(conn, req); err != nil {
		return nil, err
	}

	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	if resp.Breakpoint != "" {
		dctx.Breakpoint = resp.Breakpoint
		return &resp, nil
	}

	for _, service := range resp.Services.Lines() {
		dctx.Services.Ensure(service)
	}

	for _, line := range resp.InfoLines.Lines() {
		if strings.HasPrefix(line, "[ok]") {
			msg := strings.TrimSpace(line[4:])
			ui.Verified(msg)
			continue
		}

		if strings.HasPrefix(line, "[do]") {
			msg := strings.TrimSpace(line[4:])
			ui.Action(msg)
			continue
		}

		ui.Println(line)
	}

	return &resp, nil
}

// dialTLS connects to the configured IPv4 address and verifies the certificate against the server FQDN.
func dialTLS(ctx context.Context, srv *resource.Server) (*tls.Conn, error) {
	target := fmt.Sprintf("%s:%d", srv.IPv4Addr, srv.TLSPort)
	ui.Debug("connect to: %s", target)

	dialer := &net.Dialer{}
	rawConn, err := dialer.DialContext(ctx, "tcp", target)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", target, err)
	}

	// The TCP endpoint is an IP address, but the certificate identifies the server by name.
	tlsCfg, err := transport.LoadClientTLSConfig(srv.Transport, srv.FQDN())
	if err != nil {
		rawConn.Close()
		return nil, err
	}

	conn := tls.Client(rawConn, tlsCfg)

	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			conn.Close()
			return nil, fmt.Errorf("set deadline: %w", err)
		}
	}

	if err := conn.Handshake(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("tls handshake with %s failed: %w", target, err)
	}

	return conn, nil
}
