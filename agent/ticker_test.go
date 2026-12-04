package agent

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"os/user"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestCertRunSyncOnlyMarksChangedCertificates(t *testing.T) {
	lyt := layout.Test(t.TempDir())

	const host = "mail.example.test"
	prepareTestMailTLS(t, lyt)
	writeMailActivationFile(t, lyt, lyt.CaddySitePath("mail"), protocol.CertSyncMail+host+"\n")
	installTestCaddyCertificate(t, lyt, host)

	for _, changed := range []bool{true, false, true} {
		if ready, err := certRunSync(lyt); err != nil || !ready {
			t.Fatalf("certificate synchronization ready = %t: %v", ready, err)
		}
		for _, service := range serveServices {
			for target, source := range map[string]string{"pubcert.pem": host + ".crt", "privkey.pem": host + ".key"} {
				path := lyt.EtcPath(service, "tls", host, target)
				data, err := lyt.ReadFile(path)
				want, sourceErr := lyt.ReadFile(lyt.CaddyPath("test-ca", source))
				if err != nil || sourceErr != nil || string(data) != string(want) {
					t.Fatalf("%s: unexpected contents or error %v", path, err)
				}
				info, err := lyt.Stat(path)
				if err != nil || info.Mode().Perm() != 0o640 {
					t.Fatalf("%s: expected mode 0640: %v", path, err)
				}
			}
			if pending, err := serveIsPending(lyt, service); err != nil || pending != changed {
				t.Fatalf("%s: pending = %t, want %t: %v", service, pending, changed, err)
			}
			if changed {
				if err := lyt.Remove(servePendingPath(lyt, service)); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !changed {
			installTestCaddyCertificate(t, lyt, host)
		}
	}
}

func TestServeRunSyncRetriesFailedRestart(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	const host = "mail.example.test"
	writeMailActivationFile(t, lyt, lyt.CaddySitePath("mail"), protocol.CertSyncMail+host+"\n")
	writeMailActivationFile(t, lyt, lyt.EtcPath("postfix", "sni_maps"), host)
	installTestCaddyCertificate(t, lyt, host)
	prepareTestMailTLS(t, lyt)
	if ready, err := certRunSync(lyt); err != nil || !ready {
		t.Fatalf("certificate synchronization ready = %t: %v", ready, err)
	}

	var services []string
	failPostfix := true
	lyt.Returner = serviceReturner{output: func(name string, args ...string) (string, error) {
		switch name {
		case "postmap":
			writeMailActivationFile(t, lyt, args[1]+".db", "test database")
			return "", nil
		case "doveconf", "postfix":
			return "", nil
		}
		if name != "systemctl" || len(args) != 2 || args[0] != "restart" {
			t.Fatalf("unexpected command %s %v", name, args)
		}
		services = append(services, args[1])
		if failPostfix && args[1] == "postfix" {
			return "test restart diagnostic", errors.New("test restart failure")
		}
		return "", nil
	}}
	for _, service := range serveServices {
		if err := serveMarkPending(lyt, service); err != nil {
			t.Fatal(err)
		}
	}
	if err := serveRunSync(lyt); err == nil {
		t.Fatal("restart failure was ignored")
	}
	for _, tc := range []struct {
		path string
		want bool
	}{
		{servePendingPath(lyt, "postfix"), false},
		{servePendingPath(lyt, "postfix") + ".processing", true},
		{servePendingPath(lyt, "dovecot") + ".processing", false},
	} {
		if got, err := lyt.Exists(tc.path); err != nil || got != tc.want {
			t.Fatalf("marker %s: present = %t, want %t: %v", tc.path, got, tc.want, err)
		}
	}

	failPostfix = false
	for range 2 {
		if err := serveRunSync(lyt); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := serveIsPending(lyt, "postfix"); err != nil || got {
		t.Fatalf("Postfix marker was not acknowledged: %v", err)
	}
	if !slices.Equal(services, []string{"postfix", "dovecot", "postfix"}) {
		t.Fatalf("restart order = %v", services)
	}
}

func writeMailActivationFile(t *testing.T, lyt *layout.Layout, path, content string) {
	t.Helper()
	if err := lyt.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := lyt.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func prepareTestMailTLS(t *testing.T, lyt *layout.Layout) {
	t.Helper()
	withUserLookup(t, func(string) (*user.User, error) { return &user.User{Uid: "0"}, nil })
	withGroupLookup(t, func(string) (*user.Group, error) { return &user.Group{Gid: "100"}, nil })
	for _, service := range serveServices {
		if err := lyt.MkdirAll(lyt.EtcPath(service, "tls"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func installTestCaddyCertificate(t *testing.T, lyt *layout.Layout, host string) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		DNSNames:     []string{host},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
	}
	crt, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
	if err != nil {
		t.Fatal(err)
	}
	key, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	writeMailActivationFile(t, lyt, lyt.CaddyPath("test-ca", host+".crt"), string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: crt})))
	writeMailActivationFile(t, lyt, lyt.CaddyPath("test-ca", host+".key"), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})))
}
