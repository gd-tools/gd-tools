package agent

import (
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestMailActivationWaitsAndRetries(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	prepareTestMailTLS(t, lyt)
	const primary = "mail.example.test"
	const alias = "imap.example.test"
	writeMailActivationFile(t, lyt, lyt.CaddySitePath("mail"), protocol.CertSyncMail+primary+"\n"+protocol.CertSyncMail+alias+"\n")
	sni := lyt.EtcPath("postfix", "sni_maps")
	writeMailActivationFile(t, lyt, sni, primary+"\n"+alias+"\n")

	var calls []string
	var failCaddy, failPostmap bool
	lyt.Returner = serviceReturner{output: func(name string, args ...string) (string, error) {
		if name == "postmap" {
			if len(args) != 2 || args[0] != "-F" || args[1] == sni || filepath.Base(args[1]) != filepath.Base(sni) {
				t.Errorf("unexpected postmap arguments: %v", args)
				return "", errors.New("invalid postmap command")
			}
			writeMailActivationFile(t, lyt, args[1]+".db", "new database")
			args[1] = sni
		}
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		if name == "systemctl" && args[0] == "show" {
			return "active", nil
		}
		if name == "caddy" && failCaddy || name == "postmap" && failPostmap {
			return "", errors.New("temporary failure")
		}
		return "", nil
	}}
	assertCalls := func(want ...string) {
		t.Helper()
		if !slices.Equal(calls, want) {
			t.Fatalf("calls = %v, want %v", calls, want)
		}
		calls = nil
	}

	begin := protocol.Request{MailDeployment: protocol.MailDeploymentBegin}
	commit := protocol.Request{MailDeployment: protocol.MailDeploymentCommit}
	if err := sendTestMailDeployment(t, lyt, &begin); err != nil {
		t.Fatal(err)
	}
	for _, service := range serveServices {
		if err := serveMarkPending(lyt, service); err != nil {
			t.Fatal(err)
		}
	}
	installTestCaddyCertificate(t, lyt, primary)
	if err := reconcileMailActivation(lyt); err != nil {
		t.Fatal(err)
	}
	assertCalls()

	failCaddy = true
	commit.Reload.Ensure("caddy", nil)
	if err := sendTestMailDeployment(t, lyt, &commit); err == nil {
		t.Fatal("commit succeeded despite Caddy failure")
	}
	assertCalls("systemctl show --property=ActiveState --value caddy", "caddy reload --config "+lyt.EtcPath("caddy", "Caddyfile")+" --adapter caddyfile")
	if err := reconcileMailActivation(lyt); err != nil {
		t.Fatal(err)
	}
	assertCalls()

	failCaddy = false
	if err := sendTestMailDeployment(t, lyt, &commit); err != nil {
		t.Fatal(err)
	}
	assertCalls("systemctl show --property=ActiveState --value caddy", "caddy reload --config "+lyt.EtcPath("caddy", "Caddyfile")+" --adapter caddyfile")

	if err := reconcileMailActivation(lyt); err != nil {
		t.Fatal(err)
	}
	assertCalls()

	writeMailActivationFile(t, lyt, lyt.CaddyPath("test-ca", alias+".crt"), "invalid certificate")
	writeMailActivationFile(t, lyt, lyt.CaddyPath("test-ca", alias+".key"), "invalid key")
	if err := reconcileMailActivation(lyt); err == nil {
		t.Fatal("activation did not report the invalid certificate pair")
	}
	assertCalls()
	for _, service := range serveServices {
		path := lyt.EtcPath(service, "tls", alias, "privkey.pem")
		if exists, err := lyt.Exists(path); err != nil || exists {
			t.Fatalf("%s: invalid key was copied or check failed: %v", service, err)
		}
	}

	installTestCaddyCertificate(t, lyt, alias)
	writeMailActivationFile(t, lyt, sni+".db", "existing database")
	failPostmap = true
	if err := reconcileMailActivation(lyt); err == nil {
		t.Fatal("activation did not report the Postfix database failure")
	}
	assertCalls("postmap -F "+sni, "doveconf", "systemctl restart dovecot")

	if data, err := lyt.ReadFile(sni + ".db"); err != nil || string(data) != "existing database" {
		t.Fatalf("existing SNI database changed: %q, %v", data, err)
	}

	failPostmap = false
	if err := reconcileMailActivation(lyt); err != nil {
		t.Fatal(err)
	}
	assertCalls("postmap -F "+sni, "postfix check", "systemctl restart postfix")
	if data, err := lyt.ReadFile(sni + ".db"); err != nil || string(data) != "new database" {
		t.Fatalf("new SNI database was not published: %q, %v", data, err)
	}
	info, err := lyt.Stat(sni + ".db")
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("expected database mode 0640: %v, %v", info, err)
	}
	if err := reconcileMailActivation(lyt); err != nil {
		t.Fatal(err)
	}
	assertCalls()
}

func sendTestMailDeployment(t *testing.T, lyt *layout.Layout, req *protocol.Request) error {
	t.Helper()
	client, server := net.Pipe()
	defer client.Close()
	done := make(chan error, 1)
	go func() {
		defer server.Close()
		done <- handleRequest(lyt, server)
	}()
	if err := protocol.EncodeMessage(client, req); err != nil {
		t.Fatal(err)
	}
	var resp protocol.Response
	if err := json.NewDecoder(client).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	err := <-done
	if (err == nil && resp.Error != "") || (err != nil && resp.Error != err.Error()) {
		t.Fatalf("wire error = %q, handler error = %v", resp.Error, err)
	}
	return err
}
