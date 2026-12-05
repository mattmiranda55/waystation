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

4. Run the migrations:

   ```bash
   go run . migrate
   ```

5. Start the app server, queue worker and Vite together:

   ```bash
   npm run dev
   ```

   The app runs at `http://localhost:8000`.

If you have the Laravel CLI installed, `laravel <command>` works in place of `go run . <command>`.

## Design mockups

While the backend is being built, the v0.1 screens and the v0.2 sequence screens render with fake data. Mockup routes are registered only when `APP_ENV` is `local` or `testing`, and are listed in `routes/web.go`. Start at `/contacts`, `/login` for the sign-in page, `/setup` for first-run setup, or `/errors/404` for the error page.

Each page reads its props from a JSON file in `handlers/mockups/fixtures/`, named after the page (`Contacts/Show` reads `contacts-show.json`). A route can show another state of a page by naming a variant: `Auth/ResetPassword:expired` renders `Auth/ResetPassword` with `auth-resetpassword-expired.json`. The files are embedded in the Go binary, so restart the server after editing one. When a real handler replaces a mockup, remove its route and fixture.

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
