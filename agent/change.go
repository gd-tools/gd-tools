package agent

import (
	"log"
	"net/http"
	"net/url"

	"github.com/gd-tools/gd-tools/protocol"
)

const (
	PasswordChangeURL  = "/password/change"
	PasswordChangePage = "mail/pages/password/change.html"
)

func (sm *SessionManager) ServePasswordChange() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := SessionFromRequest(r)
		if !sess.Authorized() {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}

		mbox, prof, err := LoadProfile(sm.Layout, sess.Address)
		if err != nil {
			FlashFailure(w, profileUnavailable)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		switch r.Method {
		case http.MethodGet:
			data := Page{
				PageTitle: titleChange,
				Mailbox:   *mbox,
				Profile:   *prof,
			}
			sm.ServePage(w, r, PasswordChangePage, data)

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				FlashFailure(w, changeInvalid)
				http.Redirect(w, r, PasswordChangeURL, http.StatusSeeOther)
				return
			}

			curPassword := r.FormValue("current_password")
			ok, err := CredentialVerify(sm.Layout, sess.Address.Email(), curPassword)
			if err != nil {
				log.Printf("ERROR: verify current password: %v", err)
			}
			if err != nil || !ok {
				FlashFailure(w, currentPasswordInvalid)
				http.Redirect(w, r, PasswordChangeURL, http.StatusSeeOther)
				return
			}

			newPassword := r.FormValue("new_password")
			confirmPassword := r.FormValue("confirm_password")
			if message := validateNewPassword(newPassword, confirmPassword); message != "" {
				msg := Message{
					Type: MessageFailure,
					ID:   message,
				}
				data := Page{
					PageTitle: titleChange,
					Message:   &msg,
					Mailbox:   *mbox,
					Profile:   *prof,
				}
				sm.ServePage(w, r, PasswordChangePage, data)
				return
			}

			userArgon, err := protocol.Argon2id(newPassword)
			if err != nil {
				FlashFailure(w, passwordHashFailed)
				http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
				return
			}

			if err := CredentialChange(sm.Layout, sess.Address.Email(), userArgon); err != nil {
				FlashFailure(w, changeNotSaved)
				http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
				return
			}

			FlashSuccess(w, passwordChanged)
			http.Redirect(w, r, PasswordChangeURL, http.StatusSeeOther)

		default:
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
		}
	}
}

func validateNewPassword(password, confirm string) messageID {
	if password == "" {
		return passwordMissing
	}

	if password != confirm {
		return passwordMismatch
	}

	if len(password) < 8 {
		return passwordTooShort
	}

	return ""
}
