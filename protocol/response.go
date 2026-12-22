package protocol

import (
	"encoding/json"
	"fmt"
)

// Response is the shared response message between prod and dev.
//
// Execution stops at the first error. Therefore a single Error field is used
// instead of a list of errors.
type Response struct {
	Version    string `json:"version"`
	Date       string `json:"date"`
	Error      string `json:"error"`
	Breakpoint string `json:"breakpoint"`

	// SystemOK reports whether Hello found the data directory,
	// Caddy site directory and backup script on the target.
	SystemOK bool `json:"system_ok"`

	// EmailOK reports on top of SystemOK whether
	// the email system is up and running.
	EmailOK bool `json:"email_ok"`

	// Informational output
	InfoLines Builder `json:"info_lines"`

	// Services that need to be (re)started
	Services Builder `json:"services"`

	// User ID that Dev needs to know (e.g. vmail)
	UserID UserID `json:"user_id"`

	// Email: Mailboxes (password hashes)
	// Mailboxss []Mailbox `json:"mailboxes"`
}

func (resp *Response) String() string {
	if resp == nil {
		return ""
	}
	content, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		return "failed to marshal Response"
	}
	return string(content)
}

func (resp *Response) SetError(err error) {
	if resp == nil || err == nil {
		return
	}
	resp.Error = err.Error()
}

func (resp *Response) Info(args ...any) {
	if resp == nil {
		return
	}

	for _, arg := range args {
		switch v := arg.(type) {
		case []string:
			resp.InfoLines.Append(v...)
		default:
			resp.InfoLines.Add(fmt.Sprint(v))
		}
	}
}

func (resp *Response) Infof(format string, args ...any) {
	if resp == nil || format == "" {
		return
	}
	resp.InfoLines.Add(fmt.Sprintf(format, args...))
}
