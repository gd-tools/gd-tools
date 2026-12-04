package nextcloud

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
		Usage: "Nextcloud version to be installed",
	}

	SubDir = resource.StringFlag{
		Name:  "subdir",
		Field: "SubDir",
		Usage: "subdirectory as part of URL",
	}

	Password = resource.StringFlag{
		Name:  "password",
		Field: "Password",
		Usage: "password for the MySQL database",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}

	Instance = resource.StringFlag{
		Name:  "instance",
		Field: "Instance",
		Usage: "instance-id",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}

	Salt = resource.StringFlag{
		Name:  "salt",
		Field: "Salt",
		Usage: "password salt",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}

	Secret = resource.StringFlag{
		Name:  "secret",
		Field: "Secret",
		Usage: "base for various secret values",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}

	Language = resource.StringFlag{
		Name:  "language",
		Field: "Language",
		Usage: "language, e.g. de",
		Must:  true,
	}
	Region = resource.StringFlag{
		Name:  "region",
		Field: "Region",
		Usage: "region, e.g. DE",
		Must:  true,
	}
)
