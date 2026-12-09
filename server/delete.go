package server

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteServerDescribe = `Remove a deployment target from the local organization configuration.

An unknown server is treated as already absent.
The mail server and servers that still host applications or redirects are protected.
Clean up any deployed resources separately.`

func DeleteServerCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server <fqdn>",
		Short: "Delete a deployment target",
		Long:  deleteServerDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteServerRun(args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteServers
	}
	return cmd
}

func deleteServerRun(name string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	if err := resource.ValidateDomainName(&name); err != nil {
		return err
	}
	_, pos, err := org.FindServer(name)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no server %q", name))
		return nil
	}

	if name == org.MailFQDN() {
		return fmt.Errorf("cannot delete the organization's mail server %q", name)
	}
	for _, instance := range org.Nextclouds {
		if instance.ServerFQDN == name {
			return fmt.Errorf("cannot delete server %q: still hosts %q", name, instance.FQDN())
		}
	}
	for _, instance := range org.Seafiles {
		if instance.ServerFQDN == name {
			return fmt.Errorf("cannot delete server %q: still hosts %q", name, instance.FQDN())
		}
	}
	for _, instance := range org.OwnClouds {
		if instance.ServerFQDN == name {
			return fmt.Errorf("cannot delete server %q: still hosts %q", name, instance.FQDN())
		}
	}
	for _, instance := range org.WordPresses {
		if instance.ServerFQDN == name {
			return fmt.Errorf("cannot delete server %q: still hosts %q", name, instance.FQDN())
		}
	}
	for _, instance := range org.Redirects {
		if instance.ServerFQDN == name {
			return fmt.Errorf("cannot delete server %q: still hosts %q", name, instance.FQDN())
		}
	}

	org.Servers = slices.Delete(org.Servers, pos, pos+1)
	selected := org.CurrentServer
	if selected == name {
		selected = ""
	}
	if err := org.SaveOrganizationForServer(selected); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("server %q has been deleted", name))
	return nil
}
