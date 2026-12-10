package seafile

import (
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/cobra"
)

func completeUser(org *resource.Organization) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {

		if len(args) == 0 {
			return org.CompleteSeafiles(cmd, args, prefix)
		}

		if len(args) != 1 {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		var names []string
		for _, user := range sea.Users {
			names = append(names, user.Login)
		}
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeGroup(org *resource.Organization) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {

		if len(args) == 0 {
			return org.CompleteSeafiles(cmd, args, prefix)
		}

		if len(args) != 1 {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		var names []string
		for _, group := range sea.Groups {
			names = append(names, group.Name)
		}
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeLibrary(org *resource.Organization) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {

		if len(args) == 0 {
			return org.CompleteSeafiles(cmd, args, prefix)
		}

		if len(args) != 1 {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		names := slices.Clone(sea.Libraries)
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeNewGrant(org *resource.Organization) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return org.CompleteSeafiles(cmd, args, prefix)
		}
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}

		var names []string
		switch len(args) {
		case 1:
			names = slices.Clone(sea.Libraries)
		case 2:
			library := args[1]
			if slices.Contains(sea.Libraries, library) {
				for _, group := range sea.Groups {
					if grantIndex(sea, library, group.Name) < 0 {
						names = append(names, group.Name)
					}
				}
			}
		}
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeGrant(org *resource.Organization) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return org.CompleteSeafiles(cmd, args, prefix)
		}
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}

		var names []string
		switch len(args) {
		case 1:
			for _, grant := range sea.Grants {
				names = append(names, grant.Library)
			}
		case 2:
			for _, grant := range sea.Grants {
				if grant.Library == args[1] {
					names = append(names, grant.Group)
				}
			}
		}
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeAvailableMembers(org *resource.Organization) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
		sea, group := findCompletionGroup(org, args)
		if group == nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		names := []string{sea.Admin}
		for _, user := range sea.Users {
			names = append(names, user.Login)
		}
		names = slices.DeleteFunc(names, func(login string) bool { return slices.Contains(group.Members, login) })
		return matchingNames(names, prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeCurrentMembers(org *resource.Organization) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
		_, group := findCompletionGroup(org, args)
		if group == nil {
			return cobra.NoFileCompletions(cmd, args, prefix)
		}
		return matchingNames(slices.Clone(group.Members), prefix), cobra.ShellCompDirectiveNoFileComp
	}
}

func findCompletionGroup(org *resource.Organization, args []string) (*resource.Seafile, *resource.SeafileGroup) {
	if len(args) != 2 {
		return nil, nil
	}
	sea, _, err := org.FindSeafile(args[0])
	if err != nil {
		return nil, nil
	}
	index := groupIndex(sea, args[1])
	if index < 0 {
		return nil, nil
	}
	return sea, &sea.Groups[index]
}

func matchingNames(names []string, prefix string) []string {
	names = slices.DeleteFunc(names, func(name string) bool { return !strings.HasPrefix(name, prefix) })
	slices.Sort(names)
	return slices.Compact(names)
}
