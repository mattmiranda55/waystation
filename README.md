<p align="center"><img src="docs/design/logo.svg" width="64" height="64" alt="Waystation logo"></p>

<h1 align="center">Waystation</h1>

<p align="center">An open-source CRM you host yourself, with contacts, sales sequences and marketing email in one app. No per-contact pricing.</p>

> **In beta.** [Beta 1](https://github.com/mattmiranda55/waystation/releases/tag/v0.1.0-beta.1) is out for Linux. Drip campaigns, sales templates, analytics, dashboards, branding, embedded views and OAuth sign-in for MCP clients came after it and are only in the source for now. See the [development setup](docs/development.md) to run from source or the [beta roadmap](docs/roadmap.md) to follow progress.

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/contacts-dark.png"><img src="https://lava.mattmiranda.dev/waystation/contacts-light.png" alt="Contacts list in Waystation"></picture></p>

## Why Waystation

Hosted CRMs charge by contact tier, so the bill grows with your list even when sending is cheap. Teams often add a separate tool like Sendy on Amazon SES for campaigns, which splits contacts across two systems.

Waystation keeps contacts, marketing email and sequences together on your own infrastructure. You control the data, send through your own SES account, and there's no limit on contacts, lists or send size.

## Features

- Contacts and companies with custom fields, tags, owners and lifecycle stages
- Static lists and dynamic segments on fields, tags and email activity, with membership history
- Broadcasts through Amazon SES, with open and click reports
- A searchable suppression list, kept in sync with your other senders through webhooks
- Sales sequences sent from each rep's Microsoft 365 mailbox, with reply and bounce detection
- A template bank for sales email, with steps a rep can swap for one contact
- Drip campaigns that send a series to each contact on their own schedule
- Importers for HubSpot, Sendy and CSV
- Hosted and embedded signup forms with lead routing
- Analytics and dashboards
- A REST API and an MCP server
- Contact, company and dashboard views embedded in other apps
- Slack notifications, contact lookup and lead claiming

A broadcast sends one email to a list or segment. A [drip campaign](docs/drip-campaigns.md) sends a series to a list. Both use Amazon SES. Sales sequences use Microsoft 365.

See the [full feature list](docs/features.md) for details and what's planned later.

## Screenshots

These come from the current source, which is ahead of Beta 1.

<table>
  <tr>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/contact-dark.png"><img src="https://lava.mattmiranda.dev/waystation/contact-light.png" alt="Contact page"></picture><p align="center">Contact page</p></td>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/company-dark.png"><img src="https://lava.mattmiranda.dev/waystation/company-light.png" alt="Company page with org chart"></picture><p align="center">Company page with org chart</p></td>
  </tr>
  <tr>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/campaign-report-dark.png"><img src="https://lava.mattmiranda.dev/waystation/campaign-report-light.png" alt="Broadcast report"></picture><p align="center">Broadcast report</p></td>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/sequence-builder-dark.png"><img src="https://lava.mattmiranda.dev/waystation/sequence-builder-light.png" alt="Sequence builder"></picture><p align="center">Sequence builder</p></td>
  </tr>
  <tr>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/leads-dark.png"><img src="https://lava.mattmiranda.dev/waystation/leads-light.png" alt="Lead inbox"></picture><p align="center">Lead inbox</p></td>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/form-builder-dark.png"><img src="https://lava.mattmiranda.dev/waystation/form-builder-light.png" alt="Form builder"></picture><p align="center">Form builder</p></td>
  </tr>
  <tr>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/dashboard-dark.png"><img src="https://lava.mattmiranda.dev/waystation/dashboard-light.png" alt="Dashboard"></picture><p align="center">Dashboard</p></td>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/analytics-dark.png"><img src="https://lava.mattmiranda.dev/waystation/analytics-light.png" alt="Analytics"></picture><p align="center">Analytics</p></td>
  </tr>
  <tr>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/branding-dark.png"><img src="https://lava.mattmiranda.dev/waystation/branding-light.png" alt="Branding settings"></picture><p align="center">Branding settings</p></td>
  </tr>
</table>

## Self-hosting

The commands below install the latest release, currently Beta 1. To install a specific one, pass its tag with `--version`, such as `--version v0.1.0-beta.1`.

Each release is a tarball for Linux (amd64 or arm64) with the Waystation binary, its built frontend in `public/`, and the proxy samples in `deploy/`. The binary runs the web server, the queue worker and the scheduler, each as a systemd service. A reverse proxy in front handles TLS.

### Install script

The install script asks for your domain, database and proxy, then sets everything up under `/opt/waystation`. Run it on the server:

```bash
curl -fsSL https://waystation.mattmiranda.dev/install.sh | sudo bash
```

To see what it would do without changing anything, add `--dry-run`:

```bash
curl -fsSL https://waystation.mattmiranda.dev/install.sh | bash -s -- --dry-run
```

It also runs without prompts, for cloud-init or Ansible. Pass every answer as a flag, plus `--yes`. `install.sh --help` lists the flags. Running it again on a server that already has Waystation upgrades it in place.

If you'd rather read the script before running it, download it with the release's checksums:

```bash
curl -fsSLO https://github.com/mattmiranda55/waystation/releases/latest/download/install.sh
curl -fsSLO https://github.com/mattmiranda55/waystation/releases/latest/download/checksums.txt
sha256sum --check --ignore-missing checksums.txt
sudo bash install.sh
```

### Proxies

Sample configs for each supported proxy are in [`deploy/`](deploy):

- [`nginx.conf`](deploy/nginx.conf) for Nginx with OpenSSL 3.5 or later
- [`apache.conf`](deploy/apache.conf) for Apache 2.4.47 or later with OpenSSL 3.5 or later
- [`Caddyfile`](deploy/Caddyfile) for Caddy 2.10 or later

Each one serves the app, webhooks and email links on one hostname, and forwards to Waystation on port 8000 on the same server. Waystation only trusts `X-Forwarded-*` headers from `127.0.0.1` and `::1`, so run the proxy on the same machine.

### Microsoft 365

Sign-in with Microsoft and sequence sending both use one Entra app that you register in your own tenant.

1. In the Microsoft Entra admin center, open **App registrations** and register an app for accounts in your organization only.
2. Add `https://your-domain/auth/microsoft/callback` as a **Web** redirect URI.
3. Under **API permissions**, add the Microsoft Graph delegated permissions `User.Read`, `Mail.Read`, `Mail.ReadWrite`, `Mail.Send` and `offline_access`.
4. Under **Token configuration**, add the `xms_edov` optional claim to the ID token. Without it, Waystation can't match a Microsoft account to an existing user by email.
5. Create a client secret under **Certificates & secrets**, then set these in `.env` and restart:

```ini
MICROSOFT_CLIENT_ID=
MICROSOFT_CLIENT_SECRET=
MICROSOFT_TENANT=your-tenant-id
```

An admin then grants consent for the tenant from Settings > Email sending, and each rep connects their mailbox from their Account page.

Waystation checks each connected mailbox for replies every five minutes. When `APP_URL` starts with `https://`, it also subscribes to Graph change notifications at `/api/v1/webhooks/microsoft`, so replies are picked up within seconds. That path must be reachable from the internet.

### Encryption

Waystation prefers post-quantum encryption and falls back to classical only when the other side can't use it.

- Data stored in the database uses AES-256-GCM. Keep `APP_CIPHER=AES-256-GCM`.
- The proxy samples offer the X25519MLKEM768 key exchange first, with X25519 as the fallback. Current Chrome, Edge, Firefox and Safari use ML-KEM by default.
- Calls to AWS and webhook receivers follow the same order.
- Database and Redis connections that leave the server offer ML-KEM when the server runs OpenSSL 3.5 or later.

The [deployment and encryption notes](docs/waystation-scope.md#deployment) cover multi-server installs and the known gaps (certificates and DKIM).

## Built with

[Laravel for Go](https://laravel.com/go), Inertia, Vue 3, Nuxt UI and Tailwind. One binary serves the app, the tracking endpoint and the queue workers. It reads its built frontend from `public/` next to it. PostgreSQL, MySQL and SQLite are supported.

## Documentation

- [Features](docs/features.md)
- [Implementation roadmap](docs/roadmap.md)
- [Drip campaign architecture](docs/drip-campaigns.md)
- [API](docs/api.md)
- [MCP server](docs/mcp.md)
- [Development setup](docs/development.md)
- [Design and brand](docs/design.md)
- [Changelog](docs/changelog.md)
- [Scope and decisions](docs/waystation-scope.md)

## License

Waystation is licensed under the [GNU Affero General Public License v3.0](LICENSE).
