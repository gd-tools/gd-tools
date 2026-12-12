package agent

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/spf13/afero"
)

type fileRunner struct {
	fs    afero.Fs
	name  string
	args  []string
	calls []string
	err   error
}

func (r *fileRunner) Run(name string, args ...string) error {
	r.calls = append(r.calls, name+" "+strings.Join(args, " "))
	r.name = name
	r.args = append([]string{}, args...)

	if r.err != nil {
		return r.err
	}

	if name == "postmap" && len(args) == 1 {
		return afero.WriteFile(r.fs, args[0]+".db", []byte("db\n"), 0o600)
	}

	return nil
}

func (r *fileRunner) RunEnv(env []string, name string, args ...string) error {
	return r.Run(name, args...)
}

func (r *fileRunner) RunDir(dir string, name string, args ...string) error {
	return r.Run(name, args...)
}

func (r *fileRunner) RunEnvDir(env []string, dir string, name string, args ...string) error {
	return r.RunEnv(env, name, args...)
}

func testFileLayout() (*layout.Layout, *fileRunner) {
	fs := afero.NewMemMapFs()
	r := &fileRunner{fs: fs}

	lyt := &layout.Layout{
		FS:       fs,
		Root:     "/root",
		Var:      "/var",
		Etc:      "/etc",
		Bin:      "/usr/local/bin",
		Run:      "/run",
		Proc:     "/proc",
		Runner:   r,
		Returner: layout.NoopReturner{},
	}

	return lyt, r
}

func TestFileHandlerWriteCreatesFile(t *testing.T) {
	lyt, _ := testFileLayout()

	path := filepath.Join(lyt.Var, "gd-tools", "test.conf")

	got, changed, err := FileHandler(lyt, protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    path,
		Content: []byte("hello\n"),
		Mode:    0o640,
	})
	if err != nil {
		t.Fatalf("FileHandler() error = %v", err)
	}

	if !changed {
		t.Fatalf("changed = false, want true")
	}

	if got != `[do] file "/var/gd-tools/test.conf" has been created` {
		t.Fatalf("status = %q", got)
	}

	content, err := afero.ReadFile(lyt.FS, path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	if string(content) != "hello\n" {
		t.Fatalf("content = %q", content)
	}

	info, err := lyt.FS.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), os.FileMode(0o640))
	}
}

func TestFileHandlerWriteUnchanged(t *testing.T) {
	lyt, _ := testFileLayout()

	path := filepath.Join(lyt.Var, "gd-tools", "test.conf")

	if err := afero.WriteFile(lyt.FS, path, []byte("hello\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, changed, err := FileHandler(lyt, protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    path,
		Content: []byte("hello\n"),
		Mode:    0o640,
	})
	if err != nil {
		t.Fatalf("FileHandler() error = %v", err)
	}

	if changed {
		t.Fatalf("changed = true, want false")
	}

	if got != `[ok] file "/var/gd-tools/test.conf" is up to date` {
		t.Fatalf("status = %q", got)
	}

	info, err := lyt.FS.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), os.FileMode(0o640))
	}
}

func TestFileHandlerWriteCreatesBackupOnce(t *testing.T) {
	lyt, _ := testFileLayout()

	path := filepath.Join(lyt.Var, "gd-tools", "test.conf")
	backupPath := path + ".bak"

	if err := afero.WriteFile(lyt.FS, path, []byte("old\n"), 0o640); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, changed, err := FileHandler(lyt, protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    path,
		Content: []byte("new\n"),
		Mode:    0o640,
		Backup:  true,
	})
	if err != nil {
		t.Fatalf("FileHandler() error = %v", err)
	}

	if !changed {
		t.Fatalf("changed = false, want true")
	}

	backup, err := afero.ReadFile(lyt.FS, backupPath)
	if err != nil {
		t.Fatalf("ReadFile(backup) error = %v", err)
	}

	if string(backup) != "old\n" {
		t.Fatalf("backup = %q, want %q", backup, "old\n")
	}

	_, _, err = FileHandler(lyt, protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    path,
		Content: []byte("newer\n"),
		Mode:    0o640,
		Backup:  true,
	})
	if err != nil {
		t.Fatalf("FileHandler() second error = %v", err)
	}

	backup, err = afero.ReadFile(lyt.FS, backupPath)
	if err != nil {
		t.Fatalf("ReadFile(backup) second error = %v", err)
	}

	if string(backup) != "old\n" {
		t.Fatalf("backup was overwritten: %q", backup)
	}
}

func TestFileHandlerMeta(t *testing.T) {
	lyt, _ := testFileLayout()

	path := filepath.Join(lyt.Var, "gd-tools", "test.conf")

	if err := afero.WriteFile(lyt.FS, path, []byte("hello\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, changed, err := FileHandler(lyt, protocol.File{
		Task: protocol.FileTaskMeta,
		Path: path,
		Mode: 0o644,
	})
	if err != nil {
		t.Fatalf("FileHandler() error = %v", err)
	}

	if changed {
		t.Fatalf("changed = true, want false")
	}

	if got != `[ok] file "/var/gd-tools/test.conf" metadata are up to date` {
		t.Fatalf("status = %q", got)
	}

	info, err := lyt.FS.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Mode().Perm() != 0o644 {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), os.FileMode(0o644))
	}
}

