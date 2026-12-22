package deploy

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func DeployCertificate(ctx context.Context, dctx *DeployContext, service, provider string, domains ...string) error {
	if dctx.SkipDNS {
		panic("DeployCertificate called with SkipDNS enabled")
	}
	if len(domains) == 0 {
		return fmt.Errorf("missing domains in certificate deployment")
	}

	org := dctx.Organization
	lyt := dctx.Layout
	fqdn := domains[0]

	if err := org.EnsureCertificate(provider, domains...); err != nil {
		return err
	}

	source := filepath.Join(resource.CertificatesDir, fqdn)

	cert, err := org.Layout.ReadFile(filepath.Join(source, resource.CertificateFile))
	if err != nil {
		return err
	}

	key, err := org.Layout.ReadFile(filepath.Join(source, resource.CertificateKeyFile))
	if err != nil {
		return err
	}

	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.EtcPath(service, "tls"),
		DirMode: 0o750,
		User:    "root",
		Group:   service,
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.EtcPath(service, "tls", fqdn),
		DirMode: 0o750,
		User:    "root",
		Group:   service,
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath(service, "tls", fqdn, "pubcert.pem"),
		Content: cert,
		Mode:    0o640,
		User:    "root",
		Group:   service,
		Service: service,
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath(service, "tls", fqdn, "privkey.pem"),
		Content: key,
		Mode:    0o640,
		User:    "root",
		Group:   service,
		Service: service,
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
