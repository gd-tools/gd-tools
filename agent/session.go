package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

const (
	SessionCookieName = "gd-tools-session"
	SessionMaxAge     = 60 * 60 * 24 * 30 // 30 days
)

type sessionContextKey struct{}

type Session struct {
	ID      string
	CSRF    string
	Address protocol.Address
}

type SessionManager struct {
	AccountOffset string
	DomainOffset  string
	HasFavicon    bool
	Language      string
	mu            sync.RWMutex

	Layout *layout.Layout

	HostName    string
	WebmailFQDN string
	DisplayName string
	ImprintURL  string
	PrivacyURL  string

	Domain string

	sessions map[string]Session
}

func (sess Session) Authorized() bool {
	return sess.Address.Local != ""
}

func (sess Session) Email() string {
	if sess.Address.Domain == "" || sess.Address.Local == "" {
		return ""
	}

	return sess.Address.Local + "@" + sess.Address.Domain
}

func NewSessionManager(lyt *layout.Layout, domServ domainServer) *SessionManager {
	webmail := domServ.WebmailFQDN
	if webmail == "" {
		webmail = protocol.MakeFQDN("webmail", domServ.Domain)
	}

	return &SessionManager{
		AccountOffset: domServ.AccountOffset,
		DomainOffset:  domServ.DomainOffset,
		HasFavicon:    domServ.HasFavicon,
		Language:      domServ.Language,
		Layout:        lyt,

		HostName:    domServ.SelfcareHost,
		WebmailFQDN: webmail,
		DisplayName: domServ.DisplayName,
		ImprintURL:  domServ.ImprintURL,
		PrivacyURL:  domServ.PrivacyURL,

		Domain: domServ.Domain,

		sessions: make(map[string]Session),
	}
}

func (sm *SessionManager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		view := Session{}

		if sid := SessionIDFromRequest(r); sid != "" {
			if sess, ok := sm.GetSession(sid); ok {
				active, err := credentialExists(sm.Layout, sess.Email())
				if err != nil {
					sm.serveError(w, r, internalError, http.StatusInternalServerError)
					return
				}
				if active {
					view = sess
					SessionSetCookie(w, sid)
				} else {
					sm.ClearSession(w, r)
				}
			} else {
				SessionClearCookie(w)
			}
		}

		ctx := context.WithValue(r.Context(), sessionContextKey{}, view)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (sm *SessionManager) CreateSession(email string, w http.ResponseWriter) (string, error) {
	sid, err := NewSessionID()
	if err != nil {
		return "", err
	}

	addr := protocol.MakeEmailAddress(email)
	if addr == nil || addr.Domain != sm.Domain || addr.Email() != email {
		return "", fmt.Errorf("invalid session address")
	}
	sess := Session{
		ID:      sid,
		Address: *addr,
		CSRF:    rand.Text(),
	}

	sm.mu.Lock()
	sm.sessions[sid] = sess
	sm.mu.Unlock()

	SessionSetCookie(w, sid)

	return sid, nil
}

func (sm *SessionManager) GetSession(sid string) (Session, bool) {
	if sid == "" {
		return Session{}, false
	}

	sm.mu.RLock()
	view, ok := sm.sessions[sid]
	sm.mu.RUnlock()

	return view, ok
}

func (sm *SessionManager) DeleteSession(sid string) {
	if sid == "" {
		return
	}

	sm.mu.Lock()
	delete(sm.sessions, sid)
	sm.mu.Unlock()
}

func (sm *SessionManager) ClearSession(w http.ResponseWriter, r *http.Request) {
	sm.DeleteSession(SessionIDFromRequest(r))
	SessionClearCookie(w)
}

func (sm *SessionManager) RequireSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := SessionFromRequest(r)
		if !session.Authorized() {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}

		next(w, r)
	}
}

func SessionFromRequest(r *http.Request) Session {
	if r == nil {
		return Session{}
	}

	if session, ok := r.Context().Value(sessionContextKey{}).(Session); ok {
		return session
	}

	return Session{}
}

func SessionSetCookie(w http.ResponseWriter, sessionID string) {
	if sessionID == "" {
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   SessionMaxAge,
		Expires:  time.Now().Add(time.Duration(SessionMaxAge) * time.Second),
	})
}

func SessionClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func NewSessionID() (string, error) {
	buf := make([]byte, 32)

	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}

func SessionIDFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}

	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		return ""
	}

	return cookie.Value
}
