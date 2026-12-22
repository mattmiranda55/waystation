# Waystation: Scope & Features

See the [implementation roadmap](roadmap.md) for beta priorities and the [changelog](changelog.md) for current progress.

Items marked *(proposed)* are not yet confirmed. Most follow HubSpot's behavior.

## Overview

Waystation is an open-source, self-hosted CRM that combines contacts, sales sequences and marketing email in one app, with no per-contact pricing.

**Problem.** Teams on HubSpot pay by marketing-contact tier, so cost grows with the list even when sending is cheap. Many already run a separate tool like Sendy on SES for campaigns, which splits contacts across two systems. No open-source product does a modern CRM and sequences well in one place: Mautic is strong on campaigns but weak on CRM; Twenty is strong on CRM but has no sequences.

**Positioning.** Sendy-level sending cost plus HubSpot-style contacts and sequences, self-hosted as a single binary.

**No limits.** Waystation sets no cap on contacts, lists or send size. Hitting HubSpot's contact limit is what started this project. Every bulk path (import, export, segment queries, broadcast and drip sends) works in chunks and streams, so size is bounded by the operator's hardware and SES quota, not the app.

**Where HubSpot behavior is the default.** When this document doesn't specify a behavior, follow how HubSpot does it, unless it conflicts with a decision here.

**Potential users**

- Small and mid-size companies outgrowing HubSpot contact tiers
- Teams already sending through SES (Sendy, listmonk) who want a CRM attached
- Teams on traditional PHP/Apache hosting with no container setup

Waystation is an independent open-source project. Beta feedback will help identify the primary audience.

**Non-goals for v1:** landing-page builder, lead scoring, Gmail, sign-in methods other than Microsoft and email/password, hosted SaaS, HubSpot feature parity.

## Stack and dev environment

| Layer | Choice | Notes |
| --- | --- | --- |
| Framework | Laravel Go | Launched ~2026-12-02, MIT. Expect API churn. |
| Dev tooling | New Laravel CLI + Herd | Current Herd no longer supports Intel Macs, so local dev happens on the Apple Silicon Mac. This is a dev-machine constraint, not a project constraint. |
| Database | PostgreSQL (primary dev), MySQL, SQLite | All three supported; CI runs the test suite against each. SQLite is for dev and single-server installs only. |
| Queues | Redis (dev); Redis or SQS (prod) | Both are supported production queue drivers. Retries, backoff, failed-job inspection built in. |
| Long-running flows | Scheduled sweep plus queued jobs | Each enrollment keeps its next step and when it's due. A sweep every minute queues the due ones. Pausing, editing a live sequence and changing owners only change rows. |
| Frontend | Inertia + Vue 3 + Nuxt UI | Laravel Go supports Inertia; its starter ships React, swapped for Vue 3. TypeScript, Tailwind v4, Nuxt UI (MIT, on Reka UI) for tables, forms, modals. PrimeVue was dropped: v5 moved to a commercial license. Brand and screens: `docs/design/`. |
| Marketing sending | Amazon SES | Laravel Go's built-in `ses` mailer (`MAIL_MAILER=ses`). Messages support custom headers (List-Unsubscribe), raw `HTML`/`Text` bodies and provider tags; `SES_CONFIGURATION_SET` applies one configuration set to every send. |
| Inbox sending | Microsoft Graph | Go SDK; Laravel Go social login covers Microsoft OAuth |
| Distribution | Release tarball: one Go binary plus `public/` (+ optional Docker image) | The binary holds the Go code, views and migrations, and serves the app, the tracking endpoint and the workers. Laravel Go reads the Vite build from `public/build` on disk, so the built frontend ships next to the binary in the same tarball. Runs as systemd services; no Docker required. |

**Database portability rules**
- Use Laravel Go models (Eloquent-style) for data access, plus migrations. Models build on the query builder, so they run unchanged on PostgreSQL, MySQL and SQLite. Drop to the query builder only where a model doesn't fit (bulk inserts, reporting aggregates).
- No raw SQL (`WhereRaw` and friends) outside a dialect-specific adapter.
- Custom fields live in a JSON column. Segment filters use Laravel Go's built-in JSON paths (`custom->industry`) and `WhereJSONContains` / `WhereJSONContainsKey`, which work on all three databases, so no custom JSON adapter. Compare with the type the JSON holds; SQLite won't match the string `"3"` against the number `3`.
- No Postgres-only features in core (arrays, `ILIKE`, partial indexes). Case-insensitive email matching via a normalized lowercase column; case-insensitive search via `WhereLike` with its case flag.
- No full-text search (`WhereFullText`) in core; it doesn't run on SQLite.
- Target MySQL 8.0+, PostgreSQL 14+, SQLite 3.38+ (JSON functions built in).

Laravel Go docs ship with each app (AGENTS.md, CLAUDE.md, go.laravel.com module), so check those for exact APIs before coding.

## Deployment

Docker is optional. The primary install path is the binary itself, so it fits hosts like a load-balanced Apache setup.

**Single server**

`install.sh` at the repo root does these steps. It's attached to each release and served at `waystation.mattmiranda.dev/install.sh`, which redirects to the latest release's copy. `--dry-run` prints every step without changing the server.

1. Download the release tarball for the platform (linux/amd64, linux/arm64) and check it against the release's `checksums.txt`. The tarball holds the `waystation` binary, `public/` and `deploy/`.
2. Unpack it into `/opt/waystation`, owned by root, with a writable `storage/` owned by a `waystation` system user.
3. Set config in `/opt/waystation/.env` (DB, Redis and/or SQS, SES, timezone, and the Entra app if the install uses Microsoft sign-in or sequences). Generate `APP_KEY` with `waystation key:generate --show`.
4. Run migrations with `waystation migrate --force`.
5. Run the web process and the queue worker (`queue:work`) as systemd services, and `schedule:run` every minute from a systemd timer.
6. Put Nginx, Apache or Caddy in front as a reverse proxy for TLS. Sample configs are in `deploy/`: `nginx.conf`, `apache.conf` and `Caddyfile`. Each forwards to Waystation on port 8000 on the same server. Waystation trusts `X-Forwarded-*` headers only from `127.0.0.1` and `::1`.
7. Open `/setup` and enter the one-time setup code from the server log to create the first admin.

