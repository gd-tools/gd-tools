package deploy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployCaddyDescribe = `Deploy Caddy on the current server after applying the DNS prerequisites.

Use the Caddy package installed during basic system setup.
Generate the applicable reverse-proxy and site configuration.`

func DeployCaddyCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "04-caddy",
		Short: "Deploy the Caddy reverse proxy server",
		Long:  deployCaddyDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployCaddyRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployCaddyRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployCaddyPrerequisites(ctx, dctx); err != nil {
		return err
	}
	if ui.Dry() {
		return nil
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func deployCaddyPrerequisites(ctx context.Context, dctx *DeployContext) error {
	if err := deployDNSRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying Caddy")
		return nil
	}

	if !dctx.IsMailServer() {
		if err := caddyAppsData(ctx, dctx); err != nil {
			return err
		}
		if err := caddyAppsService(ctx, dctx); err != nil {
			return err
		}
	}

	if err := caddySites(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func caddyAppsData(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(srv.FQDN()),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	if org.Favicon != "" {
		data, err := LoadLogo(lyt, org.Favicon, 64)
		if err != nil {
			return fmt.Errorf("load favicon %q: %w", org.Favicon, err)
		}
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.DataPath(srv.FQDN(), protocol.AppsFaviconName),
			Content: data,
			Mode:    0o640,
			User:    "root",
			Group:   "www-data",
		})
	}

	appsInfo := protocol.AppsInfo{
		HasFavicon:  org.Favicon != "",
		Language:    org.Language,
		Port:        srv.AppsPort,
		FQDN:        srv.FQDN(),
		DisplayName: org.DisplayName,
		ImprintURL:  org.ImprintURL,
		PrivacyURL:  org.PrivacyURL,
	}
	appsData, err := json.MarshalIndent(appsInfo, "", "  ")
	if err != nil {
		return err
	}
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(srv.FQDN(), protocol.AppsInfoName),
		Content: appsData,
		Mode:    0o640,
		User:    "root",
		Group:   "www-data",
		Service: "gd-apps",
	})

	if org.LogoFile != "" {
		logoData, err := LoadLogo(lyt, org.LogoFile, 512)
		if err != nil {
			return err
		}
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.DataPath(srv.FQDN(), protocol.AppsLogoName),
			Content: logoData,
			Mode:    0o640,
			User:    "root",
			Group:   "www-data",
			Service: "gd-apps",
		})
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func caddyAppsService(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	vars := struct {
		Path string
		FQDN string
	}{
		Path: lyt.BootstrapBinary(),
		FQDN: srv.FQDN(),
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskService,
		Path:    lyt.ServicePath("gd-apps.service"),
		Content: render.Parse("system/gd-apps.service", vars),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "gd-apps",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func caddySites(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.CaddyPath(),
		DirMode: 0o755,
		User:    "caddy",
		Group:   "caddy",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.CaddySitesDir(),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	dctx.caddyFiles = append(dctx.caddyFiles, baseCaddySites(dctx)...)

	vars := struct {
		Email string
		Path  string
	}{
		Email: dctx.Organization.AdminEmail(),
		Path:  lyt.CaddyPath(),
	}
	data := render.Parse("caddy/Caddyfile", vars)

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("caddy", "Caddyfile"),
		Content: data,
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "caddy",
	})

	dctx.caddyFiles = append(dctx.caddyFiles, req.Files...)
	req.Files = nil
	_, err := Send(ctx, dctx, &req)
	return err
}

func baseCaddySites(dctx *DeployContext) []protocol.File {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	var sites []protocol.File

	if dctx.IsMailServer() {
		for index := range org.Domains {
			dom := &org.Domains[index]

			sites = append(sites, protocol.File{
				Task:      protocol.FileTaskWrite,
				Path:      lyt.CaddySitePath(dom.DiscoverySiteName()),
				Content:   render.Parse("discovery/caddy", dom),
				PublicDNS: publicAliases(srv, dom.DomName, dom.DiscoveryFQDNs()),
				Mode:      0o644,
				User:      "root",
				Group:     "root",
				Service:   "caddy",
			})

			sites = append(sites, protocol.File{
				Task:      protocol.FileTaskWrite,
				Path:      lyt.CaddySitePath(dom.SelfcareSiteName()),
				Content:   render.Parse("selfcare/caddy", dom),
				PublicDNS: publicAliases(srv, dom.DomName, dom.MailFQDNs()),
				Mode:      0o644,
				User:      "root",
				Group:     "root",
				Service:   "caddy",
			})
		}
	} else {
		sites = append(sites, protocol.File{
			Task:      protocol.FileTaskWrite,
			Path:      lyt.CaddySitePath(srv.FQDN()),
			Content:   render.Parse("system/apps.caddy", srv),
			PublicDNS: []protocol.PublicDNS{publicHost(srv, srv.DomainName, srv.FQDN())},
			Mode:      0o644,
			User:      "root",
			Group:     "root",
			Service:   "caddy",
		})
	}

	return sites
}
