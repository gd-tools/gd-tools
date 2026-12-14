package seafile

import (
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

var (
	serverFlag = resource.StringFlag{
		Name:  "server",
		Field: "ServerFQDN",
		Usage: "FQDN of the hosting server",
		Valid: resource.ValidateNotEmpty,
	}
	shortFlag = resource.StringFlag{
		Name:  "short",
		Field: "V_Short",
		Usage: "short name for docker container",
	}
	adminFlag = resource.StringFlag{
		Name:  "admin",
		Field: "Admin",
		Usage: "administrator email and library owner",
		Valid: protocol.ValidateEmailAddress,
	}
	versionFlag = resource.StringFlag{
		Name:  "version",
		Field: "Version",
		Usage: "Seafile Professional version series",
		Valid: resource.ValidateSeafileVersion,
	}
	languageFlag = resource.StringFlag{
		Name:  "language",
		Field: "Language",
		Usage: "language, e.g. de",
		Must:  true,
	}
	regionFlag = resource.StringFlag{
		Name:  "region",
		Field: "Region",
		Usage: "region, e.g. DE",
		Must:  true,
	}
	providerFlag = resource.StringFlag{
		Name:  "provider",
		Field: "Provider",
		Usage: dns.ActualProvider,
	}
)
