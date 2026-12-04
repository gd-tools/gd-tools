# gd-tools

**A pragmatic Go toolchain for self-hosted infrastructure.**

gd-tools is a set of composable tools for building, provisioning, and operating
self-hosted systems in a reproducible and transparent way.

Instead of relying on large, generic frameworks, gd-tools focuses on explicit
models, typed configuration, and deterministic workflows. Systems are described
once, generated from source, and deployed in a controlled and repeatable manner.

gd-tools is designed for operators who want to understand and own their stack —
from initial setup to long-term maintenance — without hiding complexity behind
layers of abstraction.

It favors clarity over convenience, reproducibility over flexibility, and code
over ad-hoc scripting. All artifacts are generated, not edited by hand. All
changes are intentional, reviewable, and repeatable.

gd-tools is opinionated by design and aims to stay small, inspectable, and
adaptable over time.

While gd-tools is designed to stay adaptable, it does make a set of explicit
assumptions about the target environment.

The reference environment for gd-tools is a self-hosted setup on Hetzner
infrastructure. This includes virtual machines hosted as Hetzner Cloud servers,
DNS management via the Hetzner Cloud API, and off-site backups using Hetzner
Storage Boxes.

These assumptions are not hard requirements, but they strongly influence the
default workflows, integrations, and abstractions provided by gd-tools. Other
providers can be or have been integrated (e.g. the IONOS and Cloudflare DNS APIs),
but Hetzner is treated as the primary, well-tested baseline.

## Getting started

