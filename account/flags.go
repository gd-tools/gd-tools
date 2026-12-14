package account

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

var (
	IsAdmin = resource.BoolFlag{
		Name:  "is-admin",
		Field: "IsAdmin",
		Usage: "Manage organization-wide Selfcare settings",
	}

	RealName = resource.StringFlag{
		Name:  "real-name",
		Field: "RealName",
		Usage: "Real name of the user or service",
		Valid: resource.ValidateNotEmpty,
	}

	Recovery = resource.StringFlag{
		Name:  "recovery-email",
		Field: "Recovery",
		Usage: "External email address for account recovery",
		Valid: protocol.ValidateEmailAddress,
	}

	Password = resource.StringFlag{
		Name:  "password",
		Field: "Password",
		Usage: "Initial cleartext password",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}

	Aliases = resource.StringFlag{
		Name:  "aliases",
		Field: "Aliases",
		Usage: "Alias email addresses, comma-separated, without domain",
		Valid: validateAliases,
	}
)

// validateAliases validates and normalizes comma-separated email aliases.
//
// Aliases are stored as local parts only because the domain is inherited
// from the parent Domain. Empty entries are ignored and duplicate aliases
// are removed.
func validateAliases(name string, valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in validateAliases()")
	}

	seen := make(map[string]struct{})
	var aliases []string

	for _, alias := range strings.Split(*valuePtr, ",") {
		alias = strings.ToLower(strings.TrimSpace(alias))
		if alias == "" {
			continue
		}

		if _, err := mail.ParseAddress(alias + "@domain.tld"); err != nil {
			return fmt.Errorf("invalid email alias %q", alias)
		}

		if _, exists := seen[alias]; exists {
			continue
		}

		seen[alias] = struct{}{}
		aliases = append(aliases, alias)
	}

	*valuePtr = strings.Join(aliases, ",")

	return nil
}
