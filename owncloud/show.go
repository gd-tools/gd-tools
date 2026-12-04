package owncloud

import (
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showOwnCloudDescribe = `Show an existing ownCloud instance.

Without an argument, list the instances and their hosting servers.
Provide an instance FQDN to show its configuration, spaces and grants.`

func ShowOwnCloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "owncloud [fqdn]",
		Short: "Show an existing ownCloud instance",
		Long:  showOwnCloudDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showOwnCloudRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteOwnClouds
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func showOwnCloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		for _, ocl := range org.OwnClouds {
			ui.Printf("ownCloud: %s (%s)\n", ocl.FQDN(), ocl.ServerFQDN)
		}

		return nil
	}

	ocl, _, err := org.FindOwnCloud(args[0])
	if err != nil {
		return err
	}
	if err := org.SaveCurrentServer(ocl.ServerFQDN); err != nil {
		return err
	}

	ui.Printf("FQDN:          %s\n", ocl.FQDN())
	ui.Printf("Server:        %s\n", ocl.ServerFQDN)
	ui.Printf("Version:       %s\n", ocl.Version)
	ui.Printf("Admin:         %s\n", ocl.Admin)
	ui.Printf("Provider:      %s\n", ocl.Provider)

	for _, space := range ocl.Spaces {
		ui.Printf("Space:         %s\n", space)
	}
	for _, grant := range ocl.Grants {
		ui.Printf("Grant:         %s -> %s (%s)\n", grant.Group, grant.Space, grant.Role)
	}

	return nil
}
