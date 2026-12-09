package seafile

import (
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showSeafileDescribe = `Show Seafile instances in the current organization.

Without an argument, list the instances and their hosting servers.
Provide an instance FQDN to show its configuration and libraries.`

func ShowSeafileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile [fqdn]",
		Short: "Show an existing Seafile instance",
		Long:  showSeafileDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showSeafileRun(cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func showSeafileRun(cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		for _, sea := range org.Seafiles {
			ui.Printf("Seafile: %s (%s)\n", sea.FQDN(), sea.ServerFQDN)
		}

		return nil
	}

	sea, _, err := org.FindSeafile(args[0])
	if err != nil {
		return err
	}

	ui.Printf("FQDN:          %s\n", sea.FQDN())
	ui.Printf("Server:        %s\n", sea.ServerFQDN)
	ui.Printf("Initial admin password: %s\n", ui.Hide(sea.AdminPassword))
	ui.Printf("Version:       %s\n", sea.Version)
	ui.Printf("Admin and library owner: %s\n", sea.Admin)
	ui.Printf("Language:      %s\n", sea.Language)
	ui.Printf("Region:        %s\n", sea.Region)
	ui.Printf("DNS provider:  %s\n", ui.Dash(sea.Provider))
	ui.Printf("Port:          %d\n", sea.Port)
	for _, library := range sea.Libraries {
		ui.Printf("Library:       %s\n", library)
	}

	return nil
}
