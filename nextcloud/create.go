package nextcloud

import (
	"fmt"
	"os"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createNextcloudDescribe = `Initialize a new Nextcloud instance

Provide the hostname and domain as separate arguments.
Use --server to select the hosting server. Default is env(GDT_SERVER).
Run 'gdt deploy nextcloud <fqdn>' to deploy the saved instance.

Homepage ...: https://nextcloud.com/de/
Docker .....: https://hub.docker.com/_/nextcloud
Docker .....: https://github.com/docker-library/docs/blob/master/nextcloud/README.md
Installation: https://docs.nextcloud.com/server/35/developer_manual/`

func CreateNextcloudCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "nextcloud <host> <domain>",
		Short: "Create a new Nextcloud instance",
		Long:  createNextcloudDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createNextcloudRun(cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	Server.StringAdd(cmd, os.Getenv("GDT_SERVER"))
	_ = cmd.RegisterFlagCompletionFunc("server", org.CompleteServers)

	AdminName.StringAdd(cmd, "admin")
	AdminPswd.StringAdd(cmd, "")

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

func createNextcloudRun(cmd *cobra.Command, args []string) error {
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

	nxt := resource.Nextcloud{}

	srv, err := org.SelectServer(cmd, nil)
	if err != nil {
		return err
	}

	var createErr error
	ui.Reset()

	version := baseline.DefaultVersion("nextcloud")
	Version.StringCreate(cmd, &nxt.Version, version, &createErr)
	if _, _, err := baseline.FindRelease("nextcloud", nxt.Version); err != nil {
		createErr = err
	}

	AdminName.StringCreate(cmd, &nxt.AdminName, "admin", &createErr)
	AdminPswd.StringCreate(cmd, &nxt.AdminPswd, protocol.CreatePassphrase(3), &createErr)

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

	nxt.AppHeader, err = srv.NewAppHeader(host, domain)
	if err != nil {
		return err
	}

	org.Nextclouds = append(org.Nextclouds, nxt)
	org.SortNextclouds()

	ui.Action(fmt.Sprintf("creating Nextcloud %q", fqdn))
	ui.Print(ui.String())

	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Verified(fmt.Sprintf("Nextcloud %q has been created", fqdn))

	return nil
}
