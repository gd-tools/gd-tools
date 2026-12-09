package seafile

import (
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/cobra"
)

func completeResource(org *resource.Organization, verb, kind string) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return org.CompleteSeafiles(cmd, args, prefix)
		}
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}

		var names []string
		switch {
		case kind == "grant" && len(args) == 2:
			if verb == "create" {
				if slices.Contains(sea.Libraries, args[1]) {
					for _, group := range sea.Groups {
						if !slices.ContainsFunc(sea.Grants, func(grant resource.SeafileGrant) bool {
							return grant.Library == args[1] && grant.Group == group.Name
						}) {
							names = append(names, group.Name)
						}
					}
				}
			} else {
				for _, grant := range sea.Grants {
					if grant.Library == args[1] {
						names = append(names, grant.Group)
					}
				}
			}
		case len(args) == 1 && kind == "grant":
			if verb == "create" {
				names = slices.Clone(sea.Libraries)
			} else {
				for _, grant := range sea.Grants {
					names = append(names, grant.Library)
				}
			}
		case len(args) == 1 && verb != "create":
			switch kind {
			case "user":
				for _, user := range sea.Users {
					names = append(names, user.Login)
				}
			case "group":
				for _, group := range sea.Groups {
					names = append(names, group.Name)
				}
			case "library":
				names = slices.Clone(sea.Libraries)
			}
		}
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeMembership(org *resource.Organization, adding bool) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 2 {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		index := slices.IndexFunc(sea.Groups, func(group resource.SeafileGroup) bool { return group.Name == args[1] })
		if index < 0 {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		members := sea.Groups[index].Members
		names := slices.Clone(members)
		if adding {
			names = []string{sea.Admin}
			for _, user := range sea.Users {
				names = append(names, user.Login)
			}
			names = slices.DeleteFunc(names, func(login string) bool { return slices.Contains(members, login) })
		}
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func matchingNames(names []string, prefix string) []string {
	names = slices.DeleteFunc(names, func(name string) bool { return !strings.HasPrefix(name, prefix) })
	slices.Sort(names)
	return slices.Compact(names)
}
