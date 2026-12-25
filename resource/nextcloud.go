package resource

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

// Nextcloud describes a Nextcloud instance.
type Nextcloud struct {
	// Common part: see resource/organization.go
	AppHeader

	// Dedicated resources
	Admin    string `json:"admin"`
	SubDir   string `json:"sub_dir,omitempty"`
	Password string `json:"password"`
	Instance string `json:"instance"`
	Salt     string `json:"salt"`
	Secret   string `json:"secret"`

	Apps    []string                  `json:"apps"`
	Folders []string                  `json:"folders"`
	Users   []protocol.NextcloudUser  `json:"users"`
	Groups  []protocol.NextcloudGroup `json:"groups"`
	Grants  []protocol.NextcloudGrant `json:"grants"`
}

// FQDN returns the fully qualified domain name of the Nextcloud instance.
func (nxt *Nextcloud) FQDN() string {
	return protocol.MakeFQDN(nxt.HostName, nxt.DomainName)
}

// SlashSubDir returns SubDir normalized with a leading slash.
// It returns an empty string if no subdir is configured.
func (nxt *Nextcloud) SlashSubDir() string {
	sub := strings.Trim(nxt.SubDir, " /")
	if sub == "" {
		return ""
	}

	return "/" + sub
}

// CreateInstanceID returns a random instance_id suitable for Nextcloud.
func CreateInstanceID() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"

	id := make([]byte, 12)
	copy(id, "oc")

	for i := 2; i < len(id); i++ {
		id[i] = chars[protocol.RandomIndex(len(chars))]
	}

	return string(id)
}

// LoadAllNextclouds loads Nextclouds into memory.
func (org *Organization) LoadAllNextclouds() error {
	if org == nil {
		panic("missing Organization in LoadAllNextclouds()")
	}

	if len(org.Nextclouds) == 0 {
		org.Nextclouds = []Nextcloud{} // avoid nil in json file
		return nil
	}

	org.SortNextclouds()
	for index := range org.Nextclouds {
		nxt := &org.Nextclouds[index]
		nxt.Layout = org.Layout
		nxt.Organization = org

		if _, _, err := baseline.FindRelease("nextcloud", nxt.Version); err != nil {
			return err
		}

		srv, _, err := org.FindServer(nxt.ServerFQDN)
		if err != nil {
			return err
		}
		nxt.Server = srv

		if err := org.RegisterFQDN(nxt.FQDN()); err != nil {
			return err
		}

		if err := srv.RegisterPort(nxt.DockerPort); err != nil {
			return err
		}
	}

	return nil
}

// SortNextclouds orders Nextclouds by FQDN.
func (org *Organization) SortNextclouds() {
	sort.Slice(org.Nextclouds, func(i, j int) bool {
		return org.Nextclouds[i].FQDN() < org.Nextclouds[j].FQDN()
	})
}

// FindNextcloud finds a Nextcloud instance by FQDN.
func (org *Organization) FindNextcloud(fqdn string) (*Nextcloud, int, error) {
	if org == nil {
		panic("missing Organization in FindNextcloud()")
	}

	for index := range org.Nextclouds {
		nxt := &org.Nextclouds[index]
		if nxt.FQDN() == fqdn {
			return nxt, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find Nextcloud %q", fqdn)
}

// CompleteNextclouds returns Nextcloud FQDNs matching the given prefix.
func (org *Organization) CompleteNextclouds(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteNextclouds()")
	}

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for index := range org.Nextclouds {
		nxt := &org.Nextclouds[index]
		if fqdn := nxt.FQDN(); strings.HasPrefix(fqdn, toComplete) {
			names = append(names, fqdn)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
