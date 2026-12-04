package agent

import (
	"net/http"
	"net/mail"
	"net/url"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

const (
	WhitelistLimit     = 100
	WhitelistURL       = "/account/whitelist"
	WhitelistDeleteURL = "/account/whitelist/delete"
)

type WhiteSender struct {
	Sender string
	CRC32  string
}

func (sm *SessionManager) ServeWhitelist() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := SessionFromRequest(r)
		if !sess.Authorized() {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}

		switch r.Method {
		case http.MethodGet:
			domainBld := protocol.NewBuilderFromFile(sm.Layout, sm.Layout.DataPath("rspamd", "whitelist_domain.map"))
			domainBld.Sort()
			data := Page{
				PageTitle:    titleWhitelist,
				WhiteDomains: domainBld.Lines(),
				WhiteSenders: LoadWhiteSenders(sm.Layout),
			}
			sm.ServePage(w, r, "mail/pages/profile/whitelist.html", data)

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				FlashFailure(w, changeInvalid)
				http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
				return
			}

			parsed, err := mail.ParseAddress(r.FormValue("address"))
			if err != nil {
				FlashFailure(w, whitelistInvalid)
				http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
				return
			}

			bld := protocol.NewBuilderFromFile(sm.Layout, sm.Layout.DataPath("rspamd", "whitelist_sender.map"))
			bld.Ensure(parsed.Address)
			bld.Sort()

			if bld.Len() > WhitelistLimit {
				FlashFailure(w, whitelistLimit)
				http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
				return
			}

			if err := bld.Save(); err != nil {
				FlashFailure(w, entryNotSaved)
				http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
				return
			}

			FlashSuccess(w, entrySaved)
			http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)

		default:
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
		}
	}
}

func (sm *SessionManager) ServeWhitelistDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := SessionFromRequest(r)
		if !sess.Authorized() {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}

		bld, index := FindWhiteSender(sm.Layout, r.PathValue("id"))
		if index < 0 {
			FlashFailure(w, entryNotFound)
			http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
			return
		}

		bld.DeleteByIndex(index)
		if err := bld.Save(); err != nil {
			FlashFailure(w, entryNotDeleted)
			http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
			return
		}

		FlashSuccess(w, entryDeleted)
		http.Redirect(w, r, WhitelistURL, http.StatusSeeOther)
	}
}

func LoadWhiteSenders(lyt *layout.Layout) []WhiteSender {
	if lyt == nil {
		lyt = layout.Prod()
	}

	bld := protocol.NewBuilderFromFile(lyt, lyt.DataPath("rspamd", "whitelist_sender.map"))
	bld.Sort()

	var whiteSenders []WhiteSender
	for _, sender := range bld.Lines() {
		whiteSenders = append(whiteSenders, WhiteSender{
			Sender: sender,
			CRC32:  CRC32String(sender),
		})
	}

	return whiteSenders
}

func FindWhiteSender(lyt *layout.Layout, search string) (*protocol.Builder, int) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	bld := protocol.NewBuilderFromFile(lyt, lyt.DataPath("rspamd", "whitelist_sender.map"))
	bld.Sort()

	for index, exist := range bld.Lines() {
		if exist == search || CRC32String(exist) == search {
			return bld, index
		}
	}

	return nil, -1
}
