package wordpress

import (
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
)

var (
	Server = resource.StringFlag{
		Name: "server", Field: "ServerFQDN", Usage: "FQDN of the hosting server",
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
		Usage: "WordPress version to be installed",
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
	Title = resource.StringFlag{
		Name:  "title",
		Field: "Title",
		Usage: "title for this new WordPress site",
	}
	AuthorName = resource.StringFlag{
		Name:  "author-name",
		Field: "AuthorName",
		Usage: "main author for this new WordPress site",
	}
	AuthorEmail = resource.StringFlag{
		Name:  "author-email",
		Field: "AuthorEmail",
		Usage: "email address of main author",
	}
	AuthorPswd = resource.StringFlag{
		Name:  "author-pswd",
		Field: "AuthorPswd",
		Usage: "password for main author",
		Hide:  true,
	}

	Password = resource.StringFlag{
		Name:  "password",
		Field: "Password",
		Usage: "password for the MySQL database",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}
	Salt = resource.StringFlag{
		Name:  "salt",
		Field: "Salt",
		Usage: "base for various secret values",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}
)
