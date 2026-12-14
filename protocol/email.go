package protocol

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
)

const (
	DomainInfoName    = ".info.json"
	DomainLogoName    = ".logo.png"
	DomainFaviconName = ".favicon.png"

	CertSyncMail = "# CERTSYNC_MAIL "
)

type Address struct {
	Local  string `json:"local"`
	Domain string `json:"domain"`
}

type Credential struct {
	Email string `json:"email"`
	Value string `json:"value"`
}

type DomainInfo struct {
	AccountOffset string `json:"account_offset"`
	DomainOffset  string `json:"domain_offset"`
	HasFavicon    bool   `json:"has_favicon"`
	Language      string `json:"language"`
	SelfcareHost  string `json:"selfcare_host"`
	SelfcarePort  int    `json:"selfcare_port"`
	WebmailFQDN   string `json:"webmail_fqdn"`

	DisplayName string `json:"display_name"`
	ImprintURL  string `json:"imprint_url"`
	PrivacyURL  string `json:"privacy_url"`
}

type Mailbox struct {
	Address Address `json:"address"` // email address

	IsAdmin  bool   `json:"is_admin"`
	RealName string `json:"real_name"` // name in real life
	Recovery string `json:"recovery"`  // recovery email, for password reset
	Aliases  string `json:"aliases"`   // comma separated aliases (without domain)

}

func (addr Address) Email() string {
	return addr.Local + "@" + addr.Domain
}

func (mb Mailbox) Email() string {
	return mb.Address.Email()
}

func (mb Mailbox) AliasList() []string {
	if mb.Aliases == "" {
		return nil
	}

	var result []string

	for _, alias := range strings.Split(mb.Aliases, ",") {
		alias = strings.TrimSpace(alias)
		if alias != "" {
			result = append(result, alias+"@"+mb.Address.Domain)
		}
	}

	return result
}

func (mb Mailbox) FullAddress() string {
	if mb.RealName == "" {
		return mb.Email()
	}

	addr := mail.Address{
		Name:    mb.RealName,
		Address: mb.Email(),
	}

	return addr.String()
}

func (mb Mailbox) VmailPath(lyt *layout.Layout, paths ...string) string {
	if lyt == nil {
		lyt = layout.Prod()
	}

	parts := append([]string{mb.Address.Domain, mb.Address.Local}, paths...)

	return lyt.MailboxesPath(parts...)
}

// MakeEmailAddress checks and returns a valid email address.
func MakeEmailAddress(email string) *Address {
	parsed, err := mail.ParseAddress(email)
	if err != nil {
		return nil
	}

	parts := strings.Split(parsed.Address, "@")
	if len(parts) != 2 {
		return nil
	}

	return &Address{
		Local:  parts[0],
		Domain: parts[1],
	}
}

// ValidateEmailAddress validates and normalizes an email address.
func ValidateEmailAddress(name string, valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateEmailAddress()")
	}

	value := strings.TrimSpace(*valuePtr)

	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value {
		return fmt.Errorf("invalid email address %q for %s", value, name)
	}

	*valuePtr = value

	return nil
}