Upgrades replace the binary and `public/`, run migrations, and restart the services. Re-running `install.sh` does this.

Nothing uses broadcasting yet, so installs don't run Reverb. The framework's `reverb:start` is a separate process its docs describe as a development server. Decide how self-hosted installs get realtime when a feature first needs it.

**Behind existing Apache servers (e.g. 4 load-balanced PHP boxes)**
- Run the binary on each server as a systemd service on a local port (8000 by default).
- Add an Apache vhost based on `deploy/apache.conf`. Existing PHP vhosts are untouched.
- The load balancer routes the CRM hostname to all four, as with any other site.
- Requires MySQL or Postgres; SQLite is not supported for multi-server installs.
- Shared state lives outside the servers: one MySQL/Postgres database, plus Redis or SQS for queues. Sessions, cache, locks, queues and durable workflow state must use these shared stores, never local disk or memory.
- Run queue workers on all four or on a subset; jobs are claimed from the shared queue, so no double sends.
- Scheduled tasks (subscription renewal, segment membership refresh) run on one server only, or use a scheduler lock.
- Uploaded files go to S3-compatible storage, not local disk.
- Deploys: copy the new binary and `public/`, run migrations once, restart the services one server at a time.
- Backups of the database and file storage are the operator's job *(proposed)*.

### Encryption

Waystation stays ahead on post-quantum encryption without breaking clients and third parties that don't support it yet. Stored data is post-quantum only. Every connection offers ML-KEM first and falls back to classical key exchange only when the other side can't do ML-KEM. In TLS 1.3 an attacker can't strip the ML-KEM offer without breaking the handshake, so the fallback happens only for clients that lack support. Current Chrome, Edge, Firefox and Safari all use ML-KEM by default. In practice:

- **Symmetric encryption** uses AES-256 only. `APP_CIPHER` is pinned to `AES-256-GCM`. The AES-128 ciphers the framework also offers are not allowed.
- **Hashes and MACs** use SHA-256 or stronger: API tokens are stored as SHA-256, signed URLs use HMAC-SHA256, and passwords use bcrypt. Laravel's cookie name prefix uses HMAC-SHA1, which only tags the cookie name and protects nothing.
- **TLS** at the proxy in front of Waystation offers X25519MLKEM768 first, with X25519 as the fallback. One hostname serves the app, webhooks and email links. The samples in `deploy/` are set up this way:
  - Nginx with OpenSSL 3.5 or later: `ssl_protocols TLSv1.2 TLSv1.3;` and `ssl_ecdh_curve X25519MLKEM768:X25519;`
  - Apache with OpenSSL 3.5 or later: `SSLProtocol -all +TLSv1.2 +TLSv1.3` and `SSLOpenSSLConfCmd Groups X25519MLKEM768:X25519`
  - Caddy offers X25519MLKEM768 first by default.
- **Reverb**, if installs ever run it, terminates TLS at the same proxy. Don't set Reverb's own certificate, because the framework's Reverb TLS doesn't offer ML-KEM.
- **Database and Redis** connections that leave the server use TLS and offer ML-KEM first. ML-KEM needs OpenSSL 3.5 or later on the database side.
- **Outbound calls** to AWS, webhook receivers and other outside services use the same order: ML-KEM first, classical fallback, TLS 1.2 or later. Third-party signatures are checked as the third party sends them: SNS uses RSA with SHA-256, and Mandrill uses HMAC-SHA1.
- **Signatures**: Waystation signs nothing with public keys today. API tokens are opaque. Anything added later that needs a public-key signature (OAuth tokens, signed webhooks to third parties) uses ML-DSA.
- **Certificates** are a gap: public CAs don't issue ML-DSA certificates yet, so certificate signatures stay RSA or ECDSA until they do.
- **DKIM** is a gap too: there's no ML-DSA DKIM standard, and SES signs with RSA 2048.

**Docker / Compose**: a convenience for self-hosters who want it. Not built yet.

## Feature scope by milestone

### v0.1 Contacts and broadcasts

**Contacts**
- Contacts and companies, with tags and custom fields
- Email is required and unique on every contact; create and import dedupe on the normalized email
- Contact owner (a user)
- Lifecycle stage using HubSpot's default stages: subscriber, lead, MQL, SQL, opportunity, customer, evangelist, other *(proposed)*
- Every lifecycle stage change is stored with its time, so the v0.3 lifecycle funnel has history from the first day *(proposed)*
- A contact belongs to one company at most. When someone changes jobs, the contact's company is updated.
- Companies are unique by domain; new contacts are auto-associated to the company matching their email domain, skipping free-mail domains. On by default, can be turned off in settings *(proposed)*
- Activity timeline per contact (emails sent, opens, clicks, notes)
- CSV import/export
- HubSpot importer: contacts, companies, custom properties, notes, owners (matched to users by email), static lists. Not imported: deals, dynamic lists, email engagement history *(proposed)*. HubSpot contacts without an email are skipped and listed in the import report *(proposed)*. A HubSpot contact linked to several companies keeps only its primary company.

**Lists and segments**
- Static lists
- Dynamic segments filtered on fields, tags and engagement
- Engagement filters: opened / clicked / not opened a given broadcast or drip email, last opened or clicked within N days, never opened, bounced *(proposed)*
- List and segment membership is stored in the database, with history: each membership row records when the contact joined and left, for historical analytics
- Segment membership is recomputed on a schedule and right before a broadcast sends to it *(proposed cadence)*

**Broadcasts**
- A broadcast is one email sent once to a list or segment, started from that list or segment
- Template editor: HTML/code editor with a plain-text part and merge fields. No drag-and-drop builder.
- Test sends to chosen addresses
- Scheduling in the install's configured timezone
- Send to a list or segment through SES, throttled to the account's send rate. The throttle is global across all workers and servers, held in the shared store *(proposed)*
- Each broadcast picks a subscription type; contacts opted out of that type are skipped
- Sendy importer: lists, subscribers, templates. Each Sendy list becomes a static list; the importer creates no subscription types. Sendy unsubscribes, bounces and complaints all go to the suppression list. Campaign history is not imported *(proposed)*
- Unsubscribe link + one-click List-Unsubscribe header (required by Gmail/Yahoo)
- Bounce and complaint handling via SES → SNS webhooks; auto-suppress
- Open and click tracking, on by default, can be turned off per broadcast *(proposed)*
- Per-broadcast reports

