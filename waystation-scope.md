# Waystation: Scope & Features

As of 2026-12-04

## Overview

Waystation is an open-source, self-hosted CRM that combines contacts, sales sequences and email campaigns in one app, with no per-contact pricing.

**Problem.** Teams on HubSpot pay by marketing-contact tier, so cost grows with the list even when sending is cheap. Many already run a separate tool like Sendy on SES for campaigns, which splits contacts across two systems. No open-source product does a modern CRM and sequences well in one place: Mautic is strong on campaigns but weak on CRM; Twenty is strong on CRM but has no sequences.

**Positioning.** Sendy-level sending cost plus HubSpot-style contacts and sequences, self-hosted as a single binary.

**Target users**

- Small and mid-size companies outgrowing HubSpot contact tiers
- Teams already sending through SES (Sendy, listmonk) who want a CRM attached
- Teams on traditional PHP/Apache hosting with no container setup
- Possible first user: the author's company (HubSpot + Sendy today). Not a requirement; the project stands on its own as an open-source Laravel Go app.

**Non-goals for v1:** landing-page builder, lead scoring, Gmail, hosted SaaS, HubSpot feature parity.

## Stack and dev environment

| Layer | Choice | Notes |
| --- | --- | --- |
| Framework | Laravel Go | Launched ~2026-12-02, MIT. Expect API churn. |
| Dev tooling | New Laravel CLI + Herd | Apple Silicon only; build on the M-series machine |
| Database | PostgreSQL (primary dev), MySQL, SQLite | All three supported; CI runs the test suite against each |
| Queues | Redis (dev), SQS optional (prod) | Retries, backoff, failed-job inspection built in |
| Long-running flows | Laravel Go durable workflows | Backbone for sequences |
| Frontend | Inertia + Vue 3 + PrimeVue | PrimeVue for tables, forms, modals |
| Campaign sending | Amazon SES | Use AWS Go SDK if the mail layer lacks an SES driver |
| Inbox sending | Microsoft Graph | Go SDK; Laravel Go social login covers Microsoft OAuth |
| Distribution | Single Go binary (+ optional Docker image) | Runs as a systemd service; no Docker required |

**Database portability rules**
- Use only the query builder and migrations; no raw SQL outside a dialect-specific adapter.
- Custom fields live in a JSON column (JSONB on Postgres, JSON on MySQL, TEXT on SQLite). Segment filters on custom fields go through one adapter that emits each dialect's JSON operators.
- No Postgres-only features in core (arrays, `ILIKE`, partial indexes). Case-insensitive email matching via a normalized lowercase column.
- Target MySQL 8.0+, PostgreSQL 14+, SQLite 3.38+ (JSON functions built in).

Laravel Go docs ship with each app (AGENTS.md, CLAUDE.md, go.laravel.com module), so check those for exact APIs before coding.

## Deployment

Docker is optional. The primary install path is the binary itself, so it fits hosts like a load-balanced Apache setup.

**Single server**
1. Download the release binary for the platform (linux/amd64, linux/arm64, darwin/arm64).
2. Set config in a `.env` file (DB, Redis, SES, Entra app).
3. Run migrations with the binary's migrate command.
4. Run the web process and the queue worker as two systemd services.
5. Put Apache or Nginx in front as a reverse proxy for TLS.

**Behind existing Apache servers (e.g. 4 load-balanced PHP boxes)**
- Run the binary on each server as a systemd service on a local port (e.g. 8080).
- Add an Apache vhost with `mod_proxy` / `mod_proxy_http`: `ProxyPass / http://127.0.0.1:8080/`. Existing PHP vhosts are untouched.
- The load balancer routes the CRM hostname to all four, as with any other site.
- Shared state lives outside the servers: one MySQL/Postgres database and one Redis. Sessions, cache, queues and durable workflow state must use these, never local disk or memory.
- Run queue workers on all four or on a subset; jobs are claimed from the shared queue, so no double sends.
- Scheduled tasks (subscription renewal, segment refresh) run on one server only, or use a scheduler lock.
- Uploaded files go to S3-compatible storage, not local disk.
- Deploys: copy the new binary, run migrations once, restart the services one server at a time.

**Docker / Compose** — shipped as a convenience for self-hosters who want it.

## Feature scope by milestone

### v0.1 — Replace HubSpot contacts + Sendy (internal dogfood)

**Contacts**
- Contacts and companies, with tags and custom fields
- Activity timeline per contact (emails sent, opens, clicks, notes)
- CSV import/export
- HubSpot importer (contacts, companies, properties via HubSpot API)

**Lists and segments**
- Static lists
- Dynamic segments filtered on fields, tags and engagement

**Campaigns (broadcasts)**
- Template editor (HTML + plain text, merge fields)
- Send to a list or segment through SES, throttled to the account's send rate
- Sendy importer (lists, subscribers, templates)
- Unsubscribe link + one-click List-Unsubscribe header (required by Gmail/Yahoo)
- Bounce and complaint handling via SES → SNS webhooks; auto-suppress
- Open and click tracking
- Per-campaign reports

**Accounts and settings**
- Microsoft OAuth sign-in
- Users and roles (admin, member)
- Sending-domain setup screen that shows the DKIM/SPF/DMARC records to add and verifies them

