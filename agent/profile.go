package agent

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

const (
	ProfileURL       = "/account/profile"
	ProfileDeleteURL = "/account/profile/delete"
	ProfilePage      = "mail/pages/profile/profile.html"

	MailboxName = "mailbox.json"
	ProfileName = "profile.json"

	MaxForwards = 20
)

type ForwardCRC struct {
	Target string `json:"target"`
	CRC32  string `json:"crc32"`
}

type Profile struct {
	RealName string `json:"real_name"`

	KeepMessages bool     `json:"keep_messages"`
	Forwards     []string `json:"forwards"`
}

func CRC32String(s string) string {
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(s)))
}

func (prof Profile) ForwardList() []ForwardCRC {
	var list []ForwardCRC

	for _, fwd := range prof.Forwards {
		list = append(list, ForwardCRC{
			Target: fwd,
			CRC32:  CRC32String(fwd),
		})
	}

	return list
}

func (prof Profile) ForwardIndex(check string) int {
	for pos, fwd := range prof.ForwardList() {
		if check == fwd.Target || check == fwd.CRC32 {
			return pos
		}
	}

	return -1
}

func LoadProfile(lyt *layout.Layout, addr protocol.Address) (*protocol.Mailbox, *Profile, error) {
	mboxPath := lyt.MailboxesPath(addr.Domain, addr.Local, MailboxName)
	profPath := lyt.MailboxesPath(addr.Domain, addr.Local, ProfileName)

	mboxData, err := afero.ReadFile(lyt.FS, mboxPath)
	if err != nil {
		return nil, nil, fmt.Errorf("email for %q was not found", addr.Email())
	}

	var mbox protocol.Mailbox
	if err := json.Unmarshal(mboxData, &mbox); err != nil {
		return nil, nil, fmt.Errorf("failed to decode %s: %w", mboxPath, err)
	}

	var prof Profile
	if _, err := lyt.FS.Stat(profPath); err != nil {
		prof = Profile{
			KeepMessages: true,
		}
	} else {
		profData, err := afero.ReadFile(lyt.FS, profPath)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read %s: %w", profPath, err)
		}

		if err := json.Unmarshal(profData, &prof); err != nil {
			return nil, nil, fmt.Errorf("failed to decode %s: %w", profPath, err)
		}
	}
	if prof.RealName == "" {
		prof.RealName = mbox.RealName
	}

	return &mbox, &prof, nil
}

func SaveProfile(lyt *layout.Layout, addr protocol.Address, prof *Profile) error {
	profPath := lyt.MailboxesPath(addr.Domain, addr.Local, ProfileName)

	profData, err := json.MarshalIndent(prof, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode %s: %w", profPath, err)
	}

	if err := afero.WriteFile(lyt.FS, profPath, profData, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", profPath, err)
	}

	if err := SieveUpdate(lyt, addr, prof); err != nil {
		return err
	}

	return nil
}

func (sm *SessionManager) ServeProfile() http.HandlerFunc {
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
				PageTitle: titleProfile,
				Mailbox:   *mbox,
				Profile:   *prof,
				Email:     sess.Email(),
			}
			sm.ServePage(w, r, ProfilePage, data)

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				FlashFailure(w, changeInvalid)
				http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
				return
			}

			switch r.FormValue("action") {
			case "profile":
				realName := strings.TrimSpace(r.FormValue("real_name"))
				if realName == prof.RealName {
					FlashSuccess(w, nameUnchanged)
					http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
					return
				}

				prof.RealName = realName
				if err := SaveProfile(sm.Layout, sess.Address, prof); err != nil {
					FlashFailure(w, changeNotSaved)
					http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
					return

				}
				FlashSuccess(w, nameUpdated)
				http.Redirect(w, r, ProfileURL, http.StatusSeeOther)

			case "forward-add":
				prof.KeepMessages = r.FormValue("keep_messages") == "on"

				target := strings.TrimSpace(strings.ToLower(r.FormValue("target")))
				if target == "" {
					FlashFailure(w, forwardMissing)
					http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
					return
				}

				if index := prof.ForwardIndex(target); index >= 0 {
					FlashSuccess(w, forwardExists)
					http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
					return
				}

				if len(prof.Forwards) >= MaxForwards {
					FlashFailure(w, forwardLimit)
					http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
					return
				}

				prof.Forwards = append(prof.Forwards, target)
				sort.Strings(prof.Forwards)

				if err := SaveProfile(sm.Layout, sess.Address, prof); err != nil {
					FlashFailure(w, changeNotSaved)
					http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
					return
				}

				FlashSuccess(w, forwardAdded)
				http.Redirect(w, r, ProfileURL, http.StatusSeeOther)

			default:
				FlashFailure(w, unknownAction)
				http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
			}

		default:
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
		}
	}
}

func (sm *SessionManager) ServeProfileDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := SessionFromRequest(r)
		if !sess.Authorized() {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}

		_, prof, err := LoadProfile(sm.Layout, sess.Address)
		if err != nil {
			FlashFailure(w, profileUnavailable)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		pos := prof.ForwardIndex(r.PathValue("id"))
		if pos < 0 {
			FlashFailure(w, forwardNotFound)
			http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
			return
		}

		prof.Forwards = append(prof.Forwards[:pos], prof.Forwards[pos+1:]...)

		if err := SaveProfile(sm.Layout, sess.Address, prof); err != nil {
			FlashFailure(w, changeNotSaved)
			http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
			return
		}

		FlashSuccess(w, forwardDeleted)
		http.Redirect(w, r, ProfileURL, http.StatusSeeOther)
	}
}