func TestFileHandlerPostmapRunsWhenChanged(t *testing.T) {
	lyt, r := testFileLayout()

	path := filepath.Join(lyt.Var, "gd-tools", "virtual")

	got, changed, err := FileHandler(lyt, protocol.File{
		Task:    protocol.FileTaskPostmap,
		Path:    path,
		Content: []byte("root root@example.org\n"),
		Mode:    0o640,
	})
	if err != nil {
		t.Fatalf("FileHandler() error = %v", err)
	}

	if !changed {
		t.Fatalf("changed = false, want true")
	}

	if got != `[do] file "/var/gd-tools/virtual" has been postmapped` {
		t.Fatalf("status = %q", got)
	}

	if r.name != "postmap" {
		t.Fatalf("command = %q, want %q", r.name, "postmap")
	}

	wantArgs := []string{path}
	if !reflect.DeepEqual(r.args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", r.args, wantArgs)
	}

	exists, err := afero.Exists(lyt.FS, path+".db")
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}

	if !exists {
		t.Fatalf("expected db file to exist")
	}
}

func TestFileHandlerPostmapUpToDate(t *testing.T) {
	lyt, r := testFileLayout()

	path := filepath.Join(lyt.Var, "gd-tools", "virtual")

	if err := afero.WriteFile(lyt.FS, path, []byte("root root@example.org\n"), 0o640); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := afero.WriteFile(lyt.FS, path+".db", []byte("db\n"), 0o640); err != nil {
		t.Fatalf("WriteFile(db) error = %v", err)
	}

	got, changed, err := FileHandler(lyt, protocol.File{
		Task:    protocol.FileTaskPostmap,
		Path:    path,
		Content: []byte("root root@example.org\n"),
		Mode:    0o640,
	})
	if err != nil {
		t.Fatalf("FileHandler() error = %v", err)
	}

	if changed {
		t.Fatalf("changed = true, want false")
	}

	if got != `[ok] postmap "/var/gd-tools/virtual" is up to date` {
		t.Fatalf("status = %q", got)
	}

	if r.name != "" {
		t.Fatalf("Run() was called unexpectedly: %s %v", r.name, r.args)
	}
}

func TestFileHandlerUnsupportedTask(t *testing.T) {
	lyt, _ := testFileLayout()

	_, _, err := FileHandler(lyt, protocol.File{
		Task: "unknown",
		Path: "/tmp/test",
	})
	if err == nil {
		t.Fatalf("FileHandler() error = nil, want error")
	}
}

func TestUnitsInstallAndEnableOnUpdate(t *testing.T) {
	for _, unit := range []struct {
		template, service string
	}{
		{"system/gd-mail.service", "gd-mail-example.test.service"},
		{"system/gd-apps.service", "gd-apps.service"},
	} {
		t.Run(unit.service, func(t *testing.T) {
			testUnitInstallAndEnable(t, unit.template, unit.service)
		})
	}
}

func testUnitInstallAndEnable(t *testing.T, template, service string) {
	t.Helper()
	lyt, runner := testFileLayout()
	const install = "[Install]\nWantedBy=multi-user.target"
	content := string(render.Parse(template, struct {
		Path, Domain, Vmail, Rspamd, FQDN string
	}{
		Path:   lyt.BootstrapBinary(),
		Domain: "example.test",
		Vmail:  lyt.VmailPath(),
		Rspamd: lyt.DataPath("rspamd"),
		FQDN:   "apps.example.test",
	}))
	if template == "system/gd-mail.service" && !strings.Contains(content, "ReadWritePaths="+lyt.VmailPath()+" "+lyt.DataPath("rspamd")+"\n") {
		t.Fatal("missing writable Selfcare paths")
	}
	old, found := strings.CutSuffix(strings.TrimSpace(content), "\n\n"+install)
	if !found {
		t.Fatalf("rendered unit is missing its install block:\n%s", content)
	}

	path := lyt.ServicePath(service)
	if err := lyt.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := lyt.WriteFile(path, []byte(old+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	file := protocol.File{
		Task:    protocol.FileTaskService,
		Path:    path,
		Content: []byte(content),
		Mode:    0o644,
	}
	for _, changed := range []bool{true, false} {
		runner.calls = nil
		if _, got, err := FileHandler(lyt, file); err != nil || got != changed {
			t.Fatalf("FileHandler changed = %t, want %t: %v", got, changed, err)
		}
		want := []string{"systemctl enable " + service + " --now"}
		if changed {
			want = append([]string{"systemctl daemon-reload"}, want...)
		}
		if !reflect.DeepEqual(runner.calls, want) {
			t.Fatalf("commands = %v, want %v", runner.calls, want)
		}
		got, err := lyt.ReadFile(path)
		if err != nil || string(got) != content {
			t.Fatalf("installed unit = %q: %v", got, err)
		}
	}
}