**Subscription preferences**
- Admin-defined subscription types (e.g. Newsletter, Product updates), as in HubSpot
- Preference center page: a contact can opt out of single types or unsubscribe from all
- Unsubscribe from all adds the contact to the suppression list
- One-click List-Unsubscribe opts out of the email's subscription type *(proposed)*

**Suppression list**

Suppressions are permanent. Unsubscribes, spam complaints and hard bounces stay suppressed until someone removes them in Waystation; nothing expires, and no outside service can remove them.

The suppression list screen is a headline feature. SES's console can't search it at all and Mandrill's barely can and can't filter; Waystation's should be fast and searchable at any size.
- Search by full or partial email, or by domain.
- Filter by reason (unsubscribe, hard bounce, spam complaint, manual), source (SES, each incoming webhook source by name e.g. Mandrill, Waystation unsubscribe, import, manual), date range, and the broadcast, drip campaign or sequence that triggered it. Filters combine and show up in the URL, so a filtered view can be bookmarked or shared.
- Columns: email, reason, source, suppressed at, linked contact, triggering broadcast, drip campaign or sequence, bounce or complaint detail. Sort on any column; paginated for large lists.
- Summary counts by reason and source for the current filter, plus suppressions over time.
- Detail view per email: full history of every add and remove, who or what did it, and the raw provider payload.
- Bulk actions: add (paste or CSV), export the current filtered view to CSV, remove selected.
- Removing a suppression requires a note, is kept in the history, and sends `suppression.removed` to outgoing webhooks. Everyone can view the list; only managers and admins can remove.
- Store the email's domain in its own indexed column so domain search and filtering stay fast on large lists.

**Webhooks**

Keeps the suppression list identical across every service that sends mail for the company, e.g. SES for marketing through Waystation and Mandrill for transactional.

- Incoming webhooks add to the suppression list; they never remove from it. The UI has one kind of source: a name, a URL and a signing secret. Any system can post suppressions as signed JSON *(proposed)*.
  - Mandrill payloads are detected and parsed on any source, so the UI never asks for a format. Mandrill signs with its own key, so each source has an optional "sender's signing key" field where the admin pastes it. Nothing else in Waystation depends on Mandrill. Details below.

**Mandrill format** (from Mailchimp Transactional webhook docs, checked 2026-12-04)
- Request: `POST`, form-encoded, one field `mandrill_events` holding a JSON array of up to 1,000 events. Mandrill batches per URL about once a minute.
- Signature: `X-Mandrill-Signature` is Base64 of HMAC-SHA1, keyed with the webhook's key from Mandrill. The signed string is the webhook URL exactly as registered in Mandrill (including any query string), followed by each POST key and value with no delimiter, keys sorted. The source stores both the key and the registered URL, since a URL rebuilt behind a reverse proxy may not match.
- Suppressed: `hard_bounce`, `spam`, `unsub`. Accept the hyphenated spellings too (`hard-bounce`); the docs use both.
- Ignored: `send`, `deferral`, `soft_bounce`, `delivered`, `open`, `click`, `reject`. A `reject` usually means the address is already on Mandrill's denylist, so it adds nothing.
- Denylist sync events (`type: denylist`): `add` is suppressed; `remove` and `change` are ignored. Mandrill's denylist entries expire on their own (hard bounce 7 days, unsubscribe and spam 1 year), and those expiries must not unsuppress anyone in Waystation.
- Fields: recipient email is `msg.email`; event time is the top-level `ts` (UTC Unix). There's no event ID, so handling is idempotent per email and reason.
- Setup check: Mandrill sends `HEAD` to the URL when the webhook is created and expects `200`. If that fails, it sends a `POST` with an empty `mandrill_events` array signed with the key `test-webhook`, which must also get a `200`.
- Responses: return `200` fast and process in a queued job. Any other status is retried up to 20 times, 15–25 minutes apart, and blocks later batches to that URL until it succeeds or gives up. Too many failures make Mandrill disable the webhook. A bad signature returns non-`200`, as Mandrill recommends, so the batch retries after a key fix.
- Outgoing webhooks send Waystation events to URLs an admin registers. Each endpoint picks its events and gets its own signing secret. Requests are signed with HMAC-SHA256 *(proposed)*.
- Events in v0.1: `suppression.added`, `suppression.removed`, `subscription.changed` (opt-out or opt-in of an email type). More event types follow the same mechanism: `contact.created`, `contact.updated`, `broadcast.sent` *(proposed)*.
- Deliveries go through the queue, with retries and backoff. Every delivery and its response is stored and visible in the UI, with a manual resend.
- An event that came in from a source is not sent back to that same source, to avoid loops.
- Each suppression records its source (SES, incoming webhook, Waystation unsubscribe, manual).

**Accounts and settings**
- Two sign-in methods, both available in production: Microsoft OAuth and email/password.
- An Entra app is needed only for Microsoft sign-in and for sequences (v0.2). A marketing-only install that uses password login doesn't need one.
- Password reset by email. Login attempts are throttled *(proposed)*.
- First admin created with a CLI command; other users are invited by an admin *(proposed)*
- Users and roles (admin, manager, marketing, member). Everyone can view all contacts. Members and marketing users can edit only the contacts they own; managers and admins can edit any contact. v0.3 limits managers to their own team (see Sales hierarchy).
- Admins, managers and marketing users manage lists, segments, broadcasts, drip campaigns, marketing templates and suppressions. Everyone can view them.
- Admins also manage users, settings, sending domains, subscription types, imports and deletes. Companies are editable by every role *(proposed)*
- Install timezone setting, used for broadcast scheduling and date-based drip campaigns
- Sending-domain setup screen that shows the DKIM/SPF/DMARC records to add and verifies them. Multiple sending domains per install, one SES account and region *(proposed)*

### v0.2 — Sequences

