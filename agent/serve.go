package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/gd-tools/gd-tools/webrender"
	"github.com/spf13/afero"
)

// domainServer is the internal representation of a selfcare server.
type domainServer struct {
	Domain string
	protocol.DomainInfo
	Listener net.Listener
}

// Page contains common fields for webrender templates.
type Page struct {
	HasFavicon bool
	Language   ui.Language
	Title      string
	PageTitle  messageID
	Version    string

	DisplayName string
	ImprintURL  string
	PrivacyURL  string

	Session Session
	Message *Message
	Token   string
	Next    string

	Email       string
	Domain      string
	MailFQDN    string
	WebmailFQDN string
	Mailbox     protocol.Mailbox
	Profile

	WhiteDomains  []string
	WhiteSenders  []string
	AccountOffset string
	DomainOffset  string
	IsAdmin       bool
}

func (pg Page) Recovery() string {
	return pg.Mailbox.Recovery
}

func (pg Page) Aliases() string {
	return pg.Mailbox.Aliases
}

func (pg Page) AliasList() []string {
	var list []string

	for _, alias := range strings.Split(pg.Mailbox.Aliases, ",") {
		list = append(list, alias+"@"+pg.Domain)
	}

	return list
}

// ServeMail starts the selfcare HTTP server for one mail domain.
//
// The function blocks until the server stops.
// The HTTP server is shut down gracefully when ctx is cancelled.
func ServeMail(ctx context.Context, lyt *layout.Layout, domain string) error {
	if lyt == nil {
		lyt = layout.Prod()
	}

	// Load the configuration for this domain.
	infoPath := lyt.MailboxesPath(domain, ".info.json")

	data, err := afero.ReadFile(lyt.FS, infoPath)
	if err != nil {
		return fmt.Errorf("read domain info for %s: %w", domain, err)
	}

	var info protocol.DomainInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return fmt.Errorf("parse domain info for %s: %w", domain, err)
	}

	if info.SelfcarePort <= 0 || info.SelfcarePort > 65535 {
		return fmt.Errorf(
			"invalid selfcare port for %s: %d",
			domain,
			info.SelfcarePort,
		)
	}

	addr := fmt.Sprintf("127.0.0.1:%d", info.SelfcarePort)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf(
			"listen for selfcare domain %s at %s: %w",
			domain,
			addr,
			err,
		)
	}

	domServ := domainServer{
		Domain:     domain,
		DomainInfo: info,
		Listener:   listener,
	}

	return serveDomain(ctx, lyt, domServ)
}

// serveDomain runs the selfcare HTTP server for one domain.
func serveDomain(ctx context.Context, lyt *layout.Layout, domServ domainServer) error {
	sm := NewSessionManager(lyt, domServ)

	mux := http.NewServeMux()

	mux.Handle("/static/", sm.ServeStatic())
	mux.Handle("/logo.png", sm.ServeLogo())
	if sm.HasFavicon {
		mux.HandleFunc("GET /favicon.png", servePNG(lyt, lyt.MailboxesPath(sm.Domain, protocol.DomainFaviconName)))
	}
	mux.HandleFunc("/", sm.ServeIndex())

	mux.HandleFunc(LoginURL, sm.ServeLogin())
	mux.HandleFunc(LogoutURL, sm.ServeLogout())

	mux.HandleFunc(ProfileURL, sm.RequireSession(sm.ServeProfile()))
	mux.HandleFunc(ProfileDeleteURL+"/{id}", sm.RequireSession(sm.ServeProfileDelete()))

	mux.HandleFunc(PasswordChangeURL, sm.RequireSession(sm.ServePasswordChange()))
	mux.HandleFunc(PasswordResetURL, sm.ServePasswordReset())
	mux.HandleFunc(PasswordTokenURL+"/{id}", sm.ServePasswordToken())

	mux.HandleFunc(WhitelistURL, sm.RequireSession(sm.ServeWhitelist()))

	srv := &http.Server{
		Handler:           sm.Middleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	shutdownDone := make(chan struct{})

	// Graceful shutdown when the process context is cancelled.
	go func() {
		defer close(shutdownDone)

		<-ctx.Done()

		log.Printf("Selfcare for %s is shutting down", domServ.Domain)

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf(
				"ERROR: Selfcare shutdown for %s failed: %v",
				domServ.Domain,
				err,
			)

			_ = srv.Close()
		}
	}()

	addr := fmt.Sprintf("127.0.0.1:%d", domServ.SelfcarePort)

	log.Printf("Selfcare for %s is starting up at %s", domServ.Domain, addr)

	err := srv.Serve(domServ.Listener)

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf(
			"selfcare server for %s failed: %w",
			domServ.Domain,
			err,
		)
	}

	// Wait for graceful shutdown to finish.
	if ctx.Err() != nil {
		<-shutdownDone
	}

	return nil
}

// ServePage renders a webrender page with the shared website layout.
func (sm *SessionManager) ServePage(w http.ResponseWriter, r *http.Request, page string, data Page) {
	data.Language = ui.RequestLanguage(r, sm.Language)
	data.HasFavicon = sm.HasFavicon
	data.Language.SetHeaders(w)
	log.Printf("Serving page %q", page)

	data.Version = foundation.Version
	data.Session = SessionFromRequest(r)
	data.IsAdmin = sm.isAdmin(data.Session)
	data.Domain = sm.Domain
	data.MailFQDN = sm.HostName
	data.WebmailFQDN = sm.WebmailFQDN

	if data.Message == nil {
		data.Message = PopFlash(w, r)
	}

	data.DisplayName = sm.DisplayName
	data.ImprintURL = sm.ImprintURL
	data.PrivacyURL = sm.PrivacyURL

	if data.PageTitle == "" {
		data.Title = data.DisplayName + " Mail"
	} else {
		data.Title = fmt.Sprintf("%s Mail - %s", data.DisplayName, data.PageTitle.Localize(data.Language))
	}

	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("ERROR: ServePage panic: %v", rec)
			sm.serveError(w, r, internalError, http.StatusInternalServerError)
		}
	}()

	html := webrender.ParseHTML("base", data, "mail/base.html", page)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(html)
}

// serveStatic serves embedded webrender/static files.
func (sm *SessionManager) ServeStatic() http.Handler {
	return http.StripPrefix(
		"/static/",
		http.FileServer(http.FS(webrender.StaticFS())),
	)
}

func (sm *SessionManager) ServeLogo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := afero.ReadFile(
			sm.Layout.FS,
			sm.Layout.MailboxesPath(sm.Domain, ".logo.png"),
		)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(data)
	}
}

func (sm *SessionManager) ServeIndex() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
			return
		}

		data := Page{
			PageTitle: titleHome,
			Domain:    sm.Domain,
		}

		sm.ServePage(w, r, "mail/pages/index.html", data)
	}
}
