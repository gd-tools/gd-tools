package webrender_test

import (
	"bytes"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"text/template"

	"github.com/gd-tools/gd-tools/agent"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/webrender"
)

func requireHTML(t *testing.T, html string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(html, fragment) {
			t.Errorf("rendered HTML is missing %q", fragment)
		}
	}
}

func TestParseHTMLMailPages(t *testing.T) {
	page := agent.Page{
		Title: "Example Mail", DisplayName: "Example", Version: "test-version",
		Domain: "example.test", Next: "/account/profile", Email: "user@example.test",
		MailFQDN: "hub.example.test", WebmailFQDN: "inbox.example.test",
		Profile:    agent.Profile{RealName: "Example User", KeepMessages: true, Forwards: []string{"forward@example.test"}},
		Reputation: agent.Reputation{WhitelistDomains: []string{"sender.example.test"}},
	}
	for _, tc := range []struct {
		name string
		want string
	}{
		{"index.html", `href="https://inbox.example.test/"`},
		{"login.html", `name="next" value="/account/profile"`},
		{"profile/profile.html", `value="Example User"`},
		{"profile/whitelist.html", "<td>sender.example.test</td>"},
		{"password/change.html", `action="/password/change"`},
		{"password/reset.html", `action="/password/reset"`},
		{"password/token.html", "<strong>user@example.test</strong>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			html := string(webrender.ParseHTML("base", page, "mail/base.html", "mail/pages/"+tc.name))
			requireHTML(t, html, "<title>Example Mail</title>", "gd-tools test-version", `href="/login"`, tc.want)
		})
	}
}

func TestParseHTMLMailSession(t *testing.T) {
	page := agent.Page{
		Title:   "Example Mail",
		Session: agent.Session{Address: protocol.Address{Local: "user", Domain: "example.test"}},
		Message: &agent.Message{Type: "success", Text: "Saved <example>"},
	}
	html := string(webrender.ParseHTML("base", page, "mail/base.html", "mail/pages/login.html"))
	requireHTML(t, html, `href="/logout"`, "<b>user@example.test</b>", "Saved &lt;example&gt;")
	if strings.Contains(html, `href="/login"`) {
		t.Error("authorized session still displays the login link")
	}
}

func TestParseHTMLAppsEscapesData(t *testing.T) {
	page := agent.Page{
		Title: "Info <example>", DisplayName: "Example & Team",
		ImprintURL: "https://example.test/legal?a=1&b=2",
		PrivacyURL: "javascript:alert(1)",
	}
	html := string(webrender.ParseHTML("base", page, "apps/base.html"))
	requireHTML(t, html, "<title>Info &lt;example&gt;</title>", "Example &amp; Team",
		`href="https://example.test/legal?a=1&amp;b=2"`, `href="#ZgotmplZ"`)
	if strings.Contains(html, page.PrivacyURL) {
		t.Error("unsafe URL appeared in the rendered HTML")
	}
}

func TestParseHTMLPanicsOnInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		root  string
		data  any
		paths []string
		want  string
	}{
		{"missing file", "base", nil, []string{"missing.html"}, "missing.html"},
		{"missing content template", "base", agent.Page{}, []string{"mail/base.html"}, "content"},
		{"unknown root", "unknown", nil, []string{"apps/base.html"}, "unknown"},
		{"missing data key", "base", map[string]string{"Language": "en"}, []string{"apps/base.html"}, "Title"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				got, ok := recover().(error)
				if !ok || !strings.Contains(got.Error(), tc.want) {
					t.Errorf("panic = %v, expected an error mentioning %q", got, tc.want)
				}
			}()
			webrender.ParseHTML(tc.root, tc.data, tc.paths...)
		})
	}
}

func TestStaticFS(t *testing.T) {
	static := webrender.StaticFS()
	if err := fstest.TestFS(static, "pico.css", "gd.css"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"pico.css", "gd.css"} {
		content, err := fs.ReadFile(static, name)
		if err != nil {
			t.Fatal(err)
		}
		if len(content) == 0 {
			t.Errorf("embedded stylesheet %s is empty", name)
		}
	}
	if _, err := fs.Stat(static, "mail/base.html"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("mail template is accessible from static FS or returned an unexpected error: %v", err)
	}
}

func TestTemplateFSTextTemplates(t *testing.T) {
	embedded := webrender.TemplateFS()
	for _, tc := range []struct {
		path string
		data any
		want string
	}{
		{"templates/mail/password/email.de.txt", struct{ Email, Domain, ResetURL, MailFQDN string }{
			"user@example.test", "example.test", "https://mail.example.test/reset/test-token", "mail.example.test",
		}, "https://mail.example.test/reset/test-token"},
		{"templates/mail/sieve/keep.sieve", agent.Profile{Forwards: []string{"forward@example.test"}}, `redirect :copy "forward@example.test";`},
		{"templates/mail/sieve/dismiss.sieve", agent.Profile{}, "discard;\nstop;"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			tmpl, err := template.ParseFS(embedded, tc.path)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := tmpl.Execute(&out, tc.data); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), tc.want) {
				t.Errorf("rendered text is missing %q", tc.want)
			}
		})
	}
}
