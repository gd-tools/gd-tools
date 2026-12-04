package agent

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestWhitelistUsesLayoutPaths(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	if err := lyt.MkdirAll(lyt.DataPath("rspamd"), 0o700); err != nil {
		t.Fatal(err)
	}
	domainPath := lyt.DataPath("rspamd", "whitelist_domain.map")
	senderPath := lyt.DataPath("rspamd", "whitelist_sender.map")
	const domain = "trusted.example.test"
	const existing = "existing@sender.example.test"
	const added = "added@sender.example.test"
	for path, content := range map[string]string{domainPath: domain, senderPath: existing} {
		if err := lyt.WriteFile(path, []byte(content+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	sm := NewSessionManager(lyt, domainServer{Domain: "example.test"})
	login := httptest.NewRecorder()
	if _, err := sm.CreateSession("user@example.test", login); err != nil {
		t.Fatal(err)
	}
	cookie := login.Result().Cookies()[0]
	call := func(handler http.HandlerFunc, method, form, id string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, WhitelistURL, strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(cookie)
		req.SetPathValue("id", id)
		resp := httptest.NewRecorder()
		sm.Middleware(handler).ServeHTTP(resp, req)
		return resp
	}

	got := call(sm.ServeWhitelist(), http.MethodGet, "", "")
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), domain) || !strings.Contains(got.Body.String(), existing) {
		t.Fatalf("whitelist page did not read both layout maps: status %d", got.Code)
	}
	if got := call(sm.ServeWhitelist(), http.MethodPost, "address="+added, ""); got.Code != http.StatusSeeOther {
		t.Fatalf("adding sender returned %d", got.Code)
	}
	if data, err := lyt.ReadFile(senderPath); err != nil || strings.TrimSpace(string(data)) != added+"\n"+existing {
		t.Fatalf("sender map after adding: %q, %v", data, err)
	}
	if got := call(sm.ServeWhitelistDelete(), http.MethodGet, "", CRC32String(added)); got.Code != http.StatusSeeOther {
		t.Fatalf("deleting sender returned %d", got.Code)
	}
	if data, err := lyt.ReadFile(senderPath); err != nil || strings.TrimSpace(string(data)) != existing {
		t.Fatalf("sender map after deleting: %q, %v", data, err)
	}
}
