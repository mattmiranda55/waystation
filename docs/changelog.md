# Changelog

Notable changes to Waystation. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions will follow [Semantic Versioning](https://semver.org/) once releases start.

## Unreleased

### Added

- Scope and feature document covering v0.1 through v0.3
- Laravel for Go application scaffold with an Inertia and Vue 3 frontend
- Junction brand: station green and signal orange, Geist type, light and dark themes that follow the OS by default
- Design mockups with fake data for the v0.1 screens, served only in local and testing environments
- README and documentation in `docs/`
- Mockups for the v0.2 sequence screens: sequence list, builder and report, task list, and the Account page with the Microsoft 365 mailbox connection
- Rows-per-page menu on every paginated table, 25 by default
- Collapsible sidebar with hover menus
- Mockups for password reset, accepting an invite, first-run setup, the Fields and tags settings tab, and the error page

### Changed

- Imports, Webhooks, Subscription types, Users and Sending domains moved into Settings as tabs. Sending domains is now Email sending and covers both the SES domains for campaigns and the Microsoft 365 connection for sequences.
- Incoming webhook sources have one type in the interface. Mandrill payloads are detected in the backend.

- Replaced PrimeVue with Nuxt UI. PrimeVue 5 moved to a commercial license that needs a key, which conflicts with Waystation's AGPL license.
