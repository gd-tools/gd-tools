package resource

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

// OwnCloud describes an ownCloud Infinite Scale instance.
type OwnCloud struct {
	// Common part: see resource/organization.go
	AppHeader

	// Dedicated resources
	Spaces []string        `json:"spaces"`
	Grants []OwnCloudGrant `json:"grants"`
}

type OwnCloudGrant struct {
	Group string `json:"group"`
	Space string `json:"space"`
	Role  string `json:"role"`
}

// FQDN returns the fully qualified domain name of the ownCloud instance.
func (ocl OwnCloud) FQDN() string {
	return protocol.MakeFQDN(ocl.HostName, ocl.DomainName)
}

// AdminName returns the admin's full name.
func (ocl OwnCloud) AdminName() (string, error) {
	if ocl.Organization == nil {
		panic("missing Organization in owncloud.AdminName()")
	}

	usr, _, err := ocl.Organization.FindUser(ocl.Admin)
	if err != nil {
		return "", err
	}

	return usr.FullName(), nil
}

// AdminEmail returns the admin's email address.
func (ocl OwnCloud) AdminEmail() (string, error) {
	if ocl.Organization == nil {
		panic("missing Organization in owncloud.AdminEmail()")
	}

	usr, _, err := ocl.Organization.FindUser(ocl.Admin)
	if err != nil {
		return "", err
	}

	return usr.Email, nil
}

// AdminPswd returns the admin's password as cleartext.
func (ocl OwnCloud) AdminPswd() (string, error) {
	if ocl.Organization == nil {
		panic("missing Organization in owncloud.AdminPswd()")
	}

	usr, _, err := ocl.Organization.FindUser(ocl.Admin)
	if err != nil {
		return "", err
	}

	return usr.Password, nil
}

// LoadAllOwnClouds loads backward references for ownCloud instances.
func (org *Organization) LoadAllOwnClouds() error {
	sort.Slice(org.OwnClouds, func(i, j int) bool {
		return org.OwnClouds[i].FQDN() < org.OwnClouds[j].FQDN()
	})

	for index := range org.OwnClouds {
		ocl := &org.OwnClouds[index]
		if _, _, err := baseline.FindRelease("owncloud", ocl.Version); err != nil {
			return err
		}

		srv, _, err := org.FindServer(ocl.ServerFQDN)
		if err != nil {
			return fmt.Errorf("load ownCloud %q: %w", ocl.FQDN(), err)
		}
		ocl.Server = srv
		ocl.Layout = org.Layout
		ocl.Organization = org
		srv.AppDocks = append(srv.AppDocks, &ocl.AppDock)
	}

	return nil
}

// FindOwnCloud finds an ownCloud instance by FQDN.
func (org *Organization) FindOwnCloud(fqdn string) (*OwnCloud, int, error) {
	if org == nil {
		panic("missing Organization in FindOwnCloud()")
	}

	for index := range org.OwnClouds {
		ocl := &org.OwnClouds[index]
		if ocl.FQDN() == fqdn {
			return ocl, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find ownCloud %q", fqdn)
}

// CompleteOwnClouds returns all ownCloud instances matching a pattern.
func (org *Organization) CompleteOwnClouds(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteOwnClouds()")
	}

	var names []string
	for index := range org.OwnClouds {
		if fqdn := org.OwnClouds[index].FQDN(); strings.HasPrefix(fqdn, toComplete) {
			names = append(names, fqdn)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
