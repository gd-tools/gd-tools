package wordpress

import (
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showWordPressDescribe = `Show an existing WordPress instance.

Without an argument, list the WordPress instances in the organization.`

func ShowWordPressCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wordpress [fqdn]",
		Short: "Show an existing WordPress instance",
		Long:  showWordPressDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showWordPressRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteWordPresses
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func showWordPressRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		for _, wpr := range org.WordPresses {
			ui.Printf("WordPress: %s (%s)\n", wpr.FQDN(), wpr.ServerFQDN)
		}

		return nil
	}

	wpr, _, err := org.FindWordPress(args[0])
	if err != nil {
		return err
	}
	if err := org.SaveCurrentServer(wpr.ServerFQDN); err != nil {
		return err
	}

	ui.Printf("FQDN:          %s\n", wpr.FQDN())
	ui.Printf("Server:        %s\n", wpr.ServerFQDN)
	ui.Printf("Version:       %s\n", wpr.Version)
	ui.Printf("Admin:         %s\n", wpr.Admin)
	ui.Printf("Language:      %s\n", wpr.Language)
	ui.Printf("Region:        %s\n", wpr.Region)
	ui.Printf("DNS provider:  %s\n", wpr.Provider)

	return nil
}
