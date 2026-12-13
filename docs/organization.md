# Organization setup

An organization is the unit of configuration in gd-tools. Keep each organization's
configuration in its own local directory. Run `gdt` from that directory to work
with its servers, domains, mail accounts, and application instances.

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
application instance. Mail accounts belong to a domain. Application accounts
and permissions are stored by the application instance.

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

## Selfcare administration

Each mail account carries an explicit `is_admin` boolean. Missing values in
older workspaces default to `false`. Saving the organization writes the value
even when false. Use `--is-admin` on account creation or update and
`--is-admin=false` on update to revoke access. Check the saved value with
`gdt show account <email>`. Deploy email to apply changes.

The flag grants access to organization-wide reputation settings in Selfcare
only. Agent authentication and permissions remain independent. Deployment
writes the flag to `mailbox.json`. Selfcare binds the session to the login
domain and checks the deployed mailbox identity and flag on each
reputation request. An existing session loses access
on the next request after revocation. The editable profile cannot grant access.

Domain creation grants Selfcare administration to the configured domain
administrator. The CLI protects this account from deletion and revocation.
Existing accounts without the flag keep their previous access level. Grant
access explicitly to a legacy domain administrator with `--is-admin`.
The origin domain and its relay account are also protected from deletion.
The relay account receives no administrative privileges by default.

After `gdt delete account <email>`, deploy email to rebuild Postfix mailbox
and alias maps and remove the Dovecot login. The complete account list is
authoritative for Dovecot. An omitted or null credentials list skips the
database update. An explicit empty list removes all logins. The transaction
preserves user password hashes for retained accounts. Selfcare checks for
an active login before accepting a session. Files under `vmail/mailboxes`
remain in place, so reusing an address can expose retained mail to its new
owner. Review retained data before reassigning an address.

## Restricted sender domains

Use `gdt show restricted-domain` to review the saved list. Use
`gdt create restricted-domain example.org` to restrict domain-wide grants
and `gdt delete restricted-domain example.org` to remove that restriction.
Apply changes with `gdt deploy email`.

The embedded `render/templates/system/restricted_domains.json` supplies the initial list of public
mail providers when creating a workspace or loading one with no
`restricted_domains` field. The next save records it in `organization.json`.
An explicit empty array stays empty. New template versions never merge
into a saved list. An inherited restriction remains effective until its
parent entry is removed.

The organization owns the score offsets. Use `gdt update organization`
with `--accounts-offset` and `--domain-offset`, then deploy email. Selfcare
displays the same values from its deployed domain configuration (`.info.json`).
[Mail deployment and recovery](deployment.md#rspamd-whitelists) covers the
server-side entries.
