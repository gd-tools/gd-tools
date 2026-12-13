package agent

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/afero"
)

func TestWhitelistAccess(t *testing.T) {
	lyt := testCredentialLayout(t, []protocol.Credential{
		{Email: "user@example.test", Value: "synthetic"},
		{Email: "user@other.test", Value: "second"},
	})
	profile := lyt.MailboxesPath("example.test", "user", ProfileName)
	if _, err := resource.SaveFile(lyt.FS, profile, []byte(`{"is_admin":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := deployReputation(lyt, []string{"gmail.com"}); err != nil {
		t.Fatal(err)
	}
	if err := WhitelistAccount.Add(lyt, "existing@sender.test"); err != nil {
		t.Fatal(err)
	}
	if err := WhitelistDomain.Add(lyt, "sender.test"); err != nil {
		t.Fatal(err)
	}
	type client struct {
		sm     *SessionManager
		sid    string
		sess   Session
		cookie *http.Cookie
	}
	loginAs := func(domain string) client {
		t.Helper()
		sm := NewSessionManager(lyt, domainServer{Domain: domain, DomainInfo: protocol.DomainInfo{AccountOffset: "-3.5", DomainOffset: "-6"}})
		login := httptest.NewRecorder()
		sid, err := sm.CreateSession("user@"+domain, login)
		if err != nil {
			t.Fatal(err)
		}
		sess, _ := sm.GetSession(sid)
		return client{sm, sid, sess, login.Result().Cookies()[0]}
	}
	first := loginAs("example.test")
	second := loginAs("other.test")
	if _, err := first.sm.CreateSession("user@other.test", httptest.NewRecorder()); err == nil {
		t.Fatal("accepted foreign domain")
	}
	setAdmin := func(c client, admin bool) {
		t.Helper()
		mailbox := protocol.Mailbox{Address: c.sess.Address, IsAdmin: admin}
		if _, err := resource.SaveJSON(lyt.FS, lyt.MailboxesPath(c.sm.Domain, "user", MailboxName), mailbox); err != nil {
			t.Fatal(err)
		}
	}
	call := func(c client, method, path, form string, status int) string {
		t.Helper()
		sm := c.sm
		mux := http.NewServeMux()
		mux.HandleFunc("/", sm.ServeIndex())
		mux.HandleFunc(WhitelistURL, sm.RequireSession(sm.ServeWhitelist()))
		req := httptest.NewRequest(method, path, strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(c.cookie)
		req.Header.Set("Accept-Language", "en")
		resp := httptest.NewRecorder()
		sm.Middleware(mux).ServeHTTP(resp, req)
		if resp.Code != status {
			t.Fatalf("%s %s returned %d, want %d", method, path, resp.Code, status)
		}
		return resp.Body.String()
	}
	add := "list=account&action=add&entry=New@Sender.Test"
	token := "&csrf=" + first.sess.CSRF
	setAdmin(first, false)
	if strings.Contains(call(first, "GET", "/", "", 200), WhitelistURL) {
		t.Fatal("visible admin link")
	}
	call(first, "GET", WhitelistURL, "", 403)
	call(first, "POST", WhitelistURL, add+token, 403)
	setAdmin(first, true)
	if !strings.Contains(call(first, "GET", "/", "", 200), WhitelistURL) {
		t.Fatal("missing admin link")
	}
	body := call(first, "GET", WhitelistURL, "", 200)
	for _, want := range []string{"existing@sender.test", "<td>sender.test</td>", "-3.5", "-6", first.sess.CSRF} {
		if !strings.Contains(body, want) {
			t.Errorf("missing map entry, score or CSRF token")
		}
	}
	call(first, "POST", WhitelistURL, add, 403)
	call(first, "POST", WhitelistURL, add+"&csrf=wrong", 403)
	call(first, "POST", WhitelistURL, "list=domain&action=remove&entry=sender.test", 403)
	call(first, "POST", WhitelistURL, "list=domain&action=add&entry=sub.gmail.com"+token, 303)
	call(first, "POST", WhitelistURL, "list=restricted&action=remove&entry=gmail.com"+token, 303)
	rep, err := ReadReputation(lyt)
	if err != nil || !slices.Equal(rep.RestrictedDomains, []string{"gmail.com"}) ||
		!slices.Equal(rep.WhitelistDomains, []string{"sender.test"}) ||
		!slices.Equal(rep.WhitelistAccounts, []string{"existing@sender.test"}) {
		t.Fatal("unauthorized change to reputation")
	}
	call(first, "POST", WhitelistURL, add+token, 303)
	call(first, "POST", WhitelistURL, "list=domain&action=add&entry=sub.sender.test"+token, 303)
	setAdmin(second, true)
	if err := deployReputation(lyt, []string{"sender.test"}); err != nil {
		t.Fatal(err)
	}
	body = call(second, "GET", WhitelistURL, "", 200)
	if !strings.Contains(body, "new@sender.test") || !strings.Contains(body, "sub.sender.test") || !strings.Contains(body, "Restricted · inactive") {
		t.Fatal("shared sender or inactive domain missing")
	}
	call(second, "POST", WhitelistURL, "list=account&action=remove&entry=new@sender.test&csrf="+second.sess.CSRF, 303)
	call(second, "POST", WhitelistURL, "list=domain&action=remove&entry=sub.sender.test&csrf="+second.sess.CSRF, 303)
	body = call(first, "GET", WhitelistURL, "", 200)
	if strings.Contains(body, "new@sender.test") || strings.Contains(body, "sub.sender.test") {
		t.Fatal("shared entries were not removed")
	}
	setAdmin(first, false)
	call(first, "GET", WhitelistURL, "", 403)
	call(first, "POST", WhitelistURL, add+token, 403)
	call(first, "POST", WhitelistURL, "list=domain&action=remove&entry=sender.test"+token, 403)
	setAdmin(first, true)
	if err := Dispatch(lyt, &protocol.Request{Credentials: []protocol.Credential{}}, &protocol.Response{}); err != nil {
		t.Fatal(err)
	}
	call(first, "GET", WhitelistURL, "", 303)
	if _, ok := first.sm.GetSession(first.sid); ok {
		t.Fatal("removed account retained its session")
	}
	call(first, "POST", WhitelistURL, add+token, 303)
	rep, err = ReadReputation(lyt)
	if err != nil ||
		!slices.Equal(rep.WhitelistAccounts, []string{"existing@sender.test"}) ||
		!slices.Equal(rep.WhitelistDomains, []string{"sender.test"}) {
		t.Fatal("revoked session changed reputation")
	}
}

func TestConcurrentWhitelistUpdates(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	lyt.FS = afero.NewOsFs()
	path := lyt.DataPath("rspamd", "reputation", "whitelist_domain.map")
	if err := deployReputation(lyt, []string{}); err != nil {
		t.Fatal(err)
	}
	if err := WhitelistDomain.Add(lyt, "original.test"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		if err := deployReputation(lyt, []string{"gmail.com"}); err != nil {
			t.Error(err)
		}
	})
	for i := range 32 {
		wg.Go(func() {
			if err := WhitelistDomain.Add(lyt, fmt.Sprintf("sender%d.test", i)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if rep, err := ReadReputation(lyt); err != nil || len(rep.WhitelistDomains) != 33 || len(rep.RestrictedDomains) != 1 {
		t.Fatalf("concurrent update lost: %v", err)
	}
	if info, err := lyt.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatal("map permissions changed")
	}
	if data, err := lyt.ReadFile(path); err != nil || !strings.HasPrefix(string(data), "original.test\n") {
		t.Fatal("lost existing map content")
	}
}

func TestMapWriteFailure(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	lyt.FS = afero.NewOsFs()
	if err := lyt.MkdirAll(lyt.DataPath("rspamd", "reputation", domainMap), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := deployReputation(lyt, []string{"gmail.com"}); !errors.Is(err, errMaps) {
		t.Fatalf("expected map error, got %v", err)
	}
	rep, err := ReadReputation(lyt)
	if err != nil || !slices.Equal(rep.RestrictedDomains, []string{"gmail.com"}) {
		t.Fatalf("JSON was not saved: %+v, %v", rep, err)
	}
}
