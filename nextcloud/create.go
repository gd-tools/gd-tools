package nextcloud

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

const createNextcloudDescribe = `Save the configuration for a new Nextcloud instance.

Provide the hostname and domain as separate arguments.
Use --server to select the hosting server. The current server is the default.
Run 'gdt deploy nextcloud <fqdn>' to deploy the saved instance.

Homepage ...: https://nextcloud.com/de/
Docker .....: https://hub.docker.com/_/nextcloud
Docker .....: https://github.com/docker-library/docs/blob/master/nextcloud/README.md
Installation: https://docs.nextcloud.com/server/35/developer_manual/
LDAP Support: https://docs.nextcloud.com/server/35/admin_manual/configuration_user/user_auth_ldap.html`

func CreateNextcloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud <host> <domain>",
		Short: "Create a new Nextcloud instance",
		Long:  createNextcloudDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createNextcloudRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org, _ := resource.GetOrganization(true)
	if org == nil {
		// Provide reasonable defaults to prevent panic attacks.
		org = &resource.Organization{
			Origin:   protocol.DefaultOrigin,
			Language: protocol.DefaultLanguage,
			Region:   protocol.DefaultRegion,
			HelpFQDN: protocol.MakeFQDN(resource.DefaultMailHost, protocol.DefaultOrigin),
		}
	}

	Server.StringAdd(cmd, org.HelpFQDN)
	cmd.RegisterFlagCompletionFunc("server", org.CompleteServers)

	Short.StringAdd(cmd, "")

	Admin.StringAdd(cmd, "")
	cmd.RegisterFlagCompletionFunc("admin", org.CompleteAppUsers)

	version := baseline.DefaultVersion("nextcloud")
	Version.StringAdd(cmd, version)
	baseline.AddVersionOptions(cmd, "nextcloud", version)

	SubDir.StringAdd(cmd, "")
	Password.StringAdd(cmd, "")
	Instance.StringAdd(cmd, "")
	Salt.StringAdd(cmd, "")
	Secret.StringAdd(cmd, "")

	Language.StringAdd(cmd, org.Language)
	Region.StringAdd(cmd, org.Region)

	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createNextcloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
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

	nxt := resource.Nextcloud{
		Apps:    []string{},
		Folders: []string{},
		Grants:  []protocol.NextGrant{},
	}

	if _, _, err := org.FindNextcloud(fqdn); err == nil {
		return fmt.Errorf("Nextcloud %q exists already", fqdn)
	}

	var createErr error
	ui.Reset()

	// Determine the server to host this instance.
	defaultServer := ""
	if srv, err := org.LoadCurrentServer(); err == nil {
		defaultServer = srv.FQDN()
	}
	Server.StringCreate(cmd, &nxt.ServerFQDN, defaultServer, &createErr)
	srv, _, err := org.FindServer(nxt.ServerFQDN)
	if err != nil {
		createErr = err
	} else {
		nxt.AppHeader = srv.NewAppHeader(host, domain)
		nxt.Port = srv.FindUnusedPort()
	}

	defaultShort := resource.MakeShort(fqdn)
	if domain == org.Origin {
		defaultShort = host
	}
	Short.StringCreate(cmd, &nxt.V_Short, defaultShort, &createErr)

	Admin.StringCreate(cmd, &nxt.Admin, "", &createErr)
	if _, _, err := org.FindUser(nxt.Admin); err != nil {
		createErr = err
	}

	if createErr == nil {
		version := baseline.DefaultVersion("nextcloud")
		Version.StringCreate(cmd, &nxt.Version, version, &createErr)
		if _, _, err := baseline.FindRelease("nextcloud", nxt.Version); err != nil {
			createErr = err
		}
	}

	SubDir.StringCreate(cmd, &nxt.SubDir, "", &createErr)
	Password.StringCreate(cmd, &nxt.Password, protocol.CreatePassword(20), &createErr)
	Instance.StringCreate(cmd, &nxt.Instance, resource.CreateInstanceID(), &createErr)
	Salt.StringCreate(cmd, &nxt.Salt, protocol.CreatePassword(32), &createErr)
	Secret.StringCreate(cmd, &nxt.Secret, protocol.CreatePassword(64), &createErr)

	Language.StringCreate(cmd, &nxt.Language, org.Language, &createErr)
	Region.StringCreate(cmd, &nxt.Region, org.Region, &createErr)

	Provider.StringCreate(cmd, &nxt.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	if nxt.V_Short == "" {
		if domain == org.Origin {
			nxt.V_Short = host
		} else {
			nxt.V_Short = fqdn
		}
	}
	nxt.Short = resource.ValidateShort(nxt.V_Short)

	candidate := *org
	candidate.Nextclouds = slices.Concat(org.Nextclouds, []resource.Nextcloud{nxt})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Action(fmt.Sprintf("creating Nextcloud %q", fqdn))
	ui.Print(ui.String())

	org.Nextclouds = candidate.Nextclouds
	sort.Slice(org.Nextclouds, func(i, j int) bool {
		return org.Nextclouds[i].FQDN() < org.Nextclouds[j].FQDN()
	})

	if err := org.SaveOrganizationForServer(srv.FQDN()); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Nextcloud %q has been created", nxt.FQDN()))

	return nil
}
