package wordpress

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

const createWordPressDescribe = `Save the configuration for a new WordPress instance.

Provide the hostname and domain as separate arguments.
If the hostname is 'www', the domain apex is the canonical address.
Use --server to select the hosting server. The current server is the default.
Run 'gdt deploy wordpress <fqdn>' to deploy the saved instance.

Homepage ...: https://wordpress.org/
Docker .....: https://hub.docker.com/_/wordpress
Installation: https://developer.wordpress.org/advanced-administration/before-install/howto-install/`

func CreateWordPressCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wordpress <host> <domain>",
		Short: "Create a new WordPress instance",
		Long:  createWordPressDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createWordPressRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org, err := resource.GetOrganization(true)
	if err != nil {
		org = &resource.Organization{
			Language: protocol.DefaultLanguage,
			Region:   protocol.DefaultRegion,
		}
	}

	Server.StringAdd(cmd, org.HelpFQDN)
	_ = cmd.RegisterFlagCompletionFunc(Server.Name, org.CompleteServers)
	Short.StringAdd(cmd, "")

	Admin.StringAdd(cmd, "")
	cmd.RegisterFlagCompletionFunc("admin", org.CompleteAppUsers)

	version := baseline.DefaultVersion("wordpress")
	Version.StringAdd(cmd, version)
	baseline.AddVersionOptions(cmd, "wordpress", version)

	Password.StringAdd(cmd, "")
	Salt.StringAdd(cmd, "")

	Language.StringAdd(cmd, org.Language)
	Region.StringAdd(cmd, org.Region)
	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createWordPressRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	host, domain, err := resource.ValidateArgsFQDN(args)
	if err != nil {
		return err
	}

	fqdn := protocol.MakeFQDN(host, domain)

	if _, _, err := org.FindWordPress(fqdn); err == nil {
		return fmt.Errorf("WordPress %q exists already", fqdn)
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
	wpr := resource.WordPress{AppHeader: srv.NewAppHeader(host, domain)}
	wpr.Server, wpr.Organization, wpr.Layout = srv, org, org.Layout

	defaultShort := resource.MakeShort(fqdn)
	if domain == org.Origin {
		defaultShort = host
	}
	Short.StringCreate(cmd, &wpr.V_Short, defaultShort, &createErr)

	Admin.StringCreate(cmd, &wpr.Admin, "", &createErr)

	version := baseline.DefaultVersion("wordpress")
	Version.StringCreate(cmd, &wpr.Version, version, &createErr)

	Password.StringCreate(cmd, &wpr.Password, protocol.CreatePassword(20), &createErr)
	Salt.StringCreate(cmd, &wpr.Salt, protocol.CreatePassword(30), &createErr)

	Language.StringCreate(cmd, &wpr.Language, org.Language, &createErr)
	Region.StringCreate(cmd, &wpr.Region, org.Region, &createErr)
	Provider.StringCreate(cmd, &wpr.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	if _, _, err := baseline.FindRelease("wordpress", wpr.Version); err != nil {
		return err
	}

	if _, _, err := org.FindUser(wpr.Admin); err != nil {
		return err
	}

	if wpr.V_Short == "" {
		if domain == org.Origin {
			wpr.V_Short = host
		} else {
			wpr.V_Short = fqdn
		}
	}
	wpr.Short = resource.ValidateShort(wpr.V_Short)

	candidate := *org
	candidate.WordPresses = slices.Concat(org.WordPresses, []resource.WordPress{wpr})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Action(fmt.Sprintf("creating WordPress %q", fqdn))
	ui.Print(ui.String())

	org.WordPresses = candidate.WordPresses
	sort.Slice(org.WordPresses, func(i, j int) bool {
		return org.WordPresses[i].FQDN() < org.WordPresses[j].FQDN()
	})

	if err := org.SaveOrganizationForServer(srv.FQDN()); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("WordPress %q has been created", wpr.FQDN()))

	return nil
}
