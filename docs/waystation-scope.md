# Waystation: Scope & Features

As of 2026-12-04

Items marked *(proposed)* follow HubSpot's behavior by default and are not yet confirmed.

## Overview

Waystation is an open-source, self-hosted CRM that combines contacts, sales sequences and email campaigns in one app, with no per-contact pricing.

**Problem.** Teams on HubSpot pay by marketing-contact tier, so cost grows with the list even when sending is cheap. Many already run a separate tool like Sendy on SES for campaigns, which splits contacts across two systems. No open-source product does a modern CRM and sequences well in one place: Mautic is strong on campaigns but weak on CRM; Twenty is strong on CRM but has no sequences.

**Positioning.** Sendy-level sending cost plus HubSpot-style contacts and sequences, self-hosted as a single binary.

**No limits.** Waystation sets no cap on contacts, lists or send size. Hitting HubSpot's contact limit is what started this project. Every bulk path (import, export, segment queries, campaign sends) works in chunks and streams, so size is bounded by the operator's hardware and SES quota, not the app.

**Where HubSpot behavior is the default.** When this document doesn't specify a behavior, follow how HubSpot does it, unless it conflicts with a decision here.

**Target users**

- Small and mid-size companies outgrowing HubSpot contact tiers
- Teams already sending through SES (Sendy, listmonk) who want a CRM attached
- Teams on traditional PHP/Apache hosting with no container setup
- Possible first user: the author's company (HubSpot + Sendy today). Not a requirement; the project stands on its own as an open-source Laravel Go app.

**Non-goals for v1:** landing-page builder, lead scoring, Gmail, sign-in methods other than Microsoft, hosted SaaS, HubSpot feature parity.

## Stack and dev environment

| Layer | Choice | Notes |
| --- | --- | --- |
| Framework | Laravel Go | Launched ~2026-12-02, MIT. Expect API churn. |
| Dev tooling | New Laravel CLI + Herd | Current Herd no longer supports Intel Macs, so local dev happens on the Apple Silicon Mac. This is a dev-machine constraint, not a project constraint. |
| Database | PostgreSQL (primary dev), MySQL, SQLite | All three supported; CI runs the test suite against each. SQLite is for dev and single-server installs only. |
| Queues | Redis (dev); Redis or SQS (prod) | Both are supported production queue drivers. Retries, backoff, failed-job inspection built in. |
| Long-running flows | Laravel Go durable workflows | Backbone for sequences |
| Frontend | Inertia + Vue 3 + PrimeVue | Laravel Go supports Inertia; its starter ships React, swapped for Vue 3. TypeScript, Tailwind v4, PrimeVue (Aura theme) for tables, forms, modals. |
| Campaign sending | Amazon SES | Laravel Go's built-in `ses` mailer (`MAIL_MAILER=ses`). Messages support custom headers (List-Unsubscribe), raw `HTML`/`Text` bodies and provider tags; `SES_CONFIGURATION_SET` applies one configuration set to every send. |
| Inbox sending | Microsoft Graph | Go SDK; Laravel Go social login covers Microsoft OAuth |
| Distribution | Single Go binary (+ optional Docker image) | Everything compiles into one binary, including the built frontend assets. It serves the app, the tracking endpoint and the workers. Runs as a systemd service; no Docker required. |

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
1. Download the release binary for the platform (linux/amd64, linux/arm64, darwin/arm64).
2. Set config in a `.env` file (DB, Redis and/or SQS, SES, Entra app, timezone).
3. Run migrations with the binary's migrate command.
4. Create the first admin with the binary's CLI command *(proposed)*.
5. Run the web process and the queue worker as two systemd services.
6. Put Apache or Nginx in front as a reverse proxy for TLS.

