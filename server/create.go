package server

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createServerDescribe = `Initialize a new production server

Creates the initial configuration on the development workstation.
Does not modify the production server (yet).`

func CreateServerCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server <host> [domain]",
		Short: "Initialize a new production server",
		Long:  createServerDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createServerRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	addCommonFlags(cmd)
	addCreateFlags(cmd)

	return cmd
}

func createServerRun(lyt *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	host, domain, err := resource.ValidateArgsFQDN(args)
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	srv := resource.Server{
		CreatedAt:  now,
		UpdatedAt:  now,
		HostName:   host,
		DomainName: domain,
	}
	fqdn := srv.FQDN()

	// Some names are created by system modules, avoid conflicts.
	reservedNames := []string{
		org.WebmailHost,
		"imap",
		"smtp",
		"autoconfig",
		"autodiscover",
		"mta-sts",
		"www",
	}
	for _, name := range reservedNames {
		if host == name {
			return fmt.Errorf("hostname %q is reserved", name)
		}
	}

	if fqdn != org.MailFQDN() {
		if _, _, err := org.FindServer(org.MailFQDN()); err != nil {
			return fmt.Errorf("need to 'gdt create server %s.%s' first for email infrastructure", org.MailHost, org.Origin)
		}
	}

	if _, _, err := org.FindServer(fqdn); err == nil {
		return fmt.Errorf("server %q exists already", fqdn)
	}

	var createErr error
	ui.Reset()

	Baseline.StringCreate(cmd, &srv.BaselineName, baseline.DefaultBaseline, &createErr)
	IPv4.StringCreate(cmd, &srv.IPv4Addr, "", &createErr)
	IPv6.StringCreate(cmd, &srv.IPv6Addr, "", &createErr)
	Swap.StringCreate(cmd, &srv.SwapSize, "", &createErr)
	Volume.StringCreate(cmd, &srv.Volume, "", &createErr)
	SSHPort.IntCreate(cmd, &srv.SSHPort, &createErr)
	TLSPort.IntCreate(cmd, &srv.TLSPort, &createErr)
	Provider.StringCreate(cmd, &srv.Provider, org.Provider, &createErr)
	BackupDays.IntCreate(cmd, &srv.BackupDays, &createErr)
	BackupWeeks.IntCreate(cmd, &srv.BackupWeeks, &createErr)
	BackupMonths.IntCreate(cmd, &srv.BackupMonths, &createErr)
	BackupHour.IntCreate(cmd, &srv.BackupHour, &createErr)
	BackupMinute.IntCreate(cmd, &srv.BackupMinute, &createErr)

	if createErr != nil {
		return createErr
	}

	if srv.Volume != "" {
		path := lyt.ToolsPath()
		mount := protocol.Mount{
			Backend: "hetzner",
			Volume:  srv.Volume,
			Path:    path,
		}
		srv.Mounts = append(srv.Mounts, mount)
	}

	if fqdn == org.MailFQDN() {
		srv.OpenFirewall(true)
	} else {
		srv.OpenFirewall(false)
		srv.AppsPort = srv.FindUnusedPort()
	}

	candidate := *org
	candidate.Servers = slices.Concat(org.Servers, []resource.Server{srv})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	msg := "generating mTLS certificates"
	ui.Record("%s %s", ui.PrefixAction, msg)
	mtls, err := transport.Generate(fqdn)
	if err != nil {
		return err
	}
	srv.Transport = *mtls

	ui.Action(fmt.Sprintf("creating server %q", fqdn))
	ui.Print(ui.String())

	candidate.Servers[len(candidate.Servers)-1] = srv
	org.Servers = candidate.Servers
	sort.Slice(org.Servers, func(i, j int) bool {
		return org.Servers[i].FQDN() < org.Servers[j].FQDN()
	})

	if err := org.SaveOrganizationForServer(srv.FQDN()); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("server %q has been created", srv.FQDN()))

	return nil
}
