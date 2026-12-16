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

func UpdateServerCommand(_ *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(true)
	if org == nil {
		org = resource.GetEmptyOrganization()
	}

	cmd := &cobra.Command{
		Use:   "server <fqdn>",
		Short: "Update the configuration of a server",
		Long:  updateServerDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(cmd, args[0])
		},
		ValidArgsFunction: org.CompleteServers,
	}

	addCommonFlags(cmd)
	addUpdateFlags(cmd)

	return cmd
}

func runUpdate(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	srv, _, err := org.FindServer(fqdn)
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
		if err := org.SaveCurrentServer(srv.FQDN()); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("server %q is not changed", srv.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating server %q", srv.FQDN()))
	ui.Print(ui.String())

	srv.UpdatedAt = time.Now().Unix()
	srv.OpenFirewall(srv.FQDN() == org.MailFQDN())
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("server %q has been updated", srv.FQDN()))

	return nil
}
