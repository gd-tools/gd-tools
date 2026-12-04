package owncloud

import (
	"fmt"
	"slices"
	"sort"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createOwnCloudDescribe = `Save the configuration for a new ownCloud Infinite Scale instance.

Provide the hostname and domain as separate arguments.
Use --server to select the hosting server.
The current server is the default, with the mail server as a fallback.
Run 'gdt deploy owncloud <fqdn>' to deploy the saved instance.

Homepage ...: https://doc.owncloud.com/ocis/8.2/index.html
Docker .....: https://hub.docker.com/r/owncloud/ocis
Installation: https://owncloud.dev/ocis/guides/ocis-mini-eval/`

func CreateOwnCloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "owncloud <host> <domain>",
		Short: "Create an ownCloud instance",
		Long:  createOwnCloudDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createOwnCloudRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org := resource.GetCurrentOrganization()
	var server, provider string
	if org != nil {
		server = ownCloudDefaultServer(org)
		provider = org.Provider
		cmd.RegisterFlagCompletionFunc(Server.Name, org.CompleteServers)
		cmd.RegisterFlagCompletionFunc(Admin.Name, org.CompleteAppUsers)
	}
	Server.StringAdd(cmd, server)

	Short.StringAdd(cmd, "")

	Admin.StringAdd(cmd, "")

	version := baseline.DefaultVersion("owncloud")
	Version.StringAdd(cmd, version)
	baseline.AddVersionOptions(cmd, "owncloud", version)

	Provider.StringAdd(cmd, provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createOwnCloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	host, domain, err := resource.ValidateArgsFQDN(args)
	if err != nil {
		return err
	}
	fqdn := protocol.MakeFQDN(host, domain)

	if _, _, err := org.FindOwnCloud(fqdn); err == nil {
		return fmt.Errorf("ownCloud %q exists already", fqdn)
	}

	var createErr error
	ui.Reset()

	var server string
	Server.StringCreate(cmd, &server, ownCloudDefaultServer(org), &createErr)
	if createErr != nil {
		return createErr
	}
	srv, _, err := org.FindServer(server)
	if err != nil {
		return err
	}

	ocl := resource.OwnCloud{
		AppHeader: srv.NewAppHeader(host, domain),
		Spaces:    []string{},
		Grants:    []resource.OwnCloudGrant{},
	}

	defaultShort := resource.MakeShort(fqdn)
	if domain == org.Origin {
		defaultShort = host
	}
	Short.StringCreate(cmd, &ocl.V_Short, defaultShort, &createErr)

	Admin.StringCreate(cmd, &ocl.Admin, "", &createErr)

	version := baseline.DefaultVersion("owncloud")
	Version.StringCreate(cmd, &ocl.Version, version, &createErr)

	Provider.StringCreate(cmd, &ocl.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	if err := resource.ValidateNotEmpty(Version.Name, &ocl.Version); err != nil {
		return err
	}
	if _, _, err := baseline.FindRelease("owncloud", ocl.Version); err != nil {
		return err
	}

	if _, _, err := org.FindUser(ocl.Admin); err != nil {
		return err
	}

	if ocl.V_Short == "" {
		if domain == org.Origin {
			ocl.V_Short = host
		} else {
			ocl.V_Short = fqdn
		}
	}
	ocl.Short = resource.ValidateShort(ocl.V_Short)

	candidate := *org
	candidate.OwnClouds = slices.Concat(org.OwnClouds, []resource.OwnCloud{ocl})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Action(fmt.Sprintf("creating ownCloud %q", fqdn))
	ui.Print(ui.String())

	org.OwnClouds = candidate.OwnClouds
	sort.Slice(org.OwnClouds, func(i, j int) bool {
		return org.OwnClouds[i].FQDN() < org.OwnClouds[j].FQDN()
	})

	if err := org.SaveOrganizationForServer(srv.FQDN()); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("ownCloud %q has been created", ocl.FQDN()))

	return nil
}

func ownCloudDefaultServer(org *resource.Organization) string {
	if srv, err := org.LoadCurrentServer(); err == nil {
		return srv.FQDN()
	}
	return org.MailFQDN()
}
