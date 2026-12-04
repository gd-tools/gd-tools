package redirect

import (
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showRedirectDescribe = `List the web redirects configured for the current organization.

Each line shows the source, target and hosting server.`

func ShowRedirectCommand(_ *layout.Layout) *cobra.Command {
	return &cobra.Command{
		Use:   "redirect",
		Short: "List web redirects",
		Long:  showRedirectDescribe,
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			org, err := resource.GetOrganization(true)
			if err != nil {
				return err
			}
			for _, rdr := range org.Redirects {
				ui.Printf("Redirect: %s -> %s (%s)\n", rdr.FQDN(), rdr.Target, rdr.ServerFQDN)
			}
			return nil
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}
