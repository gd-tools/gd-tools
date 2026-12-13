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

The organization controls domain restrictions and both score offsets.
Each email deployment replaces the entire restriction list, including an
explicit empty list. The agent leaves both Selfcare allowlists intact.
A request with a null restriction list skips this operation.

The first deployment creates two empty allowlists. All domain services use
the same `rspamd/reputation/reputation.json` under `Layout.DataPath()`.
It contains exactly three lists.

| JSON field | Managed by | Scope |
| --- | --- | --- |
| `restricted_domains` | gdt | Domain and all subdomains |
| `whitelist_domains` | Selfcare administrators | Exact sender domains |
| `whitelist_accounts` | Selfcare administrators | Complete sender addresses |

The agent and Selfcare serialize writes by locking the reputation directory.
They save the private JSON file (0600) first, then regenerate the two maps
(0644). Each file is replaced separately and only when its content changes.
If a map update fails, the JSON change remains saved and the error is
reported. The next edit or deployment regenerates both maps from the JSON.

Rspamd uses `email:domain` with `whitelist_domain.map` for
`LOCAL_WHITELIST_DOMAIN` and `email:addr` with `whitelist_account.map`
for `LOCAL_WHITELIST_ACCOUNT`. Only the domain map excludes restricted names,
their subdomains and public suffixes. Restrictions never cause rejection
or add a spam penalty. Existing checks and score offsets still apply.
Rspamd monitors [local maps](https://docs.rspamd.com/configuration/maps/)
and may take a refresh interval to observe the new files.

Borg includes the reputation directory in its data backup. For recovery,
pause edits, restore `reputation.json` in the managed directory and
redeploy email with the current organization. Verify the lists and scores
in Selfcare. The maps are derived files. They are never imported, and
allowlists never sync back to the workstation.
