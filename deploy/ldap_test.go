package deploy

import (
	"crypto/tls"
	"net"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/spf13/afero"
)

func TestSyncLDAPPersistsReconciledHashesBeforeSending(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	const oldPassword = "synthetic-old-password"
	const newPassword = "synthetic-new-password"
	oldHash, err := app.Argon2id(oldPassword)
	if err != nil {
		t.Fatal(err)
	}
	raw := &resource.Organization{Layout: lyt, Origin: "example.test", AppUsers: []app.User{
		{Login: "alice", Password: newPassword, PswdHash: oldHash, UpdatedAt: 123},
		{Login: "bob", Password: oldPassword, PswdHash: oldHash},
		{Login: "carol", Password: newPassword},
	}}
	if err := raw.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	org, err := resource.TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	if org.AppUsers[0].PswdHash != oldHash || org.AppUsers[2].PswdHash != "" {
		t.Fatal("loading repaired the manually changed credentials")
	}

	// Fail persistence first. The operation must stop before dialing an agent
	// and leave the in-memory users ready for a safe retry.
	fs := lyt.FS
	lyt.FS = afero.NewReadOnlyFs(fs)
	err = syncLDAP(t.Context(), &DeployContext{Organization: org})
	lyt.FS = fs
	if err == nil || !strings.Contains(err.Error(), "save LDAP password hashes") {
		t.Fatalf("expected save failure before transport, got %v", err)
	}
	if org.AppUsers[0].PswdHash != oldHash || org.AppUsers[2].PswdHash != "" {
		t.Fatal("failed save changed the live credentials")
	}

	keys, err := transport.Generate("apps.example.test")
	if err != nil {
		t.Fatal(err)
	}
	srv := &resource.Server{HostName: "apps", DomainName: "example.test", IPv4Addr: "127.0.0.1", Transport: *keys}
	archive, err := archiveData(lyt, srv)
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
	listener, err := tls.Listen("tcp4", "127.0.0.1:0", config)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	srv.TLSPort = listener.Addr().(*net.TCPAddr).Port
	stopped := make(chan error, 1)
	requests := 0
	received := make([]string, len(org.AppUsers))
	go func() {
		stopped <- answerAppDeployRequests(listener, func(req protocol.Request) protocol.Response {
			requests++
			if req.LDAP == nil || len(req.LDAP.Users) != len(received) {
				return protocol.Response{Error: "unexpected LDAP request"}
			}
			var saved resource.Organization
			if err := resource.LoadJSON(fs, resource.OrganizationFile, &saved); err != nil {
				return protocol.Response{Error: "could not read persisted credentials"}
			}
			for index, user := range req.LDAP.Users {
				if user.Password != "" || user.PswdHash != "{ARGON2}"+saved.AppUsers[index].PswdHash {
					return protocol.Response{Error: "sent credentials differ from the saved hashes or include a cleartext password"}
				}
				if requests == 2 && received[index] != user.PswdHash {
					return protocol.Response{Error: "repeat synchronization changed a valid hash"}
				}
				received[index] = user.PswdHash
			}
			return protocol.Response{}
		})
	}()
	dctx := &DeployContext{Organization: org, Server: srv, Timeout: 5}
	for range 2 {
		if err := syncLDAP(t.Context(), dctx); err != nil {
			t.Fatal(err)
		}
	}
	listener.Close()
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
	if requests != 2 || org.AppUsers[0].PswdHash == oldHash || org.AppUsers[1].PswdHash != oldHash || org.AppUsers[0].UpdatedAt != 123 {
		t.Fatal("unexpected hash reconciliation or timestamp change")
	}
	for _, index := range []int{0, 2} {
		user := org.AppUsers[index]
		if ok, err := app.Argon2idVerify(newPassword, user.PswdHash); err != nil || !ok {
			t.Fatalf("persisted hash %d does not match the manually saved password", index)
		}
	}
}
