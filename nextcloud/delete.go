package nextcloud

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteNextcloudDescribe = `Remove a Nextcloud instance from the organization

Provide the instance's fully qualified domain name.
An unknown instance is treated as already absent.
Remove deployed files and DNS records manually where applicable.`

// DeleteNextcloudCommand provides the 'delete nextcloud' command.
func DeleteNextcloudCommand(_ *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Delete a nextcloud instance",
		Long:  deleteNextcloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteNextcloudRun(cmd, args[0])
		},
		ValidArgsFunction: org.CompleteNextclouds,
	}

	return cmd
}

// deleteNextcloudRun deletes an existing nextcloud from the repository.
func deleteNextcloudRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	nxt, pos, err := org.FindNextcloud(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no Nextcloud %q", fqdn))
		return nil
	}

	org.CurrentFQDN = nxt.ServerFQDN
	org.Nextclouds = slices.Delete(org.Nextclouds, pos, pos+1)

	if err := org.SaveOrganization(); err != nil {
		return err
	}

	msg := fmt.Sprintf("Nextcloud %q has been deleted from %s", fqdn, org.CurrentFQDN)
	ui.Verified(msg)

	return nil
}

func DeleteUserCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:user <fqdn> <name>",
		Short:             "delete a Nextcloud user entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud user name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteUserRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func deleteUserRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	login := args[1]
	index := userIndex(nxt, login)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud user %q in the local configuration", login)
	}
	updated := *nxt
	for _, group := range nxt.Groups {
		if slices.Contains(group.Members, login) {
			return fmt.Errorf("remove the configured membership in group %q first", group.Name)
		}
	}
	updated.Users = slices.Delete(slices.Clone(nxt.Users), index, index+1)
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud user configuration for ")
}

func DeleteGroupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:group <fqdn> <name>",
		Short:             "delete a Nextcloud group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteGroupRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func deleteGroupRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	index := groupIndex(nxt, name)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud group %q in the local configuration", name)
	}
	updated := *nxt
	for _, grant := range nxt.Grants {
		if grant.Group == name {
			return fmt.Errorf("remove the configured grants for Nextcloud group %q first", name)
		}
	}
	updated.Groups = slices.Delete(slices.Clone(nxt.Groups), index, index+1)
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud group configuration for ")
}

func DeleteAppCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:app <fqdn> <name>",
		Short:             "delete a Nextcloud app entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud app ID")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteAppRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func deleteAppRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	index := slices.Index(nxt.Apps, name)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud app %q in the local configuration", name)
	}
	updated := *nxt
	updated.Apps = slices.Delete(slices.Clone(nxt.Apps), index, index+1)
	slices.Sort(updated.Apps)
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud app configuration for ")
}

func DeleteFolderCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:folder <fqdn> <name>",
		Short:             "delete a Nextcloud folder entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud folder name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteFolderRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func deleteFolderRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if err := checkFolderGrants(nxt, name); err != nil {
		return err
	}
	index := slices.Index(nxt.Folders, name)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud folder %q in the local configuration", name)
	}
	updated := *nxt
	updated.Folders = slices.Delete(slices.Clone(nxt.Folders), index, index+1)
	slices.Sort(updated.Folders)
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud folder configuration for ")
}

func DeleteGrantCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:grant <fqdn> <folder> <group>",
		Short:             "delete a Nextcloud grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud grant name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteGrantRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func deleteGrantRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	folder, group := args[1], args[2]
	index := grantIndex(nxt, folder, group)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud grant %q in the local configuration", group+" -> "+folder)
	}
	updated := *nxt
	updated.Grants = slices.Delete(slices.Clone(nxt.Grants), index, index+1)
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud grant configuration for ")
}
