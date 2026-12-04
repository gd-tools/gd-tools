package organization

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

func organizationTestEnvironment(t *testing.T) (*layout.Layout, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	resource.SetCurrentOrganization(nil)
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	return layout.Test(t.TempDir()), &output
}

func executeOrganization(cmd *cobra.Command, args ...string) error {
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func createTestOrganization(t *testing.T, lyt *layout.Layout) {
	t.Helper()
	if err := executeOrganization(CreateOrganizationCommand(lyt), "--name=Example", "--origin= Example.TEST. "); err != nil {
		t.Fatal(err)
	}
}

func TestCreateOrganizationSavesConfigurationAndKeyPair(t *testing.T) {
	lyt, _ := organizationTestEnvironment(t)
	createTestOrganization(t, lyt)
	org, err := resource.TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	if org.DisplayName != "Example" || org.Origin != "example.test" || org.MailFQDN() != "mail.example.test" || len(org.Servers) != 0 ||
		org.AdminName != "Example Admin" || org.RelayName != "Example Relay" {
		t.Fatal("unexpected organization identity or defaults")
	}
	signer, err := ssh.ParsePrivateKey([]byte(org.DeployPrivate))
	if err != nil {
		t.Fatal("invalid generated deployment private key")
	}
	public, comment, _, _, err := ssh.ParseAuthorizedKey([]byte(org.DeployPublic))
	if err != nil || comment != org.AdminEmail() || !bytes.Equal(public.Marshal(), signer.PublicKey().Marshal()) {
		t.Fatal("generated deployment key pair or comment does not match")
	}
	for name, mode := range map[string]uint32{"organization.json": 0o600, "organization.priv": 0o600, "organization.pub": 0o644} {
		info, err := lyt.FS.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if uint32(info.Mode().Perm()) != mode {
			t.Errorf("%s mode = %o, want %o", name, info.Mode().Perm(), mode)
		}
	}

	if err := executeOrganization(CreateOrganizationCommand(lyt), "--name=Other", "--origin=other.test"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("duplicate creation = %v", err)
	}
}

func TestCreateOrganizationRejectsInvalidInput(t *testing.T) {
	lyt, _ := organizationTestEnvironment(t)
	if err := lyt.FS.Mkdir("logo-dir", 0o700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"old-name"}, "unknown command"},
		{[]string{"--origin=example.test"}, "name must not be empty"},
		{[]string{"--name=Example"}, "origin must not be empty"},
		{[]string{"--name=Example", "--origin=bad name.test"}, "invalid label"},
		{[]string{"--name=Example", "--origin= EXAMPLE.DE. "}, "default placeholder"},
		{[]string{"--name=Example", "--origin=example.test", "--language=fr"}, "unsupported organization language"},
		{[]string{"--name=Example", "--origin=example.test", "--logo-file=missing"}, "does not exist"},
		{[]string{"--name=Example", "--origin=example.test", "--logo-file=logo-dir"}, "not a regular file"},
	} {
		err := executeOrganization(CreateOrganizationCommand(lyt), tc.args...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("create %v returned %v, want %q", tc.args, err, tc.want)
		}
	}

}

func TestGenerateSSHKeyReusesExistingPair(t *testing.T) {
	lyt, _ := organizationTestEnvironment(t)
	priv, pub, err := generateSSHKey(lyt, "initial@example.test")
	if err != nil {
		t.Fatal(err)
	}
	nextPriv, nextPub, err := generateSSHKey(lyt, "other@example.test")
	if err != nil || priv != nextPriv || pub != nextPub {
		t.Fatal("existing deployment key pair was not reused")
	}
}

func TestCreateOrganizationReportsSSHKeyWriteFailure(t *testing.T) {
	lyt, _ := organizationTestEnvironment(t)
	lyt.FS = afero.NewReadOnlyFs(lyt.FS)
	err := executeOrganization(CreateOrganizationCommand(lyt), "--name=Example", "--origin=example.test")
	if err == nil || !strings.Contains(err.Error(), "write private key") {
		t.Fatalf("create returned %v, want a private key write error", err)
	}
	if _, err := lyt.FS.Stat("organization.json"); err == nil {
		t.Fatal("organization was saved after key generation failed")
	}

}

func TestCreateOrganizationIgnoresLegacyJSON(t *testing.T) {
	lyt, _ := organizationTestEnvironment(t)
	const old = `{"origin":"example.test","display_name":"Existing","servers":[]}`
	if err := lyt.WriteFile("existing.json", []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	createTestOrganization(t, lyt)
	data, err := afero.ReadFile(lyt.FS, "existing.json")
	if err != nil || string(data) != old {
		t.Fatalf("legacy JSON changed or became unreadable: %v", err)
	}
}

func TestCreateOrganizationAcceptsEnglishAndUsesEnglishStatus(t *testing.T) {
	for _, locale := range []string{"de_DE.UTF-8", "en_US.UTF-8"} {
		t.Run(locale, func(t *testing.T) {
			t.Setenv("LC_ALL", locale)
			lyt, out := organizationTestEnvironment(t)
			if err := executeOrganization(CreateOrganizationCommand(lyt), "--name=Example", "--origin=example.test", "--language=en", "--region=GB"); err != nil {
				t.Fatal(err)
			}
			var org resource.Organization
			if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &org); err != nil {
				t.Fatal(err)
			}
			if org.Language != "en" || org.Region != "GB" || !strings.Contains(out.String(), `organization "Example" has been created`) {
				t.Fatal("organization language or administrative output did not match")
			}
		})
	}
}
