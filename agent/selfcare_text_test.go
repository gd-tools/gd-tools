package agent

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
)

func TestSelfcareLocalizedPages(t *testing.T) {
	sm := NewSessionManager(layout.Test(t.TempDir()), domainServer{
		Domain: "example.test", DomainInfo: protocol.DomainInfo{Language: "en"},
	})
	pages := []struct {
		path, german, english string
	}{
		{"mail/pages/index.html", "Zugang zum E-Mail-Server", "Accessing the mail server"},
		{"mail/pages/login.html", "Passwort vergessen?", "Forgot your password?"},
		{PasswordChangePage, "Aktuelles Passwort", "Current password"},
		{PasswordResetPage, "Reset-Link anfordern", "Request a reset link"},
		{PasswordTokenPage, "Neues Passwort setzen", "Set a new password"},
		{ProfilePage, "Weiterleitung hinzufügen", "Add forwarding address"},
		{"mail/pages/profile/whitelist.html", "Bestehende Absender-Einträge", "Existing sender entries"},
	}
	for _, page := range pages {
		for _, lang := range []ui.Language{ui.English, ui.German} {
			t.Run(page.path+"/"+string(lang), func(t *testing.T) {
				t.Parallel()
				r := httptest.NewRequest(http.MethodGet, "/", nil)
				if lang == ui.German {
					r.Header.Set("Accept-Language", "en;q=0.1,de-CH;q=0.8")
				}
				w := httptest.NewRecorder()
				sm.ServePage(w, r, page.path, Page{
					Profile:    Profile{Forwards: []string{"other@example.test"}},
					Reputation: Reputation{WhitelistAccounts: []string{"friend@example.test"}},
				})
				body := w.Body.String()
				if w.Code != http.StatusOK || w.Header().Get("Content-Language") != string(lang) ||
					w.Header().Get("Vary") != "Accept-Language" ||
					!strings.Contains(body, `<html lang="`+string(lang)+`">`) ||
					!strings.Contains(body, lang.Text(page.german, page.english)) ||
					strings.Contains(body, lang.Text(page.english, page.german)) {
					t.Fatalf("unexpected page language, status %d, headers %v", w.Code, w.Header())
				}
			})
		}
	}
}

func TestSelfcareFlashUsesLanguageOfDestinationRequest(t *testing.T) {
	sm := NewSessionManager(layout.Test(t.TempDir()), domainServer{
		Domain: "example.test", DomainInfo: protocol.DomainInfo{Language: "de"},
	})
	action := httptest.NewRequest(http.MethodPost, "/logout", nil)
	action.Header.Set("Accept-Language", "de")
	redirect := httptest.NewRecorder()
	sm.ServeLogout().ServeHTTP(redirect, action)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Language", "en")
	for _, cookie := range redirect.Result().Cookies() {
		req.AddCookie(cookie)
	}
	result := httptest.NewRecorder()
	sm.ServeIndex().ServeHTTP(result, req)
	if !strings.Contains(result.Body.String(), "You have been signed out.") ||
		strings.Contains(result.Body.String(), "Sie wurden abgemeldet.") {
		t.Fatal("redirect destination did not localize the flash message")
	}
}

func TestPasswordResetMailLanguage(t *testing.T) {
	sm := &SessionManager{HostName: "mail.example.test", Language: "en"}
	box := &protocol.Mailbox{
		Address:  protocol.Address{Local: "alice", Domain: "example.test"},
		Recovery: "recovery@example.org",
	}
	const link = "https://mail.example.test/password/token/synthetic?a=1&b=2"
	for _, tt := range []struct {
		header, subject, body string
	}{
		{"de-CH", "[example.test] Passwort zurücksetzen", "Der Link ist 60 Minuten gültig und kann nur einmal verwendet werden."},
		{"fr", "[example.test] Reset password", "The link is valid for 60 minutes and can only be used once."},
	} {
		req := httptest.NewRequest(http.MethodPost, PasswordResetURL, nil)
		req.Header.Set("Accept-Language", tt.header)
		data, err := sm.PasswordResetPrepareMail(box, link, ui.RequestLanguage(req, sm.Language))
		if err != nil {
			t.Fatal(err)
		}
		if data.Subject != tt.subject || data.To != box.Recovery || data.From != box.Email() ||
			data.ReplyTo != "admin@example.test" || !strings.Contains(data.Body, tt.body) ||
			!strings.Contains(data.Body, link) || !strings.Contains(data.Body, box.Email()) {
			t.Fatalf("unexpected reset mail for header %q", tt.header)
		}
	}
}

func TestAppsPageUsesRequestAndOrganizationLanguage(t *testing.T) {
	for _, tt := range []struct{ header, organization, language, title string }{
		{"de;q=0.2,en-US;q=0.9", "de", "en", "Server information"},
		{"fr", "en", "en", "Server information"},
		{"", "fr", "de", "Serverinformationen"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("Accept-Language", tt.header)
		w := httptest.NewRecorder()
		serveAppsPage(w, r, protocol.AppsInfo{Language: tt.organization})
		if w.Code != http.StatusOK || w.Header().Get("Content-Language") != tt.language ||
			!strings.Contains(w.Body.String(), "<title>"+tt.title+"</title>") {
			t.Fatalf("unexpected apps page language for header %q and organization %q", tt.header, tt.organization)
		}
	}
}

func TestFaviconMarkupIsOptional(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		mail := NewSessionManager(layout.Test(t.TempDir()), domainServer{
			Domain: "example.test", DomainInfo: protocol.DomainInfo{HasFavicon: enabled},
		})
		for _, handler := range []http.HandlerFunc{
			mail.ServeIndex(),
			func(w http.ResponseWriter, r *http.Request) {
				serveAppsPage(w, r, protocol.AppsInfo{HasFavicon: enabled})
			},
		} {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()
			handler(w, r)
			body := w.Body.String()
			if w.Code != http.StatusOK || strings.Contains(body, `href="/favicon.png"`) != enabled ||
				strings.Contains(body, "/static/favicon.ico") {
				t.Fatalf("unexpected favicon markup for enabled=%t", enabled)
			}
		}
	}
}
