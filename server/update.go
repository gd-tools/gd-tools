package server

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateServerDescribe = `Update the local configuration of a server

Provide the server FQDN as an argument or set GDT_SERVER.
If only one server exists, it is selected automatically.
Changes are saved to the local organization configuration only.
Use the deploy command to apply these changes to the target server.`

func UpdateServerCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "server <fqdn>",
		Short: "Update the configuration of a server",
		Long:  updateServerDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(cmd, args)
		},
		ValidArgsFunction: org.CompleteServers,
	}

	addCommonFlags(cmd, org)
	addUpdateFlags(cmd, org)

	return cmd
}

func runUpdate(cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	srv, err := org.SelectServer(cmd, args)
	if err != nil {
		return err
	}

	var updateErr error
	ui.Reset()
	changed := false

	IPv4.StringUpdate(cmd, &srv.IPv4Addr, &changed, &updateErr)
	IPv6.StringUpdate(cmd, &srv.IPv6Addr, &changed, &updateErr)
	SSHPort.IntUpdate(cmd, &srv.SSHPort, &changed, &updateErr)
	TLSPort.IntUpdate(cmd, &srv.TLSPort, &changed, &updateErr)

	Provider.StringUpdate(cmd, &srv.Provider, &changed, &updateErr)

	BackupDays.IntUpdate(cmd, &srv.BackupDays, &changed, &updateErr)
	BackupWeeks.IntUpdate(cmd, &srv.BackupWeeks, &changed, &updateErr)
	BackupMonths.IntUpdate(cmd, &srv.BackupMonths, &changed, &updateErr)
	BackupHour.IntUpdate(cmd, &srv.BackupHour, &changed, &updateErr)
	BackupMinute.IntUpdate(cmd, &srv.BackupMinute, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		ui.Verified(fmt.Sprintf("server %q is not changed", srv.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating server %q", srv.FQDN()))
	ui.Print(ui.String())

	srv.OpenFirewall(srv.FQDN() == org.MailFQDN())

	srv.UpdatedAt = time.Now().Unix()
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("server %q has been updated", srv.FQDN()))

	return nil
}
