package agent

import (
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

func TestDispatchHelloChecksApplicationPrerequisites(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	check := func(want bool) {
		t.Helper()
		var resp protocol.Response
		if err := Dispatch(lyt, &protocol.Request{Hello: "hello"}, &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Version != foundation.Version || resp.AppReady != want {
			t.Errorf("Hello returned version %q and AppReady=%t, want %q and %t", resp.Version, resp.AppReady, foundation.Version, want)
		}
	}
	check(false)
	for _, dir := range []string{lyt.DataPath(), lyt.CaddySitesDir(), lyt.BinPath()} {
		if err := lyt.FS.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		check(false)
	}
	script := lyt.BinPath("bb.exec")
	if err := lyt.FS.Mkdir(script, 0o750); err != nil {
		t.Fatal(err)
	}
	check(false)
	if err := lyt.FS.Remove(script); err != nil {
		t.Fatal(err)
	}
	if err := afero.WriteFile(lyt.FS, script, []byte("test"), 0o750); err != nil {
		t.Fatal(err)
	}
	check(true)
}

func TestDispatchFilesRequestRestartOnlyOnChanges(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	marker := lyt.LibStatePath("dovecot")
	files := []protocol.File{
		{Task: protocol.FileTaskWrite, Path: lyt.EtcPath("caddy.conf"), Content: []byte("first"), Mode: 0o600, Service: "caddy"},
		{Task: protocol.FileTaskWrite, Path: lyt.EtcPath("dovecot.conf"), Content: []byte("second"), Mode: 0o600, Service: marker},
	}
	req := protocol.Request{Files: files}
	for _, changed := range []bool{true, false, true} {
		var resp protocol.Response
		if err := Dispatch(lyt, &req, &resp); err != nil {
			t.Fatal(err)
		}
		var want []string
		if changed {
			want = []string{"caddy"}
		}
		if !slices.Equal(resp.Services.Lines(), want) {
			t.Errorf("services = %v, want %v", resp.Services.Lines(), want)
		}
		if present, err := lyt.Exists(marker); err != nil || present != changed {
			t.Fatalf("marker present = %t, want %t, error %v", present, changed, err)
		}
		for _, file := range files {
			data, err := lyt.ReadFile(file.Path)
			if err != nil || string(data) != string(file.Content) {
				t.Errorf("unexpected contents for %s: %q, %v", file.Path, data, err)
			}
		}
		if changed {
			if err := lyt.Remove(marker); err != nil {
				t.Fatal(err)
			}
		} else {
			files[0].Content = []byte("updated caddy")
			files[1].Content = []byte("updated dovecot")
		}
	}
}
