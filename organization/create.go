package organization

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

const (
	DefaultMailPort = 587

	OrganizationPrivateKeyFile = "organization.priv"
	OrganizationPublicKeyFile  = "organization.pub"
	ACMEAccountKeyFile         = "acme_account.key"

	DefaultAdminName  = protocol.DefaultOrganization + " Admin"
	DefaultAdminLocal = "admin"
	DefaultRelayName  = protocol.DefaultOrganization + " Relay"
	DefaultRelayLocal = "relay"

	DefaultAccountOffset = "-6.0"
	DefaultDomainOffset  = "-3.0"
)

const createOrganizationDescribe = `Create a new organization.

The organization is used as the basis for all gd-tools servers, domains and
applications within this organization.

The command writes organization.json in the working directory.
The deployment key pair is stored as organization.priv and organization.pub.
The ACME account key is stored as acme_account.key.

You must provide at least:
  --name    The free-form name of your organization
  --origin  The primary domain, home for the mail hub

The organization's origin also defines its primary email domain.
The primary domain must be created before the first mail server can be deployed.

Examples:
  gdt create organization \
    --name "Widgets Inc." \
    --origin widgets.com

  gdt create organization \
    --name "Example Widgets LLC" \
    --origin example-widgets.org \
    --language en \
    --region US

All other values have intuitive defaults and can be omitted.

Use 'gdt update organization' to change selected values.`

func CreateOrganizationCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "Initialize a new organization",
		Long:  createOrganizationDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return createOrganizationRun(lyt, cmd)
		},
	}

	organizationCommonFlags(cmd)
	organizationCreateFlags(cmd)

	return cmd
}

// createOrganizationRun prepares a new organization.
func createOrganizationRun(lyt *layout.Layout, cmd *cobra.Command) error {
	exists, err := lyt.Exists(resource.OrganizationFile)
	if err != nil {
		return fmt.Errorf("check organization file %q: %w", resource.OrganizationFile, err)
	}
	if exists {
		return fmt.Errorf("organization file %q already exists in the working directory", resource.OrganizationFile)
	}

	now := time.Now().Unix()
	org := resource.Organization{
		Layout:    lyt,
		CreatedAt: now,
		UpdatedAt: now,

		Domains:  []resource.Domain{},
		Accounts: []resource.Account{},

		Nextclouds:  []resource.Nextcloud{},
		WordPresses: []resource.WordPress{},
		Redirects:   []resource.Redirect{},
	}

	var createErr error
	ui.Reset()

	DisplayName.StringCreate(cmd, &org.DisplayName, "", &createErr)
	Origin.StringCreate(cmd, &org.Origin, "", &createErr)

	ImprintURL.StringCreate(cmd, &org.ImprintURL, "", &createErr)
	PrivacyURL.StringCreate(cmd, &org.PrivacyURL, "", &createErr)
	LogoFile.StringCreate(cmd, &org.LogoFile, "", &createErr)
	Favicon.StringCreate(cmd, &org.Favicon, "", &createErr)
	UbuntuPro.StringCreate(cmd, &org.UbuntuPro, "", &createErr)

	Timezone.StringCreate(cmd, &org.Timezone, protocol.DefaultTimezone, &createErr)
	Language.StringCreate(cmd, &org.Language, protocol.DefaultLanguage, &createErr)
	Region.StringCreate(cmd, &org.Region, protocol.DefaultRegion, &createErr)

	MailHost.StringCreate(cmd, &org.MailHost, resource.DefaultMailHost, &createErr)
	WebmailHost.StringCreate(cmd, &org.WebmailHost, resource.DefaultWebmailHost, &createErr)

	defaultAdmin := org.DisplayName + " Admin"
	AdminName.StringCreate(cmd, &org.AdminName, defaultAdmin, &createErr)
	AdminLocal.StringCreate(cmd, &org.AdminLocal, DefaultAdminLocal, &createErr)
	AdminPswd.StringCreate(cmd, &org.AdminPswd, protocol.CreatePassphrase(3), &createErr)

	defaultRelay := org.DisplayName + " Relay"
	RelayName.StringCreate(cmd, &org.RelayName, defaultRelay, &createErr)
	RelayLocal.StringCreate(cmd, &org.RelayLocal, DefaultRelayLocal, &createErr)
	RelayPswd.StringCreate(cmd, &org.RelayPswd, protocol.CreatePassphrase(3), &createErr)

	PostSRSdSecret.StringCreate(cmd, &org.PostSRSdSecret, protocol.CreatePassword(32), &createErr)

	Provider.StringCreate(cmd, &org.Provider, "", &createErr)
	CloudflareKey.StringCreate(cmd, &org.CloudflareKey, "", &createErr)
	HetznerKey.StringCreate(cmd, &org.HetznerKey, "", &createErr)
	IonosKey.StringCreate(cmd, &org.IonosKey, "", &createErr)

	Smtp2goAPIKey.StringCreate(cmd, &org.Smtp2goAPIKey, "", &createErr)
	Smtp2goHost.StringCreate(cmd, &org.Smtp2goHost, resource.DefaultSmtp2goHost, &createErr)
	Smtp2goUser.StringCreate(cmd, &org.Smtp2goUser, "", &createErr)
	Smtp2goPswd.StringCreate(cmd, &org.Smtp2goPswd, "", &createErr)

	SpamhausKey.StringCreate(cmd, &org.SpamhausKey, "", &createErr)
	SpamratsKey.StringCreate(cmd, &org.SpamratsKey, "", &createErr)
	AccountOffset.StringCreate(cmd, &org.AccountOffset, DefaultAccountOffset, &createErr)
	DomainOffset.StringCreate(cmd, &org.DomainOffset, DefaultDomainOffset, &createErr)

	if createErr != nil {
		return createErr
	}

	if org.LogoFile != "" {
		logoInfo, err := lyt.FS.Stat(org.LogoFile)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("logo file %q does not exist", org.LogoFile)
			}
			return fmt.Errorf("stat logo file %q: %w", org.LogoFile, err)
		}
		if !logoInfo.Mode().IsRegular() {
			return fmt.Errorf("logo file %q is not a regular file", org.LogoFile)
		}
	}

	privKey, pubKey, err := generateSSHKey(lyt, org.AdminEmail())
	if err != nil {
		return fmt.Errorf("prepare deployment SSH key for %q: %w", org.DisplayName, err)
	}
	org.DeployPrivate = privKey
	org.DeployPublic = pubKey

	ui.Record("%s %s", ui.PrefixAction, "generating ACME account key")
	if err := org.EnsureACMEAccountKey(); err != nil {
		return err
	}

	ui.Action(fmt.Sprintf("creating organization %q", org.DisplayName))
	ui.Print(ui.String())

	if err := org.SaveOrganization(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("organization %q has been created", org.DisplayName))

	return nil
}

