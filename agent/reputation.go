package agent

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"syscall"

	"github.com/gd-tools/gd-tools/layout"
	// "github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

type Reputation struct {
	RestrictedDomains []string `json:"restricted_domains"`
	WhitelistDomains  []string `json:"whitelist_domains"`
	WhitelistAccounts []string `json:"whitelist_accounts"`
}

type Whitelist string

const (
	reputationFile = "reputation.json"
	domainMap      = "whitelist_domain.map"
	accountMap     = "whitelist_account.map"

	WhitelistAccount Whitelist = "account"
	WhitelistDomain  Whitelist = "domain"
)

var (
	errMaps             = errors.New("reputation saved but Rspamd map update failed")
	errInvalidEntry     = errors.New("invalid whitelist entry")
	errDuplicateEntry   = errors.New("duplicate whitelist entry")
	errMissingEntry     = errors.New("whitelist entry not found")
	errRestrictedDomain = errors.New("domain-wide allowlisting is restricted")
)

// The agent and mail commands are separate processes. Lock the directory
// because SaveJSON replaces the file. Closing the directory releases the lock.
func lockReputation(lyt *layout.Layout) (afero.File, error) {
	dir, err := lyt.Open(lyt.DataPath("rspamd", "reputation"))
	if err != nil {
		return nil, err
	}
	if file, ok := dir.(*os.File); ok {
		if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
			dir.Close()
			return nil, fmt.Errorf("lock mail reputation: %w", err)
		}
	}
	return dir, nil
}

func ReadReputation(lyt *layout.Layout) (Reputation, error) {
	var rep Reputation

	/* TODO cleanup
	if err := resource.LoadJSON(lyt.FS, lyt.DataPath("rspamd", "reputation", reputationFile), &rep); err != nil {
		return Reputation{}, err
	}
	if rep.RestrictedDomains == nil || rep.WhitelistDomains == nil || rep.WhitelistAccounts == nil {
		return Reputation{}, errors.New("incomplete mail reputation")
	}
	*/

	return rep, nil
}

func deployReputation(lyt *layout.Layout, domains []string) error {
	/* TODO cleanup
	restrictions, err := resource.NormalizeRestrictedDomains(domains)
	if err != nil {
		return err
	}
	if err := lyt.MkdirAll(lyt.DataPath("rspamd", "reputation"), 0o755); err != nil {
		return err
	}
	dir, err := lockReputation(lyt)
	if err != nil {
		return err
	}
	defer dir.Close()

	rep, err := ReadReputation(lyt)
	if errors.Is(err, fs.ErrNotExist) {
		rep.WhitelistDomains = []string{}
		rep.WhitelistAccounts = []string{}
	} else if err != nil {
		return err
	}
	rep.RestrictedDomains = restrictions
	return rep.save(lyt)
	*/

	return nil
}

func (rep Reputation) save(lyt *layout.Layout) error {
	/* TODO cleanup
	var domains, accounts protocol.Builder
	for _, domain := range rep.WhitelistDomains {
		if rep.DomainAllowed(domain) {
			domains.Add(domain)
		}
	}
	accounts.Append(rep.WhitelistAccounts...)

	if _, err := resource.SaveJSON(lyt.FS, lyt.DataPath("rspamd", "reputation", reputationFile), rep); err != nil {
		return err
	}
	_, domainErr := resource.SaveFileMode(lyt.FS, lyt.DataPath("rspamd", "reputation", domainMap), domains.Bytes(), 0o644)
	_, accountErr := resource.SaveFileMode(lyt.FS, lyt.DataPath("rspamd", "reputation", accountMap), accounts.Bytes(), 0o644)
	if err := errors.Join(domainErr, accountErr); err != nil {
		return fmt.Errorf("%w: %w", errMaps, err)
	}
	*/

	return nil
}

func (list Whitelist) normalize(value string) (string, error) {
	/* TODO cleanup
	if strings.ContainsAny(value, "\r\n") {
		return "", errInvalidEntry
	}
	switch list {
	case WhitelistAccount:
		value = strings.ToLower(strings.Trim(value, " "))
		local, _, _ := strings.Cut(value, "@")
		if len(local) > 64 || len(value) > 254 || strings.ContainsAny(value, "#;") {
			return "", errInvalidEntry
		}
	case WhitelistDomain:
		if resource.ValidateSenderDomain(&value) != nil {
			return "", errInvalidEntry
		}
	default:
		return "", errInvalidEntry
	}
	*/

	return value, nil
}

// Restrictions include subdomains and apply only to domain-wide grants.
func (rep Reputation) DomainAllowed(domain string) bool {
	for _, restricted := range rep.RestrictedDomains {
		if domain == restricted || strings.HasSuffix(domain, "."+restricted) {
			return false
		}
	}
	return true
}

func (list Whitelist) Add(lyt *layout.Layout, value string) error {
	return list.update(lyt, value, false)
}

func (list Whitelist) Remove(lyt *layout.Layout, value string) error {
	return list.update(lyt, value, true)
}

func (list Whitelist) update(lyt *layout.Layout, value string, remove bool) error {
	value, err := list.normalize(value)
	if err != nil {
		return err
	}
	dir, err := lockReputation(lyt)
	if err != nil {
		return err
	}
	defer dir.Close()

	rep, err := ReadReputation(lyt)
	if err != nil {
		return err
	}
	entries := &rep.WhitelistAccounts
	if list == WhitelistDomain {
		if !remove && !rep.DomainAllowed(value) {
			return errRestrictedDomain
		}
		entries = &rep.WhitelistDomains
	}
	index := slices.Index(*entries, value)
	if remove {
		if index < 0 {
			return errMissingEntry
		}
		*entries = slices.Delete(*entries, index, index+1)
	} else {
		if index >= 0 {
			return errDuplicateEntry
		}
		*entries = append(*entries, value)
	}
	return rep.save(lyt)
}
