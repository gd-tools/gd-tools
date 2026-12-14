package agent

import (
	"bytes"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"text/template"
	"time"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/gd-tools/gd-tools/webrender"
)

const (
	PasswordResetURL  = "/password/reset"
	PasswordResetPage = "mail/pages/password/reset.html"

	PasswordPurpose = "password-reset"
)

func (sm *SessionManager) ServePasswordReset() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			page := Page{
				PageTitle: titleReset,
			}
			sm.ServePage(w, r, PasswordResetPage, page)

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				log.Printf("ERROR: PasswordReset(Parse): %v", err)
				FlashFailure(w, resetFormInvalid)
				http.Redirect(w, r, PasswordResetURL, http.StatusSeeOther)
				return
			}

			email := strings.TrimSpace(r.FormValue("email"))
			addr := protocol.MakeEmailAddress(email)

			if addr != nil {
				mbox, _, err := LoadProfile(sm.Layout, *addr)
				if err == nil {
					if err := sm.PasswordResetSendMail(r, mbox); err != nil {
						log.Printf("ERROR: PasswordReset(Send): %v", err)
					}
				}
			}

			msg := Message{
				Type: MessageInfo,
				ID:   resetPrepared,
			}
			page := Page{
				PageTitle: titleReset,
				Message:   &msg,
			}
			sm.ServePage(w, r, PasswordResetPage, page)

		default:
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
		}
	}
}

func (sm *SessionManager) PasswordResetSendMail(r *http.Request, mbox *protocol.Mailbox) error {
	if strings.TrimSpace(mbox.Recovery) == "" {
		return nil
	}

	link, err := sm.PasswordResetGetLink(mbox.Email())
	if err != nil {
		return err
	}

	data, err := sm.PasswordResetPrepareMail(mbox, link, ui.RequestLanguage(r, sm.Language))
	if err != nil {
		return err
	}

	return SendTextMail(data)
}

func (sm *SessionManager) PasswordResetGetLink(email string) (string, error) {
	db, err := sql.Open("sqlite", sm.Layout.VmailPath("dovecot", CredentialsDatabase))
	if err != nil {
		return "", fmt.Errorf("token database (open): %w", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return "", fmt.Errorf("token database (busy timeout): %w", err)
	}

	if err := TokenInit(db); err != nil {
		return "", fmt.Errorf("token database (init): %w", err)
	}

	token, err := TokenAdd(db, email, PasswordPurpose, 60*time.Minute)
	if err != nil {
		return "", fmt.Errorf("token database (add): %w", err)
	}

	addr := protocol.MakeEmailAddress(email)
	if addr == nil {
		return "", fmt.Errorf("invalid email address")
	}

	link := url.URL{
		Scheme: "https",
		Host:   sm.HostName,
		Path:   PasswordTokenURL + "/" + token,
	}

	return link.String(), nil
}

func (sm *SessionManager) PasswordResetPrepareMail(mbox *protocol.Mailbox, link string, lang ui.Language) (MailData, error) {
	var data MailData

	data.Domain = mbox.Address.Domain
	data.From = mbox.FullAddress()
	data.ReplyTo = "admin@" + data.Domain
	data.Subject = fmt.Sprintf("[%s] %s", data.Domain, titleReset.Localize(lang))

	if data.To = strings.TrimSpace(mbox.Recovery); data.To == "" {
		return data, fmt.Errorf("missing recovery address")
	}

	tpl, err := template.ParseFS(webrender.TemplateFS(), lang.Text("templates/mail/password/email.de.txt", "templates/mail/password/email.en.txt"))
	if err != nil {
		return data, err
	}

	tplData := struct {
		Email    string
		Domain   string
		ResetURL string
		MailFQDN string
	}{
		Email:    mbox.Email(),
		Domain:   mbox.Address.Domain,
		ResetURL: link,
		MailFQDN: sm.HostName,
	}

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, tplData); err != nil {
		return data, err
	}
	data.Body = buf.String()

	return data, nil
}
