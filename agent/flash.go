package agent

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/ui"
)

const (
	MessageSuccess MessageType = "success"
	MessageFailure MessageType = "failure"
	MessageInfo    MessageType = "info"

	FlashCookieName = "gd-tools-flash"
	flashMaxAge     = 60
)

type MessageType string

type Message struct {
	Type MessageType
	ID   messageID
	Text string
}

func (msg Message) Localize(lang ui.Language) string {
	if msg.ID != "" {
		return msg.ID.Localize(lang)
	}
	return msg.Text
}

func SetFlash(w http.ResponseWriter, msg Message) {
	if selfcareText[msg.ID].german == "" || !validMessageType(msg.Type) {
		return
	}

	value := url.QueryEscape(string(msg.Type) + "|" + string(msg.ID))

	http.SetCookie(w, &http.Cookie{
		Name:     FlashCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   flashMaxAge,
	})
}

func FlashSuccess(w http.ResponseWriter, id messageID) {
	SetFlash(w, Message{
		Type: MessageSuccess,
		ID:   id,
	})
}

func FlashFailure(w http.ResponseWriter, id messageID) {
	SetFlash(w, Message{
		Type: MessageFailure,
		ID:   id,
	})
}

func PopFlash(w http.ResponseWriter, r *http.Request) *Message {
	cookie, err := r.Cookie(FlashCookieName)
	if err != nil {
		return nil
	}

	clearFlash(w)

	raw, err := url.QueryUnescape(cookie.Value)
	if err != nil {
		return nil
	}

	typ, text, ok := strings.Cut(raw, "|")
	if !ok || selfcareText[messageID(text)].german == "" {
		return nil
	}

	msgType := MessageType(typ)
	if !validMessageType(msgType) {
		return nil
	}

	return &Message{
		Type: msgType,
		ID:   messageID(text),
	}
}

func clearFlash(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     FlashCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func validMessageType(t MessageType) bool {
	switch t {
	case MessageSuccess, MessageFailure, MessageInfo:
		return true
	default:
		return false
	}
}
