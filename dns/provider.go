package dns

import (
	"github.com/spf13/cobra"
)

const (
	DefaultProvider = "default DNS provider (cloudflare|hetzner|ionos)"
	ActualProvider  = "DNS provider (cloudflare|hetzner|ionos)"
)

// AddProviderOptions adds shell completion for supported DNS providers.
func AddProviderOptions(cmd *cobra.Command) {
	validProviders := []string{
		"cloudflare",
		"hetzner",
		"ionos",
	}

	_ = cmd.RegisterFlagCompletionFunc(
		"provider",
		func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return validProviders, cobra.ShellCompDirectiveNoFileComp
		},
	)
}
