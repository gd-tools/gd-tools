package redirect

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateRedirectDescribe = `Update the local configuration of a web redirect

Provide the redirect FQDN and the flags to change its target, status or DNS provider.
If the target has no HTTP or HTTPS scheme, HTTPS is used.
Changes are saved to the local organization configuration only.
Use the deploy command to apply these changes to the target server.`

func UpdateRedirectCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "redirect <fqdn>",
		Short: "Update a web redirect",
		Long:  updateRedirectDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateRedirectRun(cmd, args[0])
		},
		ValidArgsFunction: org.CompleteRedirects,
	}

	Target.StringAdd(cmd, "")
	Temporary.BoolAdd(cmd, false)

	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)

	return cmd
}

func updateRedirectRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	rdr, _, err := org.FindRedirect(fqdn)
	if err != nil {
		return err
	}

	var updateErr error
	changed := false
	ui.Reset()

	Target.StringUpdate(cmd, &rdr.Target, &changed, &updateErr)
	Temporary.BoolUpdate(cmd, &rdr.Temp, &changed)
	Provider.StringUpdate(cmd, &rdr.Provider, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		ui.Verified(fmt.Sprintf("redirect %q is not changed", fqdn))
		return nil
	}

	ui.Action(fmt.Sprintf("updating redirect %q", fqdn))
	ui.Print(ui.String())

	rdr.UpdatedAt = time.Now().Unix()
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("redirect %q has been updated", fqdn))

	return nil
}
