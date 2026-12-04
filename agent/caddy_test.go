package agent

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

const testCaddyMain = "import sites/*.caddy\n"

func TestCaddyPublicationAndActivation(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	main := lyt.EtcPath("caddy", "Caddyfile")
	writeMailActivationFile(t, lyt, main, testCaddyMain)
	radicale := lyt.CaddySitePath("radicale.example.test")
	writeMailActivationFile(t, lyt, radicale, "existing Radicale site")
	site := lyt.CaddySitePath("app.example.test")
	badSite := lyt.CaddySitePath("bad.example.test")
	cause := errors.New("synthetic Caddy failure")
	var failReload bool
	state := "active"
	var calls []string
	lyt.Returner = serviceReturner{output: func(name string, args ...string) (string, error) {
		switch {
		case name == "systemctl" && slices.Equal(args, []string{"show", "--property=ActiveState", "--value", "caddy"}):
			calls = append(calls, "state")
			return state, nil
		case name == "systemctl" && slices.Equal(args, []string{"enable", "--now", "caddy"}):
			calls = append(calls, "start")
			return "", nil
		case name == "caddy" && len(args) == 5 && slices.Equal(args[3:], []string{"--adapter", "caddyfile"}):
			calls = append(calls, args[0])
			switch args[0] {
			case "validate":
				if got, err := lyt.ReadFile(args[2]); err != nil || string(got) != testCaddyMain {
					t.Fatalf("validation did not see the complete configuration: %q, %v", got, err)
				}
				root := filepath.Dir(args[2])
				if got, err := lyt.ReadFile(filepath.Join(root, "sites", filepath.Base(radicale))); err != nil || string(got) != "existing Radicale site" {
					t.Fatalf("existing site omitted from candidate: %q, %v", got, err)
				}
				if exists, _ := lyt.Exists(filepath.Join(root, "sites", filepath.Base(badSite))); exists {
					return "invalid candidate", cause
				}
			case "reload":
				if args[2] != main {
					t.Fatalf("reload used %q, want %q", args[2], main)
				}
				if got, err := lyt.ReadFile(site); err != nil || string(got) != "app site" {
					t.Fatalf("reload did not see the published site: %q, %v", got, err)
				}
				if failReload {
					return "reload interrupted after publication", cause
				}
			default:
				t.Fatalf("unexpected Caddy command %v", args)
			}
			return "", nil
		default:
			t.Fatalf("unexpected command %s %v", name, args)
			return "", nil
		}
	}}
	assertCalls := func(want ...string) {
		t.Helper()
		if !slices.Equal(calls, want) {
			t.Fatalf("commands = %v, want %v", calls, want)
		}
		calls = nil
	}
	file := protocol.File{Task: protocol.FileTaskWrite, Path: site, Content: []byte("app site"), Mode: 0o644, Service: "caddy"}
	bad := file
	bad.Path = badSite
	apply := func(files ...protocol.File) error {
		t.Helper()
		return HandleReload(t.Context(), lyt, &protocol.Request{Files: files, Reload: protocol.ServiceList{
			Services: []protocol.Service{{Name: "caddy"}},
		}}, &protocol.Response{})
	}

	if err := apply(file, bad); !errors.Is(err, cause) || !strings.Contains(err.Error(), "invalid candidate") {
		t.Fatalf("expected validation failure, got %v", err)
	}
	for _, path := range []string{site, badSite} {
		if exists, err := lyt.Exists(path); err != nil || exists {
			t.Fatalf("part of the invalid batch was published: %s (%v)", path, err)
		}
	}
	assertCalls("validate", "validate")

	failReload = true
	if err := apply(file); !errors.Is(err, cause) {
		t.Fatalf("expected reload failure, got %v", err)
	}
	assertCalls("validate", "state", "reload")

	failReload = false
	for range 2 {
		if err := apply(file); err != nil {
			t.Fatal(err)
		}
		assertCalls("state", "reload")
	}

	state = "inactive"
	if err := apply(file); err != nil {
		t.Fatal(err)
	}
	assertCalls("state", "validate", "start")
}

func TestCaddyRetriesAfterPublicationWithoutReload(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	writeMailActivationFile(t, lyt, lyt.EtcPath("caddy", "Caddyfile"), testCaddyMain)
	site := lyt.CaddySitePath("pending.example.test")
	file := protocol.File{Task: protocol.FileTaskWrite, Path: site, Content: []byte("pending site"), Mode: 0o644, Service: "caddy"}
	if err := publishCaddyFile(lyt, file); err != nil {
		t.Fatal(err)
	}
	var commands []string
	lyt.Returner = serviceReturner{output: func(name string, args ...string) (string, error) {
		commands = append(commands, name+" "+args[0])
		return "active", nil
	}}
	if err := applyCaddy(t.Context(), lyt, []protocol.File{file}, &protocol.Response{}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"systemctl show", "caddy reload"}; !slices.Equal(commands, want) {
		t.Fatalf("commands = %v, want %v", commands, want)
	}
}