// GenerateSSHKey creates an Ed25519 SSH key pair.
//
// It returns the private key in PEM format and the public key in authorized_keys format.
// Apart from returning the data, the key is also stored on disk.
// Upon creation, an existing key is used instead of generating a new one.
func generateSSHKey(lyt *layout.Layout, signer string) (string, string, error) {
	msg := "generating SSH key pair"
	ui.Record("%s %s", ui.PrefixAction, msg)

	privData, privErr := afero.ReadFile(lyt.FS, OrganizationPrivateKeyFile)
	pubData, pubErr := afero.ReadFile(lyt.FS, OrganizationPublicKeyFile)
	if privErr == nil && pubErr == nil {
		return string(privData), string(pubData), nil
	}

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generate ed25519 key: %w", err)
	}

	privateBlock, err := ssh.MarshalPrivateKey(privateKey, signer)
	if err != nil {
		return "", "", fmt.Errorf("marshal private key: %w", err)
	}

	privatePEM := pem.EncodeToMemory(privateBlock)
	if len(privatePEM) == 0 {
		return "", "", fmt.Errorf("encode private key: empty result")
	}

	publicSSHKey, err := ssh.NewPublicKey(publicKey)
	if err != nil {
		return "", "", fmt.Errorf("create public key: %w", err)
	}

	publicText := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(publicSSHKey)))
	if signer != "" {
		publicText += " " + signer
	}
	authorizedKey := publicText + "\n"

	if err := afero.WriteFile(lyt.FS, OrganizationPrivateKeyFile, privatePEM, 0o600); err != nil {
		return "", "", fmt.Errorf("write private key: %w", err)
	}
	if err := afero.WriteFile(lyt.FS, OrganizationPublicKeyFile, []byte(authorizedKey), 0o644); err != nil {
		return "", "", fmt.Errorf("write public key: %w", err)
	}

	return string(privatePEM), authorizedKey, nil
}
