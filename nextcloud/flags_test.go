package nextcloud

import "testing"

func TestNextcloudCreateRejectsBlankIdentityFlags(t *testing.T) {
	for _, name := range []string{"password", "instance", "salt", "secret"} {
		t.Run(name, func(t *testing.T) {
			org, _ := nextcloudTestOrganization(t)
			err := executeNextcloudCommand(CreateNextcloudCommand(org.Layout), "cloud", org.Origin, "--admin", "admin", "--"+name+"= \t")
			requireNextcloudError(t, err, name+" must not be empty")
			if len(org.Nextclouds) != 0 {
				t.Fatal("invalid flag created an instance")
			}
		})
	}
}

func TestNextcloudIdentityFlagsOverrideGeneratedValues(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	err := executeNextcloudCommand(CreateNextcloudCommand(org.Layout), "cloud", org.Origin, "--admin", "admin",
		"--password", "synthetic-db", "--instance", "oc0123456789", "--salt", "synthetic-salt", "--secret", " synthetic-secret ")
	if err != nil {
		t.Fatal(err)
	}
	nxt := readStoredNextclouds(t, org)[0]
	if nxt.Password != "synthetic-db" || nxt.Instance != "oc0123456789" ||
		nxt.Salt != "synthetic-salt" || nxt.Secret != " synthetic-secret " {
		t.Fatal("explicit identity flags were not preserved")
	}
}