**Behind existing Apache servers (e.g. 4 load-balanced PHP boxes)**
- Run the binary on each server as a systemd service on a local port (e.g. 8080).
- Add an Apache vhost with `mod_proxy` / `mod_proxy_http`: `ProxyPass / http://127.0.0.1:8080/`. Existing PHP vhosts are untouched.
- The load balancer routes the CRM hostname to all four, as with any other site.
- Requires MySQL or Postgres; SQLite is not supported for multi-server installs.
- Shared state lives outside the servers: one MySQL/Postgres database, plus Redis or SQS for queues. Sessions, cache, locks, queues and durable workflow state must use these shared stores, never local disk or memory.
- Run queue workers on all four or on a subset; jobs are claimed from the shared queue, so no double sends.
- Scheduled tasks (subscription renewal, segment membership refresh) run on one server only, or use a scheduler lock.
- Uploaded files go to S3-compatible storage, not local disk.
- Deploys: copy the new binary, run migrations once, restart the services one server at a time.
- Backups of the database and file storage are the operator's job *(proposed)*.

**Docker / Compose** — shipped as a convenience for self-hosters who want it.

## Feature scope by milestone

### v0.1 — Replace HubSpot contacts + Sendy (internal dogfood)

**Contacts**
- Contacts and companies, with tags and custom fields
- Email is required and unique on every contact; create and import dedupe on the normalized email
- Contact owner (a user)
- Lifecycle stage using HubSpot's default stages: subscriber, lead, MQL, SQL, opportunity, customer, evangelist, other *(proposed)*
- A contact belongs to one company at most. When someone changes jobs, the contact's company is updated.
- Companies are unique by domain; new contacts are auto-associated to the company matching their email domain, skipping free-mail domains. On by default, can be turned off in settings *(proposed)*
- Activity timeline per contact (emails sent, opens, clicks, notes)
- CSV import/export
- HubSpot importer: contacts, companies, custom properties, notes, owners (matched to users by email), static lists. Not imported: deals, dynamic lists, email engagement history *(proposed)*. HubSpot contacts without an email are skipped and listed in the import report *(proposed)*. A HubSpot contact linked to several companies keeps only its primary company.

**Lists and segments**
- Static lists
- Dynamic segments filtered on fields, tags and engagement
- Engagement filters: opened / clicked / not opened a given campaign, last opened or clicked within N days, never opened, bounced *(proposed)*
- List and segment membership is stored in the database, with history: each membership row records when the contact joined and left, for historical analytics
- Segment membership is recomputed on a schedule and right before a campaign sends to it *(proposed cadence)*

**Campaigns (broadcasts)**
- Template editor: HTML/code editor with a plain-text part and merge fields. No drag-and-drop builder.
- Test sends to chosen addresses
- Scheduling in the install's configured timezone
- Send to a list or segment through SES, throttled to the account's send rate. The throttle is global across all workers and servers, held in the shared store *(proposed)*
- Each campaign picks a subscription type; contacts opted out of that type are skipped
- Sendy importer: lists, subscribers, templates. Each Sendy list becomes a static list; the importer creates no subscription types. Sendy unsubscribes, bounces and complaints all go to the suppression list. Campaign history is not imported *(proposed)*
- Unsubscribe link + one-click List-Unsubscribe header (required by Gmail/Yahoo)
- Bounce and complaint handling via SES → SNS webhooks; auto-suppress
- Open and click tracking, on by default, can be turned off per campaign *(proposed)*
- Per-campaign reports

**Subscription preferences**
- Admin-defined subscription types (e.g. Newsletter, Product updates), as in HubSpot
- Preference center page: a contact can opt out of single types or unsubscribe from all
- Unsubscribe from all adds the contact to the suppression list
- One-click List-Unsubscribe opts out of the campaign's subscription type *(proposed)*

**Suppression list**

Suppressions are permanent. Unsubscribes, spam complaints and hard bounces stay suppressed until someone removes them in Waystation; nothing expires, and no outside service can remove them.

