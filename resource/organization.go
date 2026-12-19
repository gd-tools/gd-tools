package resource

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/go-acme/lego/certcrypto"
	"github.com/spf13/afero"
	"golang.org/x/crypto/ssh"
)

const (
	OrganizationFile = "organization.json"

	OrganizationPrivateKeyFile = "organization.priv"
	OrganizationPublicKeyFile  = "organization.pub"
	ACMEAccountKeyFile         = "acme_account.key"

	TimeFormat = "2006-01-02 15:04:05"

	DefaultMailHost    = "mail"
	DefaultWebmailHost = "webmail"

	DefaultCAA = "letsencrypt.org,sectigo.com"

	DefaultSmtp2goHost = "mail-eu2.smtp2go.com"
)

// AppDock is the common info for Docker apps.
type AppDock struct {
	Short string `json:"short"`
	Port  int    `json:"port"`

	V_Short string `json:"-"`
	FQDN    string `json:"-"`
}

// AppHeader is the common info for Docker apps.
type AppHeader struct {
	Layout       *layout.Layout `json:"-"`
	Organization *Organization  `json:"-"`
	Server       *Server        `json:"-"`

	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	HostName   string `json:"host_name"`
	DomainName string `json:"domain_name"`
	V_Server   string `json:"-"`
	ServerFQDN string `json:"server_fqdn"`
	Version    string `json:"version"`

	AppDock

	Language string `json:"language"`
	Region   string `json:"region"`

	Provider string `json:"provider"`
}

// Organization is the complete confidential description of an organization.
//
// It contains configuration, passwords, API keys and other credentials.
// The complete Organization may be stored, imported, exported and handed over
// as one atomic confidential artifact.
type Organization struct {
	// Runtime header
	Layout      *layout.Layout `json:"-"`
	CurrentFQDN string         `json:"-"`

	// The persistent content starts here.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	DisplayName string `json:"display_name"`
	Origin      string `json:"origin"`
	ImprintURL  string `json:"imprint_url"`
	PrivacyURL  string `json:"privacy_url"`
	LogoFile    string `json:"logo_file"`
	Favicon     string `json:"favicon"`
	UbuntuPro   string `json:"ubuntu_pro"`

	Timezone string `json:"timezone"`
	Language string `json:"language"`
	Region   string `json:"region"`

	// Deploy key, used for SSH communication
	DeployPrivate string `json:"deploy_private"`
	DeployPublic  string `json:"deploy_public"`

	// ACME account key, used for obtaining certificates
	ACMEAccountKey string `json:"acme_account_key"`

	// Admin and Relay user
	AdminName  string `json:"admin_name"`
	AdminLocal string `json:"admin_local"`
	AdminPswd  string `json:"admin_pswd"`
	RelayName  string `json:"relay_name"`
	RelayLocal string `json:"relay_local"`
	RelayPswd  string `json:"relay_pswd"`

	// Host names for the primary email server
	MailHost    string `json:"mail_host"`
	WebmailHost string `json:"webmail_host"`

	// PostSRSd secret, used by the mail hub for sender rewriting
	PostSRSdSecret string `json:"postsrsd_secret"`

	// DNS provider and credentials
	Provider      string `json:"provider"`
	CloudflareKey string `json:"cloudflare_key"`
	HetznerKey    string `json:"hetzner_key"`
	IonosKey      string `json:"ionos_key"`

	// Allowed Certification authorities
	CAA string `json:"caa"`

	// SMTP2GO relay configuration
	Smtp2goAPIKey string `json:"smtp2go_api_key"`
	Smtp2goHost   string `json:"smtp2go_host"`
	Smtp2goUser   string `json:"smtp2go_user"`
	Smtp2goPswd   string `json:"smtp2go_pswd"`

	// rspamd configuration
	SpamhausKey   string `json:"spamhaus_key"`
	SpamratsKey   string `json:"spamrats_key"`
	AccountOffset string `json:"account_offset"`
	DomainOffset  string `json:"domain_offset"`

	// Email related resources (includes Roundcube on Docker)
	Freemailers []string  `json:"freemailers"`
	Domains     []Domain  `json:"domains"`
	Accounts    []Account `json:"accounts"`

	// Servers belonging to the organization
	Servers    []Server `json:"servers"`
	MailServer *Server  `json:"-"`

	// Registered FQDNs to avoid collisions
	UsedFQDNs map[string]bool `json:"-"`

	// Cloud applications (Docker)
	Nextclouds []Nextcloud `json:"nextclouds"`

	// CMS applications (Docker)
	WordPresses []WordPress `json:"word_presses"`

	// Other resources (Docker)

	// Other resources (Non-Docker)
	Redirects []Redirect `json:"redirects"`
}

// The current organization, loaded once for all subcommands.
var (
	currentOrganization *Organization
)

func SetCurrentOrganization(org *Organization) {
	currentOrganization = org
}

func GetCurrentOrganization() *Organization {
	return currentOrganization
}

