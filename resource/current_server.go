package resource

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

const CurrentServerFile = ".current-server"

func (org *Organization) loadCurrentServerSelection() error {
	data, err := org.Layout.ReadFile(CurrentServerFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", CurrentServerFile, err)
	}

	fqdn := strings.TrimSpace(string(data))
	if fqdn != "" {
		if _, _, err := org.FindServer(fqdn); err == nil {
			org.CurrentServer = fqdn
		}
	}
	return nil
}

// mostRecentlyChangedServer returns the latest server by update time, with FQDN as the tie-breaker.
func (org *Organization) mostRecentlyChangedServer() string {
	var selected string
	var latest int64
	for i := range org.Servers {
		srv := &org.Servers[i]
		fqdn := srv.FQDN()
		changed := srv.UpdatedAt
		if changed == 0 {
			changed = srv.CreatedAt
		}
		if selected == "" || changed > latest || (changed == latest && fqdn < selected) {
			selected, latest = fqdn, changed
		}
	}
	return selected
}

// SaveCurrentServer updates the local selection without writing organization.json.
func (org *Organization) SaveCurrentServer(fqdn string) error {
	if fqdn == "" {
		if err := org.Layout.Remove(CurrentServerFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", CurrentServerFile, err)
		}
	} else if _, err := SaveFile(org.Layout.FS, CurrentServerFile, []byte(fqdn+"\n")); err != nil {
		return err
	}

	org.CurrentServer = fqdn
	return nil
}

// SaveOrganizationForServer saves resource changes before updating the local selection.
func (org *Organization) SaveOrganizationForServer(fqdn string) error {
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	return org.SaveCurrentServer(fqdn)
}

// SaveOrganizationForMailServer selects the mail server when it has been configured.
func (org *Organization) SaveOrganizationForMailServer() error {
	if org.MailServer == nil {
		return org.SaveOrganization()
	}
	return org.SaveOrganizationForServer(org.MailServer.FQDN())
}
