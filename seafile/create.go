package seafile

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createSeafileDescribe = `Save the configuration for a new Seafile instance.

Provide the hostname and domain as separate arguments.
Use --server to select the hosting server. The current server is the default.
`

func CreateSeafileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile <host> <domain>",
		Short: "Create a new Seafile instance",
		Long:  createSeafileDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createSeafileRun(cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org, _ := resource.GetOrganization(true)
	if org == nil {
		// Provide help defaults when no organization is loaded.
		org = &resource.Organization{
			Origin:   protocol.DefaultOrigin,
			Language: protocol.DefaultLanguage,
			Region:   protocol.DefaultRegion,
			HelpFQDN: protocol.MakeFQDN(resource.DefaultMailHost, protocol.DefaultOrigin),
		}
	}

	serverFlag.StringAdd(cmd, org.HelpFQDN)
	cmd.RegisterFlagCompletionFunc("server", org.CompleteServers)

	shortFlag.StringAdd(cmd, "")

	adminFlag.StringAdd(cmd, "")

	versionFlag.StringAdd(cmd, resource.SeafileVersion)
	cmd.RegisterFlagCompletionFunc("version", cobra.FixedCompletions([]string{resource.SeafileVersion}, cobra.ShellCompDirectiveNoFileComp))

	languageFlag.StringAdd(cmd, cmp.Or(org.Language, protocol.DefaultLanguage))
	regionFlag.StringAdd(cmd, cmp.Or(org.Region, protocol.DefaultRegion))

	providerFlag.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createSeafileRun(cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(org.Servers) == 0 {
		return fmt.Errorf("there is no server yet - check 'gdt create server'")
	}

	host, domain, err := resource.ValidateArgsFQDN(args)
	if err != nil {
		return err
	}
	fqdn := protocol.MakeFQDN(host, domain)

	sea := resource.Seafile{
		Libraries: []string{},
	}

	if _, _, err := org.FindSeafile(fqdn); err == nil {
		return fmt.Errorf("Seafile %q exists already", fqdn)
	}

	var createErr error
	ui.Reset()

	// Determine the server to host this instance.
	defaultServer := ""
	if srv, err := org.LoadCurrentServer(); err == nil {
		defaultServer = srv.FQDN()
	}
	serverFlag.StringCreate(cmd, &sea.ServerFQDN, defaultServer, &createErr)
	if createErr != nil {
		return createErr
	}
	srv, _, err := org.FindServer(sea.ServerFQDN)
	if err != nil {
		return err
	}
	sea.AppHeader = srv.NewAppHeader(host, domain)

	defaultShort := resource.MakeShort(fqdn)
	if domain == org.Origin {
		defaultShort = host
	}
	shortFlag.StringCreate(cmd, &sea.V_Short, defaultShort, &createErr)

	adminFlag.StringCreate(cmd, &sea.Admin, org.AdminEmail(), &createErr)
	versionFlag.StringCreate(cmd, &sea.Version, resource.SeafileVersion, &createErr)

	languageFlag.StringCreate(cmd, &sea.Language, cmp.Or(org.Language, protocol.DefaultLanguage), &createErr)
	regionFlag.StringCreate(cmd, &sea.Region, cmp.Or(org.Region, protocol.DefaultRegion), &createErr)

	providerFlag.StringCreate(cmd, &sea.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	if err := resource.ValidatePort("port", &sea.Port); err != nil {
		return err
	}
	sea.AdminPassword = protocol.CreatePassword(24)

	if sea.V_Short == "" {
		if domain == org.Origin {
			sea.V_Short = host
		} else {
			sea.V_Short = fqdn
		}
	}
	sea.Short = resource.ValidateShort(sea.V_Short)

	candidate := *org
	candidate.Seafiles = slices.Concat(org.Seafiles, []resource.Seafile{sea})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Action(fmt.Sprintf("creating Seafile %q", fqdn))
	ui.Print(ui.String())

	if err := org.SaveSeafiles(candidate.Seafiles); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Seafile %q has been created", sea.FQDN()))

	return nil
}
