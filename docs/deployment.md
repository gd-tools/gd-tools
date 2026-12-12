# Deployment and operations

Configure the organization and register your hosts before deploying. See
[organization setup](organization.md).

- `gdt deploy system` applies common infrastructure to the current server.
- `gdt deploy email` applies the system and mail stack on the organization's
  mail server. The agent activates Postfix and Dovecot when the required
  certificates are available.
- Application deployment uses the named instance and its configured hosting
  server. See [application deployment](applications.md).

Hetzner Cloud is the reference environment, with integrations for Hetzner
volumes and DNS. Cloudflare and IONOS are also supported for managed DNS.
Borg backup jobs are scheduled on the server.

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
When a deployment includes public DNS readiness checks, gd-tools waits
for those checks before activating the proposed routes. Local Caddy
activation does not confirm that certificates have been issued or that
every client can resolve the names.

The agent serializes its own Caddy configuration changes. Coordinate manual
edits or reloads separately when they affect the same service.

## Rspamd whitelists

All domains on the organization's designated mail server share two maps in
`Layout.DataPath("rspamd")`. The existing multimap rules apply
`LOCAL_WHITELIST_ACCOUNT` to complete sender addresses in
`whitelist_account.map` and `LOCAL_WHITELIST_DOMAIN` to sender domains in
`whitelist_domain.map`. Each match adjusts the spam score. Delivery still
depends on the overall filtering result.

Before upgrading, keep a private backup of the workspace and the server data.
The next workspace save drops the obsolete `reputations` field. Review any
changes that were never deployed and add desired entries through Selfcare.
The first and subsequent email deployments create missing maps empty and
retain existing contents. Avoid deploying an older CLI that rewrites the
domain map from workstation data.

Each domain's systemd unit has write access to the shared map directory
alongside its existing mail data access. Selfcare serializes updates with
a directory lock across processes and atomically replaces each map in the
same directory. The maps use root ownership and mode 0644. Rspamd monitors
[local maps](https://docs.rspamd.com/configuration/maps/) for changes.
Allow for its refresh interval before checking the symbols with test mail.

The Borg job archives the entire data directory, including both maps.
During recovery, suspend Selfcare edits, restore both files from the same
archive under the data directory's `rspamd/` subdirectory and verify their
ownership and permissions. Redeploy email to restore configuration and
account permissions. Confirm both lists and offsets in Selfcare. The
workstation has no synchronized copy of the entries.