func TestCaddySerializesConcurrentPublications(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	writeMailActivationFile(t, lyt, lyt.EtcPath("caddy", "Caddyfile"), testCaddyMain)
	first := lyt.CaddySitePath("first.example.test")
	second := lyt.CaddySitePath("second.example.test")
	reloading := make(chan struct{})
	resume := make(chan struct{})
	var reloads int
	lyt.Returner = serviceReturner{output: func(name string, args ...string) (string, error) {
		if name == "systemctl" {
			return "active", nil
		}
		if args[0] == "reload" {
			reloads++
			if reloads == 1 {
				close(reloading)
				<-resume
			}
		}
		return "", nil
	}}
	done := make(chan error, 2)
	apply := func(path string) {
		file := protocol.File{Task: protocol.FileTaskWrite, Path: path, Content: []byte(filepath.Base(path)), Mode: 0o644, Service: "caddy"}
		done <- applyCaddy(t.Context(), lyt, []protocol.File{file}, &protocol.Response{})
	}
	go apply(first)
	select {
	case err := <-done:
		t.Fatalf("deployment never reached reload: %v", err)
	case <-reloading:
	}
	go apply(second)
	if caddyMu.TryLock() {
		caddyMu.Unlock()
		close(resume)
		t.Fatal("Caddy lock was released before completing activation")
	}
	close(resume)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{first, second} {
		got, err := lyt.ReadFile(path)
		if err != nil || string(got) != filepath.Base(path) {
			t.Fatalf("site %s was lost: %q, %v", path, got, err)
		}
	}
}

func TestCaddyInitialConfigurationStagesMainAndSite(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	main, site := lyt.EtcPath("caddy", "Caddyfile"), lyt.CaddySitePath("initial.example.test")
	lyt.Returner = serviceReturner{output: func(name string, args ...string) (string, error) {
		if name == "systemctl" && args[0] == "show" {
			return "inactive", nil
		}
		if name == "caddy" && args[0] == "validate" && args[2] != main {
			if exists, _ := lyt.Exists(site); exists {
				t.Fatal("site published before its full candidate was validated")
			}
			stagedSite := filepath.Join(filepath.Dir(args[2]), "sites", filepath.Base(site))
			if got, err := lyt.ReadFile(stagedSite); err != nil || string(got) != "initial site" {
				t.Fatalf("validation did not see staged initial site: %q, %v", got, err)
			}
		}
		return "", nil
	}}
	files := []protocol.File{
		{Task: protocol.FileTaskWrite, Path: main, Content: []byte(testCaddyMain), Mode: 0o644, Service: "caddy"},
		{Task: protocol.FileTaskWrite, Path: site, Content: []byte("initial site"), Mode: 0o644, Service: "caddy"},
	}
	if err := applyCaddy(t.Context(), lyt, files, &protocol.Response{}); err != nil {
		t.Fatal(err)
	}
	if info, err := lyt.Stat(lyt.CaddySitesDir()); err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("unreadable published site directory: %v, %v", info, err)
	}
}

