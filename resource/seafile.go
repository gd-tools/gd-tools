package resource

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

const SeafileVersion = "13.0"

// Seafile describes the desired configuration of a Seafile Professional instance.
type Seafile struct {
	AppHeader

	// Admin is also the owner of all managed libraries.
	Admin         string `json:"admin"`
	AdminPassword string `json:"admin_password"`

	Libraries []string       `json:"libraries"`
	Users     []SeafileUser  `json:"users,omitempty"`
	Groups    []SeafileGroup `json:"groups,omitempty"`
	Grants    []SeafileGrant `json:"grants,omitempty"`
}

type SeafileUser struct {
	Login           string `json:"login"`
	DisplayName     string `json:"display_name,omitempty"`
	InitialPassword string `json:"initial_password"`
}

type SeafileGroup struct {
	Name    string   `json:"name"`
	Members []string `json:"members,omitempty"`
}

type SeafilePermission string

const (
	SeafileRead      SeafilePermission = "r"
	SeafileReadWrite SeafilePermission = "rw"
)

type SeafileGrant struct {
	Library    string            `json:"library"`
	Group      string            `json:"group"`
	Permission SeafilePermission `json:"permission"`
}

func (sea Seafile) FQDN() string {
	return protocol.MakeFQDN(sea.HostName, sea.DomainName)
}

func ValidateSeafileVersion(_ string, value *string) error {
	if *value != SeafileVersion {
		return fmt.Errorf("unsupported Seafile Professional version series %q, expected %s", *value, SeafileVersion)
	}
	return nil
}

func (org *Organization) LoadAllSeafiles() error {
	for i := range org.Seafiles {
		// Earlier CLI versions stored the fixed patch version.
		if org.Seafiles[i].Version == "13.0.32" {
			org.Seafiles[i].Version = SeafileVersion
		}
	}
	if err := org.prepareSeafiles(org.Seafiles); err != nil {
		return err
	}
	for i := range org.Seafiles {
		sea := &org.Seafiles[i]
		sea.Server.AppDocks = append(sea.Server.AppDocks, &sea.AppDock)
	}
	return nil
}

func (org *Organization) prepareSeafiles(instances []Seafile) error {
	slices.SortFunc(instances, func(a, b Seafile) int {
		return strings.Compare(a.FQDN(), b.FQDN())
	})
	for i := range instances {
		sea := &instances[i]
		if err := sea.validate(); err != nil {
			return fmt.Errorf("Seafile %q: %w", sea.FQDN(), err)
		}
		srv, _, err := org.FindServer(sea.ServerFQDN)
		if err != nil {
			return fmt.Errorf("Seafile %q: %w", sea.FQDN(), err)
		}
		sea.Layout, sea.Organization, sea.Server = org.Layout, org, srv
	}
	return nil
}

func (sea *Seafile) validate() error {
	if err := ValidateSeafileVersion("version", &sea.Version); err != nil {
		return err
	}
	if err := ValidatePort("port", &sea.Port); err != nil {
		return err
	}
	if err := protocol.ValidateEmailAddress("admin", &sea.Admin); err != nil {
		return err
	}
	for _, group := range sea.Groups {
		for _, member := range group.Members {
			if member != sea.Admin && !slices.ContainsFunc(sea.Users, func(user SeafileUser) bool { return user.Login == member }) {
				return fmt.Errorf("group %q references unknown user %q", group.Name, member)
			}
		}
	}
	for _, grant := range sea.Grants {
		if grant.Permission != SeafileRead && grant.Permission != SeafileReadWrite {
			return fmt.Errorf("invalid permission %q for library %q and group %q", grant.Permission, grant.Library, grant.Group)
		}
		if !slices.Contains(sea.Libraries, grant.Library) {
			return fmt.Errorf("grant references unknown library %q", grant.Library)
		}
		if !slices.ContainsFunc(sea.Groups, func(group SeafileGroup) bool { return group.Name == grant.Group }) {
			return fmt.Errorf("grant references unknown group %q", grant.Group)
		}
	}
	return nil
}

// FindSeafile finds a Seafile instance by FQDN.
func (org *Organization) FindSeafile(fqdn string) (*Seafile, int, error) {
	if org == nil {
		panic("missing Organization in FindSeafile()")
	}

	for index := range org.Seafiles {
		sea := &org.Seafiles[index]
		if sea.FQDN() == fqdn {
			return sea, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find Seafile %q", fqdn)
}

// CompleteSeafiles returns Seafile FQDNs matching the given prefix.
func (org *Organization) CompleteSeafiles(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteSeafiles()")
	}

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for index := range org.Seafiles {
		sea := &org.Seafiles[index]
		if fqdn := sea.FQDN(); strings.HasPrefix(fqdn, toComplete) {
			names = append(names, fqdn)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

// SaveSeafiles persists a changed instance list and refreshes the port registrations.
func (org *Organization) SaveSeafiles(instances []Seafile) error {
	if err := org.prepareSeafiles(instances); err != nil {
		return err
	}
	previous := org.Seafiles
	org.Seafiles = instances
	if err := org.SaveOrganization(); err != nil {
		org.Seafiles = previous
		return err
	}
	for i := range previous {
		sea := &previous[i]
		if sea.Server != nil {
			sea.Server.AppDocks = slices.DeleteFunc(sea.Server.AppDocks, func(dock *AppDock) bool {
				return dock == &sea.AppDock
			})
		}
	}
	for i := range org.Seafiles {
		sea := &org.Seafiles[i]
		sea.Server.AppDocks = append(sea.Server.AppDocks, &sea.AppDock)
	}
	return nil
}
