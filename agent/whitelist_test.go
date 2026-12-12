package agent

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/afero"
)

func TestWhitelistAccess(t *testing.T) {
	lyt := testCredentialLayout(t, []protocol.Credential{{Email: "user@example.test", Value: "synthetic"}})
	org := &resource.Organization{Layout: lyt, AccountOffset: "-3.5", DomainOffset: "-6"}
	config := render.Parse("rspamd/multimap.conf", &resource.Server{Organization: org})
	accountPath := lyt.DataPath("rspamd", "whitelist_account.map")
	domainPath := lyt.DataPath("rspamd", "whitelist_domain.map")
	for path, data := range map[string]string{
		accountPath: "existing@sender.test\n",
		domainPath:  "sender.test\n",
		lyt.EtcPath("rspamd", "local.d", "multimap.conf"):      string(config),
		lyt.MailboxesPath("example.test", "user", ProfileName): `{"is_admin":true}`,
	} {
		if _, err := resource.SaveFile(lyt.FS, path, []byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	sm := NewSessionManager(lyt, domainServer{Domain: "example.test"})
	login := httptest.NewRecorder()
	if _, err := sm.CreateSession("user@other.test", login); err == nil {
		t.Fatal("accepted foreign domain")
	}
	sid, err := sm.CreateSession("user@example.test", login)
	if err != nil {
		t.Fatal(err)
	}
	sess, _ := sm.GetSession(sid)
	setAdmin := func(admin bool) {
		t.Helper()
		mailbox := protocol.Mailbox{Address: sess.Address, IsAdmin: admin}
		if _, err := resource.SaveJSON(lyt.FS, lyt.MailboxesPath(sm.Domain, "user", MailboxName), mailbox); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", sm.ServeIndex())
	mux.HandleFunc(WhitelistURL, sm.RequireSession(sm.ServeWhitelist()))
	call := func(method, path, form string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(login.Result().Cookies()[0])
		resp := httptest.NewRecorder()
		sm.Middleware(mux).ServeHTTP(resp, req)
		if resp.Code != status {
			t.Fatalf("%s %s returned %d, want %d", method, path, resp.Code, status)
		}
		return resp.Body.String()
	}
	add := "list=account&action=add&entry=New@Sender.Test"
	token := "&csrf=" + sess.CSRF
	setAdmin(false)
	if strings.Contains(call("GET", "/", "", 200), WhitelistURL) {
		t.Fatal("visible admin link")
	}
	call("GET", WhitelistURL, "", 403)
	call("POST", WhitelistURL, add+token, 403)
	setAdmin(true)
	if !strings.Contains(call("GET", "/", "", 200), WhitelistURL) {
		t.Fatal("missing admin link")
	}
	body := call("GET", WhitelistURL, "", 200)
	for _, want := range []string{"existing@sender.test", "<td>sender.test</td>", "-3.5", "-6", sess.CSRF} {
		if !strings.Contains(body, want) {
			t.Errorf("missing map entry, score or CSRF token")
		}
	}
	call("POST", WhitelistURL, add, 403)
	call("POST", WhitelistURL, add+"&csrf=wrong", 403)
	call("POST", WhitelistURL, "list=domain&action=remove&entry=sender.test", 403)
	check := func(path, want string) {
		t.Helper()
		if data, err := lyt.ReadFile(path); err != nil || string(data) != want {
			t.Fatalf("map = %q, %v, want %q", data, err, want)
		}
	}
	check(accountPath, "existing@sender.test\n")
	check(domainPath, "sender.test\n")
	call("POST", WhitelistURL, add+token, 303)
	check(accountPath, "existing@sender.test\nnew@sender.test\n")
	call("POST", WhitelistURL, "list=account&action=remove&entry=new@sender.test"+token, 303)
	check(accountPath, "existing@sender.test\n")
	call("POST", WhitelistURL, "list=domain&action=add&entry=Other.Test."+token, 303)
	check(domainPath, "sender.test\nother.test\n")
	call("POST", WhitelistURL, "list=domain&action=remove&entry=sender.test"+token, 303)
	check(domainPath, "other.test\n")
	setAdmin(false)
	call("GET", WhitelistURL, "", 403)
	call("POST", WhitelistURL, add+token, 403)
	call("POST", WhitelistURL, "list=domain&action=remove&entry=other.test"+token, 403)
	check(accountPath, "existing@sender.test\n")
	check(domainPath, "other.test\n")
	// The deployed mailbox stays in place after revocation.
	var mailbox protocol.Mailbox
	if err := resource.LoadJSON(lyt.FS, lyt.MailboxesPath(sm.Domain, "user", MailboxName), &mailbox); err != nil || mailbox.Address != sess.Address || mailbox.IsAdmin {
		t.Fatal("revocation must preserve the mailbox without admin access")
	}
	setAdmin(true)
	if err := Dispatch(lyt, &protocol.Request{Credentials: []protocol.Credential{}}, &protocol.Response{}); err != nil {
		t.Fatal(err)
	}
	call("GET", WhitelistURL, "", 303)
	if _, ok := sm.GetSession(sid); ok {
		t.Fatal("removed account retained its session")
	}
	call("POST", WhitelistURL, add+token, 303)
	check(accountPath, "existing@sender.test\n")
}

func TestWhitelistMapLifecycle(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	for _, tc := range []struct {
		list        Whitelist
		name, entry string
		invalid     []string
	}{
		{WhitelistAccount, "whitelist_account.map", "a+tag@example.test", []string{"example.test", "A <a@example.test>", "a@b", "a@x.test\nb@x.test", "#a@x.test"}},
		{WhitelistDomain, "whitelist_domain.map", "example.test", []string{"user@example.test", "*.test", "test", "x.test\r", "x.test\ny.test", "a..test", "-a.test"}},
	} {
		path := lyt.DataPath("rspamd", tc.name)
		file := protocol.File{Task: protocol.FileTaskTouch, Path: path, Mode: 0o644, User: "root", Group: "root"}
		if _, changed, err := FileHandler(lyt, file); err != nil || !changed {
			t.Fatalf("first deployment: %v, %v", changed, err)
		}
		for _, value := range tc.invalid {
			if err := tc.list.Add(lyt, value); err != errInvalidEntry {
				t.Errorf("accepted %q: %v", value, err)
			}
		}
		if err := tc.list.Add(lyt, " "+strings.ToUpper(tc.entry)+" "); err != nil {
			t.Fatal(err)
		}
		if err := tc.list.Add(lyt, tc.entry); err != errDuplicateEntry {
			t.Fatalf("duplicate: %v", err)
		}
		if _, changed, err := FileHandler(lyt, file); err != nil || changed {
			t.Fatalf("redeployment: %v, %v", changed, err)
		}
		if got, err := lyt.ReadFile(path); err != nil || string(got) != tc.entry+"\n" {
			t.Fatalf("map after deployment: %q, %v", got, err)
		}
		if err := tc.list.Remove(lyt, tc.entry); err != nil {
			t.Fatal(err)
		}
		if err := tc.list.Remove(lyt, tc.entry); err != errMissingEntry {
			t.Fatalf("missing entry: %v", err)
		}
	}
}

func TestConcurrentWhitelistUpdates(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	lyt.FS = afero.NewOsFs()
	path := lyt.DataPath("rspamd", "whitelist_domain.map")
	if _, err := resource.SaveFileMode(lyt.FS, path, []byte("# existing\noriginal.test"), 0o640); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			if err := WhitelistDomain.Add(lyt, fmt.Sprintf("sender%d.test", i)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if entries, err := WhitelistDomain.Entries(lyt); err != nil || len(entries) != 33 {
		t.Fatalf("%d entries, %v", len(entries), err)
	}
	if info, err := lyt.Stat(path); err != nil || info.Mode().Perm() != 0o640 {
		t.Fatal("map permissions changed")
	}
	if data, err := lyt.ReadFile(path); err != nil || !strings.HasPrefix(string(data), "# existing\noriginal.test\n") {
		t.Fatal("lost existing map content")
	}
}

func TestWhitelistFailedWritePreservesExistingMap(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	path := lyt.DataPath("rspamd", "whitelist_account.map")
	const original = "existing@example.test\n"
	if _, err := resource.SaveFileMode(lyt.FS, path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	writable := lyt.FS
	lyt.FS = afero.NewReadOnlyFs(writable)
	if err := WhitelistAccount.Remove(lyt, "existing@example.test"); err == nil {
		t.Fatal("removal succeeded on read-only filesystem")
	}
	if got, err := lyt.ReadFile(path); err != nil || string(got) != original {
		t.Fatalf("map after failed update: %q, %v", got, err)
	}
	lyt.FS = writable
	if err := WhitelistAccount.Remove(lyt, "existing@example.test"); err != nil {
		t.Fatal(err)
	}
	if got, err := lyt.ReadFile(path); err != nil || len(got) != 0 {
		t.Fatalf("map after retry: %q, %v", got, err)
	}
}
