package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployRspamdDescribe = `Deploy Rspamd on the organization's mail server.

The command prepares the mail server through Dovecot and configures spam
filtering and reputation settings.`

func DeployRspamdCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "17-rspamd",
		Short: "Deploy spam filtering",
		Long:  deployRspamdDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployRspamdRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployRspamdRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if !dctx.IsMailServer() {
		return ErrOnlyOnMailServer
	}

	if err := deployDovecotRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying Rspamd")
		return nil
	}

	if err := rspamdActions(ctx, dctx); err != nil {
		return err
	}

	if err := rspamdDKIM(ctx, dctx); err != nil {
		return err
	}

	if err := rspamdExtern(ctx, dctx); err != nil {
		return err
	}

	if err := rspamdHeaders(ctx, dctx); err != nil {
		return err
	}

	if err := rspamdSettings(ctx, dctx); err != nil {
		return err
	}

	if err := rspamdWhitelist(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func rspamdActions(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "actions.conf"),
		Content: render.Parse("rspamd/actions.conf", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "greylist.conf"),
		Content: render.Parse("rspamd/greylist.conf", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func rspamdDKIM(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	content := render.Parse("rspamd/dkim_signing.conf", srv)
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "dkim_signing.conf"),
		Content: content,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func rspamdExtern(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	var rblTemplate, groupsTemplate string

	switch {
	case org.SpamhausKey != "" && org.SpamratsKey != "":
		rblTemplate = "rbl_spamhaus_spamrats.conf"
		groupsTemplate = "groups_spamhaus_spamrats.conf"

	case org.SpamhausKey != "" && org.SpamratsKey == "":
		rblTemplate = "rbl_spamhaus.conf"
		groupsTemplate = "groups_spamhaus.conf"

	case org.SpamhausKey == "" && org.SpamratsKey != "":
		rblTemplate = "rbl_spamrats.conf"
		groupsTemplate = "groups_spamrats.conf"

	default:
		rblTemplate = ""
		groupsTemplate = ""
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "options.inc"),
		Content: render.Parse("rspamd/options.inc", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "groups.conf"),
		Content: render.Parse("rspamd/"+groupsTemplate, srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "rbl.conf"),
		Content: render.Parse("rspamd/"+rblTemplate, srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func rspamdHeaders(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "milter_headers.conf"),
		Content: render.Parse("rspamd/milter_headers.conf", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func rspamdSettings(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "settings.conf"),
		Content: render.Parse("rspamd/settings.conf", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func rspamdWhitelist(ctx context.Context, dctx *DeployContext) error {
	req := rspamdWhitelistRequest(dctx)
	_, err := Send(ctx, dctx, &req)
	return err
}

func rspamdWhitelistRequest(dctx *DeployContext) protocol.Request {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	var bld protocol.Builder
	for _, rep := range dctx.Organization.Reputations {
		bld.Add(rep.Domain)
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath("rspamd", "whitelist_domain.map"),
		Content: bld.Bytes(),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskTouch,
		Path:    lyt.DataPath("rspamd", "whitelist_account.map"),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("rspamd", "local.d", "multimap.conf"),
		Content: render.Parse("rspamd/multimap.conf", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "rspamd",
	})

	return req
}
