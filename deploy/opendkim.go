package deploy

import (
	"context"
	"fmt"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployOpenDKIMDescribe = `Deploy DKIM signing on the organization's mail server.

The command prepares mail discovery and configures OpenDKIM for the
organization's email domains.`

func DeployOpenDKIMCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "13-opendkim",
		Short: "Deploy DKIM signing",
		Long:  deployOpenDKIMDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployOpenDKIMRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployOpenDKIMRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if !dctx.IsMailServer() {
		return ErrOnlyOnMailServer
	}

	if err := deployDiscoveryRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying OpenDKIM")
		return nil
	}

	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath("opendkim"),
		DirMode: 0o750,
		User:    "root",
		Group:   "opendkim",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath("opendkim", "keys"),
		DirMode: 0o750,
		User:    "root",
		Group:   "opendkim",
	})

	var keyBld protocol.Builder
	var signingBld protocol.Builder

	for _, dom := range dctx.Organization.Domains {
		selector, privKey, err := dom.GetLocalDKIM()
		if err != nil {
			return err
		}

		req.AddDirectory(protocol.Directory{
			Path:    lyt.DataPath("opendkim", "keys", dom.DomName),
			DirMode: 0o750,
			User:    "root",
			Group:   "opendkim",
		})

		privKeyPath := lyt.DataPath("opendkim", "keys", dom.DomName, selector+".private")
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    privKeyPath,
			Content: privKey,
			Mode:    0o640,
			User:    "root",
			Group:   "opendkim",
			Service: "opendkim",
		})

		keyLine := fmt.Sprintf("%s._domainkey.%s %s:%s:%s",
			selector, dom.DomName,
			dom.DomName, selector, privKeyPath,
		)
		keyBld.Add(keyLine)

		signingLine := fmt.Sprintf("*@%s %s._domainkey.%s",
			dom.DomName, selector, dom.DomName,
		)
		signingBld.Add(signingLine)
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim", "KeyTable"),
		Content: keyBld.Bytes(),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim", "SigningTable"),
		Content: signingBld.Bytes(),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim", "TrustedHosts"),
		Content: render.Parse("opendkim/trusted.hosts", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim.conf"),
		Content: render.Parse("opendkim/opendkim.conf", srv),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}
