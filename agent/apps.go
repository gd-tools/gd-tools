package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/gd-tools/gd-tools/webrender"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

// NewAppsCommand creates the apps subcommand.
const appsDescribe = `Serve the application overview for the specified server FQDN.

The service uses the deployed configuration.`

func NewAppsCommand(lyt *layout.Layout) *cobra.Command {
	return &cobra.Command{
		Use:   "apps <fqdn>",
		Short: "Serve the non-mail web server",
		Long:  appsDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunApps(lyt, cmd, args)
		},
	}
}

// RunApps starts the non-mail HTTP server.
func RunApps(lyt *layout.Layout, cmd *cobra.Command, args []string) error {
	ctx, stop := signal.NotifyContext(
		cmd.Context(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	return ServeApps(ctx, lyt, args[0])
}

// ServeApps serves the informational page for the apps host.
func ServeApps(ctx context.Context, lyt *layout.Layout, fqdn string) error {
	if lyt == nil {
		lyt = layout.Prod()
	}

	appsData, err := afero.ReadFile(lyt.FS, lyt.DataPath(fqdn, protocol.AppsInfoName))
	if err != nil {
		return fmt.Errorf("read apps info: %w", err)
	}

	var appsInfo protocol.AppsInfo
	if err := json.Unmarshal(appsData, &appsInfo); err != nil {
		return fmt.Errorf("parse apps info: %w", err)
	}

	if appsInfo.Port <= 0 || appsInfo.Port > 65535 {
		return fmt.Errorf("invalid apps port: %d", appsInfo.Port)
	}

	mux := http.NewServeMux()

	mux.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.FS(webrender.StaticFS())),
		),
	)

	mux.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) {
		logo, err := afero.ReadFile(lyt.FS, lyt.DataPath(fqdn, protocol.AppsLogoName))
		if err != nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(logo)
	})

	if appsInfo.HasFavicon {
		mux.HandleFunc("GET /favicon.png", servePNG(lyt, lyt.DataPath(fqdn, protocol.AppsFaviconName)))
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serveAppsPage(w, r, appsInfo)
	})

	addr := fmt.Sprintf("127.0.0.1:%d", appsInfo.Port)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen at %s: %w", addr, err)
	}

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Apps for %s starting at %s", fqdn, addr)

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("ERROR: apps shutdown: %v", err)
		}
	}()

	err = srv.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve apps: %w", err)
	}

	return nil
}

func serveAppsPage(w http.ResponseWriter, r *http.Request, appsInfo protocol.AppsInfo) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	lang := ui.RequestLanguage(r, appsInfo.Language)
	lang.SetHeaders(w)
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, methodNotAllowed.Localize(lang), http.StatusMethodNotAllowed)
		return
	}

	page := struct {
		HasFavicon  bool
		Language    ui.Language
		Title       string
		DisplayName string
		ImprintURL  string
		PrivacyURL  string
		Version     string
	}{
		HasFavicon:  appsInfo.HasFavicon,
		Language:    lang,
		Title:       lang.Text("Serverinformationen", "Server information"),
		DisplayName: appsInfo.DisplayName,
		ImprintURL:  appsInfo.ImprintURL,
		PrivacyURL:  appsInfo.PrivacyURL,
		Version:     foundation.GetVersion(),
	}

	html := webrender.ParseHTML("base", page, "apps/base.html")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(html)
}
