package server

import (
	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/spf13/cobra"
)

const (
	DefaultSSHPort = 22
)

var (
	Baseline = resource.StringFlag{
		Name:  "baseline",
		Field: "Baseline",
		Usage: "operating environment for this production server",
		Valid: baseline.ValidateBaseline,
	}

	IPv4 = resource.StringFlag{
		Name:  "ipv4",
		Field: "IPv4Addr",
		Usage: "IPv4 address for the new server",
	}
	IPv6 = resource.StringFlag{
		Name:  "ipv6",
		Field: "IPv6Addr",
		Usage: "IPv6 address for the new server",
	}

	Volume = resource.StringFlag{
		Name:  "volume",
		Field: "Volume",
		Usage: "add a Hetzner Cloud Volume for /var/gd-tools",
		Hide:  true,
	}
	Swap = resource.StringFlag{
		Name:  "swap",
		Field: "SwapSize",
		Usage: "create or verify swapfile, e.g. '4G'",
	}

	SSHPort = resource.IntFlag{
		Name:  "ssh-port",
		Field: "SSHPort",
		Usage: "port for the SSH driven preparation phase",
		Valid: resource.ValidatePort,
	}
	TLSPort = resource.IntFlag{
		Name:  "tls-port",
		Field: "TLSPort",
		Usage: "port for the mTLS driven deployment phase",
		Valid: resource.ValidatePort,
	}

	Provider = resource.StringFlag{
		Name:  "provider",
		Field: "Provider",
		Usage: "default DNS provider (cloudflare|hetzner|ionos)",
	}

	CAA = resource.StringFlag{
		Name:  "caa",
		Field: "CAA",
		Usage: "CAA certificate authorities, comma separated",
	}

	BackupDays = resource.IntFlag{
		Name:  "backup-days",
		Field: "BackupDays",
		Usage: "how many days to keep before purging",
	}
	BackupWeeks = resource.IntFlag{
		Name:  "backup-weeks",
		Field: "BackupWeeks",
		Usage: "how many weeks to keep before purging",
	}
	BackupMonths = resource.IntFlag{
		Name:  "backup-months",
		Field: "BackupMonths",
		Usage: "how many months to keep before purging",
	}
	BackupHour = resource.IntFlag{
		Name:  "backup-hour",
		Field: "BackupHout",
		Usage: "backup hour, usually at night",
	}
	BackupMinute = resource.IntFlag{
		Name:  "backup-minute",
		Field: "BackupMinute",
		Usage: "backup minute, usually at night",
	}
)

func addCommonFlags(cmd *cobra.Command, org *resource.Organization) {
	IPv4.StringAdd(cmd, "")
	IPv6.StringAdd(cmd, "")

	SSHPort.IntAdd(cmd, DefaultSSHPort)
	TLSPort.IntAdd(cmd, transport.DefaultTLSPort)

	BackupDays.IntAdd(cmd, 7)
	BackupWeeks.IntAdd(cmd, 4)
	BackupMonths.IntAdd(cmd, 12)
	BackupHour.IntAdd(cmd, 3)
	BackupMinute.IntAdd(cmd, 30)

	CAA.StringAdd(cmd, org.CAA)
	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)
}

func addCreateFlags(cmd *cobra.Command, org *resource.Organization) {
	Baseline.StringAdd(cmd, baseline.DefaultBaseline)

	Volume.StringAdd(cmd, "")
	Swap.StringAdd(cmd, "")
}

func addUpdateFlags(cmd *cobra.Command, org *resource.Organization) {
	// nothing to see here
}
