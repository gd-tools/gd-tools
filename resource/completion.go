package resource

import (
	"strings"

	"github.com/spf13/cobra"
)

// CompleteResourceFQDN returns a completion function for a new host and domain.
func CompleteResourceFQDN(host, domain string) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		var value string

		switch len(args) {
		case 0:
			value = host
		case 1:
			value = domain
		default:
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		if value == "" ||
			!strings.HasPrefix(strings.ToLower(value), strings.ToLower(toComplete)) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		return []string{value}, cobra.ShellCompDirectiveNoFileComp
	}
}

// CompleteFlagOptions registers completion options for a command flag.
func CompleteFlagOptions(cmd *cobra.Command, options []string, name string) error {
	return cmd.RegisterFlagCompletionFunc(
		name,
		func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			var result []string
			prefix := strings.ToLower(toComplete)

			for _, option := range options {
				if strings.HasPrefix(strings.ToLower(option), prefix) {
					result = append(result, option)
				}
			}

			return result, cobra.ShellCompDirectiveNoFileComp
		},
	)
}
