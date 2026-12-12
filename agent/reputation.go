package agent

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"golang.org/x/sys/unix"
)

type Whitelist string

const (
	WhitelistAccount Whitelist = "account"
	WhitelistDomain  Whitelist = "domain"
	WhitelistLimit             = 100
)

var (
	whitelistMu       sync.Mutex
	errInvalidEntry   = errors.New("invalid whitelist entry")
	errDuplicateEntry = errors.New("duplicate whitelist entry")
	errMissingEntry   = errors.New("whitelist entry not found")
	errWhitelistFull  = errors.New("whitelist limit reached")
)

func (list Whitelist) normalize(value string) (string, error) {
	if strings.IndexFunc(value, unicode.IsControl) >= 0 || strings.ContainsAny(value, "\u2028\u2029") {
		return "", errInvalidEntry
	}
	value = strings.ToLower(strings.Trim(value, " "))
	switch list {
	case WhitelistAccount:
		local, _, _ := strings.Cut(value, "@")
		if len(local) > 64 || len(value) > 254 || strings.ContainsAny(value, "#;") || resource.ValidateAccountEmail(value) != nil {
			return "", errInvalidEntry
		}
	case WhitelistDomain:
		if strings.HasSuffix(value, "..") || resource.ValidateDomainName(&value) != nil {
			return "", errInvalidEntry
		}
	default:
		return "", errInvalidEntry
	}
	return value, nil
}

func (list Whitelist) path(lyt *layout.Layout) (string, error) {
	switch list {
	case WhitelistAccount:
		return lyt.DataPath("rspamd", "whitelist_account.map"), nil
	case WhitelistDomain:
		return lyt.DataPath("rspamd", "whitelist_domain.map"), nil
	default:
		return "", errInvalidEntry
	}
}

func (list Whitelist) Entries(lyt *layout.Layout) ([]string, error) {
	path, err := list.path(lyt)
	if err != nil {
		return nil, err
	}
	whitelistMu.Lock()
	defer whitelistMu.Unlock()
	data, err := lyt.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []string
	for line := range strings.Lines(string(data)) {
		value, err := list.normalize(strings.TrimRight(line, "\r\n"))
		if err == nil {
			entries = append(entries, value)
		}
	}
	slices.Sort(entries)
	return slices.Compact(entries), nil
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
	path, err := list.path(lyt)
	if err != nil {
		return err
	}

	// Each domain runs its own Selfcare process. Lock the directory inode
	// because atomic replacement changes the inode of the map itself.
	dir, err := lyt.Open(lyt.DataPath("rspamd"))
	if err != nil {
		return err
	}
	defer dir.Close()
	if file, ok := dir.(*os.File); ok {
		if err := unix.Flock(int(file.Fd()), unix.LOCK_EX); err != nil {
			return fmt.Errorf("lock Rspamd maps: %w", err)
		}
	} else {
		// In-memory filesystems have no OS file descriptor.
		whitelistMu.Lock()
		defer whitelistMu.Unlock()
	}
	info, err := lyt.Stat(path)
	if err != nil {
		return err
	}
	data, err := lyt.ReadFile(path)
	if err != nil {
		return err
	}

	// Keep comments and unfamiliar lines intact when editing an existing map.
	var out strings.Builder
	found := false
	count := 0
	for line := range strings.Lines(string(data)) {
		entry, err := list.normalize(strings.TrimRight(line, "\r\n"))
		if err == nil {
			count++
			if entry == value {
				if !remove {
					return errDuplicateEntry
				}
				found = true
				continue
			}
		}
		out.WriteString(line)
	}
	if remove {
		if !found {
			return errMissingEntry
		}
	} else {
		if list == WhitelistAccount && count >= WhitelistLimit {
			return errWhitelistFull
		}
		if len(data) > 0 && data[len(data)-1] != '\n' {
			out.WriteByte('\n')
		}
		out.WriteString(value + "\n")
	}
	// Selfcare runs as root, matching the root:root maps created by deployment.
	_, err = resource.SaveFileMode(lyt.FS, path, []byte(out.String()), info.Mode().Perm())
	return err
}

// Read the two scores from the deployed multimap template on each page load.
func whitelistOffsets(lyt *layout.Layout) (string, string, error) {
	data, err := lyt.ReadFile(lyt.EtcPath("rspamd", "local.d", "multimap.conf"))
	if err != nil {
		return "", "", err
	}
	var account, domain, symbol string
	for line := range strings.Lines(string(data)) {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.TrimSuffix(strings.TrimSpace(value), ";")
		switch strings.TrimSpace(key) {
		case "symbol":
			symbol = strings.Trim(value, "\"")
		case "score":
			switch symbol {
			case "LOCAL_WHITELIST_ACCOUNT":
				account = value
			case "LOCAL_WHITELIST_DOMAIN":
				domain = value
			}
			symbol = ""
		}
	}
	if account == "" || domain == "" {
		return "", "", fmt.Errorf("missing whitelist score in multimap.conf")
	}
	return account, domain, nil
}
