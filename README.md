<p align="center"><img src="docs/design/logo.svg" width="64" height="64" alt="Waystation logo"></p>

<h1 align="center">Waystation</h1>

<p align="center">An open-source CRM you host yourself, with contacts, sales sequences and email campaigns in one app. No per-contact pricing.</p>

> **Status:** early development. Waystation isn't ready to use yet. The v0.1 to v0.3 screens exist as design mockups with fake data while the backend is built.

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
