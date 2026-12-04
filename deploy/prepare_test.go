package deploy

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
)

func TestArchiveDataContainsAgentBootstrapFiles(t *testing.T) {
	srv := &resource.Server{
		TLSPort:   45678,
		Transport: transport.Transport{CACrt: "synthetic CA", AgentKey: "synthetic agent key", AgentCrt: "synthetic agent certificate"},
	}
	lyt := layout.Test(t.TempDir())
	data, err := archiveData(lyt, srv)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]struct {
		mode    int64
		content string
	}{
		"gd-tools.service":     {0o644, fmt.Sprintf("ExecStart=%s agent --port=%d\n", lyt.BootstrapBinary(), srv.TLSPort)},
		transport.FileCACrt:    {0o644, srv.Transport.CACrt},
		transport.FileAgentKey: {0o600, srv.Transport.AgentKey},
		transport.FileAgentCrt: {0o644, srv.Transport.AgentCrt},
	}
	reader := tar.NewReader(bytes.NewReader(data))
	for {
		entry, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		expected, ok := want[entry.Name]
		if !ok {
			t.Fatalf("unexpected or duplicate archive entry %q", entry.Name)
		}
		delete(want, entry.Name)
		if entry.Typeflag != tar.TypeReg || entry.Mode != expected.mode {
			t.Errorf("%s: type %c, mode %o, want regular file with mode %o", entry.Name, entry.Typeflag, entry.Mode, expected.mode)
		}
		body, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		matches := string(body) == expected.content
		if entry.Name == "gd-tools.service" {
			matches = strings.Contains(string(body), expected.content)
		}
		if !matches {
			t.Errorf("unexpected contents for %s", entry.Name)
		}
	}
	for name := range want {
		t.Errorf("missing archive entry %s", name)
	}
}