// Locale returns the configured language and region.
func (org Organization) Locale() string {
	return protocol.MakeLocale(org.Language, org.Region)
}

// RegisterFQDN adds a FQDN to the organization and prevents duplicates.
func (org Organization) RegisterFQDN(fqdn string) error {
	if org.UsedFQDNs[fqdn] {
		return fmt.Errorf("duplicate FQDN %q in %s", fqdn, OrganizationFile)
	}

	org.UsedFQDNs[fqdn] = true
	return nil
}

// Each organization has an infrastructure anchor.
func (org Organization) MailFQDN() string {
	return protocol.MakeFQDN(org.MailHost, org.Origin)
}

func (org Organization) WebmailFQDN() string {
	return protocol.MakeFQDN(org.WebmailHost, org.Origin)
}

// AdminEmail returns the admin email.
func (org Organization) AdminEmail() string {
	return org.AdminLocal + "@" + org.Origin
}

// PostmasterEmail returns the fixed postmaster email (an alias for admin).
func (org Organization) PostmasterEmail() string {
	return "postmaster@" + org.Origin
}

// RelayEmail returns the relay email.
func (org Organization) RelayEmail() string {
	return org.RelayLocal + "@" + org.Origin
}

// MakeShort returns reasonable names for Docker container.
func MakeShort(s string) string {
	s = strings.ToLower(s)

	var b strings.Builder
	dash := false

	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
			continue
		}

		if b.Len() > 0 && !dash {
			b.WriteByte('-')
			dash = true
		}
	}

	return strings.TrimRight(b.String(), "-")
}

// GetEmptyOrganization returns a minimal structure for help texts.
func GetEmptyOrganization() *Organization {
	return &Organization{
		Layout: layout.Prod(),

		Origin:      protocol.DefaultOrigin,
		CurrentFQDN: protocol.MakeFQDN(DefaultMailHost, protocol.DefaultOrigin),

		Language: protocol.DefaultLanguage,
		Region:   protocol.DefaultRegion,

		UsedFQDNs: make(map[string]bool),
	}
}

// GetOrganization returns the current (or an empty) organization.
// If required is true, a missing organization results in an error.
func GetOrganization(required bool) (*Organization, error) {
	if org := GetCurrentOrganization(); org != nil {
		return org, nil
	}

	if required {
		return nil, fmt.Errorf("missing organization.json - check 'gdt create organization'")
	}

	return GetEmptyOrganization(), nil
}

// TryLoadOrganization loads the current organization if there is one.
//
// The complete resource tree is loaded into memory.
// Runtime references are initialized.
func TryLoadOrganization(lyt *layout.Layout) (*Organization, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	// Load the entire organization into memory.
	var org Organization
	if err := LoadJSON(lyt.FS, OrganizationFile, &org); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	org.Layout = lyt
	org.UsedFQDNs = make(map[string]bool)

	// Ensure mail orientated default values.
	if org.MailHost == "" {
		org.MailHost = DefaultMailHost
	}
	if org.WebmailHost == "" {
		org.WebmailHost = DefaultWebmailHost
	}

	if org.AdminName == "" {
		org.AdminName = org.DisplayName + " Admin"
	}
	if org.AdminLocal == "" {
		org.AdminLocal = "admin"
	}
	if org.AdminPswd == "" {
		org.AdminPswd = protocol.CreatePassphrase(3)
	}

	if org.RelayName == "" {
		org.RelayName = org.DisplayName + " Relay"
	}
	if org.RelayLocal == "" {
		org.RelayLocal = "relay"
	}
	if org.RelayPswd == "" {
		org.RelayPswd = protocol.CreatePassphrase(3)
	}

	if org.CAA == "" {
		org.CAA = DefaultCAA
	}

	if err := org.EnsureSSHKey(); err != nil {
		return nil, err
	}

	if err := org.EnsureACMEAccountKey(); err != nil {
		return nil, err
	}

	// Resolve runtime references within the organization.
	if err := org.LoadAllServers(); err != nil {
		return nil, err
	}
	org.LoadCurrentServer()

	if err := org.LoadAllDomains(); err != nil {
		return nil, err
	}
	if err := org.LoadAllAccounts(); err != nil {
		return nil, err
	}

	if err := org.LoadAllFreemailers(); err != nil {
		return nil, err
	}

	if err := org.LoadAllNextclouds(); err != nil {
		return nil, err
	}

	if err := org.LoadAllWordPresses(); err != nil {
		return nil, err
	}

	if err := org.LoadAllRedirects(); err != nil {
		return nil, err
	}

	// All application and webmail ports must be registered before checking for collisions.
	for index := range org.Servers {
		srv := &org.Servers[index]
		if err := srv.ValidateAppPorts(); err != nil {
			return nil, err
		}
	}

	// Save the sanitized organization - this is idempotent.
	if err := org.SaveOrganization(); err != nil {
		return nil, err
	}

	// Make DNS credentials available to the provider implementations.
	if org.CloudflareKey != "" {
		dns.SetCloudflareToken(org.CloudflareKey)
	}
	if org.HetznerKey != "" {
		dns.SetHetznerToken(org.HetznerKey)
	}
	if org.IonosKey != "" {
		dns.SetIonosToken(org.IonosKey)
	}

	if org.Smtp2goAPIKey != "" {
		dns.SetSmtp2goAPIKey(org.Smtp2goAPIKey)
	}

	if ui.Verbose() {
		ui.Verified(fmt.Sprintf("loaded organization %q", org.DisplayName))
	}

	return &org, nil
}

