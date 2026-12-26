package redirect

import (
	"fmt"
	"os"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createRedirectDescribe = `Initialize a new web redirect.

A redirect consists of a host and domain (the 'from' part) and a target (the 'to' part).
A 'www' redirect uses the domain apex as its canonical address.
Use --temporary to change the response to the target.
Use --server to select the hosting server. Default is env(GDT_SERVER).

If the target does not start with 'http://' or 'https://', then 'https://' is prepended.
The redirect may contain a complete URL path.`

// CreateRedirectCommand provides the create redirect command.
func CreateRedirectCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "redirect <host> <domain>",
		Short: "Create a web redirect",
		Long:  createRedirectDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createRedirectRun(cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	Server.StringAdd(cmd, os.Getenv("GDT_SERVER"))
	_ = cmd.RegisterFlagCompletionFunc("server", org.CompleteServers)

	Target.StringAdd(cmd, "")
	Temporary.BoolAdd(cmd, false)

	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createRedirectRun(cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	host, domain, err := resource.ValidateArgsFQDN(args)
	if err != nil {
		return err
	}

	fqdn := protocol.MakeFQDN(host, domain)
	if err := org.RegisterFQDN(fqdn); err != nil {
		return err
	}

	rdr := resource.Redirect{}

	var createErr error
	ui.Reset()

	Server.StringCreate(cmd, &rdr.ServerFQDN, "", &createErr)
	srv, _, err := org.FindServer(rdr.ServerFQDN)
	if err != nil {
		return err
	}

	Target.StringCreate(cmd, &rdr.Target, "", &createErr)
	Temporary.BoolCreate(cmd, &rdr.Temp, &createErr)

	Provider.StringCreate(cmd, &rdr.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	rdr.AppHeader, err = srv.NewAppHeader(host, domain)
	if err != nil {
		return err
	}
	rdr.DockerPort = 0 // no docker, no port

	org.Redirects = append(org.Redirects, rdr)
	org.SortRedirects()

	ui.Action(fmt.Sprintf("creating redirect %q", fqdn))
	ui.Print(ui.String())

	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Verified(fmt.Sprintf("redirect %q has been created", rdr.FQDN()))

	return nil
}
