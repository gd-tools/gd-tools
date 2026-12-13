package agent

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

const WhitelistURL = "/account/whitelist"

// Never cache privileges in the session or trust the editable profile.
func (sm *SessionManager) isAdmin(sess Session) bool {
	if !sess.Authorized() || sess.Address.Domain != sm.Domain || resource.ValidateAccountEmail(sess.Email()) != nil {
		return false
	}
	var mailbox protocol.Mailbox
	path := sm.Layout.MailboxesPath(sm.Domain, sess.Address.Local, MailboxName)
	return resource.LoadJSON(sm.Layout.FS, path, &mailbox) == nil && mailbox.Address == sess.Address && mailbox.IsAdmin
}

func (sm *SessionManager) ServeWhitelist() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		sess := SessionFromRequest(r)
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 4096)
			if r.ParseForm() != nil || sess.CSRF == "" || subtle.ConstantTimeCompare([]byte(sess.CSRF), []byte(r.PostForm.Get("csrf"))) != 1 {
				sm.serveError(w, r, whitelistForbidden, http.StatusForbidden)
				return
			}
		}
		if !sm.isAdmin(sess) {
			sm.serveError(w, r, whitelistForbidden, http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodGet:
			data := Page{PageTitle: titleWhitelist, AccountOffset: sm.AccountOffset, DomainOffset: sm.DomainOffset}
			var err error
			data.Reputation, err = ReadReputation(sm.Layout)
			if err != nil {
				sm.serveError(w, r, internalError, http.StatusInternalServerError)
				return
			}
			sm.ServePage(w, r, "mail/pages/profile/whitelist.html", data)
		case http.MethodPost:
			list := Whitelist(r.PostForm.Get("list"))
			value := r.PostForm.Get("entry")
			var err error
			success, failure := entrySaved, entryNotSaved
			switch r.PostForm.Get("action") {
			case "add":
				err = list.Add(sm.Layout, value)
			case "remove":
				success, failure = entryDeleted, entryNotDeleted
				err = list.Remove(sm.Layout, value)
			default:
				err = errInvalidEntry
			}
			switch err {
			case nil:
				FlashSuccess(w, success)
			case errInvalidEntry:
				FlashFailure(w, whitelistInvalid)
			case errRestrictedDomain:
				FlashFailure(w, whitelistRestricted)
			case errDuplicateEntry:
				FlashFailure(w, whitelistDuplicate)
			case errMissingEntry:
				FlashFailure(w, entryNotFound)
			default:
				log.Printf("update mail reputation: %v", err)
				if errors.Is(err, errMaps) {
					failure = whitelistMapsFailed
				}
				FlashFailure(w, failure)
			}
			http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
		default:
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
		}
	}
}