The suppression list screen is a headline feature. SES's console can't search it at all and Mandrill's barely can and can't filter; Waystation's should be fast and searchable at any size.
- Search by full or partial email, or by domain.
- Filter by reason (unsubscribe, hard bounce, spam complaint, manual), source (SES, each incoming webhook source by name e.g. Mandrill, Waystation unsubscribe, import, manual), date range, and the campaign or sequence that triggered it. Filters combine and show up in the URL, so a filtered view can be bookmarked or shared.
- Columns: email, reason, source, suppressed at, linked contact, triggering campaign or sequence, bounce or complaint detail. Sort on any column; paginated for large lists.
- Summary counts by reason and source for the current filter, plus suppressions over time.
- Detail view per email: full history of every add and remove, who or what did it, and the raw provider payload.
- Bulk actions: add (paste or CSV), export the current filtered view to CSV, remove selected.
- Removing a suppression requires a note, is kept in the history, and sends `suppression.removed` to outgoing webhooks. Everyone can view the list; only managers and admins can remove.
- Store the email's domain in its own indexed column so domain search and filtering stay fast on large lists.

**Webhooks**

Keeps the suppression list identical across every service that sends mail for the company, e.g. SES for marketing through Waystation and Mandrill for transactional.

- Incoming webhooks add to the suppression list; they never remove from it. Each incoming source has a format:
  - Generic (default): any system posts suppressions as signed JSON, using a per-source shared secret *(proposed)*. No provider is required.
  - Mandrill (optional): an admin can add a Mandrill source that accepts Mandrill's own webhooks directly. Nothing else in Waystation depends on it. Details below.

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
- Events in v0.1: `suppression.added`, `suppression.removed`, `subscription.changed` (opt-out or opt-in of an email type). More event types follow the same mechanism: `contact.created`, `contact.updated`, `campaign.sent` *(proposed)*.
- Deliveries go through the queue, with retries and backoff. Every delivery and its response is stored and visible in the UI, with a manual resend.
- An event that came in from a source is not sent back to that same source, to avoid loops.
- Each suppression records its source (SES, incoming webhook, Waystation unsubscribe, manual).

**Accounts and settings**
- Microsoft OAuth sign-in only (no email/password in v1). Every install needs an Entra app, even if it only uses campaigns.
- First admin created with a CLI command; other users are invited by an admin *(proposed)*
- Users and roles (admin, manager, member). Everyone can view all contacts. Members can edit only the contacts they own; managers and admins can edit any contact.
- Admins also manage users, settings, sending domains, subscription types, imports and deletes. Companies, lists and campaigns are editable by every role *(proposed)*
- Install timezone setting, used for campaign scheduling
- Sending-domain setup screen that shows the DKIM/SPF/DMARC records to add and verifies them. Multiple sending domains per install, one SES account and region *(proposed)*

### v0.2 — Sequences

- Connect a rep's M365 inbox (Graph, delegated permissions)
- Sequence builder: email step, wait step, task step, stop-on-reply
- Enroll contacts manually or from a segment
- A contact can be in only one active sequence at a time *(proposed)*
- Send from the rep's own mailbox, threaded as replies
- Every send checks the suppression list
- Unsubscribe link is optional on sequence emails, as in HubSpot
- Reply detection (Graph change notifications, polling fallback) → auto-unenroll
- Per-sequence option to also unenroll other contacts at the same company when one replies; off by default *(proposed)*
- Auto-replies (out-of-office) are detected by their headers and do not unenroll *(proposed)*
- Replies and other inbound mail from known contacts are logged on the contact's activity timeline
- Per-mailbox daily send limits and business-hours sending, in the rep's timezone *(proposed)*
- Tasks: assignee, contact, type (call, email, to-do), due date, completed. Each user has a task list. A task step waits until the task is done before the next step runs *(proposed)*. Tasks ship in v0.2 but are built last; email and wait steps come first.
- Disconnecting a mailbox or deactivating a user pauses its enrollments. An admin reassigns them to another rep's mailbox, which resumes them.
- Sequence reports: enrolled, replied, bounced, finished

### Later

