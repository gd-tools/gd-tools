package owncloud

import (
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
)

var (
	Server = resource.StringFlag{
		Name:  "server",
		Field: "ServerFQDN",
		Usage: "FQDN of the hosting server",
		Valid: resource.ValidateNotEmpty,
	}

	Short = resource.StringFlag{
		Name:  "short",
		Field: "V_Short",
		Usage: "short name for docker container",
	}

	Admin = resource.StringFlag{
		Name:  "admin",
		Field: "Admin",
		Usage: "Administrator login",
	}

	Provider = resource.StringFlag{
		Name:  "provider",
		Field: "Provider",
		Usage: dns.ActualProvider,
	}

	Version = resource.StringFlag{
		Name:  "version",
		Field: "Version",
		Usage: "ownCloud version to be installed",
	}
)