func TestCaddyDNSBlocksPublicationAndPreservesMailHold(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	writeMailActivationFile(t, lyt, lyt.EtcPath("caddy", "Caddyfile"), testCaddyMain)
	existingSite := lyt.CaddySitePath("existing.example.test")
	writeMailActivationFile(t, lyt, existingSite, "existing.example.test {}")
	newSite := lyt.CaddySitePath("webmail.example.test")

	oldCheck, oldHosts := checkCaddyDNS, readCaddyHosts
	t.Cleanup(func() { checkCaddyDNS, readCaddyHosts = oldCheck, oldHosts })
	active := map[string]bool{"existing.example.test": true}
	readCaddyHosts = func(context.Context, *layout.Layout) (map[string]bool, error) { return active, nil }
	var attempts, reloads int
	checkCaddyDNS = func(_ context.Context, names []protocol.PublicDNS) error {
		if !caddyMu.TryLock() {
			t.Fatal("DNS query was made under the Caddy lock")
		}
		caddyMu.Unlock()
		attempts++
		if len(names) != 1 || names[0].Name != "webmail.example.test" {
			t.Fatalf("unexpected DNS checks: %+v", names)
		}
		if attempts == 1 {
			return errors.New("recursive DNS: NXDOMAIN")
		}
		return nil
	}
	lyt.Returner = serviceReturner{output: func(name string, args ...string) (string, error) {
		if name == "systemctl" {
			return "active", nil
		}
		if name == "caddy" && args[0] == "reload" {
			reloads++
			if reloads == 1 {
				return "", errors.New("simulated failed reload")
			}
			active["webmail.example.test"] = true
		}
		return "", nil
	}}
	if err := handleMailDeployment(t.Context(), lyt, &protocol.Request{MailDeployment: protocol.MailDeploymentBegin}, &protocol.Response{}); err != nil {
		t.Fatal(err)
	}
	req := &protocol.Request{MailDeployment: protocol.MailDeploymentCommit}
	req.Reload.Ensure("caddy", nil)
	for _, site := range []struct{ path, hostname string }{{existingSite, "existing.example.test"}, {newSite, "webmail.example.test"}} {
		req.AddFile(protocol.File{Task: protocol.FileTaskWrite, Path: site.path, Mode: 0o644, Service: "caddy",
			Content: []byte(site.hostname + " {}"), PublicDNS: []protocol.PublicDNS{{Name: site.hostname}}})
	}
	resp := &protocol.Response{}
	if err := handleMailDeployment(t.Context(), lyt, req, resp); err != nil || resp.DNSPending == "" || reloads != 0 {
		t.Fatalf("DNS did not block activation: %v, pending=%q, reloads=%d", err, resp.DNSPending, reloads)
	}
	if exists, _ := lyt.Exists(newSite); exists {
		t.Fatal("a site with pending DNS entered the live import tree")
	}
	if content, err := lyt.ReadFile(existingSite); err != nil || string(content) != "existing.example.test {}" {
		t.Fatal("existing Caddy site changed while DNS was pending")
	}
	if exists, _ := lyt.Exists(mailConfiguringPath(lyt)); !exists {
		t.Fatal("DNS wait released the mail activation hold")
	}

	if err := handleMailDeployment(t.Context(), lyt, req, &protocol.Response{}); err == nil {
		t.Fatal("expected the first actual reload to fail")
	}
	if err := handleMailDeployment(t.Context(), lyt, req, &protocol.Response{}); err != nil || attempts != 3 {
		t.Fatalf("an on-disk site with failed reload was not checked again: %v, attempts=%d", err, attempts)
	}
	if err := HandleReload(t.Context(), lyt, req, &protocol.Response{}); err != nil || attempts != 3 {
		t.Fatalf("unchanged active site needed another DNS check: %v, attempts=%d", err, attempts)
	}
}

func TestDecodeActiveCaddyHosts(t *testing.T) {
	config := `{"http":{"servers":{"srv0":{"routes":[{"match":[{"host":["Existing.Example.Test."]}],
		"handle":[{"routes":[{"match":[{"host":["nested.example.test"]}]}]}]}]}}},"tls":{"certificates":{"automate":["mail.example.test"]}}}`
	hosts, err := decodeActiveCaddyHosts(strings.NewReader(config))
	if err != nil || len(hosts) != 3 || !hosts["existing.example.test"] || !hosts["nested.example.test"] || !hosts["mail.example.test"] {
		t.Fatalf("hosts = %v, %v", hosts, err)
	}
}

func TestAbandonedCaddyRequestCancelsDNSProbe(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	oldCheck, oldHosts := checkCaddyDNS, readCaddyHosts
	t.Cleanup(func() { checkCaddyDNS, readCaddyHosts = oldCheck, oldHosts })
	readCaddyHosts = func(context.Context, *layout.Layout) (map[string]bool, error) { return nil, nil }
	started := make(chan struct{})
	checkCaddyDNS = func(ctx context.Context, _ []protocol.PublicDNS) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}

	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	done := make(chan error, 1)
	go func() { done <- handleRequest(lyt, server) }()
	path := lyt.CaddySitePath("new.example.test")
	req := &protocol.Request{Files: []protocol.File{{
		Path: path, Task: protocol.FileTaskWrite, Mode: 0o644, Service: "caddy",
		PublicDNS: []protocol.PublicDNS{{Name: "new.example.test"}},
	}}}
	req.Reload.Ensure("caddy", nil)
	if err := protocol.EncodeMessage(client, req); err != nil {
		t.Fatal(err)
	}
	<-started
	client.Close()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Caddy request = %v, want cancellation", err)
	}
	if exists, _ := lyt.Exists(path); exists {
		t.Fatal("canceled DNS check published a site")
	}
}
