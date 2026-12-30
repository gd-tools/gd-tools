package resource

import (
	"fmt"
	"os"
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
	FinalPort = 9000
	DockerNet = 30
)

// Server is the persistent user-facing configuration of a server.
//
// WARNING: this struct may contain sensitive data such as private keys and API
// tokens. It must never be deployed to production systems as-is.
type Server struct {
	// Runtime header
	Layout       *layout.Layout `json:"-"`
	Organization *Organization  `json:"-"`

	// The persistent content starts right here.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	// Server identity
	HostName   string `json:"host_name"`
	DomainName string `json:"domain_name"`

	// Baseline selected for this server
	BaselineName string             `json:"baseline"`
	Baseline     *baseline.Baseline `json:"-"`

	// Network addresses and ports
	IPv4Addr string `json:"ipv4_addr"`
	IPv6Addr string `json:"ipv6_addr"`
	SSHPort  int    `json:"ssh_port"`
	TLSPort  int    `json:"tls_port"`

	// Basic server settings
	SwapSize  string   `json:"swap_size"`
	FireRules []string `json:"-"`

	// Mounted filesystems
	//
	// Volume is a transient helper used for Hetzner volumes and is not persisted.
	Volume string           `json:"-"`
	Mounts []protocol.Mount `json:"mounts"`

	// Default DNS provider
	Provider string `json:"provider"`

	// Allowed Certification authorities
	CAA string `json:"caa"`

	// mTLS credentials
	Transport transport.Transport `json:"transport"`

	// BorgBackup retention periods and execution time
	BackupDays   int `json:"backup_days"`
	BackupWeeks  int `json:"backup_weeks"`
	BackupMonths int `json:"backup_months"`
	BackupHour   int `json:"backup_hour"`
	BackupMinute int `json:"backup_minute"`

	// Registered Docker ports to avoid collisions
	UsedPorts map[int]bool `json:"-"`

	// Things that are needed on a mail server (filled on load)
	VmailUser        protocol.UserID   `json:"vmail_user"`
	MailcareUser     protocol.UserID   `json:"mailcare_user"`
	PostSRSdDownload protocol.Download `json:"-"`
}

// FQDN returns the fully qualified domain name of the server.
func (srv *Server) FQDN() string {
	return protocol.MakeFQDN(srv.HostName, srv.DomainName)
}

// FindUnusedPort returns the first free port for Docker use.
func (srv *Server) FindUnusedPort() (int, error) {
	if srv.UsedPorts == nil {
		panic("uninitialized UsedPorts in FindUnusedPort()")
	}

	for port := FirstPort; port < FinalPort; port += PortStep {
		if !srv.UsedPorts[port] {
			return port, nil
		}
	}

	return 0, fmt.Errorf("no more available Docker ports")
}

// RegisterPort adds a Docker port to the server and prevents duplicates.
func (srv *Server) RegisterPort(port int) error {
	if srv.UsedPorts == nil {
		panic("uninitialized UsedPorts in RegisterPort()")
	}

	if srv.UsedPorts[port] {
		return fmt.Errorf("duplicate docker port %d in %s", port, srv.FQDN())
	}
	srv.UsedPorts[port] = true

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
func (srv *Server) NewAppHeader(host, domain string) (AppHeader, error) {
	if srv == nil {
		panic("missing Server in NewAppHeader()")
	}
	if srv.Organization == nil {
		panic("missing Organization in NewAppHeader()")
	}

	port, err := srv.FindUnusedPort()
	if err != nil {
		return AppHeader{}, err
	}

	now := time.Now().Unix()

	hdr := AppHeader{
		CreatedAt:  now,
		UpdatedAt:  now,
		HostName:   host,
		DomainName: domain,
		DockerPort: port,
		ServerFQDN: srv.FQDN(),
		Language:   srv.Organization.Language,
		Region:     srv.Organization.Region,
		Provider:   srv.Provider,
	}

	return hdr, nil
}

// PostSRSdDomains returns the list of email domains, comma separated.
func (srv *Server) PostSRSdDomains() string {
	var list []string

	for _, dom := range srv.Organization.Domains {
		list = append(list, fmt.Sprintf(`"%s"`, dom.DomainName))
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

// LoadAllServers loads servers into memory.
func (org *Organization) LoadAllServers() error {
	if org == nil {
		panic("missing Organization in LoadAllServers()")
	}

	if len(org.Servers) == 0 {
		org.Servers = []Server{} // avoid nil in json file
		return nil
	}

	org.SortServers()
	for index := range org.Servers {
		srv := &org.Servers[index]
		srv.Layout = org.Layout
		srv.Organization = org

		fqdn := srv.FQDN()
		if err := org.RegisterFQDN(fqdn); err != nil {
			return err
		}

		srv.UsedPorts = make(map[int]bool)

		if err := ValidatePort("ssh-port", &srv.SSHPort); err != nil {
			return fmt.Errorf("server %q: %w", fqdn, err)
		}
		if err := ValidatePort("tls-port", &srv.TLSPort); err != nil {
			return fmt.Errorf("server %q: %w", fqdn, err)
		}

		bl, err := baseline.LoadBaseline(srv.BaselineName)
		if err != nil {
			return err
		}
		srv.Baseline = bl

		_, srsRel, _ := baseline.FindRelease("postsrsd", bl.PostSRSd)
		srv.PostSRSdDownload = srsRel.Download

		if srv.Mounts == nil {
			srv.Mounts = []protocol.Mount{}
		}

		if srv.CAA == "" {
			srv.CAA = org.CAA
		}

		if fqdn == org.MailFQDN() {
			// N.B. DockerPorts will be collected from domains.
			srv.OpenFirewall(true)
			org.MailServer = srv
		} else {
			srv.OpenFirewall(false)
		}
	}

	return nil
}

// SortServers orders servers by FQDN.
func (org *Organization) SortServers() {
	sort.Slice(org.Servers, func(i, j int) bool {
		return org.Servers[i].FQDN() < org.Servers[j].FQDN()
	})
}

func (org *Organization) FindServer(fqdn string) (*Server, int, error) {
	if org == nil {
		panic("missing Organization in FindServer()")
	}

	if len(org.Servers) == 0 {
		return nil, -1, fmt.Errorf("there is no server yet - check 'gdt create server'")
	}

	if fqdn == "" {
		if len(org.Servers) == 1 {
			return &org.Servers[0], 0, nil
		}
		return nil, -1, fmt.Errorf("please select a server with --server or GDT_SERVER")
	}

	for index := range org.Servers {
		srv := &org.Servers[index]

		if srv.FQDN() == fqdn {
			return srv, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find server %q", fqdn)
}

func (org *Organization) SelectServer(cmd *cobra.Command, args []string) (*Server, error) {
	if org == nil {
		panic("missing Organization in SelectServer()")
	}

	fqdn := ""

	if len(args) == 1 {
		fqdn = args[0]
	}

	if fqdn == "" && cmd != nil {
		if name, err := cmd.Flags().GetString("server"); err == nil {
			fqdn = name
		}
	}

	if fqdn == "" {
		fqdn = os.Getenv("GDT_SERVER")
	}

	srv, _, err := org.FindServer(fqdn)
	if err != nil {
		return nil, err
	}

	return srv, nil
}

func (org *Organization) CompleteServers(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteServers()")
	}

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for _, srv := range org.Servers {
		fqdn := srv.FQDN()
		if strings.HasPrefix(fqdn, toComplete) {
			names = append(names, fqdn)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
