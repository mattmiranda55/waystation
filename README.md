<p align="center"><img src="docs/design/logo.svg" width="64" height="64" alt="Waystation logo"></p>

<h1 align="center">Waystation</h1>

<p align="center">An open-source CRM you host yourself, with contacts, sales sequences and email campaigns in one app. No per-contact pricing.</p>

> **Status:** early development. Waystation isn't ready to use yet. The v0.1 to v0.3 screens exist as design mockups with fake data while the backend is built.

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/contacts-dark.png"><img src="https://lava.mattmiranda.dev/waystation/contacts-light.png" alt="Contacts list in Waystation"></picture></p>

## Why Waystation

Hosted CRMs charge by contact tier, so the bill grows with your list even when sending is cheap. Teams often add a separate tool like Sendy on Amazon SES for campaigns, which splits contacts across two systems.

Waystation keeps contacts, campaigns and sequences together on your own infrastructure. You control the data, send through your own SES account, and there's no limit on contacts, lists or send size.

## Features

- Contacts and companies with custom fields, tags, owners and lifecycle stages
- Static lists and dynamic segments, with membership history
- Email campaigns through Amazon SES, with open and click reports
- A searchable suppression list, kept in sync with your other senders through webhooks
- Sales sequences sent from each rep's Microsoft 365 mailbox, with reply detection (v0.2)
- Importers for HubSpot, Sendy and CSV

See the [full feature list](docs/features.md) for everything planned, by milestone.

## Screenshots

<table>
  <tr>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/contact-dark.png"><img src="https://lava.mattmiranda.dev/waystation/contact-light.png" alt="Contact page"></picture><p align="center">Contact page</p></td>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/company-dark.png"><img src="https://lava.mattmiranda.dev/waystation/company-light.png" alt="Company page with org chart"></picture><p align="center">Company page with org chart</p></td>
  </tr>
  <tr>
    <td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="https://lava.mattmiranda.dev/waystation/campaign-report-dark.png"><img src="https://lava.mattmiranda.dev/waystation/campaign-report-light.png" alt="Campaign report"></picture><p align="center">Campaign report</p></td>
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

## Built with

[Laravel for Go](https://laravel.com/go), Inertia, Vue 3, Nuxt UI and Tailwind. It ships as a single binary that serves the app, the tracking endpoint and the queue workers. PostgreSQL, MySQL and SQLite are supported.

## Documentation

- [Features](docs/features.md)
- [API](docs/api.md)
- [MCP server](docs/mcp.md)
- [Development setup](docs/development.md)
- [Design and brand](docs/design.md)
- [Changelog](docs/changelog.md)
- [Scope and decisions](docs/waystation-scope.md)

## License

Waystation is licensed under the [GNU Affero General Public License v3.0](LICENSE).
