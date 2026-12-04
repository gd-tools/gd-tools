# Application deployment

See the [organization guide](organization.md) for workspace and server setup. See [deployment and operations](deployment.md) for how public routes are activated.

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