- Connect a rep's M365 inbox (Graph, delegated permissions)
- Sequence builder: email step, wait step, task step, stop-on-reply. A HubSpot-style step list and a visual editor, with a switch between them.
- A sequence belongs to the rep who built it. Only that rep, their managers and admins can edit or pause it. Anyone can enroll contacts they can edit in any active sequence.
- Enroll contacts manually or from a segment
- A contact can be in only one active sequence at a time *(proposed)*
- Send from the contact owner's mailbox, threaded as replies. Tasks go to the owner too.
- Every send checks the suppression list
- Unsubscribe link is optional on sequence emails, as in HubSpot
- Open and click tracking on sequence emails, with separate open and click switches per sequence. New sequences start from the tracking defaults in Settings. Click tracking wraps each bare URL in the plain-text body in a tracked link that still shows the URL. Likely machine opens are left out of open rates, as for broadcasts.
- Opens and clicks show per step in the sequence report, per template on fillable steps and in sales template version stats, and on the contact page.
- Reply detection (Graph change notifications, polling fallback) → auto-unenroll
- Per-sequence option to also unenroll other contacts at the same company when one replies; off by default *(proposed)*
- Auto-replies (out-of-office) are detected by their headers and do not unenroll *(proposed)*
- Delivery reports in the rep's mailbox are matched to the sequence email they're about. An address that doesn't exist ends the enrollment as Bounced and is suppressed. Other failures are logged on the timeline.
- Replies and other inbound mail from known contacts are logged on the contact's activity timeline
- Per-mailbox daily send limits and business-hours sending, in the owner's timezone. No per-sequence send window.
- Tasks: assignee, contact, type (call, email, to-do), due date, completed. Each user has a task list. A task step waits until the task is done before the next step runs *(proposed)*. Tasks ship in v0.2 but are built last; email and wait steps come first.
- Disconnecting a mailbox or deactivating a user pauses its enrollments. An admin reassigns them to another rep's mailbox, which resumes them.
- Sequence reports: enrolled, replied, bounced, finished, with opens and clicks per step. Fillable steps break results down by the template sent *(proposed)*.

**Sales templates**
- A template bank for sequence emails, separate from marketing templates
- Templates are versioned. Stats roll up across every sequence and contact that used a template, overall and per version.
- Tags on a template are matched against a contact's tags and field values to recommend templates for that contact.
- A rep can copy any template and edit the copy. Copies are private to the rep until they share them to the bank.
- Members add to the bank by sharing a private template. Managers and admins can also create templates in the bank directly.
- A shared template can be edited by its owner, managers and admins. Everyone else copies it to change it.
- Edits are saved as a draft. Publishing the draft makes it the next version. Sequences keep sending the published version until then.
- A template has plain tags, matched to the contact's tags, and optional field rules built with the drip campaign condition builder.

**Fillable steps**

A general sequence can carry one email aimed at the contact's industry. The rep keeps the contact in that sequence and swaps the industry email for one from the bank.

- The author marks email steps as fixed or fillable when building the sequence. A fixed step uses a bank template or its own subject and body. A fillable step must have a default template from the bank.
- For one contact's enrollment, the rep can swap the template on a fillable step, add fillable steps and remove fillable steps, until that step sends. Fixed steps stay as the author built them.
- Templates can't be edited for one contact. To change the wording, copy the template and edit the copy.
- Recommended templates for the contact appear first when picking.
- Each step the author sets uses the template version the author picked. When the author changes that version, contacts already enrolled get the new one.
- A template the rep picks for a fillable step sends the version that's current at send time, unless the rep locks a version.
- An added step follows a step the rep picks and sends a set number of business days after it. The rest of the sequence waits for it. Added steps always reply in the contact's thread.
- Removing a fillable step for one contact also skips the wait right before it.
- Reps change a contact's fillable steps from the contact's row in the sequence report.

### v0.3 — Leads, integrations and reporting

**Sales hierarchy**
- Each user has an optional manager (another user). Users and their managers form a team tree.
- Everyone still views all contacts. Members edit the contacts they own, managers edit contacts owned by anyone in their team tree, and admins edit any contact. This replaces the v0.1 rule that managers edit any contact.
- Analytics and dashboards roll up by manager and team.
- Lead routing rules can target a team.
- Org chart screen showing users and their managers.

**Contact org chart**
- Contacts get a job title (free text; reps enter whatever they know) and an optional "reports to" contact at the same company.
- The company view shows an org chart of its contacts, built from "reports to". The job title is display only.
- When a contact moves to another company, their "reports to" link is cleared and contacts that reported to them are unlinked *(proposed)*.

**Inbound leads**
- Leads come in from embedded forms and from API/webhook intake. Each intake source has its own API key.
- Submissions create or update the contact by normalized email, the same dedupe as import, and record the source.
- For a contact that already exists, a form fills in only blank fields, because anyone can submit it with someone else's address. An API source can also replace custom field values. The lead keeps everything that was sent either way.
- New inbound contacts appear in a lead inbox, where someone qualifies or rejects them *(proposed)*. Rejecting a lead hides the contact it created. Moving the lead back, or a new submission from the same address, shows it again.
- Routing rules assign an owner: round robin within a team, or a fixed user or team chosen by field conditions *(proposed)*. The new owner is notified in the app and in Slack.

**Embedding**
- Signup forms embeddable on external websites (JS snippet or iframe). Submissions feed inbound leads. A form can add contacts to a static list and opt them in to subscription types *(proposed)*.
- Waystation views embeddable in other apps:
  - Contact card and timeline, looked up by email or ID
  - Company view: details, its contacts and the contact org chart
  - A shared dashboard or a single widget
- Embedded views authenticate with signed embed tokens. The host app's backend signs a JWT (HS256, at most 10 minutes from iat to exp) with a shared secret, scoped to a Waystation user (whose permissions apply) or to read-only. Each token opens one view.
- After the first load, the view sends a session ID in a header. Browsers block cookies in iframes from other sites, so embeds use no cookies. The session ends after the normal session lifetime without use, when the secret is rotated, or when the app is removed.
- User views can add notes and see what the user can see. Read-only views show any contact or company and only dashboards shared with everyone.
- Admins register each host app with its own signing secret and allowed origins. Origins are enforced with CSP `frame-ancestors`.

