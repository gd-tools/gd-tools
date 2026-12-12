package agent

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestRequireSessionAndLogout(t *testing.T) {
	lyt := testCredentialLayout(t, []protocol.Credential{{Email: "pat@example.test", Value: "synthetic"}})
	sm := NewSessionManager(lyt, domainServer{Domain: "example.test"})
	login := httptest.NewRecorder()
	sid, err := sm.CreateSession("pat@example.test", login)
	if err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != sid || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].MaxAge != SessionMaxAge {
		t.Fatal("session cookie does not have the expected security attributes")
	}

	protected := sm.Middleware(sm.RequireSession(func(w http.ResponseWriter, r *http.Request) {
		if email := SessionFromRequest(r).Email(); email != "pat@example.test" {
			t.Errorf("unexpected session identity %q", email)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	request := func(cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/profile", nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, r)
		return rec
	}
	if got := request(nil); got.Code != http.StatusSeeOther || !strings.HasPrefix(got.Header().Get("Location"), "/login?next=") {
		t.Fatalf("unauthenticated request returned %d to %q", got.Code, got.Header().Get("Location"))
	}
	if got := request(cookies[0]); got.Code != http.StatusNoContent || got.Header().Get("Set-Cookie") == "" {
		t.Fatalf("valid session was not accepted and refreshed: %d", got.Code)
	}

	logout := httptest.NewRequest(http.MethodPost, "/logout", nil)
	logout.AddCookie(cookies[0])
	sm.ServeLogout().ServeHTTP(httptest.NewRecorder(), logout)
	if got := request(cookies[0]); got.Code != http.StatusSeeOther {
		t.Fatalf("revoked session returned %d", got.Code)
	} else if cleared := got.Result().Cookies(); len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Fatal("revoked session cookie was not cleared")
	}
}

func TestSelfcareShowsConfiguredServiceNames(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	for _, tc := range []struct{ webmail, want string }{
		{"inbox.example.test", "inbox.example.test"},
		{"", "webmail.example.test"},
	} {
		sm := NewSessionManager(lyt, domainServer{
			Domain:     "example.test",
			DomainInfo: protocol.DomainInfo{SelfcareHost: "hub.example.test", WebmailFQDN: tc.webmail},
		})
		resp := httptest.NewRecorder()
		sm.ServeIndex().ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/", nil))
		html := resp.Body.String()
		if resp.Code != http.StatusOK || !strings.Contains(html, "https://"+tc.want+"/") || !strings.Contains(html, ">hub.example.test<") {
			t.Fatalf("selfcare did not display configured service names: status %d", resp.Code)
		}
	}
}
