# Organization setup

An organization is the unit of configuration in gd-tools. Keep each organization's
configuration in its own local directory. Run `gdt` from that directory to work
with its servers, domains, mail accounts, application users, groups, and app
instances.

## Set up the first server

1. Create your organization as shown in the [quick start](../README.md#get-started).
   Choose a primary domain you administer.
2. Prepare an Ubuntu 24.04 LTS server on amd64. Use `gdt create server --help` to
   register it with its addresses and SSH settings. Register the mail server
   first. Its name combines the configured mail hostname (by default `mail`)
   with the organization's primary domain.
3. Before deploying, authorize the organization's deployment public key for
   root SSH access on that server. Verify the server's SSH host key fingerprint
   and add the verified key to your OpenSSH `known_hosts`.
4. Register the primary mail domain with `gdt create domain <domain>`.
   If gd-tools will manage DNS, configure your provider credentials. Review
   `gdt deploy email --help` before applying the configuration.

`gdt create server` and `gdt create domain` update the local configuration.
Deployment applies changes to servers and can update public DNS.

The workspace contains credentials and deployment keys. Keep it outside the
public project checkout. Use a separate private repository if you track it
with Git.

## Work with multiple servers

Each organization has one designated mail server. It can serve multiple mail
domains. You can register additional servers and choose which server hosts each
application instance. Mail accounts belong to a domain. Application users and
groups are defined at the organization level.

Use `gdt show server <fqdn>` to select the server for commands such as
`gdt deploy system`. Application deploy commands take the application's fully
qualified domain name and resolve the hosting server from its configuration.

## Browser icons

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