**Slack**
- One Slack workspace per install. Slack users are matched to Waystation users by email.
- Channel notifications: admins choose which events post to which channels, e.g. new lead, reply received, broadcast sent, suppression added *(proposed event list)*.
- Lookup commands: a slash command looks up a contact or company and shows a summary with recent timeline.
- Interactive actions: claim or assign a lead, complete a task, enroll a contact in a sequence. Actions run as the matched Waystation user and follow their permissions.
- No personal DMs.

**Public API**
- Documented REST API, moved up from Later. The MCP server and lead intake are built on it.
- Calls act as the token's user and follow their role and team permissions.
- Built first, ahead of the v0.1 screens' handlers (started 2026-12-06). The first version covers contacts, companies, notes and tasks, plus read-only users, tags and custom field definitions. See [api.md](api.md).
- Lives under `/api/v1`. Lists use cursor pagination, and every success response puts the record or list under `data`.
- The OpenAPI spec is generated from the handlers by a separate MIT-licensed module, `github.com/mattmiranda55/openapi-go`, built to work like Scramble for Laravel. Bruno and Postman collections are generated from the spec.

**MCP server**
- Remote MCP server served by the main binary at `/api/v1/mcp` (started 2026-12-06). See [mcp.md](mcp.md).
- Each tool is an API operation from the OpenAPI spec, called in-process with the caller's token. New API endpoints become tools without extra code. Delete operations are left out.
- Read: contacts, companies, lists, segments, broadcasts, sequences and reports.
- Write: create and update contacts, companies, notes and tasks.
- No sending: it can't send or schedule broadcasts, start drip campaigns or enroll contacts in sequences.

**API authentication**
- One token table and one request guard (`auth.Via`) serve both the API and the MCP server. Laravel Go v0.2.0 has request guards for stateless auth but no OAuth server.
- Personal access tokens, for scripts and headless agents: users create and revoke them on a settings page. Only a SHA-256 hash of each token is stored. Tokens start with `wst_` so secret scanners can spot leaked ones.
- Scopes are enforced per route. A token with no scopes stored has all of them. The scope list adds `tasks:read` to the ones in the Account mockup.
- Rate limit: 120 requests a minute per user.
- OAuth 2.1, for interactive MCP clients such as Claude and IDEs. Waystation runs its own authorization server, compiled into the binary and built on `ory/fosite`. It follows the MCP authorization spec of 2026-07-28:
  - Metadata endpoints under `/.well-known/` that tell clients where to sign in, and a `WWW-Authenticate` challenge on 401s that points at them
  - Clients identify themselves with a client metadata document URL, which Waystation fetches, or register themselves (RFC 7591). Both need no manual setup.
  - Redirect URIs can be https, http on localhost, or a desktop app's custom scheme such as `cursor://`
  - Authorize page using the normal Waystation login (Microsoft or password), then a consent screen. The client gets the scopes it asks for, or every scope when it names none.
  - Token endpoint that exchanges the one-time code for an access token and refresh token. PKCE (S256) is required. Access tokens last 1 hour. Refresh tokens rotate on every use and last 90 days, so a client unused for 90 days signs in again. A reused refresh token ends the connection.
  - Access tokens go in the same table as personal access tokens, so the API and MCP server check both the same way