- Gmail inbox connection
- Sign-in methods other than Microsoft
- Event-triggered drips (signed up, tag added, field changed)
- Forms / embeddable signup
- Double opt-in, consent records, GDPR export/delete
- A/B subject-line tests
- Manual contact merge
- Custom tracking domain per sending domain
- Audit log
- Deals and pipeline
- Lead scoring
- Public API
- Integrations with existing CRMs (Twenty, HubSpot two-way sync)

## Email architecture

Two sending paths, mirroring HubSpot:

```mermaid
flowchart LR
    subgraph Campaigns
      C[Campaign / broadcast] --> Q1[Send queue] --> SES[Amazon SES<br/>mail.example.com]
      SES -- bounce / complaint --> SNS[SNS webhook] --> S[Suppression list]
    end
    subgraph Sequences
      SQ[Sequence step] --> WF[Durable workflow] --> G[Microsoft Graph<br/>rep's own mailbox]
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

**Campaign path (SES)**
- Send from a dedicated subdomain (e.g. `mail.example.com`) to protect the root domain's reputation.
- Required DNS: DKIM (SES Easy DKIM CNAMEs), SPF via custom MAIL FROM, DMARC TXT. Google and Yahoo require all three for bulk senders.
- SES configuration set → SNS topic → app webhook for bounces, complaints, deliveries.

**Sequence path (Graph)**
- Each self-hoster registers their own Entra ID app (single-tenant for one company). The same app handles sign-in.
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
    CAMPAIGN }o--|| TEMPLATE : uses
    CAMPAIGN }o--|| SUBSCRIPTION_TYPE : "sent under"
    CAMPAIGN ||--o{ MESSAGE : sends
    CONTACT ||--o{ MESSAGE : receives
    MESSAGE ||--o{ EVENT : "open/click/bounce"
    USER ||--o{ MAILBOX : connects
    USER ||--o{ TASK : assigned
    CONTACT ||--o{ TASK : about
    SEQUENCE ||--o{ SEQUENCE_STEP : has
    SEQUENCE ||--o{ ENROLLMENT : has
    CONTACT ||--o{ ENROLLMENT : enrolled
    ENROLLMENT }o--|| MAILBOX : "sends via"
    ENROLLMENT ||--o{ TASK : creates
    CONTACT ||--o| SUPPRESSION : suppressed
    SUPPRESSION ||--o{ SUPPRESSION_EVENT : history
    WEBHOOK_SOURCE ||--o{ SUPPRESSION : reports
    WEBHOOK_ENDPOINT ||--o{ WEBHOOK_DELIVERY : receives
```

| Entity | Key fields |
| --- | --- |
| User | name, email, role (admin, manager, member), timezone, status (active, deactivated) |
| Contact | email (required, unique), normalized email, name, company_id, owner_id, lifecycle_stage, custom fields (JSON), source, engagement rollups (last sent / opened / clicked) |
| Company | name, domain (unique), custom fields |
| List / Segment | name; segment stores a filter definition |
| List / Segment membership | list_id or segment_id, contact_id, joined_at, left_at (null while a member); rows are kept after leaving |
| Subscription type | name, description |
| Subscription | contact_id, subscription_type_id, status (subscribed, unsubscribed), at |
| Template | subject, html, text, merge fields |
| Campaign | template_id, subscription_type_id, from address, audience (list/segment), tracking flags, status, scheduled_at |
| Message | contact_id, campaign_id or enrollment_id, provider message id, status |
| Event | message_id, type (open, click, bounce, complaint, reply), machine-open flag, payload, at |
| Mailbox | user_id, provider, encrypted refresh token, daily limit, status (connected, disconnected) |
| Sequence / Step | steps ordered: email, wait, task |
| Enrollment | contact_id, sequence_id, mailbox_id, current step, workflow id, state (active, paused, finished, unenrolled) |
| Task | assignee_id, contact_id, enrollment_id (optional), type (call, email, to-do), due_at, completed_at |
| Suppression | email (unique), domain (indexed), reason (unsubscribe, hard bounce, complaint, manual), source (ses, webhook, unsubscribe, import, manual), webhook_source_id (set when source is webhook), message_id (triggering message, optional), detail, at. One row per currently suppressed email. |
| Suppression event | email, action (added, removed), reason, source, user_id (for manual actions), note, raw payload, at. Full history; never deleted. |
| Webhook source | name, format (generic, mandrill), encrypted signing secret, registered URL (mandrill only), active |
| Webhook endpoint | url, events, encrypted signing secret, active |
| Webhook delivery | webhook_endpoint_id, event, payload, attempts, last response status, delivered_at |

