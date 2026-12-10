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

## Design mockups

While the backend is being built, every v0.1, v0.2 and v0.3 screen renders with fake data. Mockup routes are registered only when `APP_ENV` is `local` or `testing`, and are listed in `routes/web.go`. Start at `/contacts`, `/contacts/42` for a contact in a sequence, `/settings/imports/6` for an import report, `/login` for the sign-in page, `/setup` for first-run setup, `/leads` for the lead inbox, `/forms/1/edit` for the form builder, `/f/1` for a hosted form, `/dashboards/1` for a dashboard, `/settings/branding` for branding, `/settings/slack` for Slack, `/oauth/authorize` for the consent screen, `/embed/contacts/1` for an embedded contact, or `/errors/404` and `/errors/419` for the error pages.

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
