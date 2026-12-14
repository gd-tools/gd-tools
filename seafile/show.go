package seafile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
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

func ShowUserCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:user <fqdn> [email]",
		Short:             "show a Seafile user entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
				return err
			}
			if err := validateResourceNames(args, "Seafile user name"); err != nil {
				return err
			}
			if len(args) == 1 {
				return nil
			}
			return protocol.ValidateEmailAddress("login", &args[1])
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showUserRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeUser(org)
	}
	return cmd
}

func showUserRun(args []string) error {
	_, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, user := range sea.Users {
			ui.Println(user.Login)
		}
		return nil
	}
	login := args[1]
	index := userIndex(sea, login)
	if index < 0 {
		return fmt.Errorf("could not find Seafile user %q in the local configuration", login)
	}
	user := sea.Users[index]
	ui.Printf("Login: %s\nDisplay name: %s\nInitial password: %s\n", user.Login, user.DisplayName, ui.Hide(user.InitialPassword))
	return nil
}

func ShowGroupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:group <fqdn> [name]",
		Short:             "show a Seafile group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showGroupRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeGroup(org)
	}
	return cmd
}

func showGroupRun(args []string) error {
	_, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, group := range sea.Groups {
			ui.Println(group.Name)
		}
		return nil
	}
	name := args[1]
	index := groupIndex(sea, name)
	if index < 0 {
		return fmt.Errorf("could not find Seafile group %q in the local configuration", name)
	}
	ui.Printf("Group: %s\nMembers: %s\n", name, strings.Join(sea.Groups[index].Members, ", "))
	return nil
}

func ShowLibraryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:library <fqdn> [name]",
		Short:             "show a Seafile library entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile library name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showLibraryRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeLibrary(org)
	}
	return cmd
}

func showLibraryRun(args []string) error {
	_, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, name := range sea.Libraries {
			ui.Println(name)
		}
		return nil
	}
	name := args[1]
	index := slices.Index(sea.Libraries, name)
	if index < 0 {
		return fmt.Errorf("could not find Seafile library %q in the local configuration", name)
	}
	ui.Println(name)
	return nil
}

func ShowGrantCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:grant <fqdn> [<library> <group>]",
		Short:             "show a Seafile grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(1, 3)(cmd, args); err != nil {
				return err
			}
			if len(args) == 2 {
				return fmt.Errorf("specify both library and group")
			}
			return validateResourceNames(args, "Seafile grant name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return showGrantRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeGrant(org)
	}
	return cmd
}

func showGrantRun(args []string) error {
	_, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	if len(args) == 1 {
		for _, grant := range sea.Grants {
			ui.Printf("%s -> %s\n", grant.Group, grant.Library)
		}
		return nil
	}
	library, group := args[1], args[2]
	index := grantIndex(sea, library, group)
	if index < 0 {
		return fmt.Errorf("could not find Seafile grant %q in the local configuration", group+" -> "+library)
	}
	grant := sea.Grants[index]
	ui.Printf("%s -> %s (%s)\n", group, library, grant.Permission)
	return nil
}
