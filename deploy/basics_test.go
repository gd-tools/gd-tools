package deploy

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestCaddyAPTRepository(t *testing.T) {
	bl, err := baseline.LoadBaseline(baseline.DefaultBaseline)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(bl.CommonPackages, "caddy") {
		t.Fatal("default baseline must list Caddy as a common package")
	}

	system := protocol.System{}
	fillRepo(&system, "caddy")
	if len(system.Repos) != 1 {
		t.Fatalf("got %d repositories, want 1", len(system.Repos))
	}
	repo := system.Repos[0]
	if repo.Name != "caddy" || !bytes.HasPrefix(repo.Key, []byte("-----BEGIN PGP PUBLIC KEY BLOCK-----")) {
		t.Fatalf("repository %q has no armored public key", repo.Name)
	}
	for _, line := range []string{
		"URIs: https://dl.cloudsmith.io/public/caddy/stable/deb/debian",
		"Signed-By: /etc/apt/keyrings/caddy.asc",
	} {
		if !slices.Contains(strings.Split(repo.Source, "\n"), line) {
			t.Errorf("Caddy APT source is missing %q", line)
		}
	}
}
