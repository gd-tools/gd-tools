package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
)

func TestRootVersionIncludesBuildDate(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetArgs([]string{"--version"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	want := "gdt version " + foundation.Version + " (" + foundation.Date + ")\n"
	if got := output.String(); got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
}

func TestRootHasNoInfoCommand(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	if _, _, err := root.Find([]string{"info"}); err == nil {
		t.Fatal("gdt info is still registered")
	}
}

func TestCreateNextcloudHelpListsVersions(t *testing.T) {
	product, _, err := baseline.FindRelease("nextcloud", "")
	if err != nil {
		t.Fatal(err)
	}
	var versions []string
	for _, release := range product.Versions {
		versions = append(versions, release.Number)
	}
	want := "Available versions: " + strings.Join(versions, ", ")
	root := NewRootCommand(layout.Test(t.TempDir()))
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetArgs([]string{"create", "nextcloud", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), want) {
		t.Fatalf("help does not list available versions: %q", want)
	}
}

func TestRootHasNoUseCommand(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	if _, _, err := root.Find([]string{"use"}); err == nil {
		t.Fatal("gdt use is still registered")
	}
}

func TestAppCommandsRequireFQDN(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))

	for _, app := range []string{"nextcloud", "owncloud", "wordpress"} {
		for _, verb := range []string{"update", "deploy"} {
			cmd, args, err := root.Find([]string{verb, app})
			if err != nil || cmd.Name() != app || len(args) != 0 {
				t.Fatalf("could not find %s %s: %v", verb, app, err)
			}
			if err := cmd.Args(cmd, nil); err == nil {
				t.Errorf("%s %s accepted an omitted FQDN", verb, app)
			}
			if err := cmd.Args(cmd, []string{"app.example.test"}); err != nil {
				t.Errorf("%s %s rejected a FQDN: %v", verb, app, err)
			}
		}
	}
}
