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
	SubDir   string `json:"sub_dir,omitempty"`
	Password string `json:"password"`
	Instance string `json:"instance"`
	Salt     string `json:"salt"`
	Secret   string `json:"secret"`

	Apps    []string             `json:"apps"`
	Folders []string             `json:"folders"`
	Grants  []protocol.NextGrant `json:"grants"`
}

// FQDN returns the fully qualified domain name of the Nextcloud instance.
func (nxt Nextcloud) FQDN() string {
	return protocol.MakeFQDN(nxt.HostName, nxt.DomainName)
}

// SlashSubDir returns SubDir normalized with a leading slash.
// It returns an empty string if no subdir is configured.
func (nxt Nextcloud) SlashSubDir() string {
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

// AdminName returns the admin's full name.
func (nxt Nextcloud) AdminName() (string, error) {
	if nxt.Organization == nil {
		panic("missing Organization in nextcloud.AdminName()")
	}

	usr, _, err := nxt.Organization.FindUser(nxt.AppHeader.Admin)
	if err != nil {
		return "", err
	}

	return usr.FullName(), nil
}

// AdminEmail returns the admin's email address.
func (nxt Nextcloud) AdminEmail() (string, error) {
	if nxt.Organization == nil {
		panic("missing Organization in nextcloud.AdminEmail()")
	}

	usr, _, err := nxt.Organization.FindUser(nxt.Admin)
	if err != nil {
		return "", err
	}

	return usr.Email, nil
}

// AdminPswd returns the admin's password as cleartext.
func (nxt Nextcloud) AdminPswd() (string, error) {
	if nxt.Organization == nil {
		panic("missing Organization in nextcloud.AdminPswd()")
	}

	usr, _, err := nxt.Organization.FindUser(nxt.Admin)
	if err != nil {
		return "", err
	}

	return usr.Password, nil
}

// MailFrom returns the local or domain part of the administrator's email address.
func (nxt Nextcloud) MailFrom(part string) (string, error) {
	if nxt.Organization == nil {
		panic("missing Organization in nextcloud.MailFrom()")
	}

	usr, _, err := nxt.Organization.FindUser(nxt.Admin)
	if err != nil {
		return "", err
	}

	addr := protocol.MakeAddress(usr.Email)
	if addr == nil {
		return "", fmt.Errorf("invalid email address %q", usr.Email)
	}

	switch part {
	case "local":
		return addr.Local, nil
	case "domain":
		return addr.Domain, nil
	}

	return "", fmt.Errorf("invalid mail-from part %q", part)
}

// LoadAllNextclouds loads backward references for Nextcloud instances.
func (org *Organization) LoadAllNextclouds() error {
	if org == nil {
		panic("missing Organization in LoadAllNextclouds()")
	}

	sort.Slice(org.Nextclouds, func(i, j int) bool {
		return org.Nextclouds[i].FQDN() < org.Nextclouds[j].FQDN()
	})

	for index := range org.Nextclouds {
		nxt := &org.Nextclouds[index]

		if _, _, err := baseline.FindRelease("nextcloud", nxt.Version); err != nil {
			return err
		}

		nxt.Layout = org.Layout
		nxt.Organization = org

		srv, _, err := org.FindServer(nxt.ServerFQDN)
		if err != nil {
			return err
		}
		nxt.Server = srv
		srv.AppDocks = append(srv.AppDocks, &nxt.AppDock)
	}

	return nil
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