### v0.2 — Sequences

- Connect a rep's M365 inbox (Graph, delegated permissions)
- Sequence builder: email step, wait step, task step, stop-on-reply
- Enroll contacts manually or from a segment
- Send from the rep's own mailbox, threaded as replies
- Reply detection (Graph change notifications, polling fallback) → auto-unenroll
- Per-mailbox daily send limits and business-hours sending
- Sequence reports: enrolled, replied, bounced, finished

### Later

- Gmail inbox connection
- Event-triggered drips (signed up, tag added, field changed)
- Forms / embeddable signup
- Deals and pipeline
- Lead scoring
- Webhooks and a public API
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
    SES --> R[Recipient]
    G --> R
    R -- open / click --> T[Tracking endpoint]
```

**Campaign path (SES)**
- Send from a dedicated subdomain (e.g. `mail.example.com`) to protect the root domain's reputation.
- Required DNS: DKIM (SES Easy DKIM CNAMEs), SPF via custom MAIL FROM, DMARC TXT. Google and Yahoo require all three for bulk senders.
- SES configuration set → SNS topic → app webhook for bounces, complaints, deliveries.

**Sequence path (Graph)**
- Each self-hoster registers their own Entra ID app (single-tenant for one company).
- Delegated scopes: `Mail.Send`, `Mail.ReadWrite`, `Mail.Read`, `User.Read`, `offline_access`, `openid`, `email`.
- Refresh tokens stored encrypted at rest.
- App-only permissions are an option for shared mailboxes only, restricted with an Exchange application access policy.
- Reply detection: Graph change-notification subscriptions on the inbox, renewed before expiry; polling as fallback when the instance has no public URL. (Verify subscription lifetimes in current Graph docs.)

**Tracking**
- Open pixel and click redirects on a small, separate endpoint. It's the highest-traffic path; keep it stateless and cheap.

## Core data model

```mermaid
erDiagram
    COMPANY ||--o{ CONTACT : has
    CONTACT }o--o{ TAG : tagged
    CONTACT }o--o{ LIST : member
    CONTACT ||--o{ ACTIVITY : timeline
    SEGMENT ||--o{ CONTACT : "matches (query)"
    CAMPAIGN }o--|| TEMPLATE : uses
    CAMPAIGN ||--o{ MESSAGE : sends
    CONTACT ||--o{ MESSAGE : receives
    MESSAGE ||--o{ EVENT : "open/click/bounce"
    USER ||--o{ MAILBOX : connects
    SEQUENCE ||--o{ SEQUENCE_STEP : has
    SEQUENCE ||--o{ ENROLLMENT : has
    CONTACT ||--o{ ENROLLMENT : enrolled
    ENROLLMENT }o--|| MAILBOX : "sends via"
    CONTACT ||--o| SUPPRESSION : suppressed
```

| Entity | Key fields |
| --- | --- |
| Contact | email (unique), name, company_id, custom fields (JSON), status, source |
| Company | name, domain, custom fields |
| List / Segment | name; segment stores a filter definition |
| Template | subject, html, text, merge fields |
| Campaign | template_id, audience (list/segment), status, scheduled_at |
| Message | contact_id, campaign_id or enrollment_id, provider message id, status |
| Event | message_id, type (open, click, bounce, complaint, reply), payload, at |
| Mailbox | user_id, provider, encrypted refresh token, daily limit |
| Sequence / Step | steps ordered: email, wait, task |
| Enrollment | contact_id, sequence_id, mailbox_id, current step, workflow id, state |
| Suppression | email, reason (unsubscribe, bounce, complaint), at |

## Risks

| Risk | Mitigation |
| --- | --- |
| Laravel Go is days old; APIs may change | Pin versions, keep domain logic in plain Go packages, follow releases |
| SES deliverability / account suspension | Build bounce/complaint handling and suppression in v0.1, before the first real send |
| No Laravel-specific admin kit | PrimeVue covers tables, forms and modals |
| Three database dialects | Query builder only; JSON filters behind one adapter; CI matrix on Postgres, MySQL, SQLite |
| Graph subscriptions need a public HTTPS URL | Polling fallback for self-hosters behind firewalls |
| Small, price-sensitive self-host market | HubSpot/Sendy importers lower switching cost; being an early flagship Laravel Go app brings visibility |
| Twenty adds sequences | Lead with SES campaigns + no per-contact pricing, not sequences alone |

## Decisions

| Topic | Decision |
| --- | --- |
| Name | Waystation |
| Framework | Laravel Go |
| Frontend | Inertia + Vue 3 + PrimeVue |
| Databases | PostgreSQL, MySQL, SQLite (Postgres for primary development) |
| Deployment | Binary + systemd first; Docker optional |
| Tenancy | Single-tenant per install for v1; one install = one organization. Workspaces later if demand appears. |
| License | AGPL-3.0: keeps hosted forks open source. |
| HubSpot import (proposed) | v0.1: contacts, companies, custom properties, notes. Deals wait for the pipeline feature. |

## Open questions

- Does the Laravel Go mail layer have an SES driver, or do we wrap the AWS SDK? (check Laravel Go docs)
- Graph change-notification limits and renewal cadence (check Microsoft Graph docs)
