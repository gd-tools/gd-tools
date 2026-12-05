package nextcloud

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

type resourceOptions struct {
	displayName, email        string
	addUser, removeUser       string
	newPassword               bool
	write, share, deleteFiles bool
}

// ResourceCommand reads or updates one instance's desired Nextcloud resources.
func ResourceCommand(verb, kind string) *cobra.Command {
	use := "nextcloud:" + kind + " <fqdn> <name>"
	count := cobra.ExactArgs(2)
	if kind == "grant" {
		use = "nextcloud:grant <fqdn> <folder> <group>"
		count = cobra.ExactArgs(3)
	}
	if verb == "show" {
		use = "nextcloud:" + kind + " <fqdn> [name]"
		count = cobra.RangeArgs(1, 2)
		if kind == "grant" {
			use = "nextcloud:grant <fqdn> [<folder> <group>]"
			count = cobra.MatchAll(cobra.RangeArgs(1, 3), func(_ *cobra.Command, args []string) error {
				if len(args) == 2 {
					return fmt.Errorf("specify both folder and group")
				}
				return nil
			})
		}
	}
	if verb == "update" && (kind == "app" || kind == "folder") {
		use += " <new-name>"
		count = cobra.ExactArgs(3)
	}

	var opts resourceOptions
	cmd := &cobra.Command{
		Use:               use,
		Short:             verb + " a Nextcloud " + kind + " entry in the local configuration",
		Long:              "Manage the local configuration. Deployment adds missing resources. Removing an entry leaves the resource on the server.",
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := count(cmd, args); err != nil {
				return err
			}
			if err := resource.ValidateDomainName(&args[0]); err != nil {
				return err
			}
			for i := 1; i < len(args); i++ {
				label := "Nextcloud " + kind + " name"
				if kind == "app" {
					label = "Nextcloud app ID"
				}
				if err := resource.ValidateNotEmpty(label, &args[i]); err != nil {
					return err
				}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return nextcloudResourceRun(cmd, verb, kind, args, opts)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	flags := cmd.Flags()
	if kind == "user" && (verb == "create" || verb == "update") {
		flags.StringVar(&opts.displayName, "display-name", "", "initial display name")
		flags.StringVar(&opts.email, "email", "", "initial email address")
		if verb == "update" {
			flags.BoolVar(&opts.newPassword, "new-initial-password", false, "generate a new password for future account creation")
		}
	}
	if kind == "group" && verb == "update" {
		flags.StringVar(&opts.addUser, "add-user", "", "add a configured user to the desired membership")
		flags.StringVar(&opts.removeUser, "remove-user", "", "remove a user from the desired membership")
		cmd.MarkFlagsMutuallyExclusive("add-user", "remove-user")
	}
	if kind == "grant" && (verb == "create" || verb == "update") {
		flags.BoolVar(&opts.write, "write", false, "allow writing on first grant")
		flags.BoolVar(&opts.share, "share", false, "allow sharing on first grant")
		flags.BoolVar(&opts.deleteFiles, "allow-delete", false, "allow deleting files on first grant")
	}
	return cmd
}

func nextcloudResourceRun(cmd *cobra.Command, verb, kind string, args []string, opts resourceOptions) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	nxt, _, err := org.FindNextcloud(args[0])
	if err != nil {
		return err
	}

	updated := *nxt
	args = args[1:]
	switch kind {
	case "app":
		err = changeNextcloudName(verb, kind, args, &updated.Apps)
	case "folder":
		if verb == "delete" || verb == "update" && args[0] != args[1] {
			for _, grant := range nxt.Grants {
				if grant.Folder == args[0] {
					return fmt.Errorf("remove the configured grants for Nextcloud folder %q first", args[0])
				}
			}
		}
		err = changeNextcloudName(verb, kind, args, &updated.Folders)
	case "user":
		err = changeNextcloudUser(cmd, verb, args, opts, &updated)
	case "group":
		err = changeNextcloudGroup(verb, args, opts, &updated)
	case "grant":
		err = changeNextcloudGrant(cmd, verb, args, opts, &updated)
	}
	if err != nil || verb == "show" {
		return err
	}
	previous := *nxt
	*nxt = updated
	if err := org.SaveOrganization(); err != nil {
		*nxt = previous
		return err
	}
	ui.Verified(fmt.Sprintf("Saved Nextcloud %s configuration for %s", kind, nxt.FQDN()))
	return nil
}

func changeNextcloudName(verb, kind string, args []string, names *[]string) error {
	if verb == "show" && len(args) == 0 {
		for _, name := range *names {
			ui.Println(name)
		}
		return nil
	}
	name := args[0]
	index := slices.Index(*names, name)
	if err := checkResourceEntry(verb, kind, name, index); err != nil {
		return err
	}
	switch verb {
	case "show":
		ui.Println(name)
	case "create":
		*names = append(slices.Clone(*names), name)
	case "update":
		newName := args[1]
		if name == newName {
			return nil
		}
		if slices.Contains(*names, newName) {
			return fmt.Errorf("Nextcloud %s %q already exists", kind, newName)
		}
		*names = slices.Clone(*names)
		(*names)[index] = newName
	case "delete":
		*names = slices.Delete(slices.Clone(*names), index, index+1)
	}
	if verb != "show" {
		slices.Sort(*names)
	}
	return nil
}

func checkResourceEntry(verb, kind, name string, index int) error {
	if verb == "create" && index >= 0 {
		return fmt.Errorf("Nextcloud %s %q already exists", kind, name)
	}
	if verb != "create" && index < 0 {
		return fmt.Errorf("could not find Nextcloud %s %q in the local configuration", kind, name)
	}
	return nil
}

func changeNextcloudUser(cmd *cobra.Command, verb string, args []string, opts resourceOptions, nxt *resource.Nextcloud) error {
	if verb == "show" && len(args) == 0 {
		for _, user := range nxt.Users {
			ui.Println(user.Login)
		}
		return nil
	}
	login := args[0]
	if verb == "create" && login == nxt.Admin {
		return fmt.Errorf("Nextcloud user %q is the initial administrator", login)
	}
	index := slices.IndexFunc(nxt.Users, func(user protocol.NextcloudUser) bool { return user.Login == login })
	if err := checkResourceEntry(verb, "user", login, index); err != nil {
		return err
	}
	switch verb {
	case "show":
		user := nxt.Users[index]
		ui.Printf("Login: %s\nDisplay name: %s\nEmail: %s\nInitial password: %s\n", user.Login, user.DisplayName, user.Email, ui.Hide(user.InitialPassword))
	case "create", "update":
		email := strings.TrimSpace(opts.email)
		if email != "" {
			address := protocol.MakeAddress(email)
			if address == nil {
				return fmt.Errorf("invalid Nextcloud user email address")
			}
			email = address.Email()
		}
		user := protocol.NextcloudUser{Login: login}
		if verb == "update" {
			user = nxt.Users[index]
		}
		if cmd.Flags().Changed("display-name") {
			user.DisplayName = strings.TrimSpace(opts.displayName)
		}
		if cmd.Flags().Changed("email") {
			user.Email = email
		}
		if verb == "create" || opts.newPassword {
			user.InitialPassword = protocol.CreatePassword(24)
		}
		nxt.Users = slices.Clone(nxt.Users)
		if verb == "create" {
			nxt.Users = append(nxt.Users, user)
			slices.SortFunc(nxt.Users, func(a, b protocol.NextcloudUser) int { return strings.Compare(a.Login, b.Login) })
		} else {
			nxt.Users[index] = user
		}
	case "delete":
		for _, group := range nxt.Groups {
			if slices.Contains(group.Members, login) {
				return fmt.Errorf("remove the configured membership in group %q first", group.Name)
			}
		}
		nxt.Users = slices.Delete(slices.Clone(nxt.Users), index, index+1)
	}
	return nil
}

func changeNextcloudGroup(verb string, args []string, opts resourceOptions, nxt *resource.Nextcloud) error {
	if verb == "show" && len(args) == 0 {
		for _, group := range nxt.Groups {
			ui.Println(group.Name)
		}
		return nil
	}
	name := args[0]
	index := slices.IndexFunc(nxt.Groups, func(group protocol.NextcloudGroup) bool { return group.Name == name })
	if err := checkResourceEntry(verb, "group", name, index); err != nil {
		return err
	}
	switch verb {
	case "show":
		ui.Printf("Group: %s\nMembers: %s\n", name, strings.Join(nxt.Groups[index].Members, ", "))
	case "create":
		nxt.Groups = append(slices.Clone(nxt.Groups), protocol.NextcloudGroup{Name: name})
		slices.SortFunc(nxt.Groups, func(a, b protocol.NextcloudGroup) int { return strings.Compare(a.Name, b.Name) })
	case "update":
		group := nxt.Groups[index]
		switch {
		case strings.TrimSpace(opts.addUser) != "":
			login := strings.TrimSpace(opts.addUser)
			if login != nxt.Admin && !slices.ContainsFunc(nxt.Users, func(user protocol.NextcloudUser) bool { return user.Login == login }) {
				return fmt.Errorf("could not find Nextcloud user %q in the local configuration", login)
			}
			if !slices.Contains(group.Members, login) {
				group.Members = append(slices.Clone(group.Members), login)
				slices.Sort(group.Members)
			}
		case strings.TrimSpace(opts.removeUser) != "":
			login := strings.TrimSpace(opts.removeUser)
			group.Members = slices.DeleteFunc(slices.Clone(group.Members), func(member string) bool { return member == login })
		default:
			return fmt.Errorf("specify --add-user or --remove-user")
		}
		nxt.Groups = slices.Clone(nxt.Groups)
		nxt.Groups[index] = group
	case "delete":
		for _, grant := range nxt.Grants {
			if grant.Group == name {
				return fmt.Errorf("remove the configured grants for Nextcloud group %q first", name)
			}
		}
		nxt.Groups = slices.Delete(slices.Clone(nxt.Groups), index, index+1)
	}
	return nil
}

func changeNextcloudGrant(cmd *cobra.Command, verb string, args []string, opts resourceOptions, nxt *resource.Nextcloud) error {
	if verb == "show" && len(args) == 0 {
		for _, grant := range nxt.Grants {
			ui.Printf("%s -> %s\n", grant.Group, grant.Folder)
		}
		return nil
	}
	folder, group := args[0], args[1]
	index := slices.IndexFunc(nxt.Grants, func(grant protocol.NextcloudGrant) bool { return grant.Folder == folder && grant.Group == group })
	if err := checkResourceEntry(verb, "grant", group+" -> "+folder, index); err != nil {
		return err
	}
	switch verb {
	case "show":
		grant := nxt.Grants[index]
		ui.Printf("%s -> %s (read, write=%t, share=%t, delete=%t)\n", group, folder, grant.Write, grant.Share, grant.Delete)
	case "create":
		if !slices.Contains(nxt.Folders, folder) {
			return fmt.Errorf("could not find Nextcloud folder %q in the local configuration", folder)
		}
		if !slices.ContainsFunc(nxt.Groups, func(item protocol.NextcloudGroup) bool { return item.Name == group }) {
			return fmt.Errorf("could not find Nextcloud group %q in the local configuration", group)
		}
		nxt.Grants = append(slices.Clone(nxt.Grants), protocol.NextcloudGrant{Folder: folder, Group: group, Write: opts.write, Share: opts.share, Delete: opts.deleteFiles})
		slices.SortFunc(nxt.Grants, func(a, b protocol.NextcloudGrant) int {
			if order := strings.Compare(a.Folder, b.Folder); order != 0 {
				return order
			}
			return strings.Compare(a.Group, b.Group)
		})
	case "update":
		grant := nxt.Grants[index]
		if cmd.Flags().Changed("write") {
			grant.Write = opts.write
		}
		if cmd.Flags().Changed("share") {
			grant.Share = opts.share
		}
		if cmd.Flags().Changed("allow-delete") {
			grant.Delete = opts.deleteFiles
		}
		nxt.Grants = slices.Clone(nxt.Grants)
		nxt.Grants[index] = grant
	case "delete":
		nxt.Grants = slices.Delete(slices.Clone(nxt.Grants), index, index+1)
	}
	return nil
}
