package redirect

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateRedirectDescribe = `Update a web redirect.

Provide the redirect FQDN and the flags to change its target, status or DNS provider.
If the target has no HTTP or HTTPS scheme, HTTPS is used.`

func UpdateRedirectCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "redirect <fqdn>",
		Short: "Update a web redirect",
		Long:  updateRedirectDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateRedirectRun(cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	Target.StringAdd(cmd, "")
	Temporary.BoolAdd(cmd, false)
	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteRedirects
	}
	return cmd
}

func updateRedirectRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	if err := resource.ValidateDomainName(&fqdn); err != nil {
		return err
	}
	rdr, _, err := org.FindRedirect(fqdn)
	if err != nil {
		return err
	}
	updated := *rdr
	var updateErr error
	changed := false
	ui.Reset()
	Target.StringUpdate(cmd, &updated.Target, &changed, &updateErr)
	Temporary.BoolUpdate(cmd, &updated.Temp, &changed)
	Provider.StringUpdate(cmd, &updated.Provider, &changed, &updateErr)
	if updateErr != nil {
		return updateErr
	}

	if !changed {
		if err := org.SaveCurrentServer(rdr.ServerFQDN); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("redirect %q is not changed", fqdn))
		return nil
	}

	ui.Action(fmt.Sprintf("updating redirect %q", fqdn))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	previous := *rdr
	*rdr = updated
	if err := org.SaveOrganization(); err != nil {
		*rdr = previous
		return err
	}
	if err := org.SaveCurrentServer(rdr.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("redirect %q has been updated", fqdn))
	return nil
}
