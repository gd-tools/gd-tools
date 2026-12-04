package server

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateServerDescribe = `Update the saved configuration of a server.

Provide the server FQDN and the flags to change.`

func UpdateServerCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server <fqdn>",
		Short: "Update the configuration of a server",
		Long:  updateServerDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(lyt, cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	addCommonFlags(cmd)
	addUpdateFlags(cmd)

	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteServers
	}

	return cmd
}

func runUpdate(_ *layout.Layout, cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	srv, _, err := org.FindServer(fqdn)
	if err != nil {
		return err
	}

	updated := *srv
	var updateErr error
	ui.Reset()
	changed := false

	IPv4.StringUpdate(cmd, &updated.IPv4Addr, &changed, &updateErr)
	IPv6.StringUpdate(cmd, &updated.IPv6Addr, &changed, &updateErr)
	SSHPort.IntUpdate(cmd, &updated.SSHPort, &changed, &updateErr)
	TLSPort.IntUpdate(cmd, &updated.TLSPort, &changed, &updateErr)

	Provider.StringUpdate(cmd, &updated.Provider, &changed, &updateErr)

	BackupDays.IntUpdate(cmd, &updated.BackupDays, &changed, &updateErr)
	BackupWeeks.IntUpdate(cmd, &updated.BackupWeeks, &changed, &updateErr)
	BackupMonths.IntUpdate(cmd, &updated.BackupMonths, &changed, &updateErr)
	BackupHour.IntUpdate(cmd, &updated.BackupHour, &changed, &updateErr)
	BackupMinute.IntUpdate(cmd, &updated.BackupMinute, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		if err := org.SaveCurrentServer(srv.FQDN()); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("server %q is not changed", srv.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating server %q", srv.FQDN()))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	updated.OpenFirewall(updated.FQDN() == org.MailFQDN())
	*srv = updated
	if err := org.SaveOrganizationForServer(srv.FQDN()); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("server %q has been updated", srv.FQDN()))

	return nil
}
