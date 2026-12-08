# gd-tools

[![Release](https://img.shields.io/github/v/release/gd-tools/gd-tools)](https://github.com/gd-tools/gd-tools/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/gd-tools/gd-tools)](https://go.dev/)
[![License](https://img.shields.io/github/license/gd-tools/gd-tools)](https://github.com/gd-tools/gd-tools/blob/HEAD/LICENSE)
[![Homebrew](https://img.shields.io/badge/homebrew-available-orange?logo=homebrew)](https://github.com/gd-tools/homebrew-gdt)
[![CI](https://github.com/gd-tools/gd-tools/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/gd-tools/gd-tools/actions/workflows/ci.yml)

gd-tools helps administrators deploy and maintain self-hosted infrastructure on
Ubuntu servers. It brings mail, DNS, backups, and web applications into one
configuration you can review and apply from your workstation.

It is for people who run their own servers and want a repeatable way to set up
services, add domains, and deploy applications. gd-tools replaces one-off setup
steps with declarative configuration. It follows KISS by keeping the model
small and applying changes when you run an explicit deployment command.

## How it works

An organization brings together your servers, domains, mail accounts, and
application instances. Each instance owns its user accounts and permissions.
An organization has one designated
mail server and can have additional servers for applications. Each application
instance identifies the server that hosts it.

`gdt` is the command-line tool on your workstation and the only executable
distributed in releases. It stores the organization's configuration locally.
When you deploy, `gdt` prepares the configuration and installs or updates its
embedded `gd-tools` agent over SSH as needed. SSH checks the server's host key,
and deployment requests to the agent use mutual TLS. The agent applies changes
to native services and Docker Compose applications on the target server.

```mermaid
flowchart LR
    A["Administrator workstation<br/>gdt and organization configuration"]
    B["Ubuntu server<br/>gd-tools agent"]
    C["Native services and Docker Compose apps"]
    A -->|"SSH bootstrap and mutual TLS deployment"| B
    B --> C
```

## What you can deploy

| Area | Support |
| --- | --- |
| System infrastructure | Caddy reverse proxy, firewall rules, and scheduled Borg backups |
| Mail | Postfix, Dovecot, and Rspamd, with Roundcube webmail and a mail self-service site |
| Applications | Nextcloud, ownCloud, and WordPress via Docker Compose, plus web redirects via Caddy |
| Managed DNS | Cloudflare, Hetzner, and IONOS |

Ubuntu 24.04 LTS on amd64 is the server baseline. Hetzner Cloud is the
reference hosting environment.

## Get started

1. Install `gdt` with Homebrew on Linux or macOS (amd64 or arm64).

   ```sh
   brew install gd-tools/gdt/gdt
   ```

   To upgrade later, run:

   ```sh
   brew update
   brew upgrade gdt
   ```

   You can also download the matching archive from the
   [GitHub releases page](https://github.com/gd-tools/gd-tools/releases) and put
   `gdt` on your `PATH`.

2. From a dedicated private directory, create an organization. Replace
   `example.test` with a domain you administer.

   ```sh
   gdt --version
   gdt create organization --name "Example Organization" --origin example.test
   gdt show organization
   ```

3. Follow [organization setup](docs/organization.md) to register your first
   Ubuntu server, configure SSH access, and prepare your primary mail domain.
   Keep the organization files private because they contain credentials.

## Documentation

- [Organization setup](docs/organization.md) covers workspaces, servers, and end-user settings.
- [Deployment and operations](docs/deployment.md) covers common infrastructure, mail, and Caddy activation.
- [Application deployment](docs/applications.md) covers Nextcloud and WordPress behavior and acceptance checks.
- [Builds and releases](docs/releases.md) covers the embedded agent, build tools, and corresponding source.

gd-tools is licensed under the [GNU General Public License v3.0](LICENSE).
