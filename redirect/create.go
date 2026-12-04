package redirect

import (
	"fmt"
	"slices"
	"sort"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createRedirectDescribe = `Initialize a new web redirect.

A redirect consists of a host and domain (the 'from' part) and a target (the 'to' part).
A 'www' redirect uses the domain apex as its canonical address.
Use --temporary to change the response to the target.

If the target does not start with 'http://' or 'https://', then 'https://' is prepended.
The redirect may contain a complete URL path.
Use --server to select the hosting server (defaults to the current server).`

// CreateRedirectCommand provides the create redirect command.
func CreateRedirectCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "redirect <host> <domain>",
		Short: "Create a web redirect",
		Long:  createRedirectDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createRedirectRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org, err := resource.GetOrganization(true)
	if err != nil {
		org = &resource.Organization{}
	}

	V_Short.StringAdd(cmd, "")
	Server.StringAdd(cmd, org.HelpFQDN)
	_ = cmd.RegisterFlagCompletionFunc(Server.Name, org.CompleteServers)
	Target.StringAdd(cmd, "")
	Temporary.BoolAdd(cmd, false)

	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createRedirectRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	host, domain, err := resource.ValidateArgsFQDN(args)
	if err != nil {
		return err
	}

	fqdn := protocol.MakeFQDN(host, domain)

	if _, _, err := org.FindRedirect(fqdn); err == nil {
		return fmt.Errorf("redirect %q exists already", fqdn)
	}

	var createErr error
	ui.Reset()

	var serverFQDN, defaultServer string
	if srv, err := org.LoadCurrentServer(); err == nil {
		defaultServer = srv.FQDN()
	}
	Server.StringCreate(cmd, &serverFQDN, defaultServer, &createErr)
	if createErr != nil {
		return createErr
	}
	srv, _, err := org.FindServer(serverFQDN)
	if err != nil {
		return err
	}

	rdr := resource.Redirect{AppHeader: srv.NewAppHeader(host, domain)}
	rdr.Port = 0
	rdr.Server = srv
	rdr.Organization = org
	rdr.Layout = org.Layout

	V_Short.StringCreate(cmd, &rdr.V_Short, resource.ValidateShort(domain), &createErr)

	Target.StringCreate(cmd, &rdr.Target, "", &createErr)
	Temporary.BoolCreate(cmd, &rdr.Temp, &createErr)
	Provider.StringCreate(cmd, &rdr.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	if rdr.V_Short == "" {
		rdr.V_Short = domain
	}
	rdr.Short = resource.ValidateShort(rdr.V_Short)

	candidate := *org
	candidate.Redirects = slices.Concat(org.Redirects, []resource.Redirect{rdr})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Action(fmt.Sprintf("creating redirect %q", fqdn))
	ui.Print(ui.String())

	org.Redirects = candidate.Redirects
	sort.Slice(org.Redirects, func(i, j int) bool {
		return org.Redirects[i].FQDN() < org.Redirects[j].FQDN()
	})

	if err := org.SaveOrganizationForServer(srv.FQDN()); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("redirect %q has been created", rdr.FQDN()))

	return nil
}
