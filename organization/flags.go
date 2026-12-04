package organization

import (
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

var (
	DisplayName = resource.StringFlag{
		Name:  "name",
		Field: "Name",
		Usage: "Name of your organization",
		Valid: validateBasics,
	}
	Origin = resource.StringFlag{
		Name:  "origin",
		Field: "Origin",
		Usage: "Primary internet domain of your organization",
		Valid: validateOrigin,
	}

	UbuntuPro = resource.StringFlag{
		Name:  "ubuntu-pro",
		Field: "UbuntuPro",
		Usage: "Ubuntu Pro subscription key (see https://ubuntu.com/pro)",
		Hide:  true,
	}
	ImprintURL = resource.StringFlag{
		Name:  "imprint-url",
		Field: "ImprintURL",
		Usage: "Imprint URL for the organization (Impressum)",
	}
	PrivacyURL = resource.StringFlag{
		Name:  "privacy-url",
		Field: "PrivacyURL",
		Usage: "Privacy URL for the organization (Datenschutzerklärung)",
	}
	Favicon = resource.StringFlag{
		Name:  "favicon",
		Field: "Favicon",
		Usage: "favicon image (PNG, JPEG or GIF; empty uses no custom icon)",
	}
	LogoFile = resource.StringFlag{
		Name:  "logo-file",
		Field: "LogoFile",
		Usage: "filename of the logo for the organization",
	}

	Timezone = resource.StringFlag{
		Name:  "timezone",
		Field: "Timezone",
		Usage: "Timezone, e.g. Europe/Berlin",
		Must:  true,
	}
	Language = resource.StringFlag{
		Name:  "language",
		Field: "Language",
		Usage: "End-user language (de or en)",
		Valid: ui.ValidateLanguage,
		Must:  true,
	}
	Region = resource.StringFlag{
		Name:  "region",
		Field: "Region",
		Usage: "Region, e.g. DE",
		Must:  true,
	}

	MailHost = resource.StringFlag{
		Name:  "mail-host",
		Field: "MailHost",
		Usage: "hostname for the mail and selfcare server",
		Must:  true,
	}
	WebmailHost = resource.StringFlag{
		Name:  "webmail-host",
		Field: "WebmailHost",
		Usage: "hostname for the webmail server",
		Must:  true,
	}

	AdminName = resource.StringFlag{
		Name:  "admin-name",
		Field: "AdminName",
		Usage: "System administrator name",
	}
	AdminLocal = resource.StringFlag{
		Name:  "admin-local",
		Field: "AdminLocal",
		Usage: "System administrator email local part",
	}
	AdminPswd = resource.StringFlag{
		Name:  "admin-password",
		Field: "AdminPswd",
		Usage: "System administrator password",
		Hide:  true,
	}

	RelayName = resource.StringFlag{
		Name:  "relay-name",
		Field: "RelayName",
		Usage: "Relay user name",
	}
	RelayLocal = resource.StringFlag{
		Name:  "relay-local",
		Field: "RelayLocal",
		Usage: "Relay user email local part",
	}
	RelayPswd = resource.StringFlag{
		Name:  "relay-password",
		Field: "RelayPswd",
		Usage: "Relay user password",
		Hide:  true,
	}

	PostSRSdSecret = resource.StringFlag{
		Name:  "postsrsd-secret",
		Field: "PostSRSdSecret",
		Usage: "secret key for Sender Rewriting Scheme (SRS)",
		Hide:  true,
	}

	AppPassword = resource.StringFlag{
		Name:  "app-password",
		Field: "AppPassword",
		Usage: "LDAP administrator password for application integration",
		Hide:  true,
	}

	Provider = resource.StringFlag{
		Name:  "provider",
		Field: "Provider",
		Usage: "Standard DNS provider (cloudflare|hetzner|ionos)",
	}
	CloudflareKey = resource.StringFlag{
		Name:  "cloudflare-key",
		Field: "CloudflareKey",
		Usage: "Cloudflare DNS API key (see https://developers.cloudflare.com/api/)",
		Hide:  true,
	}
	HetznerKey = resource.StringFlag{
		Name:  "hetzner-key",
		Field: "HetznerKey",
		Usage: "Hetzner Cloud API key (see https://docs.hetzner.cloud/)",
		Hide:  true,
	}
	IonosKey = resource.StringFlag{
		Name:  "ionos-key",
		Field: "IonosKey",
		Usage: "IONOS DNS API key (see https://developer.hosting.ionos.de/docs/getstarted)",
		Hide:  true,
	}

	Smtp2goAPIKey = resource.StringFlag{
		Name:  "smtp2go-api-key",
		Field: "Smtp2goAPIKey",
		Usage: "SMTP2GO API key (see https://developers.smtp2go.com/docs/smtp-relay)",
		Hide:  true,
	}
	Smtp2goHost = resource.StringFlag{
		Name:  "smtp2go-host",
		Field: "Smtp2goHost",
		Usage: "SMTP2GO relay host",
	}
	Smtp2goUser = resource.StringFlag{
		Name:  "smtp2go-user",
		Field: "Smtp2goUser",
		Usage: "SMTP2GO SASL user name",
	}
	Smtp2goPswd = resource.StringFlag{
		Name:  "smtp2go-password",
		Field: "Smtp2goPswd",
		Usage: "SMTP2GO SASL user password",
		Hide:  true,
	}

	SpamhausKey = resource.StringFlag{
		Name:  "spamhaus-key",
		Field: "SpamhausKey",
		Usage: "Spamhaus DQS key (see https://www.spamhaus.com/data/spam-data/)",
		Hide:  true,
	}
	SpamratsKey = resource.StringFlag{
		Name:  "spamrats-key",
		Field: "SpamratsKey",
		Usage: "SpamRATS API key (see https://spamrats.com/lists.php)",
		Hide:  true,
	}

	AccountOffset = resource.StringFlag{
		Name:  "accounts-offset",
		Field: "AccountOffset",
		Usage: "Score offset for whitelisted accounts",
	}
	DomainOffset = resource.StringFlag{
		Name:  "domain-offset",
		Field: "DomainOffset",
		Usage: "Score offset for whitelisted domains",
	}
)

func organizationCommonFlags(cmd *cobra.Command) {
	DisplayName.StringAdd(cmd, "")
	UbuntuPro.StringAdd(cmd, "")
	ImprintURL.StringAdd(cmd, "")
	PrivacyURL.StringAdd(cmd, "")
	LogoFile.StringAdd(cmd, "")
	Favicon.StringAdd(cmd, "")

	AdminName.StringAdd(cmd, "")
	AdminPswd.StringAdd(cmd, "")
	RelayName.StringAdd(cmd, "")
	RelayPswd.StringAdd(cmd, "")

	PostSRSdSecret.StringAdd(cmd, "")
	AppPassword.StringAdd(cmd, "")

	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)

	CloudflareKey.StringAdd(cmd, "")
	HetznerKey.StringAdd(cmd, "")
	IonosKey.StringAdd(cmd, "")

	Smtp2goAPIKey.StringAdd(cmd, "")
	Smtp2goHost.StringAdd(cmd, resource.DefaultSmtp2goHost)
	Smtp2goUser.StringAdd(cmd, "")
	Smtp2goPswd.StringAdd(cmd, "")

	SpamhausKey.StringAdd(cmd, "")
	SpamratsKey.StringAdd(cmd, "")
}

