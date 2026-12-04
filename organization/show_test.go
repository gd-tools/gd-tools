package organization

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/resource"
)

func TestShowOrganizationDisplaysSummaryAndMasksSecrets(t *testing.T) {
	lyt, output := organizationTestEnvironment(t)
	if err := executeOrganization(ShowOrganizationCommand(lyt)); err == nil {
		t.Fatal("show succeeded without an organization")
	}
	resource.SetCurrentOrganization(&resource.Organization{
		CurrentServer: "apps.example.test", DisplayName: "Example", Origin: "example.test", MailHost: "mail",
		AdminPswd: "synthetic-admin-secret", DeployPrivate: "synthetic-private-key",
		CloudflareKey: "synthetic-dns-key", DeployPublic: "synthetic-public-key",
		AppUsers: []app.User{{Login: "pat", FirstName: "Pat", LastName: "Example"}},
		Servers: []resource.Server{
			{HostName: "mail", DomainName: "example.test"},
			{HostName: "apps", DomainName: "example.test"},
		},
		Domains:     []resource.Domain{{DomName: "example.test"}},
		Accounts:    []resource.Account{{Email: "pat@example.test"}},
		Reputations: []resource.Reputation{{Domain: "sender.example.test"}},
		Nextclouds: []resource.Nextcloud{
			{AppHeader: resource.AppHeader{HostName: "cloud", DomainName: "example.test", ServerFQDN: "apps.example.test"}, SubDir: "/service/"},
			{AppHeader: resource.AppHeader{HostName: "cloud-root", DomainName: "example.test", ServerFQDN: "mail.example.test"}},
		},
		OwnClouds:   []resource.OwnCloud{{AppHeader: resource.AppHeader{HostName: "storage", DomainName: "example.test", ServerFQDN: "apps.example.test"}}},
		WordPresses: []resource.WordPress{{AppHeader: resource.AppHeader{HostName: "blog", DomainName: "example.test", ServerFQDN: "mail.example.test"}}},
		Redirects:   []resource.Redirect{{AppHeader: resource.AppHeader{HostName: "www", DomainName: "example.test"}}},
	})
	output.Reset()
	if err := executeOrganization(ShowOrganizationCommand(lyt)); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	for _, want := range []string{"Name:          Example", "mail.example.test", "synthetic-public-key",
		"App users:\n  pat (Pat Example)\n", "Servers:\n  mail.example.test\n  apps.example.test (current)\n",
		"Domains:\n  example.test\n", "Accounts:\n  pat@example.test\n", "Reputations:\n  sender.example.test\n",
		"Nextclouds:\n  cloud.example.test/service (apps.example.test)\n  cloud-root.example.test (mail.example.test)\n", "OwnClouds:\n  storage.example.test (apps.example.test)\n",
		"WordPress:\n  blog.example.test (mail.example.test)\n", "Redirects:\n  www.example.test\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("overview omits %q", want)
		}
	}
	if strings.Contains(got, "App groups:") {
		t.Error("overview shows an empty resource section")
	}
	for _, secret := range []string{"synthetic-admin-secret", "synthetic-private-key", "synthetic-dns-key"} {
		if strings.Contains(got, secret) {
			t.Error("show exposed a secret")
		}
	}
}
