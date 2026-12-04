package layout

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/foundation"
)

func TestBasePaths(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "root",
			got:  lyt.RootPath("file.txt"),
			want: filepath.Join("/tmp/gd-tools", "root", "file.txt"),
		},
		{
			name: "var",
			got:  lyt.VarPath("lib", "x"),
			want: filepath.Join("/tmp/gd-tools", "var", "lib", "x"),
		},
		{
			name: "etc",
			got:  lyt.EtcPath("gd-tools", "config.json"),
			want: filepath.Join("/tmp/gd-tools", "etc", "gd-tools", "config.json"),
		},
		{
			name: "bin",
			got:  lyt.BinPath("gd-tools"),
			want: filepath.Join("/tmp/gd-tools", "bin", "gd-tools"),
		},
		{
			name: "run",
			got:  lyt.RunPath("gd-tools.sock"),
			want: filepath.Join("/tmp/gd-tools", "run", "gd-tools.sock"),
		},
		{
			name: "proc",
			got:  lyt.ProcPath("mounts"),
			want: filepath.Join("/tmp/gd-tools", "proc", "mounts"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q want %q", tt.got, tt.want)
			}
		})
	}
}

func TestGdToolsPaths(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "tools",
			got:  lyt.ToolsPath("x"),
			want: filepath.Join("/tmp/gd-tools", "var", "gd-tools", "x"),
		},
		{
			name: "downloads",
			got:  lyt.DownloadsPath("file.tar.gz"),
			want: filepath.Join("/tmp/gd-tools", "var", "gd-downloads", "file.tar.gz"),
		},
		{
			name: "data",
			got:  lyt.DataPath("wordpress", "site"),
			want: filepath.Join("/tmp/gd-tools", "var", "gd-tools", "data", "wordpress", "site"),
		},
		{
			name: "hooks",
			got:  lyt.HooksPath("backup.sh"),
			want: filepath.Join("/tmp/gd-tools", "var", "gd-tools", "data", "hooks", "backup.sh"),
		},
		{
			name: "vmail",
			got:  lyt.VmailPath("example.org", "alice"),
			want: filepath.Join("/tmp/gd-tools", "var", "gd-tools", "data", "vmail", "example.org", "alice"),
		},
		{
			name: "service",
			got:  lyt.ServicePath("gd-tools.service"),
			want: filepath.Join("/tmp/gd-tools", "etc", "systemd", "system", "gd-tools.service"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q want %q", tt.got, tt.want)
			}
		})
	}
}

func TestBootstrapPathsContainVersion(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	binary := lyt.BootstrapBinary()
	if !strings.HasSuffix(binary, "gd-tools-"+foundation.Version) {
		t.Fatalf("unexpected bootstrap binary: %q", binary)
	}

	archive := lyt.BootstrapArchive()
	if !strings.HasSuffix(archive, "gd-tools-"+foundation.Version+".tar") {
		t.Fatalf("unexpected bootstrap archive: %q", archive)
	}
}

func TestDeploymentPaths(t *testing.T) {
	base := t.TempDir()
	lyt := Test(base)
	for _, tc := range []struct{ name, got, want string }{
		{"backup", lyt.BackupPath("repo"), filepath.Join(base, "var", "gd-tools", "backup", "repo")},
		{"logs", lyt.LogsPath("agent.log"), filepath.Join(base, "var", "gd-tools", "logs", "agent.log")},
		{"Caddy data", lyt.CaddyPath("apps"), filepath.Join(base, "var", "gd-tools", "data", "caddy", "apps")},
		{"mailbox", lyt.MailboxesPath("example.test", "alex"), filepath.Join(base, "var", "gd-tools", "data", "vmail", "mailboxes", "example.test", "alex")},
		{"persistent state", lyt.LibStatePath("state.json"), filepath.Join(base, "var", "lib", "gd-tools", "state.json")},
		{"Caddy site", lyt.CaddySitePath("example.test"), filepath.Join(base, "etc", "caddy", "sites", "example.test.caddy")},
		{"Caddy site with extension", lyt.CaddySitePath("example.test.caddy"), filepath.Join(base, "etc", "caddy", "sites", "example.test.caddy")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("path = %q, want %q", tc.got, tc.want)
			}
		})
	}
}
