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