## Risks

| Risk | Mitigation |
| --- | --- |
| Laravel Go is days old; APIs may change | Pin versions, keep domain logic in plain Go packages, follow releases |
| SES deliverability / account suspension | Build bounce/complaint handling and suppression in v0.1, before the first real send |
| No Laravel-specific admin kit | PrimeVue covers tables, forms and modals |
| Three database dialects | Laravel Go models, which are portable across all three; JSON filters via built-in JSON paths; CI matrix on Postgres, MySQL, SQLite |
| No contact limits means very large lists | Chunked queries, batched sends, streaming CSV import/export; no full-table loads in memory |
| Graph subscriptions need a public HTTPS URL | Polling fallback for self-hosters behind firewalls |
| Microsoft-only sign-in excludes Google Workspace teams | Accepted for v1; other sign-in methods listed under Later |
| Small, price-sensitive self-host market | HubSpot/Sendy importers lower switching cost; being an early flagship Laravel Go app brings visibility |
| Twenty adds sequences | Lead with SES campaigns + no per-contact pricing, not sequences alone |

## Decisions

| Topic | Decision |
| --- | --- |
| Name | Waystation |
| Framework | Laravel Go |
| Frontend | Inertia + Vue 3 + PrimeVue |
| Databases | PostgreSQL, MySQL, SQLite (Postgres for primary development). SQLite for dev and single-server only. |
| Data access | Laravel Go models (Eloquent-style); query builder only where a model doesn't fit |
| Contacts | Email required and unique; one company per contact |
| Permissions | Everyone views all contacts; members edit only contacts they own; managers and admins edit any |
| Webhooks | In v0.1: incoming webhooks (generic by default, Mandrill as an optional format) feed the suppression list; outgoing webhooks publish suppression and subscription changes. Public API stays Later. |
| History | Store data in the database, including list and segment membership history, for historical analytics |
| Queues | Redis or SQS in production |
| Deployment | Binary + systemd first; Docker optional. Everything, including tracking, ships in one binary. |
| Dev machine | Apple Silicon Mac (current Herd dropped Intel Mac support) |
| Tenancy | Single-tenant per install for v1; one install = one organization. Workspaces later if demand appears. |
| Sign-in | Microsoft OAuth only for v1 |
| Unsubscribes | Preference center with subscription types, HubSpot-style |
| Suppression | Checked on every send, campaigns and sequences. Permanent until removed in Waystation; outside services can add but never remove. |
| Suppression list screen | Searchable and filterable at any size; a headline feature over SES and Mandrill |
| Sequence unsubscribe link | Optional, as in HubSpot |
| Template editor | HTML/code editor |
| Campaign extras in v0.1 | Test sends; scheduling in the install timezone. A/B tests later. |
| Consent / GDPR tooling | Deferred past v0.1 |
| Limits | No caps on contacts, lists or send size |
| Rep leaves | Their enrollments are paused for reassignment to another rep |
| Activity timeline | Includes replies and inbound mail from contacts |
| Default behavior | Follow HubSpot where this document is silent |
| License | AGPL-3.0: keeps hosted forks open source. |
| Campaign mailer | Laravel Go's built-in `ses` mailer; no custom SES wrapper |
| Timeline | No target date for v0.1 |
| Maintainers | The author builds it alone for now and stays primary maintainer once it's open source |
| HubSpot import (proposed) | v0.1: contacts, companies, custom properties, notes, owners, static lists. Deals wait for the pipeline feature. |

## Open questions

- Review every *(proposed)* item above and confirm or change it.
