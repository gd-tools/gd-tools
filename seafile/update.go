package seafile

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/protocol"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateSeafileDescribe = `Update the configuration of a Seafile instance.

Provide the instance FQDN and the flags to update.
The command saves the changes in the organization configuration.`

func UpdateSeafileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile <fqdn>",
		Short: "Update a Seafile instance",
		Long:  updateSeafileDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateSeafileRun(cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	languageFlag.StringAdd(cmd, "")
	regionFlag.StringAdd(cmd, "")
	providerFlag.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	}

	return cmd
}

func updateSeafileRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	sea, _, err := org.FindSeafile(fqdn)
	if err != nil {
		return err
	}

	updated := *sea
	var updateErr error
	changed := false
	ui.Reset()

	languageFlag.StringUpdate(cmd, &updated.Language, &changed, &updateErr)
	regionFlag.StringUpdate(cmd, &updated.Region, &changed, &updateErr)
	providerFlag.StringUpdate(cmd, &updated.Provider, &changed, &updateErr)
	if updateErr != nil {
		return updateErr
	}

	if !changed {
		ui.Verified(fmt.Sprintf("Seafile %q is not changed", sea.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating Seafile %q", sea.FQDN()))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	previous := *sea
	*sea = updated
	if err := org.SaveOrganization(); err != nil {
		*sea = previous
		return err
	}
	ui.Verified(fmt.Sprintf("Seafile %q has been updated", sea.FQDN()))
	return nil
}

func UpdateUserCommand() *cobra.Command {
	var displayName string
	var initialPassword string
	cmd := &cobra.Command{
		Use:               "seafile:user <fqdn> <email>",
		Short:             "update a Seafile user entry in the local configuration",
		Long:              resourceDescription + "\nOmit --password to keep the stored initial password. Deployment uses it only when creating the account.",
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			if err := validateResourceNames(args, "Seafile user name"); err != nil {
				return err
			}
			return resource.ValidateEmailAddress("login", &args[1])
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateUserRun(cmd, args, displayName, initialPassword)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeUser(org)
	}
	cmd.Flags().StringVar(&displayName, "display-name", "", "initial display name")
	cmd.Flags().StringVar(&initialPassword, "password", "", "replace the initial password (empty generates a three-word passphrase)")
	return cmd
}

func updateUserRun(cmd *cobra.Command, args []string, displayName, initialPassword string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	login := args[1]
	index := userIndex(sea, login)
	if index < 0 {
		return fmt.Errorf("could not find Seafile user %q in the local configuration", login)
	}
	updated := *sea
	user := sea.Users[index]
	if cmd.Flags().Changed("display-name") {
		user.DisplayName = strings.TrimSpace(displayName)
	}
	if cmd.Flags().Changed("password") {
		if initialPassword == "" {
			initialPassword = protocol.CreatePassphrase(3)
		}
		user.InitialPassword = initialPassword
	}
	updated.Users = slices.Clone(sea.Users)
	updated.Users[index] = user
	return saveSeafileResources(org, sea, updated, "Saved Seafile user configuration for ")
}

func UpdateGroupCommand() *cobra.Command {
	var addUser string
	var removeUser string
	cmd := &cobra.Command{
		Use:               "seafile:group <fqdn> <name>",
		Short:             "update a Seafile group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return updateGroupRun(args, addUser, removeUser)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeGroup(org)
	}
	cmd.Flags().StringVar(&addUser, "add-user", "", "add a configured user to the desired membership")
	cmd.Flags().StringVar(&removeUser, "remove-user", "", "remove a user from the desired membership")
	cmd.MarkFlagsMutuallyExclusive("add-user", "remove-user")
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.RegisterFlagCompletionFunc("add-user", completeAvailableMembers(org))
		cmd.RegisterFlagCompletionFunc("remove-user", completeCurrentMembers(org))
	}
	return cmd
}

func updateGroupRun(args []string, addUser, removeUser string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	index := groupIndex(sea, name)
	if index < 0 {
		return fmt.Errorf("could not find Seafile group %q in the local configuration", name)
	}
	updated := *sea
	group := sea.Groups[index]
	switch {
	case strings.TrimSpace(addUser) != "":
		login := strings.TrimSpace(addUser)
		if login != sea.Admin && userIndex(sea, login) < 0 {
			return fmt.Errorf("could not find Seafile user %q in the local configuration", login)
		}
		if !slices.Contains(group.Members, login) {
			group.Members = append(slices.Clone(group.Members), login)
			slices.Sort(group.Members)
		}
	case strings.TrimSpace(removeUser) != "":
		login := strings.TrimSpace(removeUser)
		group.Members = slices.DeleteFunc(slices.Clone(group.Members), func(member string) bool { return member == login })
	default:
		return fmt.Errorf("specify --add-user or --remove-user")
	}
	updated.Groups = slices.Clone(sea.Groups)
	updated.Groups[index] = group
	return saveSeafileResources(org, sea, updated, "Saved Seafile group configuration for ")
}

func UpdateLibraryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:library <fqdn> <name> <new-name>",
		Short:             "update a Seafile library entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile library name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return updateLibraryRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeLibrary(org)
	}
	return cmd
}

func updateLibraryRun(args []string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if name != args[2] {
		if err := checkLibraryGrants(sea, name); err != nil {
			return err
		}
	}
	index := slices.Index(sea.Libraries, name)
	if index < 0 {
		return fmt.Errorf("could not find Seafile library %q in the local configuration", name)
	}
	updated := *sea
	newName := args[2]
	if name != newName {
		if slices.Contains(sea.Libraries, newName) {
			return fmt.Errorf("Seafile library %q already exists", newName)
		}
		updated.Libraries = slices.Clone(sea.Libraries)
		updated.Libraries[index] = newName
		slices.Sort(updated.Libraries)
	}
	return saveSeafileResources(org, sea, updated, "Saved Seafile library configuration for ")
}

func UpdateGrantCommand() *cobra.Command {
	var permissionFlag string
	cmd := &cobra.Command{
		Use:               "seafile:grant <fqdn> <library> <group>",
		Short:             "update a Seafile grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile grant name")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateGrantRun(cmd, args, permissionFlag)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeGrant(org)
	}
	cmd.Flags().StringVar(&permissionFlag, "permission", string(resource.SeafileRead), "library permission (r or rw)")
	cmd.RegisterFlagCompletionFunc("permission", cobra.FixedCompletions([]string{string(resource.SeafileRead), string(resource.SeafileReadWrite)}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func updateGrantRun(cmd *cobra.Command, args []string, permissionFlag string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	library, group := args[1], args[2]
	index := grantIndex(sea, library, group)
	if index < 0 {
		return fmt.Errorf("could not find Seafile grant %q in the local configuration", group+" -> "+library)
	}
	updated := *sea
	grant := sea.Grants[index]
	if cmd.Flags().Changed("permission") {
		permission := resource.SeafilePermission(permissionFlag)
		if permission != resource.SeafileRead && permission != resource.SeafileReadWrite {
			return fmt.Errorf("invalid Seafile permission %q, expected r or rw", permission)
		}
		grant.Permission = permission
	}
	updated.Grants = slices.Clone(sea.Grants)
	updated.Grants[index] = grant
	return saveSeafileResources(org, sea, updated, "Saved Seafile grant configuration for ")
}
