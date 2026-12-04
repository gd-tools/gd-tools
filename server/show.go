package server

import (
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showServerDescribe = `Show all servers configured for the current organization.

Each server is displayed by its fully qualified domain name.
Provide a FQDN to show its details and select it.

With shell completion enabled, type 'gdt show server ' and press Tab twice
to list the server names. If .current-server is missing or its selection
is invalid, gdt selects the most recently changed server when loading the
organization.`

func ShowServerCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server [fqdn]",
		Short: "Show configured servers",
		Long:  showServerDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showServerRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteServers
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func showServerRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		return showServerOverview(org)
	}

	srv, _, err := org.FindServer(args[0])
	if err != nil {
		return err
	}
	if err := org.SaveCurrentServer(srv.FQDN()); err != nil {
		return err
	}

	ui.Printf("Server name:  %s\n", srv.FQDN())
	createdAt := "-"
	if srv.CreatedAt != 0 {
		createdAt = time.Unix(srv.CreatedAt, 0).UTC().Format(time.RFC3339)
	}
	ui.Printf("Created at:   %s\n", createdAt)
	ui.Printf("Baseline:     %s\n", srv.BaselineName)
	ui.Printf("IPv4 address: %s\n", srv.IPv4Addr)
	ui.Printf("IPv6 address: %s\n", srv.IPv6Addr)
	ui.Printf("SSH port:     %d\n", srv.SSHPort)
	ui.Printf("TLS port:     %d\n", srv.TLSPort)
	ui.Printf("Swap size:    %s\n", srv.SwapSize)
	ui.Printf("DNS provider: %s\n", srv.Provider)

	ui.Printf("\n")
	for _, rule := range srv.FireRules {
		ui.Printf("Firewall: %s\n", rule)
	}

	ui.Printf("\n")
	for _, mnt := range srv.Mounts {
		ui.Printf("Mount:    %s:%s on %s\n", mnt.Backend, ui.Hide(mnt.Volume), mnt.Path)
	}

	ui.Printf("\n")
	ui.Printf("CA certificate:     %d bytes\n", len(srv.Transport.CACrt))
	ui.Printf("CA private key:     %d bytes\n", len(srv.Transport.CAKey))
	ui.Printf("Client certificate: %d bytes\n", len(srv.Transport.ClientCrt))
	ui.Printf("Client private key: %d bytes\n", len(srv.Transport.ClientKey))
	ui.Printf("Agent certificate:  %d bytes\n", len(srv.Transport.AgentCrt))
	ui.Printf("Agent private key:  %d bytes\n", len(srv.Transport.AgentKey))

	ui.Printf("\n")
	ui.Printf("Backup days:   %d\n", srv.BackupDays)
	ui.Printf("Backup weeks:  %d\n", srv.BackupWeeks)
	ui.Printf("Backup months: %d\n", srv.BackupMonths)
	ui.Printf("Backup hour:   %d\n", srv.BackupHour)
	ui.Printf("Backup minute: %d\n", srv.BackupMinute)

	return nil
}

func showServerOverview(org *resource.Organization) error {
	for _, srv := range org.Servers {
		ui.Println(srv.FQDN())

		for _, rdr := range org.Redirects {
			if rdr.ServerFQDN == srv.FQDN() {
				ui.Println(" Redirect:   " + rdr.FQDN())
			}
		}
	}

	return nil
}
