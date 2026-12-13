package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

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

Use 'gdt create', 'gdt show', 'gdt update' and 'gdt delete' to manage local
resources.
Use 'gdt show server <fqdn>' to select a deployment server. App commands identify
the instance by FQDN.`

// NewRootCommand assembles the local resource commands and deployment commands for gdt.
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

	// Initialize the User Interface.
	ui.AddUserInterfaceFlags(rootCmd)

	// Initialize shell completion.
	rootCmd.CompletionOptions.DisableDefaultCmd = false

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
	load := resource.TryLoadOrganization
	var dry bool
	for _, arg := range args {
		if arg == "--"+ui.FlagDry || strings.HasPrefix(arg, "--"+ui.FlagDry+"=") {
			var err error
			dry, err = parseDryRun(lyt, args)
			if err != nil {
				return err
			}
			break
		}
	}
	if dry || isRestrictedDomainCommand(lyt, args) || isDomainOverview(lyt, args) || isNextcloudResourceShow(lyt, args) || isSeafileCommand(lyt, args) {
		load = resource.TryLoadOrganizationReadOnly
	}

	org, err := load(lyt)
	if err != nil {
		return err
	}
	resource.SetCurrentOrganization(org)

	cmd := NewRootCommand(lyt)
	cmd.SetArgs(args)
	return cmd.Execute()
}

// The domain overview must not persist a fallback server selection on startup.
func isDomainOverview(lyt *layout.Layout, args []string) bool {
	if !slices.Contains(args, "show") || !slices.Contains(args, "domain") {
		return false
	}
	cmd, remaining, err := NewRootCommand(lyt).Find(args)
	return err == nil && cmd.Name() == "domain" && cmd.Parent().Name() == "show" &&
		cmd.ParseFlags(remaining) == nil && cmd.Flags().NArg() == 0
}

// parseDryRun uses Cobra's flag parsing before the organization is loaded.
func parseDryRun(lyt *layout.Layout, args []string) (bool, error) {
	root := NewRootCommand(lyt)
	cmd, remaining, err := root.Find(args)
	if err != nil {
		return false, err
	}
	if err := cmd.ParseFlags(remaining); err != nil {
		return false, err
	}
	dry, err := cmd.Flags().GetBool(ui.FlagDry)
	if err != nil || !dry {
		return dry, err
	}
	for parent := cmd; parent != root; parent = parent.Parent() {
		if parent.Parent() == root && parent.Name() == "deploy" {
			return true, nil
		}
	}
	return false, fmt.Errorf("--dry is only supported by deploy commands")
}

// A resource overview reads the workspace without updating server selection or defaults.
func isNextcloudResourceShow(lyt *layout.Layout, args []string) bool {
	if !slices.Contains(args, "show") {
		return false
	}
	cmd, _, err := NewRootCommand(lyt).Find(args)
	return err == nil && cmd.Parent() != nil && cmd.Parent().Name() == "show" &&
		strings.HasPrefix(cmd.Name(), "nextcloud:")
}

func isRestrictedDomainCommand(lyt *layout.Layout, args []string) bool {
	if !slices.Contains(args, "restricted-domain") {
		return false
	}
	if args[0] == "__complete" || args[0] == "__completeNoDesc" {
		args = args[1:]
	}
	cmd, _, err := NewRootCommand(lyt).Find(args)
	return err == nil && cmd.Name() == "restricted-domain"
}

// Seafile commands save only explicit changes to the admin JSON.
func isSeafileCommand(lyt *layout.Layout, args []string) bool {
	if !slices.ContainsFunc(args, func(arg string) bool {
		return arg == "seafile" || strings.HasPrefix(arg, "seafile:")
	}) {
		return false
	}
	if len(args) > 0 && (args[0] == "__complete" || args[0] == "__completeNoDesc") {
		args = args[1:]
	}
	cmd, _, err := NewRootCommand(lyt).Find(args)
	return err == nil && (cmd.Name() == "seafile" || strings.HasPrefix(cmd.Name(), "seafile:"))
}