func organizationCreateFlags(cmd *cobra.Command) {
	Origin.StringAdd(cmd, "")

	MailHost.StringAdd(cmd, resource.DefaultMailHost)
	WebmailHost.StringAdd(cmd, resource.DefaultWebmailHost)

	Timezone.StringAdd(cmd, protocol.DefaultTimezone)
	Language.StringAdd(cmd, protocol.DefaultLanguage)
	Region.StringAdd(cmd, protocol.DefaultRegion)

	AdminLocal.StringAdd(cmd, "")
	RelayLocal.StringAdd(cmd, "")

	AccountOffset.StringAdd(cmd, DefaultAccountOffset)
	DomainOffset.StringAdd(cmd, DefaultDomainOffset)
}

func organizationUpdateFlags(cmd *cobra.Command) {
	Timezone.StringAdd(cmd, "")
	Language.StringAdd(cmd, "")
	Region.StringAdd(cmd, "")

	AccountOffset.StringAdd(cmd, "")
	DomainOffset.StringAdd(cmd, "")

	// TODO add bool flag to update --ssh-key
}

// validateBasics ensures a valid organization name and origin.
func validateBasics(name string, valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateBasics()")
	}

	value := strings.TrimSpace(*valuePtr)

	if value == "" {
		return fmt.Errorf("%s must not be empty", name)
	}

	if *valuePtr == protocol.DefaultOrganization || *valuePtr == protocol.DefaultOrigin {
		return fmt.Errorf("%s must not use the default placeholder value", name)
	}

	return nil
}

func validateOrigin(name string, valuePtr *string) error {
	if err := validateBasics(name, valuePtr); err != nil {
		return err
	}
	if err := resource.ValidateDomainName(valuePtr); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return validateBasics(name, valuePtr)
}
