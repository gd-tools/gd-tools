package domain

import (
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
)

var (
	DisplayName = resource.StringFlag{
		Name:  "display-name",
		Field: "DisplayName",
		Usage: "Name for Selfcare / Webmail interface",
	}

	ImprintURL = resource.StringFlag{
		Name:  "imprint-url",
		Field: "ImprintURL",
		Usage: "Imprint URL for the domain (Impressum)",
	}
	PrivacyURL = resource.StringFlag{
		Name:  "privacy-url",
		Field: "PrivacyURL",
		Usage: "Privacy URL for the domain (Datenschutzerklärung)",
	}

	Favicon = resource.StringFlag{
		Name:  "favicon",
		Field: "Favicon",
		Usage: "favicon image (PNG, JPEG or GIF; empty uses the organization icon)",
	}
	LogoFile = resource.StringFlag{
		Name:  "logo-file",
		Field: "LogoFile",
		Usage: "filename of the logo for the domain",
	}

	Short = resource.StringFlag{
		Name:  "short",
		Field: "V_Short",
		Usage: "short name for webmail docker container",
	}

	AdminName = resource.StringFlag{
		Name:  "admin-name",
		Field: "AdminName",
		Usage: "Domain administrator real name",
	}
	AdminLocal = resource.StringFlag{
		Name:  "admin-local",
		Field: "AdminLocal",
		Usage: "Domain administrator local email part",
	}
	AdminPswd = resource.StringFlag{
		Name:  "admin-password",
		Field: "AdminPswd",
		Usage: "domain admin password",
		Hide:  true,
	}

	CAA = resource.StringFlag{
		Name:  "caa",
		Field: "CAA",
		Usage: "CAA certificate authorities, comma separated",
	}

	DMARC = resource.StringFlag{
		Name:  "dmarc",
		Field: "DMARC",
		Usage: "DMARC policy",
	}
	MX = resource.StringFlag{
		Name:  "mx",
		Field: "MX",
		Usage: "MX record(s) prio:fqdn[,...]",
	}
	SPF = resource.StringFlag{
		Name:  "includes",
		Field: "Includes",
		Usage: "additional SPF includes, comma separated",
	}
	DKIM = resource.StringFlag{
		Name:  "dkim-selector",
		Field: "V_DKIM",
		Usage: "local DKIM selector",
	}

	Provider = resource.StringFlag{
		Name:  "provider",
		Field: "DNS provider",
		Usage: dns.ActualProvider,
	}

	Smtp2go = resource.BoolFlag{
		Name:  "smtp2go",
		Field: "Smtp2go",
		Usage: "send emails using SMTP2GO.com as relay",
	}
	Legacy = resource.BoolFlag{
		Name:  "legacy",
		Field: "Legacy",
		Usage: "include legacy names (imap/smtp)",
	}

	Alias = resource.StringFlag{
		Name:  "alias",
		Field: "Alias",
		Usage: "additional alias, e.g. 'email'",
	}
)