// SaveOrganization writes the repository JSON.
func (org *Organization) SaveOrganization() error {
	if org == nil {
		panic("missing Organization in SaveOrganization()")
	}
	if org.Layout == nil {
		panic("missing Layout in SaveOrganization()")
	}

	if org.CAA == "" {
		org.CAA = DefaultCAA
	}

	if org.Servers == nil {
		org.Servers = []Server{}
	}

	if org.Domains == nil {
		org.Domains = []Domain{}
	}
	if org.Accounts == nil {
		org.Accounts = []Account{}
	}

	if err := org.LoadAllFreemailers(); err != nil {
		return err
	}

	if org.Nextclouds == nil {
		org.Nextclouds = []Nextcloud{}
	}

	if org.WordPresses == nil {
		org.WordPresses = []WordPress{}
	}

	if org.Redirects == nil {
		org.Redirects = []Redirect{}
	}

	if _, err := SaveJSON(org.Layout.FS, OrganizationFile, org); err != nil {
		return err
	}

	if err := org.SaveCurrentServer(""); err != nil {
		return err
	}

	return nil
}

// EnsureSSHKey creates an Ed25519 SSH key pair.
//
// It stores the private key in PEM format and the public key in authorized_keys format.
// Apart from setting the data, the key is also stored on disk.
// Upon creation, an existing key is used instead of generating a new one.
func (org *Organization) EnsureSSHKey() error {
	if org == nil {
		panic("missing Organization in EnsureSSHKey()")
	}
	signer := org.AdminEmail()

	if org.Layout == nil {
		panic("missing Layout in EnsureSSHKey()")
	}
	lyt := org.Layout

	privData, privErr := afero.ReadFile(lyt.FS, OrganizationPrivateKeyFile)
	pubData, pubErr := afero.ReadFile(lyt.FS, OrganizationPublicKeyFile)
	if privErr == nil && pubErr == nil {
		org.DeployPrivate = string(privData)
		org.DeployPublic = string(pubData)
		return nil
	}

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate ed25519 key: %w", err)
	}

	privateBlock, err := ssh.MarshalPrivateKey(privateKey, signer)
	if err != nil {
		return fmt.Errorf("marshal private key: %w", err)
	}

	privatePEM := pem.EncodeToMemory(privateBlock)
	if len(privatePEM) == 0 {
		return fmt.Errorf("encode private key: empty result")
	}

	publicSSHKey, err := ssh.NewPublicKey(publicKey)
	if err != nil {
		return fmt.Errorf("create public key: %w", err)
	}

	publicText := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(publicSSHKey)))
	if signer != "" {
		publicText += " " + signer
	}
	authorizedKey := publicText + "\n"

	if err := afero.WriteFile(lyt.FS, OrganizationPrivateKeyFile, privatePEM, 0o600); err != nil {
		return fmt.Errorf("write private key: %w", err)
	}
	if err := afero.WriteFile(lyt.FS, OrganizationPublicKeyFile, []byte(authorizedKey), 0o644); err != nil {
		return fmt.Errorf("write public key: %w", err)
	}

	org.DeployPrivate = string(privatePEM)
	org.DeployPublic = authorizedKey

	return nil
}

// EnsureACMEAccountKey creates an RSA private key for the ACME account.
//
// It stores the private key in PEM format and stores it on disk.
// An existing key is reused instead of generating a new one.
func (org *Organization) EnsureACMEAccountKey() error {
	if org == nil {
		panic("missing Organization in EnsureACMEAccountKey()")
	}
	if org.Layout == nil {
		panic("missing Layout in EnsureACMEAccountKey()")
	}

	data, err := afero.ReadFile(org.Layout.FS, ACMEAccountKeyFile)
	if err == nil {
		if _, err := certcrypto.ParsePEMPrivateKey(data); err != nil {
			return fmt.Errorf("parse ACME account key: %w", err)
		}
		org.ACMEAccountKey = string(data)
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("read ACME account key: %w", err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("generate RSA key: %w", err)
	}

	privatePEM := certcrypto.PEMEncode(key)
	if err := afero.WriteFile(org.Layout.FS, ACMEAccountKeyFile, privatePEM, 0o600); err != nil {
		return fmt.Errorf("write ACME account key: %w", err)
	}

	org.ACMEAccountKey = string(privatePEM)

	return nil
}