- Connected OAuth apps are listed next to personal access tokens; users can revoke either.
- Lead intake uses one API key per source, not OAuth.
- Ruled out: Entra as the authorization server (password users have no Entra account, and Entra doesn't support client self-registration); Keycloak or Authentik (an extra service breaks the single-binary goal).

**Analytics**
- Email trends across all broadcasts and drip campaigns over time: sends, opens, clicks, bounces, unsubscribes. Likely machine opens can be excluded.
- Audience growth: contact, list and segment size over time, from membership history.
- Rep activity: sequence emails sent, replies, tasks completed and leads worked, per rep and rolled up by team.
- Lifecycle funnel: conversion between lifecycle stages and time in each stage, from stored stage changes.

**Dashboards**
- Dashboards are built from widgets that show the analytics above.
- Each user builds their own dashboards. Managers and admins can also publish shared dashboards.
- Shared dashboards and single widgets are embeddable (see Embedding).
- A team is a manager and their direct reports, named by the Team field on the manager's user, or "Name's team" when it's blank.
- Only the owner edits a dashboard. Managers share with their own team, and admins with any team or everyone.

### Drip campaigns before stable

Sendy-style email series through SES. Each drip campaign uses one static list, and each contact follows their own schedule.

- Start types: a delay after joining the list, once from a contact date field, and every year from a contact date field
- Starting a drip campaign adds every current member of its list. People who join later are added as they join.
- Staggered starts: a drip campaign can split its starting members into a number of groups, a set number of days apart, so a large list doesn't get each email on the same day. Group 1 starts when the drip campaign starts, group 2 that many days later, and so on. Every email after the first keeps the same spacing, since each contact's delays count from their own start.
  - Starting members are ordered by when they joined the list, longest first, and split into equal groups.
  - People who join while groups are still waiting are held and start with the next group, counted in it. Once the last group has started, joiners start when they join.
  - Date-based drip campaigns (once or every year) can stagger too: each group's sends move later by its offset.
  - Each contact's group and start date show in the drip campaign's contact list, with a group filter. Email reports break down by group as well as by variant.
  - Stagger settings can't change once the drip campaign starts *(proposed)*
- An email can have a condition with two variants: a whole different email, or sections inside one email. Conditions use contact fields and tags, checked at send. An empty field gets the default.
- Edits apply to contacts partway through. Locking a drip campaign freezes it against edits.
- A Sendy-style email list editor and a visual editor, with a switch between them
- Reports per email and per variant

The [architecture proposal](drip-campaigns.md) defines execution and delivery. The [roadmap](roadmap.md) lists proposed defaults that need a decision before implementation.

### Later

- Gmail inbox connection
- Sign-in methods beyond Microsoft and email/password (e.g. Google)
- Double opt-in, consent records, GDPR export/delete
- A/B subject-line tests
- Manual contact merge
- Custom tracking domain per sending domain
- Audit log
- Deals and pipeline
- Lead scoring
- Integrations with existing CRMs (Twenty, HubSpot two-way sync)
- Drip campaign starts from segments, forms, tags, owner changes and other field changes
- CRM actions in drip campaigns: list and tag changes, field updates, owner assignment and tasks

## Email architecture

The planned design shares SES delivery between broadcasts and drip campaigns. Sales sequences keep their Microsoft mailbox delivery path.

```mermaid
flowchart LR
    subgraph Marketing
      A[Due drip email] --> Q1
      C[Broadcast] --> Q1[Send queue] --> SES[Amazon SES<br/>mail.example.com]
      SES -- bounce / complaint --> SNS[SNS webhook] --> S[Suppression list]
    end
    subgraph Sequences
      SQ[Due enrollment] --> WF[Queued step job] --> G[Microsoft Graph<br/>rep's own mailbox]
      G -- change notification --> RD[Reply detection] --> WF
    end
    subgraph Suppression sync
      MD[Other senders, e.g. Mandrill] -- incoming webhook --> S
      S -- outgoing webhook --> EXT[Other systems]
    end
    SES --> R[Recipient]
    G --> R
    R -- open / click --> T[Tracking endpoint]
```

**Both paths**
- Every send checks the suppression list first.
- The suppression list is shared with the company's other senders through incoming and outgoing webhooks (see v0.1 Webhooks). Incoming webhook endpoints need a public HTTPS URL, like the SNS and Graph endpoints.

**Marketing path (SES)**
- Send from a dedicated subdomain (e.g. `mail.example.com`) to protect the root domain's reputation.
- Required DNS: DKIM (SES Easy DKIM CNAMEs), SPF via custom MAIL FROM, DMARC TXT. Google and Yahoo require all three for bulk senders.
- SES configuration set → SNS topic → app webhook for bounces, complaints, deliveries.

**Sequence path (Graph)**
- Each self-hoster registers their own Entra ID app (single-tenant for one company). The same app handles sign-in.
- Mail goes out from the rep's own mailbox, so any domain verified in the tenant works and Microsoft 365 handles DKIM. Waystation shows no DNS records for this path. Settings > Email sending shows the tenant, admin consent, its domains and each rep's mailbox connection.
- Delegated scopes: `Mail.Send`, `Mail.ReadWrite`, `Mail.Read`, `User.Read`, `offline_access`, `openid`, `email`.
- Refresh tokens stored encrypted at rest.
- App-only permissions are an option for shared mailboxes only, restricted with an Exchange application access policy.
- Reply detection: Graph change-notification subscriptions on the inbox, renewed before expiry; polling as fallback when the instance has no public URL.

**Graph change notifications** (from Microsoft Graph docs, checked 2026-12-04)
- Subscribe each connected mailbox to `me/mailFolders('inbox')/messages` with `changeType=created`, as basic notifications (no resource data), then fetch the message. Basic notifications allow the longest lifetime.
- Max lifetime for Outlook messages: 10,080 minutes (just under 7 days) for basic notifications; 1,440 minutes for notifications with resource data. An expired subscription can't be renewed; create a new one.
- Renew with `PATCH /subscriptions/{id}` and a new `expirationDateTime`. Each notification carries `subscriptionExpirationDateTime`. Proposed cadence: a daily scheduled task renews every subscription expiring within 2 days *(proposed)*.
- Set `lifecycleNotificationUrl` to receive `reauthorizationRequired`, `subscriptionRemoved` and `missed` events. Handle each by reauthorizing, recreating, or running a catch-up sweep.
- Limit: 1,000 active subscriptions per mailbox, across all apps. Exceeding it returns `403`. No per-app or per-tenant limit for Outlook messages.
- Webhook endpoint must be public HTTPS. Validation handshake: answer `?validationToken=` within 10 seconds with `200`, `text/plain`, and the decoded token.
- Notifications must get a `2xx` within 3 seconds. The handler only checks `clientState`, queues a job and returns `202`; all work happens in the job.
- Slow endpoints are throttled: if over 10% of responses take more than 3 seconds in 10 minutes, delivery is delayed. If over 15% take more than 10 seconds, notifications are dropped for 10 minutes, and dropped notifications can't be recovered. Failed deliveries retry for up to 4 hours.
- Latency for message notifications: under 1 minute on average, 3 minutes at most.
- Because notifications can be lost, run a periodic catch-up sweep of each inbox with a Graph delta query, the same mechanism as the polling fallback *(proposed; delta query docs not yet checked)*.

**Tracking**
- Open pixel and click redirects are routes in the main binary, not a separate service. It's the highest-traffic path; keep the handlers stateless and cheap, and record events through the queue.
- Opens are inflated by machine opens (e.g. Apple Mail Privacy Protection); flag likely machine opens so reports and engagement filters can exclude them *(proposed)*.

## Core data model

```mermaid
erDiagram
    COMPANY ||--o{ CONTACT : has
    USER ||--o{ CONTACT : owns
    CONTACT }o--o{ TAG : tagged
    CONTACT ||--o{ LIST_MEMBERSHIP : "joins / leaves"
    LIST ||--o{ LIST_MEMBERSHIP : has
    CONTACT ||--o{ SEGMENT_MEMBERSHIP : "joins / leaves"
    SEGMENT ||--o{ SEGMENT_MEMBERSHIP : has
    CONTACT ||--o{ ACTIVITY : timeline
    SUBSCRIPTION_TYPE ||--o{ SUBSCRIPTION : has
    CONTACT ||--o{ SUBSCRIPTION : "opts in/out"
    BROADCAST }o--|| TEMPLATE : uses
    BROADCAST }o--|| SUBSCRIPTION_TYPE : "sent under"
    BROADCAST ||--o{ MESSAGE : sends
    CONTACT ||--o{ MESSAGE : receives
    LIST ||--o{ DRIP_CAMPAIGN : feeds
    DRIP_CAMPAIGN ||--o{ DRIP_EMAIL : has
    DRIP_CAMPAIGN ||--o{ DRIP_ENROLLMENT : has
    CONTACT ||--o{ DRIP_ENROLLMENT : enrolled
    DRIP_EMAIL ||--o{ MESSAGE : sends
    MESSAGE ||--o{ EVENT : "open/click/bounce"
    USER ||--o{ MAILBOX : connects
    USER ||--o{ TASK : assigned
    CONTACT ||--o{ TASK : about
    SEQUENCE ||--o{ SEQUENCE_STEP : has
    SEQUENCE ||--o{ ENROLLMENT : has
    CONTACT ||--o{ ENROLLMENT : enrolled
    ENROLLMENT }o--|| MAILBOX : "sends via"
    ENROLLMENT ||--o{ TASK : creates
    SALES_TEMPLATE ||--o{ SALES_TEMPLATE_VERSION : has
    SEQUENCE_STEP }o--o| SALES_TEMPLATE_VERSION : uses
    ENROLLMENT ||--o{ ENROLLMENT_STEP : customizes
    ENROLLMENT_STEP }o--|| SALES_TEMPLATE : uses
    CONTACT ||--o| SUPPRESSION : suppressed
    SUPPRESSION ||--o{ SUPPRESSION_EVENT : history
    WEBHOOK_SOURCE ||--o{ SUPPRESSION : reports
    WEBHOOK_ENDPOINT ||--o{ WEBHOOK_DELIVERY : receives
    USER ||--o{ USER : manages
    CONTACT ||--o{ CONTACT : "reports to"
    CONTACT ||--o{ LIFECYCLE_CHANGE : history
    USER ||--o{ API_TOKEN : owns
    OAUTH_CLIENT ||--o{ OAUTH_GRANT : "connected as"
    USER ||--o{ OAUTH_GRANT : connects
    OAUTH_GRANT ||--o{ API_TOKEN : "issues"
    LEAD_SOURCE ||--o{ CONTACT : brings
    ROUTING_RULE }o--o| USER : "assigns to"
    USER ||--o{ DASHBOARD : owns
    DASHBOARD ||--o{ WIDGET : has
```

| Entity | Key fields |
| --- | --- |
| User | name, email, password hash (null for users who only sign in with Microsoft), role (admin, manager, marketing, member), manager_id (v0.3), timezone, status (active, deactivated) |
| Contact | email (required, unique), normalized email, name, job_title (v0.3), reports_to_id (v0.3, a contact at the same company), company_id, owner_id, lifecycle_stage, custom fields (JSON), source, lead_source_id and triage status (v0.3, inbound only), engagement rollups (last sent / opened / clicked) |
| Lifecycle change | contact_id, from stage, to stage, user_id (optional), at |
| Company | name, domain (unique), custom fields |
| List / Segment | name; segment stores a filter definition |
| List / Segment membership | list_id or segment_id, contact_id, joined_at, left_at (null while a member); rows are kept after leaving |
| Subscription type | name, description |
| Subscription | contact_id, subscription_type_id, status (subscribed, unsubscribed), at |
| Template | subject, html, text, merge fields |
| Broadcast | template_id, subscription_type_id, from address, audience (list/segment), tracking flags, status, scheduled_at |
| Drip campaign *(proposed)* | list_id, start type (after joining, on a date, every year), date field (date types only), subscription_type_id, from address, tracking flags, status (draft, running, paused, archived), locked |
| Drip email *(proposed)* | drip_campaign_id, position, delay, subject, html, text, condition (optional), default variant, conditional sections |
| Drip enrollment *(proposed)* | drip_campaign_id, contact_id, next email, next send at, state |
| Message | contact_id, broadcast_id, drip email and enrollment, or sequence enrollment_id, variant (drip only), provider message id, status |
| Event | message_id, type (open, click, bounce, complaint, reply), machine-open flag, payload, at |
| Mailbox | user_id, provider, encrypted refresh token, daily limit, status (connected, disconnected) |
| Sequence / Step | owner_id, tracking flag; steps ordered: email, wait, task. Email steps are fixed or fillable and use a sales template version or their own subject and body. |
| Sales template | owner_id, name, shared, tags, field rules, draft subject and body, current version |
| Sales template version | sales_template_id, number, subject, body, published by, published at |
| Enrollment step | enrollment_id, kind (swap, remove, add), sequence step (swapped or removed, or the step an added one follows), business days (added), sales_template_id, locked version (optional), sent |
| Enrollment | contact_id, sequence_id, next step position, next step at, thread message and owner, open task, state (active, paused, replied, finished, bounced, unsubscribed, unenrolled) |
| Task | assignee_id, contact_id, enrollment_id (optional), type (call, email, to-do), due_at, completed_at |
| Suppression | email (unique), domain (indexed), reason (unsubscribe, hard bounce, complaint, manual), source (ses, webhook, unsubscribe, import, manual), webhook_source_id (set when source is webhook), message_id (triggering message, optional), detail, at. One row per currently suppressed email. |
| Suppression event | email, action (added, removed), reason, source, user_id (for manual actions), note, raw payload, at. Full history; never deleted. |
| Webhook source | name, format (generic, mandrill), encrypted signing secret, registered URL (mandrill only), active |
| Webhook endpoint | url, events, encrypted signing secret, active |
| Webhook delivery | webhook_endpoint_id, event, payload, attempts, last response status, delivered_at |
| API token (v0.3) | user_id, kind (personal, oauth), name, token hash (SHA-256), oauth_grant_id (oauth only), scopes, expires_at, last_used_at, revoked_at |
| OAuth client (v0.3) | client_id (an ID it registered, or its metadata document URL), name, redirect URIs, metadata_document, fetched_at |
| OAuth grant (v0.3) | One user's connection to a client: client, user, scopes, expires_at (the refresh token's), last_used_at, revoked_at |
| OAuth secret (v0.3) | Hashed authorization codes, PKCE challenges and refresh tokens, with the request each belongs to |
| Lead source (v0.3) | name, kind (form, api), form fields (form only), API key hash (api only), target static list (optional), subscription types |
| Routing rule (v0.3) | name, order, conditions, method (round robin, fixed), target user or team manager |
| Embed app (v0.3) | name, encrypted signing secret, allowed origins |
| Slack channel (v0.3) | Slack channel id, events |
| Dashboard / Widget (v0.3) | dashboard: owner_id, name, shared; widget: dashboard_id, type, config, position |

