package resource

import (
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
)

const (
	CurrentServerFile = ".current-server"
)

// LoadCurrentServer ensures tha the organization has a current server.
func (org *Organization) LoadCurrentServer() {
	if len(org.Servers) == 0 {
		org.CurrentFQDN = protocol.MakeFQDN(DefaultMailHost, protocol.DefaultOrigin)
		return
	}

	data, err := org.Layout.ReadFile(CurrentServerFile)
	if err == nil {
		fqdn := strings.TrimSpace(string(data))
		if _, _, err := org.FindServer(fqdn); err == nil {
			org.CurrentFQDN = fqdn
			return
		}
	}

	latest := org.Servers[0]
	for _, server := range org.Servers[1:] {
		if server.UpdatedAt > latest.UpdatedAt {
			latest = server
		}
	}

	org.CurrentFQDN = latest.FQDN()
}

// SaveCurrentServer updates the local selection without writing organization.json.
func (org *Organization) SaveCurrentServer(fqdn string) error {
	if fqdn != "" {
		org.CurrentFQDN = fqdn
	}

	if org.CurrentFQDN == "" {
		org.LoadCurrentServer()
	}

	data := []byte(org.CurrentFQDN + "\n")
	if _, err := SaveFile(org.Layout.FS, CurrentServerFile, data); err != nil {
		return err
	}

	return nil
}
