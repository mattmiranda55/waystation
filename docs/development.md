# Development

How to run Waystation on your machine and check your changes. For code conventions and where things live, see [AGENTS.md](../AGENTS.md).

## Requirements

- Go 1.27 or later
- Node.js 22.18+, 24.11+ or 26+
- PostgreSQL 14 or later. Postgres is the primary development database; MySQL 8.0+ and SQLite 3.38+ are also supported.

## Setup

1. Install frontend dependencies:

   ```bash
   npm install
   ```

2. Copy the example environment file and point `DATABASE_URL` at your local database:

   ```bash
   cp .env.example .env
   ```

3. Generate an application key:

   ```bash
   go run . key:generate
   ```

4. Run the migrations and seed the development users:

   ```bash
   go run . migrate --seed
   ```

   This creates `admin@example.com`, `manager@example.com` and `member@example.com` with the password `password`. Each one also gets an API token, listed in the [API docs](api.md#authentication).

5. Start the app server, queue worker and Vite together:

   ```bash
   npm run dev
   ```

   The app runs at `http://localhost:8000`.

If you have the Laravel CLI installed, `laravel <command>` works in place of `go run . <command>`.

## Background work and recovery

`npm run dev` starts the queue worker. Run `go run . schedule:work` in another terminal for scheduled broadcasts and recovery. On a server, keep a queue worker running and invoke the binary with `schedule:run` every minute.

The scheduler checks for interrupted work every five minutes.

- **Imports.** After 15 minutes without progress, Settings > Imports shows Waiting for recovery. The worker resumes from the last saved step. Leave the import in place while recovery runs.
- **Broadcasts.** A dispatch error marks remaining queued recipients as stalled. The scheduler requeues those recipients on its next pass. It also picks up queued recipients that have waited 15 minutes without starting.
- **Uncertain sends.** A provider error with no definite outcome, or an attempted send still pending after 15 minutes, goes to Needs review. Open the broadcast report and check the provider’s activity. A marketing manager can choose Close without resending. This records an unknown outcome and lets the broadcast finish once all other recipients are settled. A later delivery event can still update the report.

If progress stops, check the scheduler and queue worker logs before starting another import or duplicating a broadcast.

## Local emulators

Three emulators stand in for the outside services, so integrations can run without real accounts:

| Tool | Emulates | URL |
|---|---|---|
| [Floci](https://floci.io) | AWS (SES, SNS, SQS) | `http://localhost:4566` |
| [emulate](https://emulate.dev) | Google and Microsoft 365 | `http://localhost:4002` (Google), `http://localhost:4003` (Microsoft) |
| [Backlot](https://github.com/brekkylab/backlot) | HubSpot and Slack | `http://localhost:4100` |

Install them once. Floci runs in Docker, emulate is an npm dev dependency, and Backlot is a Python tool:

```bash
brew install floci-io/floci/floci
```

```bash
uv tool install backlot
```

```bash
npm run backlot:import
```

`backlot:import` loads Backlot's bundled test data into `storage/backlot`. Then start all three:

```bash
npm run emulators
```

Floci keeps running in Docker after you stop the others, with its state in `~/.floci/data/waystation`. Stop it with `floci aws stop`.

Point the app at them in `.env`. `.env.example` lists the values:

```
AWS_ACCESS_KEY_ID=test
AWS_SECRET_ACCESS_KEY=test
AWS_ENDPOINT_URL_SESV2=http://localhost:4566
HUBSPOT_URL=http://localhost:4100/hubspot
MICROSOFT_GRAPH_URL=http://localhost:4003/v1.0
MICROSOFT_LOGIN_URL=http://localhost:4003
```

`AWS_ENDPOINT_URL_SESV2` moves both the SES mailer and sending domains to Floci. emulate seeds the development users, a contact mailbox for `pat.reyes@contoso.example` and the organization from `emulate.config.yaml`. Backlot accepts `admin-service-token` as a HubSpot private app token.

The Microsoft connect flow can't reach emulate, so connect a rep's mailbox from the command line. The token lasts an hour:

```bash
go run . mailbox:emulate admin@example.com
```

Sequence steps sent from that mailbox land in the inbox of any user seeded in `emulate.config.yaml`. To test reply detection, sign in to emulate as that user, answer with `createReply`, then let `check-inboxes` run.

Coverage has gaps:

- Microsoft sign-in always goes to `login.microsoftonline.com`, because the framework doesn't let the URL change.
- emulate 0.15.0 serves only `/v1.0/me` and sign-in. Sending, `createReply`, reading the inbox and `/organization` need [vercel-labs/emulate#549](https://github.com/vercel-labs/emulate/pull/549), so until a release ships them, install a local build of that branch with `npm install -D ../emulate/packages/emulate`.
- Mail `/subscriptions` and the `/{tenant}/oauth2/v2.0/token` refresh path aren't emulated yet, so new mail is only found by `check-inboxes` and a mailbox stops working when its token expires. Run `mailbox:emulate` again.
- Backlot's owners, properties and lists endpoints come from [brekkylab/backlot#1875](https://github.com/brekkylab/backlot/pull/1875). Until it ships, install that branch with `uv tool install --force --editable ../backlot`, then run `npm run backlot:import`.
- Nothing in the app calls Google yet.
- Slack calls always go to `slack.com`, because the framework's Slack client has a fixed URL, so Backlot's Slack emulator isn't used. Tests fake Slack with `httpclienttest` and `slacktest`.

## Design mockups

The remaining mockups use fake data and are registered only when `APP_ENV` is `local` or `testing`. See `MockupPages` in [routes/web.go](../routes/web.go) for the current list. Examples include `/dashboards/1`, `/analytics`, `/settings/branding` and `/oauth/authorize`. Contacts, lead intake and signup forms use application data.

Emails preview in the browser at `/mail/invite`, `/mail/reset-password`, `/mail/mailbox-disconnected` and `/mail/import-finished`. Their views live in `resources/views/mails/`, except the password reset email, which overrides the framework's view in `resources/views/vendor/auth/`. Set `APP_NAME=Waystation` so the email header shows the product name.

Each page reads its props from a JSON file in `handlers/mockups/fixtures/`, named after the page (`Lists/Show` reads `lists-show.json`). A route can show another state of a page by naming a variant: `Auth/ResetPassword:expired` renders `Auth/ResetPassword` with `auth-resetpassword-expired.json`. The files are embedded in the Go binary, so restart the server after editing one. When a real handler replaces a mockup, remove its route and fixture.

## API docs

The OpenAPI spec, the Markdown API docs and the Bruno collection are generated from the code by `go tool openapi`, configured in `openapi.config.json`. After changing an API route, handler, request struct or model, regenerate them and commit the result:

```bash
npm run api:docs
```

`go test ./...` fails while the committed files are out of date. See the [API docs](api.md#spec-and-collections) for where each file is served.

## Checks

Run these before committing:

```bash
go test ./...
```

```bash
go vet ./...
```

```bash
gofmt -l .
```

```bash
npm run types:check
```

```bash
npm run check
```

`npm run check:fix` fixes formatting and the lint issues it can. The Go tests need a running PostgreSQL server. They use a separate test database, so your development data is left alone.

## Releases

Pushing a tag that starts with `v` runs `.github/workflows/release.yml`. It builds the frontend, builds the binary for linux/amd64 and linux/arm64, and publishes a GitHub release with `waystation-linux-amd64.tar.gz`, `waystation-linux-arm64.tar.gz`, `install.sh` and `checksums.txt`. Pushes without a tag don't build anything.

```bash
git tag v0.1.0
```

```bash
git push origin v0.1.0
```

A tag with a dash, like `v0.1.0-rc.1`, is published as a pre-release. The install script's default download skips pre-releases, so use one to test a build on a server first. Pass the tag with `--version`:

```bash
curl -fsSL https://raw.githubusercontent.com/mattmiranda55/waystation/master/install.sh | sudo bash -s -- --version v0.1.0-rc.1
```

To build the tarballs without a release, run the Release workflow from the Actions tab. It attaches them to the run as an artifact.

Each tarball holds the `waystation` binary, `public/` and `deploy/`. To try the install script with a tarball built on your machine, copy it to the server and pass `--from-file`:

```bash
npm run build && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o waystation . && tar czf waystation-linux-amd64.tar.gz waystation public deploy
```
