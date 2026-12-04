package resource

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/spf13/cobra"
)

const (
	FirstPort = 8010
	PortStep  = 10
	DockerNet = 30
)

// Server is the persistent user-facing configuration of a server.
//
// WARNING: this struct may contain sensitive data such as private keys and API
// tokens. It must never be deployed to production systems as-is.
type Server struct {
	// Runtime header.
	Layout       *layout.Layout `json:"-"`
	Organization *Organization  `json:"-"`

	// The persistent content starts right here.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	// Server identity.
	HostName   string `json:"host_name"`
	DomainName string `json:"domain_name"`

	// Baseline selected for this server.
	BaselineName string             `json:"baseline"`
	Baseline     *baseline.Baseline `json:"-"`

	// Network addresses and ports.
	IPv4Addr string `json:"ipv4_addr"`
	IPv6Addr string `json:"ipv6_addr"`
	SSHPort  int    `json:"ssh_port"`
	TLSPort  int    `json:"tls_port"`

	// Basic server settings.
	SwapSize  string   `json:"swap_size"`
	FireRules []string `json:"-"`

	// Mounted filesystems. Volume is a transient helper used for Hetzner
	// volume operations and is not persisted.
	Volume string           `json:"-"`
	Mounts []protocol.Mount `json:"mounts"`

	// Default DNS provider.
	Provider string `json:"provider"`

	// mTLS credentials.
	Transport transport.Transport `json:"transport"`

	// BorgBackup retention periods and execution time.
	BackupDays   int `json:"backup_days"`
	BackupWeeks  int `json:"backup_weeks"`
	BackupMonths int `json:"backup_months"`
	BackupHour   int `json:"backup_hour"`
	BackupMinute int `json:"backup_minute"`

	// Non-mail-server web interface port.
	AppsPort int `json:"apps_port"`

	// Registered Docker infos to avoid collisions.
	AppDocks []*AppDock `json:"-"`

	// Things that are needed on a mail server (filled on load).
	VmailUser        protocol.UserID   `json:"vmail_user"`
	PostSRSdDownload protocol.Download `json:"-"`
}

// FQDN returns the fully qualified domain name of the server.
func (srv Server) FQDN() string {
	return protocol.MakeFQDN(srv.HostName, srv.DomainName)
}

// FindUnusedPort returns the first free port on the application's port grid for this server.
func (srv Server) FindUnusedPort() int {
	port := FirstPort

	for {
		used := false

		for _, dock := range srv.AppDocks {
			if dock.Port == port {
				used = true
				break
			}
		}

		if !used {
			return port
		}

		port += PortStep
	}
}

// validateAppPorts rejects duplicate assigned ports on this server.
func (srv *Server) validateAppPorts() error {
	ports := make(map[int]struct{}, len(srv.AppDocks))
	for _, dock := range srv.AppDocks {
		if dock.Port == 0 {
			continue
		}
		if _, exists := ports[dock.Port]; exists {
			return fmt.Errorf("server %q has duplicate application port %d", srv.FQDN(), dock.Port)
		}
		ports[dock.Port] = struct{}{}
	}
	return nil
}

// OpenFirewall creates the ufw allow rules for this server.
func (srv *Server) OpenFirewall(isMailServer bool) {
	if srv == nil {
		panic("missing Server in OpenFirewall()")
	}
	if srv.SSHPort <= 0 || srv.SSHPort >= 65536 {
		panic("invalid SSHPort in OpenFirewall()")
	}
	if srv.TLSPort <= 0 || srv.TLSPort >= 65536 {
		panic("invalid TLSPort in OpenFirewall()")
	}

	// Each server has a web server.
	openPorts := []int{
		srv.SSHPort,
		srv.TLSPort,
		80,  // http
		443, // https
	}

	// Mail servers also provide IMAP and SMTP.
	if isMailServer {
		openPorts = append(openPorts,
			25,  // smtp
			465, // submissions
			587, // submission
			143, // imap
			993, // imaps
		)
	}

	sort.Ints(openPorts)

	// Rebuild rules to avoid duplicates on repeated calls.
	srv.FireRules = nil
	last := 0
	for _, port := range openPorts {
		if port != last {
			srv.FireRules = append(srv.FireRules,
				fmt.Sprintf("%d/tcp", port))
			last = port
		}
	}

	// Allow Docker containers to access the host's OpenLDAP.
	srv.FireRules = append(srv.FireRules,
		fmt.Sprintf("in from 172.%d.0.0/16 to any port 389 proto tcp", DockerNet),
	)
}

