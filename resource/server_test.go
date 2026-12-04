package resource

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
)

func TestLoadAllServersPreparesDeploymentTargets(t *testing.T) {
	makeServer := func(host string) Server {
		return Server{HostName: host, DomainName: "example.test", SSHPort: 443, TLSPort: 4711, BaselineName: baseline.DefaultBaseline}
	}
	org := &Organization{
		Layout: layout.Test(t.TempDir()), Origin: "example.test", MailHost: "mail",
		Servers:       []Server{makeServer("apps"), makeServer("mail"), makeServer("mail-backup")},
		CurrentServer: "apps.example.test",
	}
	org.Servers[2].AppsPort = FirstPort + PortStep
	if err := org.LoadAllServers(); err != nil {
		t.Fatal(err)
	}
	apps, mail, other := &org.Servers[0], &org.Servers[1], &org.Servers[2]
	if org.MailServer != mail || org.HelpFQDN != apps.FQDN() {
		t.Fatal("incorrect deployment target selection")
	}
	if current, err := org.LoadCurrentServer(); err != nil || current != apps {
		t.Fatalf("LoadCurrentServer returned the wrong target: %v", err)
	}
	for _, srv := range []*Server{apps, mail, other} {
		if srv.Organization != org || srv.Layout != org.Layout || srv.Baseline == nil || srv.Baseline.Name != baseline.DefaultBaseline {
			t.Errorf("missing runtime links on %s", srv.FQDN())
		}
	}
	wantApps := []string{"80/tcp", "443/tcp", "4711/tcp", "in from 172.30.0.0/16 to any port 389 proto tcp"}
	wantMail := []string{"25/tcp", "80/tcp", "143/tcp", "443/tcp", "465/tcp", "587/tcp", "993/tcp", "4711/tcp", wantApps[len(wantApps)-1]}
	if !slices.Equal(apps.FireRules, wantApps) || !slices.Equal(other.FireRules, wantApps) || !slices.Equal(mail.FireRules, wantMail) {
		t.Error("firewall rules did not distinguish the mail server and deduplicate ports")
	}
	if apps.AppsPort != FirstPort || len(apps.AppDocks) != 1 || apps.FindUnusedPort() != FirstPort+PortStep ||
		other.AppsPort != FirstPort+PortStep || other.AppDocks[0].Port != other.AppsPort || len(mail.AppDocks) != 0 ||
		mail.PostSRSdDownload.Filename == "" {
		t.Error("unexpected per-server runtime deployment settings")
	}
}

func TestLoadAllServersRejectsUnknownBaseline(t *testing.T) {
	org := &Organization{Servers: []Server{{BaselineName: "unknown-baseline", SSHPort: 22, TLSPort: 4711}}}
	if err := org.LoadAllServers(); err == nil || !strings.Contains(err.Error(), "unknown-baseline") {
		t.Errorf("unknown baseline returned %v", err)
	}
}

func TestServerDockerNetworkFollowsAllocatedPort(t *testing.T) {
	srv := Server{HostName: "apps", DomainName: "example.test", AppDocks: []*AppDock{{Port: FirstPort}}}
	header := srv.NewAppHeader("cloud", "example.test")
	if header.ServerFQDN != srv.FQDN() || header.HostName != "cloud" || header.Port != FirstPort+PortStep {
		t.Fatal("unexpected application header")
	}
	if subnet, gateway := srv.DockerSubnet(header.Port), srv.DockerGateway(header.Port); subnet != "172.30.1.0/24" || gateway != "172.30.1.1" {
		t.Errorf("Docker subnet/gateway = %q, %q", subnet, gateway)
	}
}

func TestLoadAllServersRejectsInvalidPorts(t *testing.T) {
	for _, tc := range []struct {
		ssh, tls int
		want     string
	}{
		{0, 4711, "ssh-port"},
		{22, 65536, "tls-port"},
	} {
		org := &Organization{Servers: []Server{{
			HostName: "apps", DomainName: "example.test", BaselineName: baseline.DefaultBaseline,
			SSHPort: tc.ssh, TLSPort: tc.tls,
		}}}
		err := org.LoadAllServers()
		if err == nil || !strings.Contains(err.Error(), `server "apps.example.test": `+tc.want) {
			t.Errorf("LoadAllServers() = %v, want error for %s", err, tc.want)
		}
	}
}

func TestServerFirewallRulesAreDerivedFromDeploymentInputs(t *testing.T) {
	org := &Organization{}
	const data = `{"servers":[{"host_name":"apps","domain_name":"example.test","baseline":"noble-001","ssh_port":1,"tls_port":65535,"fire_rules":["123/tcp"]}]}`
	if err := json.Unmarshal([]byte(data), org); err != nil {
		t.Fatal(err)
	}
	srv := &org.Servers[0]
	if len(srv.FireRules) != 0 {
		t.Fatal("loaded legacy firewall rules")
	}
	if err := org.LoadAllServers(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(srv.FireRules, "1/tcp") || !slices.Contains(srv.FireRules, "65535/tcp") || slices.Contains(srv.FireRules, "123/tcp") {
		t.Errorf("derived firewall rules = %v", srv.FireRules)
	}
	saved, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(saved), `"fire_rules"`) {
		t.Error("serialized deployment target contains derived firewall rules")
	}
}
