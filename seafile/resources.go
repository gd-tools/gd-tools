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

type resourceOptions struct {
	displayName         string
	addUser, removeUser string
	newPassword         bool
	permission          string
}

// ResourceCommand reads or updates one instance's desired Seafile resources.
func ResourceCommand(verb, kind string) *cobra.Command {
	use := "seafile:" + kind + " <fqdn> <name>"
	if kind == "user" {
		use = "seafile:user <fqdn> <email>"
	}
	count := cobra.ExactArgs(2)
	if kind == "grant" {
		use = "seafile:grant <fqdn> <library> <group>"
		count = cobra.ExactArgs(3)
	}
	if verb == "show" {
		use = "seafile:" + kind + " <fqdn> [name]"
		count = cobra.RangeArgs(1, 2)
		if kind == "user" {
			use = "seafile:user <fqdn> [email]"
		}
		if kind == "grant" {
			use = "seafile:grant <fqdn> [<library> <group>]"
			count = cobra.MatchAll(cobra.RangeArgs(1, 3), func(_ *cobra.Command, args []string) error {
				if len(args) == 2 {
					return fmt.Errorf("specify both library and group")
				}
				return nil
			})
		}
	}
	if verb == "update" && kind == "library" {
		use += " <new-name>"
		count = cobra.ExactArgs(3)
	}

	var opts resourceOptions
	cmd := &cobra.Command{
		Use:               use,
		Short:             verb + " a Seafile " + kind + " entry in the local configuration",
		Long:              "Manage the desired resources in the local organization configuration.",
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := count(cmd, args); err != nil {
				return err
			}
			if err := resource.ValidateDomainName(&args[0]); err != nil {
				return err
			}
			for i := 1; i < len(args); i++ {
				label := "Seafile " + kind + " name"
				if err := resource.ValidateNotEmpty(label, &args[i]); err != nil {
					return err
				}
			}
			if kind == "user" && len(args) > 1 {
				return resource.ValidateEmailAddress("login", &args[1])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return seafileResourceRun(cmd, verb, kind, args, opts)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeResource(org, verb, kind)
	}
	flags := cmd.Flags()
	if kind == "user" && (verb == "create" || verb == "update") {
		flags.StringVar(&opts.displayName, "display-name", "", "initial display name")
		if verb == "update" {
			flags.BoolVar(&opts.newPassword, "new-initial-password", false, "generate a new password for future account creation")
		}
	}
	if kind == "group" && verb == "update" {
		flags.StringVar(&opts.addUser, "add-user", "", "add a configured user to the desired membership")
		flags.StringVar(&opts.removeUser, "remove-user", "", "remove a user from the desired membership")
		cmd.MarkFlagsMutuallyExclusive("add-user", "remove-user")
		if org := resource.GetCurrentOrganization(); org != nil {
			cmd.RegisterFlagCompletionFunc("add-user", completeMembership(org, true))
			cmd.RegisterFlagCompletionFunc("remove-user", completeMembership(org, false))
		}
	}
	if kind == "grant" && (verb == "create" || verb == "update") {
		flags.StringVar(&opts.permission, "permission", string(resource.SeafileRead), "library permission (r or rw)")
		cmd.RegisterFlagCompletionFunc("permission", cobra.FixedCompletions([]string{string(resource.SeafileRead), string(resource.SeafileReadWrite)}, cobra.ShellCompDirectiveNoFileComp))
	}
	return cmd
}

func seafileResourceRun(cmd *cobra.Command, verb, kind string, args []string, opts resourceOptions) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	sea, _, err := org.FindSeafile(args[0])
	if err != nil {
		return err
	}

	updated := *sea
	args = args[1:]
	switch kind {
	case "library":
		if verb == "delete" || verb == "update" && args[0] != args[1] {
			for _, grant := range sea.Grants {
				if grant.Library == args[0] {
					return fmt.Errorf("remove the configured grants for Seafile library %q first", args[0])
				}
			}
		}
		err = changeSeafileLibrary(verb, args, &updated.Libraries)
	case "user":
		err = changeSeafileUser(cmd, verb, args, opts, &updated)
	case "group":
		err = changeSeafileGroup(verb, args, opts, &updated)
	case "grant":
		err = changeSeafileGrant(cmd, verb, args, opts, &updated)
	}
	if err != nil || verb == "show" {
		return err
	}
	previous := *sea
	*sea = updated
	if err := org.SaveOrganization(); err != nil {
		*sea = previous
		return err
	}
	ui.Verified(fmt.Sprintf("Saved Seafile %s configuration for %s", kind, sea.FQDN()))
	return nil
}

func changeSeafileLibrary(verb string, args []string, names *[]string) error {
	if verb == "show" && len(args) == 0 {
		for _, name := range *names {
			ui.Println(name)
		}
		return nil
	}
	name := args[0]
	index := slices.Index(*names, name)
	if err := checkResourceEntry(verb, "library", name, index); err != nil {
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
			return fmt.Errorf("Seafile library %q already exists", newName)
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
		return fmt.Errorf("Seafile %s %q already exists", kind, name)
	}
	if verb != "create" && index < 0 {
		return fmt.Errorf("could not find Seafile %s %q in the local configuration", kind, name)
	}
	return nil
}

