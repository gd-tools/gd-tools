package wordpress

import (
	"fmt"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createWordPressDescribe = `Initialize a new WordPress instance.

Provide the hostname and domain as separate arguments.
If the hostname is 'www', the domain apex is the canonical address.
Use --server to select the hosting server. The current server is the default.
Run 'gdt deploy wordpress <fqdn>' to deploy the saved instance.

Homepage ...: https://wordpress.org/
Docker .....: https://hub.docker.com/_/wordpress
Installation: https://developer.wordpress.org/advanced-administration/before-install/howto-install/`

func CreateWordPressCommand(_ *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "wordpress <host> <domain>",
		Short: "Create a new WordPress instance",
		Long:  createWordPressDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createWordPressRun(cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	Server.StringAdd(cmd, org.CurrentFQDN)
	_ = cmd.RegisterFlagCompletionFunc("server", org.CompleteServers)

	Short.StringAdd(cmd, "")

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

func createWordPressRun(cmd *cobra.Command, args []string) error {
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

	wpr := resource.WordPress{}

	var createErr error
	ui.Reset()

	Server.StringCreate(cmd, &wpr.V_Server, org.CurrentFQDN, &createErr)
	srv, _, err := org.FindServer(wpr.V_Server)
	if err != nil {
		createErr = err
	} else {
		org.CurrentFQDN = srv.FQDN()
	}

	defaultShort := resource.MakeShort(fqdn)
	if domain == org.Origin {
		defaultShort = host
	}
	Short.StringCreate(cmd, &wpr.V_Short, defaultShort, &createErr)

	version := baseline.DefaultVersion("wordpress")
	Version.StringCreate(cmd, &wpr.Version, version, &createErr)
	if _, _, err := baseline.FindRelease("wordpress", wpr.Version); err != nil {
		createErr = err
	}

	Password.StringCreate(cmd, &wpr.Password, protocol.CreatePassword(20), &createErr)
	Salt.StringCreate(cmd, &wpr.Salt, protocol.CreatePassword(30), &createErr)

	Language.StringCreate(cmd, &wpr.Language, org.Language, &createErr)
	Region.StringCreate(cmd, &wpr.Region, org.Region, &createErr)

	Provider.StringCreate(cmd, &wpr.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	wpr.AppHeader = srv.NewAppHeader(host, domain)

	if wpr.V_Short == "" {
		if domain == org.Origin {
			wpr.V_Short = host
		} else {
			wpr.V_Short = fqdn
		}
	}
	wpr.Short = resource.ValidateShort(wpr.V_Short)

	org.WordPresses = append(org.WordPresses, wpr)
	org.SortWordPresses()

	ui.Action(fmt.Sprintf("creating WordPress %q", fqdn))
	ui.Print(ui.String())

	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Verified(fmt.Sprintf("WordPress %q has been created", fqdn))

	return nil
}
