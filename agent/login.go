package agent

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
)

const (
	LoginURL  = "/login"
	LogoutURL = "/logout"
)

func (sm *SessionManager) ServeLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next := CleanLoginNext(r)

		switch r.Method {
		case http.MethodGet:
			data := Page{
				PageTitle: titleLogin,
				Next:      next,
			}
			sm.ServePage(w, r, "mail/pages/login.html", data)

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				FlashFailure(w, loginFormInvalid)
				http.Redirect(w, r, LoginURL, http.StatusSeeOther)
				return
			}

			email := strings.TrimSpace(r.FormValue("email"))
			password := r.FormValue("password")

			addr := protocol.MakeEmailAddress(email)
			if addr == nil || addr.Domain != sm.Domain || addr.Email() != email {
				log.Printf("invalid email address %q", email)
				data := Page{
					PageTitle: titleLogin,
					Message: &Message{
						Type: MessageFailure,
						ID:   loginEmailInvalid,
					},
					Email: email,
					Next:  next,
				}
				sm.ServePage(w, r, "mail/pages/login.html", data)
				return
			}

			if err := sm.ServeAuthenticate(*addr, password); err != nil {
				log.Printf("login failed for %q: %v", email, err)
				data := Page{
					PageTitle: titleLogin,
					Message: &Message{
						Type: MessageFailure,
						ID:   loginFailed,
					},
					Email: email,
					Next:  next,
				}
				sm.ServePage(w, r, "mail/pages/login.html", data)
				return
			}

			if _, err := sm.CreateSession(email, w); err != nil {
				log.Printf("ERROR: create session: %v", err)
				sm.serveError(w, r, internalError, http.StatusInternalServerError)
				return
			}

			if next == "" {
				next = "/"
			}
			log.Printf(`login for "%s" was successful (%s)`, email, next)
			http.Redirect(w, r, next, http.StatusSeeOther)

		default:
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
		}
	}
}

func (sm *SessionManager) ServeAuthenticate(addr protocol.Address, password string) error {
	db, err := sql.Open("sqlite", sm.Layout.VmailPath("dovecot", CredentialsDatabase))
	if err != nil {
		return fmt.Errorf("open credentials database: %w", err)
	}
	defer db.Close()

	var hash string

	err = db.QueryRow(`
		SELECT COALESCE(user_hash, init_hash)
		FROM credentials
		WHERE email = ?
	`, addr.Email()).Scan(&hash)
	if err != nil {
		return fmt.Errorf("load credentials: %w", err)
	}

	ok, err := protocol.Argon2idVerify(password, hash)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("invalid password")
	}

	return nil
}

func (sm *SessionManager) ServeLogout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sm.ClearSession(w, r)
		FlashSuccess(w, loggedOut)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func CleanLoginNext(r *http.Request) string {
	if r == nil {
		return ""
	}

	next := r.FormValue("next")
	if next == "" {
		next = r.URL.Query().Get("next")
	}

	if next == "" || next[0] != '/' {
		return ""
	}

	if strings.HasPrefix(next, "//") {
		return ""
	}

	return next
}