## Risks

| Risk | Mitigation |
| --- | --- |
| Laravel Go is days old; APIs may change | Pin versions, keep domain logic in plain Go packages, follow releases |
| SES deliverability / account suspension | Build bounce/complaint handling and suppression in v0.1, before the first real send |
| No Laravel-specific admin kit | Nuxt UI covers tables, forms and modals |
| Three database dialects | Laravel Go models, which are portable across all three; JSON filters via built-in JSON paths; CI matrix on Postgres, MySQL, SQLite |
| No contact limits means very large lists | Chunked queries, batched sends, streaming CSV import/export; no full-table loads in memory |
| Graph subscriptions need a public HTTPS URL | Polling fallback for self-hosters behind firewalls |
| Password login means storing credentials | Hashed passwords, throttled logins, reset by email. Google sign-in stays Later; Google Workspace teams use password login meanwhile. |
| Laravel Go has no OAuth server, so Waystation builds its own | Narrow scope on `ory/fosite`: one sign-in flow, MCP clients only, tokens shared with personal access tokens |
| Embedded views expose CRM data inside other apps | Short-lived signed embed tokens, a secret per host app, allowed origins via `frame-ancestors` |
| Small, price-sensitive self-host market | HubSpot/Sendy importers lower switching cost; being an early flagship Laravel Go app brings visibility |
| Twenty adds sequences | Lead with SES broadcasts and drip campaigns + no per-contact pricing, not sequences alone |

