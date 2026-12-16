package main

import (
	"fmt"
	"os"

	"github.com/gd-tools/gd-tools/deploy"
	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/login"
	"github.com/gd-tools/gd-tools/password"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const rootDescribe = `Manage Ubuntu servers and applications from an organization configuration.

Use 'gdt create', 'gdt show', 'gdt update' and 'gdt delete' to manage local resources.
Use 'gdt show server <fqdn>' to select a deployment server.
App commands identify the instance by FQDN.`

func NewRootCommand(lyt *layout.Layout) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:     "gdt",
		Version: fmt.Sprintf("%s (%s)", foundation.Version, foundation.Date),
		Short:   "gdt helps managing Ubuntu servers",
		Long:    rootDescribe,

		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return ui.Configure(cmd)
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = true

	ui.AddUserInterfaceFlags(rootCmd)

	rootCmd.AddCommand(
		createCommand(lyt),
		showCommand(lyt),
		updateCommand(lyt),
		deleteCommand(lyt),

		deploy.DeployCommand(lyt),
		login.LoginCommand(lyt),
		password.PasswordCommand(lyt),
	)

	return rootCmd
}

func main() {
	if err := run(); err != nil {
		ui.Error(err)
		os.Exit(1)
	}
}

func run() error {
	lyt := layout.Prod()

	workspace, err := lockWorkspace()
	if err != nil {
		return err
	}
	defer workspace.Close()

	return execute(lyt, os.Args[1:])
}

func execute(lyt *layout.Layout, args []string) error {
	org, err := resource.TryLoadOrganization(lyt)
	if err != nil {
		return err
	}
	resource.SetCurrentOrganization(org)

	cmd := NewRootCommand(lyt)
	cmd.SetArgs(args)

	return cmd.Execute()
}
