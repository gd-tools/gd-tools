package agent

import (
	"bytes"
	"fmt"
	"text/template"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/webrender"
	"github.com/spf13/afero"
)

func SieveUpdate(lyt *layout.Layout, addr protocol.Address, prof *Profile) error {
	name := "templates/mail/sieve/dismiss.sieve"
	if prof.KeepMessages {
		name = "templates/mail/sieve/keep.sieve"
	}

	tpl, err := template.ParseFS(webrender.TemplateFS(), name)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, prof); err != nil {
		return err
	}

	path := lyt.MailboxesPath(addr.Domain, addr.Local, "sieve", "forwards.sieve")
	content := []byte(buf.String() + "\n")

	if err := afero.WriteFile(lyt.FS, path, content, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	return nil
}