Download the `gdt` release for your workstation from the
[GitHub releases page](https://github.com/gd-tools/gd-tools/releases).
Client builds are available for Linux and macOS on amd64 and arm64.
Put `gdt` on your `PATH`. It includes the agent for Ubuntu amd64 servers
and installs or updates it over SSH when required.

Run these commands from a dedicated local directory for the organization.
Replace `example.test` with a domain you administer:

```sh
gdt --version
gdt create organization --name "Example Organization" --origin example.test
gdt show organization
```

Organization files contain credentials. Keep them outside the public source
repository. If you track them with Git, use a separate private repository.

Use `gdt create server --help` and `gdt create domain --help` to configure the
first mail server and its primary mail domain. Review `gdt deploy email --help`
before deployment. Before the first deployment, verify the server's SSH host
key fingerprint and add the verified key to your OpenSSH `known_hosts`.

Additional operational guides will be published as they are reviewed.

## Organization model

Each organization has exactly one mail server. Its fully qualified domain
name is `<MailHost>.<Origin>`, where `MailHost` is the configured mail hostname
and `Origin` is the organization's primary domain. In Go, `org.MailFQDN()`
returns this name. Create the mail server before adding any other servers to
the organization.

For a custom browser tab icon, set `--favicon` when creating or updating
the organization. The Apps overview uses the organization icon. Mail
Selfcare inherits it unless the domain has its own `--favicon` value.
Use a PNG, JPEG or GIF image. Deployment publishes it as a PNG up to
64 pixels on each side. Set `--favicon=` to clear the setting, then redeploy
the affected service.

## End-user languages

Administrative commands and diagnostics use English. The self-service pages
and the server information page use weighted browser language preferences,
then the organization's configured language, then German. A password reset
email uses the language of the request that initiated it. Password letters
use the organization's language regardless of the workstation locale.

Set the organization language with `--language=de` or `--language=en`.
The region remains a separate application setting. Redeploy the relevant
service after changing the organization's language. When adding a supported
language, update the language selection in `ui/language.go` together with
the self-service messages, HTML templates, reset email and password letter.
Exercise each surface in the new language before enabling it in the CLI.

---

## Caddy configuration activation

At the end of a Caddy deployment, the agent validates proposed changes
against a temporary copy of the complete Caddy configuration tree,
including existing sites. It validates each intermediate configuration
before publishing any changes, then atomically replaces each changed file.
The generated Caddyfile imports sites by relative path. Keep custom imports
within the configuration tree so the candidate can be validated in isolation.

The agent applies the saved Caddyfile even when its files have not changed.
A running Caddy uses a regular reload without `--force`. An inactive
Caddy is validated and started. If the reload fails, rerun the deployment
to reconcile the saved configuration with the running service.
Successful activation confirms local configuration only. DNS propagation
and certificate issuance may still be in progress.

The agent serializes its own Caddy configuration changes. Coordinate manual
edits or reloads separately when they affect the same service.

## Nextcloud public URL and internal webroot

Caddy strips the public `SubDir` prefix before proxying to Nextcloud.
Apache serves Nextcloud at `/` inside the container, so its
`htaccess.RewriteBase` is always `/`. Nextcloud uses `overwritewebroot`
for the public prefix and `overwrite.cli.url` for the public base URL.
The base URL has no trailing slash. Caddy redirects an exact subdirectory
request such as `/service` to `/service/`. A root deployment uses an empty
public webroot and serves the landing page at `/`.

Deployment readiness checks the local application independently of Caddy,
public DNS and TLS. For release acceptance, run the following checks on
a test server for a root deployment and a subdirectory deployment. Repeat
them after redeploying an existing instance with a stale Apache rewrite base.

| Check | Root instance | Subdirectory instance |
| --- | --- | --- |
| Public landing page | Open `/` | Open `/service` and verify the redirect to `/service/` |
| Login page and sign-in | Open `/login` and sign in | Open `/service/login` and sign in |
| Static and dynamic assets | Verify CSS, JavaScript and a dynamic preview load | Verify the same assets load under `/service/` |
| URLs without `index.php` | Navigate to `/apps/files/` | Navigate to `/service/apps/files/` |
| CalDAV and CardDAV | Check both `/.well-known/` redirects to `/remote.php/dav/` and sync with a DAV client | Check both redirects to `/service/remote.php/dav/` and sync with a DAV client |
| WebDAV files | List and read a file via `/remote.php/dav/files/<user>/` | List and read a file via `/service/remote.php/dav/files/<user>/` |

## WordPress deployment and acceptance

Run `gdt deploy wordpress <fqdn>` to start the stack, check the database
and the local WordPress page, then activate the Caddy site. Complete the
first-time setup in the browser. The agent checks the native installer form
for an empty database or the native login form for an installed site. The
local check uses the public host and proxy HTTPS headers over loopback.
It does not depend on Caddy, public DNS or TLS.

Use `--pull` to refresh the configured images. The official image seeds
WordPress into the persistent web directory at first startup. A new image
can update the container runtime while the WordPress core in that directory
retains its own version. Use WordPress's native core and database upgrade
workflow for that installation. A pending or incompatible schema stops
deployment before Caddy changes. Existing Caddy routes remain available
for the operator to complete a native upgrade. Deployments do not run
plugin or theme updates.

| Test-server check | Expected result |
| --- | --- |
| First deployment | Canonical HTTPS URL reaches the browser installer after Caddy activation |
| Manual setup | Create the administrator in the browser and reach the installed site |
| Sign-in and administration | Log in and open the dashboard without a redirect loop |
| Static and dynamic assets | Load CSS, JavaScript and dynamically generated content |
| Permalinks | Enable a pretty permalink structure and open a post by its new URL |
| Media | Upload and retrieve a file |
| REST API | Retrieve the REST index and verify a representative endpoint |
| Unchanged redeploy | Site, administrator, login session, keys, salts and content remain intact |
| Image change with existing data | Verify the new image and preserved database, uploads, plugins and themes. Exercise the native database upgrade prompt separately |
| Reboot | Existing site returns without gdt, including with delayed MariaDB startup |
| Interrupted deployment | Retry the same command after interruption before readiness and after Caddy file publication |

## Release client and embedded agent

Each release client contains the same statically linked Linux/amd64
`gd-tools` agent for Ubuntu servers. Only the native `gdt` binary is
needed on the administrator's workstation. The existing SSH bootstrap
uploads the embedded agent when the server needs that release.

Run `make embedded-gdt` for a local deployable client at
`dist/local/gdt`. This builds the agent first and gives both binaries
the same version. GoReleaser uses the Git release tag or its snapshot
version for both builds. To check the release configuration without
publishing, run `goreleaser check` and `goreleaser release --snapshot`
in a checkout with an empty release output directory.

Regular Go builds and tests require no generated agent. A `gdt` built
without the `embedagent` build tag uses the `gd-tools` file next to it.

## Release licenses and corresponding source

gd-tools is distributed under GPL-3.0. The release hook uses
`go-licenses` v2.0.1. Install that build tool with
`go install github.com/google/go-licenses/v2@v2.0.1` if needed.
The release configuration is verified with GoReleaser v2.20.4.

Each binary archive contains the same `licenses/` directory, with Go
toolchain notices, dependency notices and the module versions for each
target. The build rejects missing or unapproved dependency licenses.
The root `LICENSE*` files cover gd-tools and the bundled Diceware and
Pico CSS assets.

The additional notices cover independently licensed code carried by the
Go toolchain and by dependencies, including the musl and SQLite sources
and the glibc and GCC header translations carried by modernc. See
`licenses/go/NOTICE` and `licenses/dependencies/` in the archive.

Download `gd-tools_<version>_source.tar.gz` from the same
[GitHub release](https://github.com/gd-tools/gd-tools/releases) as
the binaries at no additional charge. Keep this archive available
alongside the binaries. It contains the project source, embedded
templates, build scripts and vendored Go dependencies. Its checksum
is included in `checksums.txt`. A local snapshot places the companion
archive alongside the binary archives in `dist/`.

To rebuild locally from the unpacked source, use the Go version, release
version and build date recorded in `licenses/BUILD-INFO`. Run
`make embedded-gdt GOFLAGS=-mod=vendor VERSION=<version> DATE=<date>`
with the recorded values to build the workstation's `gdt` and its embedded
Linux/amd64 agent. The Go toolchain is available from
[go.dev/dl](https://go.dev/dl/), and its source is published at
[go.googlesource.com/go](https://go.googlesource.com/go/).
