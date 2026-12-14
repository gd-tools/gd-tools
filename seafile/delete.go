package seafile

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteSeafileDescribe = `Remove a Seafile instance from the local organization configuration.

Provide the instance's fully qualified domain name.
An unknown instance is treated as already absent.`

// DeleteSeafileCommand provides the 'delete seafile' command.
func DeleteSeafileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile <fqdn>",
		Short: "Delete a Seafile instance",
		Long:  deleteSeafileDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteSeafileRun(args[0])
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

// deleteSeafileRun deletes an existing seafile from the repository.
func deleteSeafileRun(fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if err := resource.ValidateDomainName(&fqdn); err != nil {
		return err
	}
	sea, pos, err := org.FindSeafile(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no Seafile %q", fqdn))
		return nil
	}

	if len(sea.Grants)+len(sea.Groups)+len(sea.Users)+len(sea.Libraries) > 0 {
		return fmt.Errorf("remove the configured resources for Seafile %q first", fqdn)
	}
	if err := org.SaveSeafiles(slices.Delete(slices.Clone(org.Seafiles), pos, pos+1)); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Seafile %q has been deleted", fqdn))

	return nil
}

func DeleteUserCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:user <fqdn> <email>",
		Short:             "delete a Seafile user entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			if err := validateResourceNames(args, "Seafile user name"); err != nil {
				return err
			}
			return protocol.ValidateEmailAddress("login", &args[1])
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteUserRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeUser(org)
	}
	return cmd
}

func deleteUserRun(args []string) error {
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
	for _, group := range sea.Groups {
		if slices.Contains(group.Members, login) {
			return fmt.Errorf("remove the configured membership in group %q first", group.Name)
		}
	}
	updated.Users = slices.Delete(slices.Clone(sea.Users), index, index+1)
	return saveSeafileResources(org, sea, updated, "Saved Seafile user configuration for ")
}

func DeleteGroupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:group <fqdn> <name>",
		Short:             "delete a Seafile group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteGroupRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeGroup(org)
	}
	return cmd
}

func deleteGroupRun(args []string) error {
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
	for _, grant := range sea.Grants {
		if grant.Group == name {
			return fmt.Errorf("remove the configured grants for Seafile group %q first", name)
		}
	}
	updated.Groups = slices.Delete(slices.Clone(sea.Groups), index, index+1)
	return saveSeafileResources(org, sea, updated, "Saved Seafile group configuration for ")
}

func DeleteLibraryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:library <fqdn> <name>",
		Short:             "delete a Seafile library entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile library name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteLibraryRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeLibrary(org)
	}
	return cmd
}

func deleteLibraryRun(args []string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if err := checkLibraryGrants(sea, name); err != nil {
		return err
	}
	index := slices.Index(sea.Libraries, name)
	if index < 0 {
		return fmt.Errorf("could not find Seafile library %q in the local configuration", name)
	}
	updated := *sea
	updated.Libraries = slices.Delete(slices.Clone(sea.Libraries), index, index+1)
	slices.Sort(updated.Libraries)
	return saveSeafileResources(org, sea, updated, "Saved Seafile library configuration for ")
}

func DeleteGrantCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:grant <fqdn> <library> <group>",
		Short:             "delete a Seafile grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile grant name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteGrantRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeGrant(org)
	}
	return cmd
}

func deleteGrantRun(args []string) error {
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
	updated.Grants = slices.Delete(slices.Clone(sea.Grants), index, index+1)
	return saveSeafileResources(org, sea, updated, "Saved Seafile grant configuration for ")
}
