package deploy

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/gd-tools/gd-tools/ui"
)

func TestAppDeployPrerequisites(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	keys, err := transport.Generate("localhost")
	if err != nil {
		t.Fatal(err)
	}
	bl, err := baseline.LoadBaseline(baseline.DefaultBaseline)
	if err != nil {
		t.Fatal(err)
	}
	org := &resource.Organization{
		Layout: lyt, Origin: "example.test", MailHost: "mail", RelayLocal: "relay",
		Domains: []resource.Domain{{DomName: "example.test"}},
		Servers: []resource.Server{{
			// Both PTR checks use the same local endpoint. No DNS records are written.
			HostName: "localhost", IPv4Addr: "127.0.0.1", IPv6Addr: "127.0.0.1",
			Transport: *keys, Baseline: bl, Layout: lyt,
		}},
	}
	host := &org.Servers[0]
	const fqdn = "app.example.test"
	header := resource.AppHeader{
		Layout: lyt, Organization: org, Server: host, ServerFQDN: host.FQDN(),
		HostName: "app", DomainName: "example.test", AppDock: resource.AppDock{Port: 8040, Short: "app"},
	}
	org.Nextclouds = []resource.Nextcloud{{AppHeader: header, Admin: "admin", AdminPassword: "synthetic-$HOME-\""}}
	org.OwnClouds = []resource.OwnCloud{{AppHeader: header}}
	org.WordPresses = []resource.WordPress{{AppHeader: header, Password: "wordpress-db-fixture", Salt: "wordpress-salt-fixture"}}
	org.Seafiles = []resource.Seafile{{AppHeader: header, Admin: "admin@example.test", AdminPassword: "synthetic-seafile-password"}}
	org.Seafiles[0].Version = resource.SeafileVersion
	org.Redirects = []resource.Redirect{{AppHeader: header, Target: "https://target.example.test"}}

	archive, err := archiveData(lyt, host)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resource.SaveFile(lyt.FS, lyt.BootstrapArchive(), archive); err != nil {
		t.Fatal(err)
	}
	config, err := transport.LoadAgentTLSConfig(lyt)
	if err != nil {
		t.Fatal(err)
	}
	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	resource.SetCurrentOrganization(org)

	for _, name := range []string{"nextcloud", "owncloud", "wordpress", "seafile", "redirect"} {
		t.Run(name, func(t *testing.T) {
			fullDeployment := name == "nextcloud" || name == "wordpress" || name == "seafile"
			for _, tc := range []struct {
				name      string
				response  protocol.Response
				wantError string
				pull      bool
				resources bool
				failAt    string
			}{
				{name: "first deployment"},
				{name: "explicit pull on deployment", pull: true},
				{name: "provision resources", resources: true},
				{name: "resource provisioning fails", resources: true, failAt: "https", wantError: "create Seafile library failed"},
				{name: "database timeout", failAt: "start", wantError: "db healthcheck timed out"},
				{name: "not ready locally", failAt: "reconcile", wantError: "local readiness failed"},
				{name: "TLS certificate pending", failAt: "https", wantError: "HTTPS readiness failed"},
				{name: "Caddy activation fails then retries", failAt: "reload", wantError: "Caddy reload failed"},
				{name: "APT breakpoint", response: protocol.Response{Breakpoint: "one package needs upgrade - run command again with --upgrade"}, wantError: "needs upgrade"},
				{name: "reboot breakpoint", response: protocol.Response{Breakpoint: "reboot required after package upgrade"}, wantError: "reboot required"},
				{name: "failed prerequisite", response: protocol.Response{Error: "synthetic setup error"}, wantError: "synthetic setup error"},
			} {
				if tc.pull && name == "redirect" || tc.failAt != "" && !fullDeployment || (tc.failAt == "https" || tc.resources) && name != "seafile" {
					continue
				}
				t.Run(tc.name, func(t *testing.T) {
					if tc.resources {
						sea := &org.Seafiles[0]
						initial := *sea
						t.Cleanup(func() { *sea = initial })
						sea.Users = []resource.SeafileUser{{Login: "user@example.test", InitialPassword: "synthetic-user-password"}}
						sea.Groups = []resource.SeafileGroup{{Name: "Readers", Members: []string{"user@example.test"}}}
						sea.Libraries = []string{"Documents"}
						sea.Grants = []resource.SeafileGrant{{Library: "Documents", Group: "Readers", Permission: resource.SeafileRead}}
					}
					listener, err := tls.Listen("tcp4", "127.0.0.1:0", config)
					if err != nil {
						t.Fatal(err)
					}
					defer listener.Close()
					host.TLSPort = listener.Addr().(*net.TCPAddr).Port
					var stages []string
					var failedReload bool
					var firstWordPressCompose string
					stopped := make(chan error, 1)
					go func() {
						stopped <- answerAppDeployRequests(listener, func(req protocol.Request) protocol.Response {
							if req.Hello != "" {
								stages = append(stages, "hello")
								return protocol.Response{Version: foundation.Version, AppReady: false}
							}
							if req.System != nil {
								stages = append(stages, "system")
								return tc.response
							}

							if req.Compose != nil {
								stages = append(stages, "start")
								pull := req.Compose.Pull
								if pull != tc.pull {
									t.Errorf("agent start received pull = %t, want %t", pull, tc.pull)
								}
							}
							if req.WordPress != nil {
								if req.WordPress.PublicHost != fqdn || req.WordPress.Port != header.Port || req.WordPress.FQDN != fqdn {
									t.Error("WordPress readiness targeted the wrong instance")
								}
							}
							if req.Nextcloud != nil || req.WordPress != nil {
								stages = append(stages, "reconcile")
							}
							if len(req.Reload.Services) > 0 {
								stages = append(stages, "reload")
								if fullDeployment && !slices.ContainsFunc(req.Files, func(f protocol.File) bool {
									return f.Path == lyt.CaddySitePath(fqdn)
								}) {
									t.Error("Caddy request does not contain the ready application site")
								}
							}
							if tc.failAt != "" && !failedReload && len(stages) > 0 && stages[len(stages)-1] == tc.failAt {
								failedReload = tc.failAt == "reload"
								return protocol.Response{Error: tc.wantError}
							}
							for _, file := range req.Files {
								if name == "redirect" && file.Path == lyt.CaddySitePath(fqdn) {
									stages = append(stages, "redirect")
									if req.Reload.Names() != "caddy" {
										t.Errorf("redirect site was sent without Caddy activation")
									}
								}
								if name == "wordpress" && strings.HasPrefix(file.Path, lyt.DataPath(fqdn, "html")+"/") {
									t.Error("WordPress deployment tried to rewrite persistent web content")
								}
								if file.Path == lyt.DataPath(fqdn, "compose.yaml") {
									stages = append(stages, "app")
									assertAppComposeTemplate(t, name, string(file.Content))
									if name == "wordpress" {
										compose := string(file.Content)
										if firstWordPressCompose == "" {
											firstWordPressCompose = compose
										} else if firstWordPressCompose != compose {
											t.Error("WordPress retry changed the Compose configuration")
										}
										if file.Mode != 0o600 || !strings.Contains(compose, `"wordpress-db-fixture"`) {
											t.Error("WordPress Compose permissions or persisted database credentials changed")
										}
										for index, key := range []string{"AUTH_KEY", "SECURE_AUTH_KEY", "LOGGED_IN_KEY", "NONCE_KEY", "AUTH_SALT", "SECURE_AUTH_SALT", "LOGGED_IN_SALT", "NONCE_SALT"} {
											want := fmt.Sprintf(`"wordpress-salt-fixture_%d"`, index+1)
											if !slices.ContainsFunc(strings.Split(compose, "\n"), func(line string) bool {
												return strings.HasPrefix(strings.TrimSpace(line), "WORDPRESS_"+key+":") && strings.HasSuffix(line, want)
											}) {
												t.Errorf("WordPress Compose changed the persisted value for %s", key)
											}
										}
									}
								}
								if file.Path == lyt.BinPath("bb.exec") || file.Path == lyt.EtcPath("cron.d", "borg-backup") {
									stages = append(stages, "backup")
								}
							}
							if req.Seafile != nil {
								sea := req.Seafile
								if sea.VerifyHTTPS {
									stages = append(stages, "https")
									if sea.FQDN != fqdn || sea.HasResources() != tc.resources {
										t.Error("Seafile HTTPS request targeted the wrong instance or lost its provisioning mode")
									}
									if tc.resources {
										configured := org.Seafiles[0]
										if sea.Admin != configured.Admin || sea.AdminPassword != configured.AdminPassword ||
											len(sea.Users) != 1 || sea.Users[0] != protocol.SeafileUser(configured.Users[0]) ||
											len(sea.Groups) != 1 || sea.Groups[0].Name != "Readers" || !slices.Equal(sea.Groups[0].Members, configured.Groups[0].Members) ||
											!slices.Equal(sea.Libraries, configured.Libraries) || len(sea.Grants) != 1 ||
											sea.Grants[0] != (protocol.SeafileGrant{Library: "Documents", Group: "Readers", Permission: "r"}) {
											t.Error("Seafile HTTPS request lost desired resources or administrator credentials")
										}
									} else if sea.Admin != "" || sea.AdminPassword != "" {
										t.Error("Seafile HTTPS probe included credentials without resources")
									}
									if tc.failAt == "https" {
										return protocol.Response{Error: tc.wantError}
									}
									return protocol.Response{}
								}
								if sea.HasResources() || sea.FQDN != fqdn || sea.Project != header.Short || sea.Port != header.Port || sea.Pull != tc.pull ||
									sea.Admin != org.Seafiles[0].Admin || sea.AdminPassword != org.Seafiles[0].AdminPassword {
									t.Error("Seafile request lost its target, pull strategy or bootstrap credentials")
								}
								stages = append(stages, "start")
								if tc.failAt == "start" {
									return protocol.Response{Error: tc.wantError}
								}
								stages = append(stages, "reconcile")
								if tc.failAt == "reconcile" {
									return protocol.Response{Error: tc.wantError}
								}
							}
							return protocol.Response{}
						})
					}()

					org.CurrentServer = "previous.example.test"
					cmd := DeployCommand(lyt)
					ui.AddUserInterfaceFlags(cmd)
					cmd.SetOut(io.Discard)
					cmd.SetErr(io.Discard)
					args := []string{name, fqdn}
					if tc.pull {
						args = append(args, "--pull")
					} else if name != "redirect" && !fullDeployment {
						args = append(args, "--1-files")
					}
					cmd.SetArgs(args)
					ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
					defer cancel()
					err = cmd.ExecuteContext(ctx)

					var retryErr error
					if tc.failAt == "reload" {
						retry := DeployCommand(lyt)
						ui.AddUserInterfaceFlags(retry)
						retry.SetOut(io.Discard)
						retry.SetErr(io.Discard)
						retry.SetArgs(args)
						if org.CurrentServer != "previous.example.test" {
							t.Fatal("failed activation selected the server")
						}
						retryErr = retry.ExecuteContext(ctx)
					}

					_ = listener.Close()
					if agentErr := <-stopped; agentErr != nil {
						t.Fatal(agentErr)
					}
					wantStages := "hello,system"
					appFiles := ",app"
					if tc.failAt != "" {
						wantStages += appFiles + ",start"
						if tc.failAt != "start" {
							wantStages += ",reconcile"
						}
						if tc.failAt == "reload" || tc.failAt == "https" {
							wantStages += ",reload"
						}
						if tc.failAt == "https" {
							wantStages += ",https"
						}
						wantServer := "previous.example.test"
						if tc.failAt == "reload" {
							wantStages += ",hello,system" + appFiles + ",start,reconcile,reload"
							if name == "seafile" {
								wantStages += ",https"
							}
							wantServer = host.FQDN()
						}
						if err == nil || !strings.Contains(err.Error(), tc.wantError) || org.CurrentServer != wantServer || retryErr != nil {
							t.Fatalf("failed deployment or retry did not behave as expected: %v, retry %v", err, retryErr)
						}
					} else if tc.wantError == "" {
						if err != nil || org.CurrentServer != host.FQDN() {
							t.Fatalf("first deployment did not select its host: %v", err)
						}
						if name == "redirect" {
							wantStages += ",reload,redirect"
						} else {
							wantStages += appFiles
							if fullDeployment {
								wantStages += ",start,reconcile,reload"
								if name == "seafile" {
									wantStages += ",https"
								}
							} else if tc.pull {
								wantStages += ",start,reload"
							}
						}
					} else if err == nil || !strings.Contains(err.Error(), tc.wantError) || org.CurrentServer != "previous.example.test" {
						t.Fatalf("failed prerequisites did not stop deployment: %v", err)
					}
					if got := strings.Join(stages, ","); got != wantStages {
						t.Fatalf("stages = %s, want %s", got, wantStages)
					}
				})
			}
		})
	}
}

