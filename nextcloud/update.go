package nextcloud

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/protocol"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateNextcloudDescribe = `Update the configuration of a Nextcloud instance.

Provide the instance FQDN and the flags to update.
The command saves the changes in the organization configuration.`

func UpdateNextcloudCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Update a Nextcloud instance",
		Long:  updateNextcloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateNextcloudRun(cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	Language.StringAdd(cmd, "")
	Region.StringAdd(cmd, "")
	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}

	return cmd
}

func updateNextcloudRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	nxt, _, err := org.FindNextcloud(fqdn)
	if err != nil {
		return err
	}

	updated := *nxt
	var updateErr error
	changed := false
	ui.Reset()

	Language.StringUpdate(cmd, &updated.Language, &changed, &updateErr)
	Region.StringUpdate(cmd, &updated.Region, &changed, &updateErr)
	Provider.StringUpdate(cmd, &updated.Provider, &changed, &updateErr)
	if updateErr != nil {
		return updateErr
	}

	if !changed {
		if err := org.SaveCurrentServer(nxt.ServerFQDN); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("Nextcloud %q is not changed", nxt.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating Nextcloud %q", nxt.FQDN()))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	*nxt = updated
	if err := org.SaveOrganizationForServer(nxt.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Nextcloud %q has been updated", nxt.FQDN()))
	return nil
}

func UpdateUserCommand() *cobra.Command {
	var displayName string
	var email string
	var initialPassword string
	cmd := &cobra.Command{
		Use:               "nextcloud:user <fqdn> <name>",
		Short:             "update a Nextcloud user entry in the local configuration",
		Long:              resourceDescription + "\nOmit --password to keep the stored initial password. Deployment uses it only when creating the account.",
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud user name")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateUserRun(cmd, args, displayName, email, initialPassword)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	cmd.Flags().StringVar(&displayName, "display-name", "", "initial display name")
	cmd.Flags().StringVar(&email, "email", "", "initial email address")
	cmd.Flags().StringVar(&initialPassword, "password", "", "replace the initial password (empty generates a three-word passphrase)")
	return cmd
}

func updateUserRun(cmd *cobra.Command, args []string, displayName, email, initialPassword string) error {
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
	user := nxt.Users[index]
	if cmd.Flags().Changed("display-name") {
		user.DisplayName = strings.TrimSpace(displayName)
	}
	if cmd.Flags().Changed("email") {
		address, err := normalizeUserEmail(email)
		if err != nil {
			return err
		}
		user.Email = address
	}
	if cmd.Flags().Changed("password") {
		if initialPassword == "" {
			initialPassword = protocol.CreatePassphrase(3)
		}
		user.InitialPassword = initialPassword
	}
	updated.Users = slices.Clone(nxt.Users)
	updated.Users[index] = user
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud user configuration for ")
}

func UpdateGroupCommand() *cobra.Command {
	var addUser string
	var removeUser string
	cmd := &cobra.Command{
		Use:               "nextcloud:group <fqdn> <name>",
		Short:             "update a Nextcloud group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return updateGroupRun(args, addUser, removeUser)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	cmd.Flags().StringVar(&addUser, "add-user", "", "add a configured user to the desired membership")
	cmd.Flags().StringVar(&removeUser, "remove-user", "", "remove a user from the desired membership")
	cmd.MarkFlagsMutuallyExclusive("add-user", "remove-user")
	return cmd
}

func updateGroupRun(args []string, addUser, removeUser string) error {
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
	group := nxt.Groups[index]
	switch {
	case strings.TrimSpace(addUser) != "":
		login := strings.TrimSpace(addUser)
		if login != nxt.Admin && userIndex(nxt, login) < 0 {
			return fmt.Errorf("could not find Nextcloud user %q in the local configuration", login)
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
	updated.Groups = slices.Clone(nxt.Groups)
	updated.Groups[index] = group
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud group configuration for ")
}

func UpdateAppCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:app <fqdn> <name> <new-name>",
		Short:             "update a Nextcloud app entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud app ID")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return updateAppRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func updateAppRun(args []string) error {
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
	newName := args[2]
	if name != newName {
		if slices.Contains(nxt.Apps, newName) {
			return fmt.Errorf("Nextcloud app %q already exists", newName)
		}
		updated.Apps = slices.Clone(nxt.Apps)
		updated.Apps[index] = newName
		slices.Sort(updated.Apps)
	}
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud app configuration for ")
}

func UpdateFolderCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:folder <fqdn> <name> <new-name>",
		Short:             "update a Nextcloud folder entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud folder name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return updateFolderRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func updateFolderRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if name != args[2] {
		if err := checkFolderGrants(nxt, name); err != nil {
			return err
		}
	}
	index := slices.Index(nxt.Folders, name)
	if index < 0 {
		return fmt.Errorf("could not find Nextcloud folder %q in the local configuration", name)
	}
	updated := *nxt
	newName := args[2]
	if name != newName {
		if slices.Contains(nxt.Folders, newName) {
			return fmt.Errorf("Nextcloud folder %q already exists", newName)
		}
		updated.Folders = slices.Clone(nxt.Folders)
		updated.Folders[index] = newName
		slices.Sort(updated.Folders)
	}
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud folder configuration for ")
}

func UpdateGrantCommand() *cobra.Command {
	var write bool
	var share bool
	var deleteFiles bool
	cmd := &cobra.Command{
		Use:               "nextcloud:grant <fqdn> <folder> <group>",
		Short:             "update a Nextcloud grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud grant name")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateGrantRun(cmd, args, write, share, deleteFiles)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	cmd.Flags().BoolVar(&write, "write", false, "allow writing on first grant")
	cmd.Flags().BoolVar(&share, "share", false, "allow sharing on first grant")
	cmd.Flags().BoolVar(&deleteFiles, "allow-delete", false, "allow deleting files on first grant")
	return cmd
}

func updateGrantRun(cmd *cobra.Command, args []string, write, share, deleteFiles bool) error {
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
	grant := nxt.Grants[index]
	if cmd.Flags().Changed("write") {
		grant.Write = write
	}
	if cmd.Flags().Changed("share") {
		grant.Share = share
	}
	if cmd.Flags().Changed("allow-delete") {
		grant.Delete = deleteFiles
	}
	updated.Grants = slices.Clone(nxt.Grants)
	updated.Grants[index] = grant
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud grant configuration for ")
}