func changeSeafileUser(cmd *cobra.Command, verb string, args []string, opts resourceOptions, sea *resource.Seafile) error {
	if verb == "show" && len(args) == 0 {
		for _, user := range sea.Users {
			ui.Println(user.Login)
		}
		return nil
	}
	login := args[0]
	if verb == "create" && login == sea.Admin {
		return fmt.Errorf("Seafile user %q is the initial administrator", login)
	}
	index := slices.IndexFunc(sea.Users, func(user resource.SeafileUser) bool { return user.Login == login })
	if err := checkResourceEntry(verb, "user", login, index); err != nil {
		return err
	}
	switch verb {
	case "show":
		user := sea.Users[index]
		ui.Printf("Login: %s\nDisplay name: %s\nInitial password: %s\n", user.Login, user.DisplayName, ui.Hide(user.InitialPassword))
	case "create", "update":
		user := resource.SeafileUser{Login: login}
		if verb == "update" {
			user = sea.Users[index]
		}
		if cmd.Flags().Changed("display-name") {
			user.DisplayName = strings.TrimSpace(opts.displayName)
		}
		if verb == "create" || opts.newPassword {
			user.InitialPassword = protocol.CreatePassword(24)
		}
		sea.Users = slices.Clone(sea.Users)
		if verb == "create" {
			sea.Users = append(sea.Users, user)
			slices.SortFunc(sea.Users, func(a, b resource.SeafileUser) int { return strings.Compare(a.Login, b.Login) })
		} else {
			sea.Users[index] = user
		}
	case "delete":
		for _, group := range sea.Groups {
			if slices.Contains(group.Members, login) {
				return fmt.Errorf("remove the configured membership in group %q first", group.Name)
			}
		}
		sea.Users = slices.Delete(slices.Clone(sea.Users), index, index+1)
	}
	return nil
}

func changeSeafileGroup(verb string, args []string, opts resourceOptions, sea *resource.Seafile) error {
	if verb == "show" && len(args) == 0 {
		for _, group := range sea.Groups {
			ui.Println(group.Name)
		}
		return nil
	}
	name := args[0]
	index := slices.IndexFunc(sea.Groups, func(group resource.SeafileGroup) bool { return group.Name == name })
	if err := checkResourceEntry(verb, "group", name, index); err != nil {
		return err
	}
	switch verb {
	case "show":
		ui.Printf("Group: %s\nMembers: %s\n", name, strings.Join(sea.Groups[index].Members, ", "))
	case "create":
		sea.Groups = append(slices.Clone(sea.Groups), resource.SeafileGroup{Name: name})
		slices.SortFunc(sea.Groups, func(a, b resource.SeafileGroup) int { return strings.Compare(a.Name, b.Name) })
	case "update":
		group := sea.Groups[index]
		switch {
		case strings.TrimSpace(opts.addUser) != "":
			login := strings.TrimSpace(opts.addUser)
			if login != sea.Admin && !slices.ContainsFunc(sea.Users, func(user resource.SeafileUser) bool { return user.Login == login }) {
				return fmt.Errorf("could not find Seafile user %q in the local configuration", login)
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
		sea.Groups = slices.Clone(sea.Groups)
		sea.Groups[index] = group
	case "delete":
		for _, grant := range sea.Grants {
			if grant.Group == name {
				return fmt.Errorf("remove the configured grants for Seafile group %q first", name)
			}
		}
		sea.Groups = slices.Delete(slices.Clone(sea.Groups), index, index+1)
	}
	return nil
}

func changeSeafileGrant(cmd *cobra.Command, verb string, args []string, opts resourceOptions, sea *resource.Seafile) error {
	if verb == "show" && len(args) == 0 {
		for _, grant := range sea.Grants {
			ui.Printf("%s -> %s\n", grant.Group, grant.Library)
		}
		return nil
	}
	library, group := args[0], args[1]
	index := slices.IndexFunc(sea.Grants, func(grant resource.SeafileGrant) bool { return grant.Library == library && grant.Group == group })
	if err := checkResourceEntry(verb, "grant", group+" -> "+library, index); err != nil {
		return err
	}
	permission := resource.SeafilePermission(opts.permission)
	if (verb == "create" || cmd.Flags().Changed("permission")) && permission != resource.SeafileRead && permission != resource.SeafileReadWrite {
		return fmt.Errorf("invalid Seafile permission %q, expected r or rw", permission)
	}
	switch verb {
	case "show":
		grant := sea.Grants[index]
		ui.Printf("%s -> %s (%s)\n", group, library, grant.Permission)
	case "create":
		if !slices.Contains(sea.Libraries, library) {
			return fmt.Errorf("could not find Seafile library %q in the local configuration", library)
		}
		if !slices.ContainsFunc(sea.Groups, func(item resource.SeafileGroup) bool { return item.Name == group }) {
			return fmt.Errorf("could not find Seafile group %q in the local configuration", group)
		}
		sea.Grants = append(slices.Clone(sea.Grants), resource.SeafileGrant{Library: library, Group: group, Permission: permission})
		slices.SortFunc(sea.Grants, func(a, b resource.SeafileGrant) int {
			if order := strings.Compare(a.Library, b.Library); order != 0 {
				return order
			}
			return strings.Compare(a.Group, b.Group)
		})
	case "update":
		grant := sea.Grants[index]
		if cmd.Flags().Changed("permission") {
			grant.Permission = permission
		}
		sea.Grants = slices.Clone(sea.Grants)
		sea.Grants[index] = grant
	case "delete":
		sea.Grants = slices.Delete(slices.Clone(sea.Grants), index, index+1)
	}
	return nil
}
