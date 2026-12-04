package resource

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const (
	OrganizationFile = "organization.json"

	TimeFormat = "2006-01-02 15:04:05"

	DefaultMailHost    = "mail"
	DefaultWebmailHost = "webmail"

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
	ServerFQDN string `json:"server_fqdn"`
	Version    string `json:"version"`

	// App admin (app.User)
	Admin string `json:"admin"`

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
	Layout        *layout.Layout `json:"-"`
	CurrentServer string         `json:"-"`

	// The persistent content starts right here.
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

	// Application users and groups, via LDAP
	AppPassword string      `json:"app_password"`
	AppUsers    []app.User  `json:"app_users"`
	AppGroups   []app.Group `json:"app_groups"`

	// Registered Docker infos to avoid collisions
	AppDocks []*AppDock `json:"-"`

	// Servers belonging to the organization
	Servers    []Server `json:"servers"`
	MailServer *Server  `json:"-"`
	HelpFQDN   string   `json:"-"`

	Domains     []Domain     `json:"domains"`
	Accounts    []Account    `json:"accounts"`
	Reputations []Reputation `json:"reputations"`

	Nextclouds []Nextcloud `json:"nextclouds"`
	OwnClouds  []OwnCloud  `json:"own_clouds"`

	WordPresses []WordPress `json:"word_presses"`

	Redirects []Redirect `json:"redirects"`
}

// The current organization is loaded once for all subcommands.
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

// BaseDN returns the LDAP base DN derived from the organization origin.
func (org Organization) BaseDN() string {
	parts := strings.Split(strings.TrimSuffix(org.Origin, "."), ".")

	for i, part := range parts {
		parts[i] = "dc=" + part
	}

	return strings.Join(parts, ",")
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

// GetOrganization returns the current organization.
// If required is true, a missing organization results in an error.
func GetOrganization(required bool) (*Organization, error) {
	if org := GetCurrentOrganization(); org != nil {
		return org, nil
	}

	if required {
		return nil, fmt.Errorf("missing organization.json in the working directory - run 'gdt create organization' to create it")
	}

	return nil, nil
}

// TryLoadOrganization loads the current organization if there is one.
//
// The complete resource tree is loaded into memory.
// Runtime references are initialized.
func TryLoadOrganization(lyt *layout.Layout) (*Organization, error) {
	return tryLoadOrganization(lyt, true)
}

// TryLoadOrganizationReadOnly resolves the same resources without persisting defaults or selection.
func TryLoadOrganizationReadOnly(lyt *layout.Layout) (*Organization, error) {
	return tryLoadOrganization(lyt, false)
}

func tryLoadOrganization(lyt *layout.Layout, persist bool) (*Organization, error) {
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
	if err := org.loadCurrentServerSelection(); err != nil {
		return nil, err
	}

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

	// Ensure AppPassword (for OpenLDAP).
	if org.AppPassword == "" {
		org.AppPassword = protocol.CreatePassword(20)
	}

	// Normalize application users.
	if len(org.AppUsers) == 0 {
		org.AppUsers = []app.User{}
	}
	for index := range org.AppUsers {
		usr := &org.AppUsers[index]
		if usr.FirstName == "" && usr.LastName == "" {
			usr.LastName = usr.Login
		}
		if err := usr.ValidatePasswordData(); err != nil {
			return nil, err
		}
	}

	// Normalize application groups.
	if len(org.AppGroups) == 0 {
		org.AppGroups = []app.Group{}
	}
	for index := range org.AppGroups {
		grp := &org.AppGroups[index]
		for _, login := range grp.Members {
			if _, _, err := org.FindUser(login); err != nil {
				return nil, fmt.Errorf("invalid user %q in group %q", login, grp.Name)
			}
		}
	}

	// Resolve runtime references within the organization.
	if err := org.LoadAllServers(); err != nil {
		return nil, err
	}

	if err := org.LoadAllDomains(); err != nil {
		return nil, err
	}
	if err := org.LoadAllAccounts(); err != nil {
		return nil, err
	}

	if err := org.LoadAllReputations(); err != nil {
		return nil, err
	}

	if err := org.LoadAllNextclouds(); err != nil {
		return nil, err
	}

	if err := org.LoadAllOwnClouds(); err != nil {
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
		if err := org.Servers[index].validateAppPorts(); err != nil {
			return nil, err
		}
	}

	if persist {
		if err := org.SaveOrganization(); err != nil {
			return nil, err
		}
	} else if err := org.ValidateFQDNs(); err != nil {
		return nil, err
	}

	if org.CurrentServer == "" && len(org.Servers) > 0 {
		fqdn := org.mostRecentlyChangedServer()
		if persist {
			if err := org.SaveCurrentServer(fqdn); err != nil {
				return nil, err
			}
		} else {
			org.CurrentServer = fqdn
		}
		org.HelpFQDN = fqdn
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

	if err := org.ValidateFQDNs(); err != nil {
		return err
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
	if org.Reputations == nil {
		org.Reputations = []Reputation{}
	}

	if org.Nextclouds == nil {
		org.Nextclouds = []Nextcloud{}
	}
	if org.OwnClouds == nil {
		org.OwnClouds = []OwnCloud{}
	}

	if org.WordPresses == nil {
		org.WordPresses = []WordPress{}
	}

	if org.Redirects == nil {
		org.Redirects = []Redirect{}
	}

	for index := range org.Servers {
		srv := &org.Servers[index]
		srv.NormalizeServer()
	}

	if _, err := SaveJSON(org.Layout.FS, OrganizationFile, org); err != nil {
		return err
	}

	return nil
}

func (org *Organization) FindUser(login string) (*app.User, int, error) {
	if org == nil {
		panic("missing Organization in FindUser()")
	}
	if login == "" {
		return nil, -1, fmt.Errorf("no user given")
	}

	for index := range org.AppUsers {
		usr := &org.AppUsers[index]

		if usr.Login == login {
			return usr, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find user %q", login)
}

func (org *Organization) CompleteAppUsers(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteAppUsers()")
	}

	var names []string
	for _, usr := range org.AppUsers {
		if strings.HasPrefix(usr.Login, toComplete) {
			names = append(names, usr.Login)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

func (org *Organization) FindGroup(name string) (*app.Group, int, error) {
	if org == nil {
		panic("missing Organization in FindGroup()")
	}

	for index := range org.AppGroups {
		grp := &org.AppGroups[index]

		if grp.Name == name {
			return grp, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find group %q", name)
}

// CompleteAppGroups completes a group name followed by application user logins.
func (org *Organization) CompleteAppGroups(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteAppGroups()")
	}

	if len(args) > 0 {
		return org.CompleteAppUsers(cmd, args, toComplete)
	}

	if cmd.Parent().Name() == "create" {
		return cobra.NoFileCompletions(cmd, args, toComplete)
	}

	var names []string
	for _, grp := range org.AppGroups {
		if strings.HasPrefix(grp.Name, toComplete) {
			names = append(names, grp.Name)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