// DockerSubnet returns the Docker subnet for a port.
func (srv *Server) DockerSubnet(port int) string {
	subnet := (port - FirstPort) / PortStep

	return fmt.Sprintf("172.%d.%d.0/24", DockerNet, subnet)
}

// DockerGateway returns the Docker gateway for a port.
func (srv *Server) DockerGateway(port int) string {
	subnet := (port - FirstPort) / PortStep

	return fmt.Sprintf("172.%d.%d.1", DockerNet, subnet)
}

// NewAppHeader assigns the hosting server and picks a free port. The resource loader registers the port.
func (srv *Server) NewAppHeader(host, domain string) AppHeader {
	appDock := AppDock{
		Port: srv.FindUnusedPort(),
	}

	now := time.Now().Unix()

	return AppHeader{
		AppDock:    appDock,
		CreatedAt:  now,
		UpdatedAt:  now,
		HostName:   host,
		DomainName: domain,
		ServerFQDN: srv.FQDN(),
	}
}

// PostSRSdDomains returns the list of email domains, comma separated.
func (srv *Server) PostSRSdDomains() string {
	var list []string

	for _, dom := range srv.Organization.Domains {
		list = append(list, fmt.Sprintf(`"%s"`, dom.DomName))
	}

	return strings.Join(list, ", ")
}

// BackupCronLine returns the /etc/crontab entry for daily BorgBackup execution.
func (srv *Server) BackupCronLine() string {
	lyt := srv.Organization.Layout

	return fmt.Sprintf(
		"%02d %02d * * * root test -x %s && %s\n",
		srv.BackupMinute,
		srv.BackupHour,
		lyt.BinPath("bb.exec"),
		lyt.BinPath("bb.exec"),
	)
}

// loadAllServers prepares servers to be accessed.
func (org *Organization) LoadAllServers() error {
	for index := range org.Servers {
		srv := &org.Servers[index]
		srv.Layout = org.Layout
		srv.Organization = org
		srv.AppDocks = nil // start fresh, apps/domains will fill

		if err := ValidatePort("ssh-port", &srv.SSHPort); err != nil {
			return fmt.Errorf("server %q: %w", srv.FQDN(), err)
		}
		if err := ValidatePort("tls-port", &srv.TLSPort); err != nil {
			return fmt.Errorf("server %q: %w", srv.FQDN(), err)
		}

		bl, err := baseline.LoadBaseline(srv.BaselineName)
		if err != nil {
			return err
		}
		srv.Baseline = bl

		_, srsRel, _ := baseline.FindRelease("postsrsd", bl.PostSRSd)
		srv.PostSRSdDownload = srsRel.Download

		if srv.FQDN() == org.CurrentServer {
			org.HelpFQDN = srv.FQDN()
		}

		if srv.FQDN() == org.MailFQDN() {
			// N.B. Appdocks come with domains.
			srv.OpenFirewall(true)
			org.MailServer = srv
		} else {
			srv.OpenFirewall(false)

			if srv.AppsPort == 0 {
				srv.AppsPort = srv.FindUnusedPort()
			}
			appsDock := AppDock{
				Short: "apps",
				Port:  srv.AppsPort,
			}
			srv.AppDocks = append(srv.AppDocks, &appsDock)
		}
	}

	// Make sure there is a valid FQDN for help texts.
	if org.HelpFQDN == "" {
		org.HelpFQDN = protocol.MakeFQDN(org.MailHost, org.Origin)
	}

	return nil
}

// LoadCurrentServer resolves the selected server in the organization.
func (org *Organization) LoadCurrentServer() (*Server, error) {
	if org == nil {
		panic("missing Organization in LoadCurrentServer()")
	}

	if org.CurrentServer == "" {
		return nil, fmt.Errorf("no current server - run 'gdt create server' to add one")
	}

	srv, _, err := org.FindServer(org.CurrentServer)
	if err != nil {
		return nil, fmt.Errorf("could not find current server %q", org.CurrentServer)
	}

	return srv, nil
}

func (srv *Server) NormalizeServer() {
	if srv.Mounts == nil {
		srv.Mounts = []protocol.Mount{}
	}
}

func (org *Organization) FindServer(fqdn string) (*Server, int, error) {
	if org == nil {
		panic("missing Organization in FindServer()")
	}

	for index := range org.Servers {
		srv := &org.Servers[index]

		if srv.FQDN() == fqdn {
			return srv, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find server %q", fqdn)
}

func (org *Organization) CompleteServers(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteServers()")
	}

	var names []string
	for _, srv := range org.Servers {
		if strings.HasPrefix(srv.FQDN(), toComplete) {
			names = append(names, srv.FQDN())
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
