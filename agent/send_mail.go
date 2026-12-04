package agent

import (
	"fmt"

	mail "github.com/wneessen/go-mail"
)

type MailData struct {
	Domain  string
	From    string
	ReplyTo string
	To      string
	Subject string
	Body    string
}

func SendTextMail(data MailData) error {
	msg := mail.NewMsg(mail.WithNoDefaultUserAgent())

	if err := msg.From(data.From); err != nil {
		return fmt.Errorf("set from address: %w", err)
	}
	if err := msg.ReplyTo(data.ReplyTo); err != nil {
		return fmt.Errorf("set reply-to: %w", err)
	}
	if err := msg.To(data.To); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	msg.Subject(data.Subject)
	msg.SetBodyString(mail.TypeTextPlain, data.Body)

	client, err := mail.NewClient(
		"127.0.0.1",
		mail.WithPort(25),
		mail.WithTLSPolicy(mail.NoTLS),
	)
	if err != nil {
		return fmt.Errorf("create mail client: %w", err)
	}

	if err := client.DialAndSend(msg); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}

	return nil
}