func assertAppComposeTemplate(t *testing.T, app, compose string) {
	t.Helper()
	want := []string{"pull_policy: missing", "restart: unless-stopped"}
	if app == "owncloud" {
		want = append(want, "test -f /etc/ocis/ocis.yaml", "ocis init", "exec ocis server", "ocis proxy health && ocis idp health && ocis idm health")
	} else {
		want = append(want, "healthcheck.sh", "--innodb_initialized", "condition: service_healthy")
	}
	if app == "nextcloud" {
		want = append(want, "redis-cli ping")
	}
	if app == "nextcloud" {
		want = append(want, "cron:", "/etc/gd-tools/ready.php", "/etc/gd-tools/cron/www-data",
			"depends_on:\n      app:\n        condition: service_healthy", `"127.0.0.1", "bootstrap"`)
		if strings.Contains(compose, "synthetic-") {
			t.Error("Nextcloud Compose contains the bootstrap admin password")
		}
		if strings.Contains(compose, "NEXTCLOUD_ADMIN_USER") || strings.Contains(compose, "post-installation") ||
			strings.Contains(compose, "NEXTCLOUD_INIT_HTACCESS") {
			t.Error("Nextcloud Compose still enables automatic installation or the old hook")
		}
	}
	if app == "seafile" {
		want = append(want, "name: app", "image: seafileltd/seafile-pro-mc:13.0-latest", "image: mariadb:10.11",
			"image: redis:7.4", "127.0.0.1:8040:80", "/db:/var/lib/mysql", "/shared:/shared", "subnet:", "gateway:",
			"SEAFILE_SERVER_HOSTNAME: \"app.example.test\"", "SEAFILE_SERVER_PROTOCOL: https",
			`MARIADB_ROOT_PASSWORD: "${GDT_SEAFILE_DB_ROOT_PASSWORD:?missing database root password}"`,
			`INIT_SEAFILE_MYSQL_ROOT_PASSWORD: "${GDT_SEAFILE_DB_ROOT_PASSWORD:?missing database root password}"`,
			"SEAFILE_MYSQL_DB_HOST: db\n", `SEAFILE_MYSQL_DB_PORT: "3306"`, "SEAFILE_MYSQL_DB_USER: seafile\n",
			`SEAFILE_MYSQL_DB_PASSWORD: "${GDT_SEAFILE_DB_PASSWORD:?missing database password}"`,
			"SEAFILE_MYSQL_DB_CCNET_DB_NAME: ccnet_db\n",
			"SEAFILE_MYSQL_DB_SEAFILE_DB_NAME: seafile_db\n",
			"SEAFILE_MYSQL_DB_SEAHUB_DB_NAME: seahub_db\n",
			`INIT_SEAFILE_ADMIN_EMAIL: "${GDT_SEAFILE_ADMIN:?missing initial administrator}"`,
			`INIT_SEAFILE_ADMIN_PASSWORD: "${GDT_SEAFILE_ADMIN_PASSWORD:?missing initial administrator password}"`,
			`JWT_PRIVATE_KEY: "${GDT_SEAFILE_JWT_KEY:?missing JWT key}"`,
			"CACHE_PROVIDER: redis\n", "REDIS_HOST: redis\n", `REDIS_PORT: "6379"`,
			"ENABLE_SEADOC: \"false\"", "ENABLE_NOTIFICATION_SERVER: \"false\"")
		if strings.Count(compose, "    image:") != 3 || strings.Contains(compose, "synthetic-seafile-password") {
			t.Error("Seafile Compose must contain exactly three images and keep bootstrap credentials in the environment file")
		}
	}
	for _, text := range want {
		if !strings.Contains(compose, text) {
			t.Errorf("%s Compose template is missing %q", app, text)
		}
	}
	if app == "wordpress" && strings.Contains(compose, "redis:") {
		t.Error("WordPress Compose unexpectedly depends on Redis")
	}
}

