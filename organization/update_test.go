package organization

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestUpdateOrganizationPersistsSettingsAndPreservesIdentity(t *testing.T) {
	lyt, _ := organizationTestEnvironment(t)
	if err := executeOrganization(UpdateOrganizationCommand(lyt)); err == nil {
		t.Fatal("update succeeded without an organization")
	}
	createTestOrganization(t, lyt)
	org, err := resource.TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	resource.SetCurrentOrganization(org)
	org.UpdatedAt = 1
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	if err := executeOrganization(UpdateOrganizationCommand(lyt), "--name=Example"); err != nil || org.UpdatedAt != 1 {
		t.Fatalf("unchanged update modified the timestamp: %v", err)
	}
	if err := executeOrganization(UpdateOrganizationCommand(lyt), "--name= ", "--provider=ionos"); err == nil || !strings.Contains(err.Error(), "name must not be empty") {
		t.Errorf("invalid name returned %v", err)
	}
	if err := executeOrganization(UpdateOrganizationCommand(lyt), "--language=fr"); err == nil || !strings.Contains(err.Error(), "unsupported organization language") {
		t.Fatalf("invalid language returned %v", err)
	}
	if org.Language != "de" {
		t.Fatalf("invalid update changed the language to %q", org.Language)
	}
	if err := executeOrganization(UpdateOrganizationCommand(lyt), "--language=en", "--region=GB", "--name=New Example", "--provider=ionos", "--domain-offset=-4.5"); err != nil {
		t.Fatal(err)
	}

	var saved resource.Organization
	if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.DisplayName != "New Example" || saved.Provider != "ionos" || saved.DomainOffset != "-4.5" || saved.Language != "en" || saved.Region != "GB" || saved.UpdatedAt <= 1 {
		t.Fatal("update did not persist the requested settings")
	}
	if saved.Origin != "example.test" || saved.DeployPublic != org.DeployPublic || saved.MailFQDN() != "mail.example.test" {
		t.Fatal("update changed deployment identity")
	}
}
