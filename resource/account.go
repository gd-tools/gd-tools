package resource

import (
	"fmt"
	"net/mail"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

type Account struct {
	// Runtime header.
	Layout       *layout.Layout `json:"-"`
	Organization *Organization  `json:"-"`
	Server       *Server        `json:"-"`
	Domain       *Domain        `json:"-"`

	// The persistent content starts right here.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	Email    string `json:"email"`
	IsAdmin  bool   `json:"is_admin"`
	RealName string `json:"real_name"`
	Recovery string `json:"recovery"`
	Aliases  string `json:"aliases"`

	Password  string `json:"password"`
	InitArgon string `json:"init_argon"`
}

// LocalPart returns the mailbox name from a validated account email.
func (acct Account) LocalPart() string {
	local, _, _ := strings.Cut(acct.Email, "@")
	return local
}

// DomainName returns the organization domain from a validated account email.
func (acct Account) DomainName() string {
	_, domain, _ := strings.Cut(acct.Email, "@")
	return domain
}

func (acct Account) AliasList() []string {
	return acct.Mailbox().AliasList()
}

// EnsurePassword fills missing credentials and keeps the existing hash when it still matches.
func (acct *Account) EnsurePassword() (bool, error) {
	changed := false

	if acct.Password == "" {
		acct.Password = protocol.CreatePassphrase(3)
		changed = true
	}

	if acct.InitArgon != "" {
		ok, err := protocol.Argon2idVerify(acct.Password, acct.InitArgon)
		if err != nil {
			return false, err
		}
		if !ok {
			changed = true
			acct.InitArgon = ""
		}
	}
	if acct.InitArgon == "" {
		pswdHash, err := protocol.Argon2id(acct.Password)
		if err != nil {
			return false, err
		}
		acct.InitArgon = pswdHash
		changed = true
	}

	return changed, nil
}

// Address converts the persisted email into the split address used by the agent.
func (acct Account) Address() protocol.Address {
	return protocol.Address{
		Local:  acct.LocalPart(),
		Domain: acct.DomainName(),
	}
}

// Mailbox builds metadata for Selfcare and omits passwords and password hashes.
func (acct Account) Mailbox() protocol.Mailbox {
	return protocol.Mailbox{
		Address:  acct.Address(),
		RealName: acct.RealName,
		IsAdmin:  acct.IsAdmin,
		Recovery: acct.Recovery,
		Aliases:  acct.Aliases,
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
		return fmt.Errorf("invalid email address %q", value)
	}

	*valuePtr = value

	return nil
}

// ValidateAccountEmail checks the mailbox identity without modifying it.
func ValidateAccountEmail(email string) error {
	addr, err := mail.ParseAddress(email)
	local, domain, found := strings.Cut(email, "@")
	if err != nil || addr.Address != email || !found || local == "" || local == "." || local == ".." ||
		strings.ContainsAny(local, "/\\") || strings.Contains(domain, "@") {
		return fmt.Errorf("invalid email address %q for account", email)
	}
	if err := validateDNSName(strings.ToLower(domain), "account domain", true); err != nil {
		return err
	}
	return nil
}

// LoadAllAccounts resolves the domain references of the organization's accounts.
func (org *Organization) LoadAllAccounts() error {
	org.SortAccounts()

	for index := range org.Accounts {
		acct := &org.Accounts[index]
		if err := ValidateAccountEmail(acct.Email); err != nil {
			return err
		}
		if index > 0 && acct.Email == org.Accounts[index-1].Email {
			return fmt.Errorf("duplicate account %q in organization configuration", acct.Email)
		}
		dom, _, err := org.FindDomain(acct.DomainName())
		if err != nil {
			return fmt.Errorf("load account %q: %w", acct.Email, err)
		}
		acct.Domain = dom
		acct.Server = dom.Server
		acct.Layout = org.Layout
		acct.Organization = org
	}
	return nil
}

// SortAccounts orders accounts by their email addresses.
func (org *Organization) SortAccounts() {
	sort.Slice(org.Accounts, func(i, j int) bool {
		return org.Accounts[i].Email < org.Accounts[j].Email
	})
}

// FindAccount returns the account and its index in the organization slice.
func (org *Organization) FindAccount(email string) (*Account, int, error) {
	if org == nil {
		panic("missing Organization in FindAccount()")
	}

	for index := range org.Accounts {
		acct := &org.Accounts[index]

		if acct.Email == email {
			return acct, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find account %q", email)
}

func (org *Organization) CompleteAccounts(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteAccounts()")
	}

	var names []string
	for _, acct := range org.Accounts {
		if strings.HasPrefix(acct.Email, toComplete) {
			names = append(names, acct.Email)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
