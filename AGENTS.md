# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + Vue 3 + TypeScript + Tailwind + Nuxt UI frontend.

## Project Layout

- `bootstrap/app.go`: Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/`: Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/`: Request handler packages organized by resource. Web pages live at the top level, API handlers under `handlers/api/`, and shared save logic in `actions/`.
- `models/`: Database models (and `CurrentUser`).
- `services/`: Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/`: Console commands and scheduled tasks.
- `jobs/`: Queued jobs.
- `events/` & `listeners/`: Application events and listeners.
- `database/`: Migrations, seeders, and factories.
- `resources/js/pages/`: Inertia Vue page components (`.vue` single-file components).
- `tests/feature/`: Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks. Use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders: organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly, only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Build Rules

1. Use any skills, docs, MCP servers, and other resources that help during development. Don't skip one because it seems optional.
2. Tests are required. Write feature tests for new behavior and run them (`go test ./...`), along with `go vet ./...`, `gofmt`, `npm run types:check`, and `npm run check`. Verify through real tests only, never throwaway scripts.
3. Everything you write must read like a person wrote it: UI copy, code comments, commit messages, PR descriptions, docs. Keep it plain, specific, and short.
   - No em dashes (`—`). Use a period, comma, or colon.
   - No contrast framing: "It's not X, it's Y", "Not just X, but Y", "More than X", or similar.
   - No hype words: seamless, effortless, powerful, robust, unlock, elevate, supercharge, delve, journey, game-changer.
   - No groups of three for rhythm ("Fast, simple, and secure").
   - No filler openers or closers: "Simply", "Just", "Let's get started!", "You're all set!"
   - No exclamation marks, except for rare real celebrations in the UI.
   - No emoji.
   - No rhetorical questions as headings ("Ready to get organized?").
   - Labels and buttons name the action ("Save trip", not "Let's go"). Empty states and errors say what happened and what to do next.
4. Commit and push in small steps. Commit each piece as soon as it works (a migration, a handler with its tests, a page), so a broken change can be rolled back or a working file restored from git. Don't let large batches of work pile up uncommitted.
5. Every commit must be authored with the personal identity set in this repo's `.git/config`, never the global `~/.gitconfig` identity, and pushed through the `personal-github` SSH host. Check `git config user.email` and `git remote -v` before committing if anything looks off.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps`: Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models`: Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input`: Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization`: Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows`: Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps`: Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend`: Building Inertia v3 pages, forms, shared props, and Vite Plus assets. Its examples use React; this app uses Vue 3 (`@inertiajs/vue3`) with Nuxt UI (`U*` components, auto-imported), so translate them.
- `upgrading-laravel-go`: Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

Third-party skills from skills.sh live under `.claude/skills/`, pinned in `skills-lock.json` (restore with `npx skills install`):

- `nuxt-ui`: Nuxt UI components, layouts, theming and data tables.
- `vue-best-practices`: Vue 3 Composition API and `<script setup lang="ts">` conventions. Where it asks for more type annotations than the project's code style allows, follow the project.
- `interface-design`: Design process for dashboards, admin panels and settings pages.
- `web-design-guidelines`: Reviews UI files against Vercel's interface and accessibility guidelines.