func answerAppDeployRequests(listener net.Listener, reply func(protocol.Request) protocol.Response) error {
	for {
		conn, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		err = func() error {
			defer conn.Close()
			if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
				return err
			}
			var req protocol.Request
			if _, err := protocol.DecodeMessage(conn, &req); err != nil {
				return err
			}
			return json.NewEncoder(conn).Encode(reply(req))
		}()
		if err != nil {
			return err
		}
	}
}

func TestNextcloudDeploymentHasNoManualStages(t *testing.T) {
	cmd := DeployNextcloudCmd(&DeployContext{Layout: layout.Test(t.TempDir())})
	for _, name := range []string{"1-files", "2-db", "3-stack", "4-caddy", "clear", "repair"} {
		if cmd.Flags().Lookup(name) != nil {
			t.Errorf("obsolete Nextcloud flag %q is still available", name)
		}
	}
	if cmd.Flags().Lookup(FlagPull) == nil {
		t.Fatal("Nextcloud deployment is missing the pull flag")
	}
}

func TestNextcloudPublicPaths(t *testing.T) {
	for _, tc := range []struct {
		name, input, path string
	}{
		{name: "root"},
		{name: "subdirectory", input: "/service/", path: "/service"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			org := &resource.Organization{Origin: "example.test"}
			nxt := &resource.Nextcloud{
				AppHeader: resource.AppHeader{
					Organization: org, Server: &resource.Server{}, HostName: "cloud", DomainName: "example.test",
					AppDock: resource.AppDock{Port: 8040},
				},
				SubDir: tc.input,
			}
			ctx := &DeployContext{Organization: org, Layout: lyt, Nextcloud: nxt, Server: nxt.Server}
			cfg, err := nextcloudSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SubDir != tc.path || cfg.URL != "https://cloud.example.test"+tc.path {
				t.Fatalf("public path = %q, URL = %q", cfg.SubDir, cfg.URL)
			}
			nextcloudCaddy(ctx)
			site := string(ctx.caddyFiles[0].Content)
			for _, dav := range []string{"caldav", "carddav"} {
				if want := "redir /.well-known/" + dav + " " + tc.path + "/remote.php/dav/ 301"; !strings.Contains(site, want) {
					t.Errorf("missing Caddy directive %q", want)
				}
			}
			if tc.path == "" {
				if strings.Contains(site, "handle_path") || !strings.Contains(site, "reverse_proxy 127.0.0.1:8040") {
					t.Errorf("expected a direct root proxy, got %s", site)
				}
			} else {
				for _, want := range []string{"redir /service /service/ 308", "handle_path /service/* {\n        reverse_proxy 127.0.0.1:8040"} {
					if !strings.Contains(site, want) {
						t.Errorf("missing Caddy directive %q", want)
					}
				}
			}
		})
	}
}
