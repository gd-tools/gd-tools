package redirect

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteRedirectDescribe = `Remove a web redirect from the local organization configuration.

Provide the redirect's fully qualified domain name.
An unknown redirect is treated as already absent.
Remove deployed configuration and DNS records manually where applicable.`

func DeleteRedirectCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "redirect <fqdn>",
		Short: "Delete a web redirect",
		Long:  deleteRedirectDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteRedirectRun(args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteRedirects
	}
	return cmd
}

func deleteRedirectRun(fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	if err := resource.ValidateDomainName(&fqdn); err != nil {
		return err
	}

	_, pos, err := org.FindRedirect(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no redirect %q", fqdn))
		return nil
	}

	server := org.Redirects[pos].ServerFQDN
	org.Redirects = slices.Delete(org.Redirects, pos, pos+1)
	if err := org.SaveOrganizationForServer(server); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("redirect %q has been deleted", fqdn))
	return nil
}