## Decisions

| Topic | Decision |
| --- | --- |
| Name | Waystation |
| Framework | Laravel Go |
| Frontend | Inertia + Vue 3 + Nuxt UI. Brand: Junction (station green, signal orange, Geist). Theme follows the OS by default. |
| Databases | PostgreSQL, MySQL, SQLite (Postgres for primary development). SQLite for dev and single-server only. |
| Data access | Laravel Go models (Eloquent-style); query builder only where a model doesn't fit |
| Contacts | Email required and unique; one company per contact |
| Permissions | Everyone views all contacts; members edit only contacts they own; admins edit any. Managers edit any in v0.1–v0.2, then only their team tree's contacts from v0.3. |
| Webhooks | In v0.1: incoming webhooks feed the suppression list, with one source type in the UI and Mandrill payloads detected in the backend; outgoing webhooks publish suppression and subscription changes. |
| Public API | Documented REST API in v0.3; the MCP server and lead intake build on it |
| API auth | Personal access tokens plus a built-in OAuth 2.1 server for MCP clients, sharing one token table. Lead intake uses per-source API keys. Entra, Keycloak and Authentik ruled out as authorization servers. |
| MCP server | Read plus CRM writes (contacts, companies, notes, tasks); no broadcast sending, drip campaign starts or sequence enrollment |
| Embedding | Signup forms on external sites; contact, company and dashboard views in other apps via signed embed tokens |
| Slack | One workspace per install, users matched by email; channel notifications, lookup commands, interactive actions; no DMs |
| Sales hierarchy | User manager tree drives edit permissions, team reporting, lead routing and an org chart screen |
| Contact org chart | Free-text job title plus "reports to" a contact at the same company; the chart is built from "reports to" |
| Dashboards | Per-user dashboards, plus shared ones published by managers and admins |
| v0.3 | Leads, embedding, Slack, Public API, MCP, analytics, dashboards, sales hierarchy |
| History | Store data in the database, including list and segment membership history, for historical analytics |
| Queues | Redis or SQS in production |
| Deployment | Release tarball + systemd first, set up by `install.sh`; Docker optional. One binary serves everything, including tracking, and reads its frontend build from `public/`. |
| Dev machine | Apple Silicon Mac (current Herd dropped Intel Mac support) |
| Tenancy | Single-tenant per install for v1; one install = one organization. Workspaces later if demand appears. |
| Sign-in | Microsoft OAuth and email/password, both in production from v0.1. Entra app needed only for Microsoft sign-in and sequences. |
| Unsubscribes | Preference center with subscription types, HubSpot-style |
| Email terms | Broadcast: one email sent once to a list or segment. Drip campaign: a Sendy-style series on one static list. Sequence: a HubSpot-style series a rep sends to their own contacts. |
| Drip campaigns | One static list each. Start after joining, on a date or every year. Edits reach contacts partway through unless the drip campaign is locked. Starting members can be staggered into groups a set number of days apart. |
| Sequence ownership | A sequence belongs to its author, who edits it along with their managers and admins. Anyone can enroll contacts they can edit. |
| Sales templates | A versioned bank separate from marketing templates. Reps fill fillable steps per contact from the bank. |
| Suppression | Check before every broadcast, drip campaign and sequence email. Permanent until removed in Waystation. Outside services can add but never remove. |
| Suppression list screen | Searchable and filterable at any size; a headline feature over SES and Mandrill |
| Sequence unsubscribe link | Optional, as in HubSpot |
| Template editor | HTML/code editor |
| Broadcast extras in v0.1 | Test sends; scheduling in the install timezone. A/B tests later. |
| Consent / GDPR tooling | Deferred past v0.1 |
| Limits | No caps on contacts, lists or send size |
| Rep leaves | Their enrollments are paused for reassignment to another rep |
| Contact changes owner mid-sequence | The remaining steps move to the new owner. The next email starts a new thread from their mailbox. |
| Rejected leads | The contact is kept but hidden from contact lists, segments and sends until the lead is moved back. Contacts that were in Waystation before the lead stay visible. |
| Sequence bounces | An address that doesn't exist ends the enrollment and is suppressed everywhere, as an SES hard bounce is. Full mailboxes, delays and policy refusals are only logged. |
| In-app notifications | A bell in the sidebar covers assigned leads, sequence replies, disconnected mailboxes and finished imports |
| Turning off sign-in methods | `PASSWORD_SIGN_IN=false` in `.env` turns off passwords. Leaving out the Microsoft settings turns off Microsoft. |
| Activity timeline | Includes replies and inbound mail from contacts |
| Default behavior | Follow HubSpot where this document is silent |
| License | AGPL-3.0: keeps hosted forks open source. |
| Marketing mailer | Laravel Go's built-in `ses` mailer; no custom SES wrapper |
| Timeline | No target date for v0.1 |
| Maintainers | The author builds it alone for now and stays primary maintainer once it's open source |
| HubSpot import (proposed) | v0.1: contacts, companies, custom properties, notes, owners, static lists. Deals wait for the pipeline feature. |

## Open questions

- Review every *(proposed)* item above and confirm or change it.
- The drip campaign open questions are listed in the [architecture proposal](drip-campaigns.md#open-questions).
