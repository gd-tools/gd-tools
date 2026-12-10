package nextcloud

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showNextcloudDescribe = `Show Nextcloud instances in the current organization.

Without an argument, list the instances and their hosting servers.
Provide an instance FQDN to show its configuration, apps, users, groups,
folders and grants. This also selects its hosting server.`

func ShowNextcloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud [fqdn]",
		Short: "Show an existing Nextcloud instance",
		Long:  showNextcloudDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showNextcloudRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func showNextcloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		for _, nxt := range org.Nextclouds {
			ui.Printf("Nextcloud: %s (%s)\n", nxt.FQDN(), nxt.ServerFQDN)
		}

		return nil
	}

	nxt, _, err := org.FindNextcloud(args[0])
	if err != nil {
		return err
	}
	if err := org.SaveCurrentServer(nxt.ServerFQDN); err != nil {
		return err
	}

	ui.Printf("FQDN:          %s\n", nxt.FQDN())
	ui.Printf("Server:        %s\n", nxt.ServerFQDN)
	ui.Printf("Initial admin password: %s\n", ui.Hide(nxt.AdminPassword))
	ui.Printf("Version:       %s\n", nxt.Version)
	if nxt.SubDir != "" {
		ui.Printf("Subdirectory:  %s\n", nxt.SubDir)
	}
	ui.Printf("Admin:         %s\n", nxt.Admin)
	ui.Printf("Password:      %s\n", ui.Hide(nxt.Password))
	ui.Printf("Instance ID:   %s\n", ui.Hide(nxt.Instance))
	ui.Printf("Password salt: %s\n", ui.Hide(nxt.Salt))
	ui.Printf("Secret:        %s\n", ui.Hide(nxt.Secret))

	for _, app := range nxt.Apps {
		ui.Printf("App:           %s\n", app)
	}

	for _, folder := range nxt.Folders {
		ui.Printf("Folder:        %s\n", folder)
	}

	return nil
}

func ShowUserCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:user <fqdn> [name]",
		Short:             "show a Nextcloud user entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud user name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showUserRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func showUserRun(args []string) error {
	_, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, user := range nxt.Users {
			ui.Println(user.Login)
		}
		return nil
	}
	login := args[1]
	index := userIndex(nxt, login)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud user %q in the local configuration", login)
	}
	user := nxt.Users[index]
	ui.Printf("Login: %s\nDisplay name: %s\nEmail: %s\nInitial password: %s\n", user.Login, user.DisplayName, user.Email, ui.Hide(user.InitialPassword))
	return nil
}

func ShowGroupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:group <fqdn> [name]",
		Short:             "show a Nextcloud group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showGroupRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func showGroupRun(args []string) error {
	_, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, group := range nxt.Groups {
			ui.Println(group.Name)
		}
		return nil
	}
	name := args[1]
	index := groupIndex(nxt, name)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud group %q in the local configuration", name)
	}
	ui.Printf("Group: %s\nMembers: %s\n", name, strings.Join(nxt.Groups[index].Members, ", "))
	return nil
}

func ShowAppCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:app <fqdn> [name]",
		Short:             "show a Nextcloud app entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud app ID")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showAppRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func showAppRun(args []string) error {
	_, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, name := range nxt.Apps {
			ui.Println(name)
		}
		return nil
	}
	name := args[1]
	index := slices.Index(nxt.Apps, name)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud app %q in the local configuration", name)
	}
	ui.Println(name)
	return nil
}

func ShowFolderCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:folder <fqdn> [name]",
		Short:             "show a Nextcloud folder entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud folder name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showFolderRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func showFolderRun(args []string) error {
	_, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, name := range nxt.Folders {
			ui.Println(name)
		}
		return nil
	}
	name := args[1]
	index := slices.Index(nxt.Folders, name)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud folder %q in the local configuration", name)
	}
	ui.Println(name)
	return nil
}

func ShowGrantCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:grant <fqdn> [<folder> <group>]",
		Short:             "show a Nextcloud grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 3)(cmd, args); err != nil {
				return err
			}
			if len(args) == 2 {
				return fmt.Errorf("specify both folder and group")
			}
			return validateResourceNames(args, "Nextcloud grant name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showGrantRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func showGrantRun(args []string) error {
	_, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, grant := range nxt.Grants {
			ui.Printf("%s -> %s\n", grant.Group, grant.Folder)
		}
		return nil
	}
	folder, group := args[1], args[2]
	index := grantIndex(nxt, folder, group)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud grant %q in the local configuration", group+" -> "+folder)
	}
	grant := nxt.Grants[index]
	ui.Printf("%s -> %s (read, write=%t, share=%t, delete=%t)\n", group, folder, grant.Write, grant.Share, grant.Delete)
	return nil
}
