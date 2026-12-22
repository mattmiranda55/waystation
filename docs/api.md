# API

Waystation has a REST API under `/api/v1`. It reads and writes the same data as the app, as the user who owns the token, with that user's role and permissions.

## Spec and collections

The reference is generated from the code, so it always matches the routes, validation rules and responses:

| File | Served at | In the repo |
| --- | --- | --- |
| OpenAPI 3.1 spec | `/api/v1/openapi.json` | `resources/api/openapi.json` |
| Markdown pages, one per resource | `/api/v1/docs/contacts.md` and so on | `resources/api/docs/` |
| Index for LLMs and agents | `/api/v1/docs/llms.txt`, `/api/v1/docs/llms-full.txt` | `resources/api/docs/` |
| Bruno collection | | `docs/api/bruno/` |

To try the API from a client:

- **Bruno**: open `docs/api/bruno` as a collection, pick the Local development environment and add a `token` variable with one of the tokens below.
- **Postman**: Import, then paste `http://localhost:8000/api/v1/openapi.json`. Set the collection's `bearerToken` variable.
- **Insomnia**: Import from URL with `http://localhost:8000/api/v1/openapi.json`.
- **HTTPie** (desktop or web app): Import, choose OpenAPI and give it the same URL.

After changing a route, handler, request struct or model, run `npm run api:docs` and commit the result. `go test ./...` fails while the committed files are out of date.

## Authentication

Send a personal access token as a bearer token:

```bash
curl http://localhost:8000/api/v1/me -H "Authorization: Bearer wst_..."
```

Tokens start with `wst_`. Waystation stores only a SHA-256 hash of each one. A token is rejected with `401` when it's missing, unknown, revoked or expired, or when its user is deactivated.

In development, `go run . migrate --seed` creates three users, each with a token:

| User | Role | Token |
| --- | --- | --- |
| `admin@example.com` | Admin | `wst_dev_admin_token_do_not_use_in_production` |
| `manager@example.com` | Manager | `wst_dev_manager_token_do_not_use_in_production` |
| `member@example.com` | Member | `wst_dev_member_token_do_not_use_in_production` |

Their password is `password`.

## Scopes

A token either has every scope or a list of them. A request without the route's scope gets `403`.

| Scope | Allows |
| --- | --- |
| `contacts:read` | Listing and showing contacts and their notes |
| `contacts:write` | Creating, updating and deleting contacts |
| `companies:read` | Listing and showing companies |
| `companies:write` | Creating, updating and deleting companies |
| `notes:write` | Adding, editing and deleting notes |
| `tasks:read` | Listing and showing tasks |
| `tasks:write` | Creating, updating and deleting tasks |
| `lists:read` | Listing and showing lists and segments. Reading their contacts also needs `contacts:read`. |
| `broadcasts:read` | Listing and showing broadcasts with their results |
| `sequences:read` | Listing and showing sequences and who is enrolled |
| `reports:read` | Reading the analytics reports |

Users, tags and custom field definitions need no scope.

## Permissions

Everyone can read everything. Members and marketing users can change and delete only the contacts and companies they own, the notes they wrote and the tasks assigned to them. Managers can also change what belongs to anyone in their team, and contacts and companies with no owner. Admins can change everything. Anything else gets `403`.

## Responses

Single records come back under `data`:

```json
{ "data": { "id": 42, "email": "grace@example.com" } }
```

Lists use cursor pagination. Pass `limit` (1 to 100, default 25) and follow `next_cursor`:

```json
{
  "data": [{ "id": 42 }],
  "path": "http://localhost:8000/api/v1/contacts",
  "per_page": 25,
  "next_cursor": "eyJpZCI6NDJ9",
  "next_page_url": "http://localhost:8000/api/v1/contacts?cursor=eyJpZCI6NDJ9",
  "prev_cursor": null,
  "prev_page_url": null
}
```

Lists are ordered by `id`, oldest first, except notes, which are newest first. Use `updated_since` on contacts, companies and tasks to sync changes.

Creating returns `201`, deleting returns `204` with no body, and a missing record returns `404`. Validation errors return `422`:

```json
{
  "message": "The email field is required.",
  "errors": { "email": ["The email field is required."] }
}
```

Each user gets 120 requests a minute across their tokens. Responses carry `X-RateLimit-Limit` and `X-RateLimit-Remaining`, and a request over the limit gets `429` with `Retry-After`.

## Updates

`PATCH` and `PUT` change only the fields you send. Send `null` to clear a field.

`custom_fields` is an object keyed by each field's `key` from `GET /custom-fields`. Sent keys are merged into the stored values, and `null` removes a key. Unknown keys and values of the wrong type return `422`.

## Endpoints

| Method | Path | Scope |
| --- | --- | --- |
| `GET` | `/me` | |
| `GET` | `/users`, `/users/{user}` | |
| `GET` | `/tags` | |
| `GET` | `/custom-fields` | |
| `GET` | `/contacts`, `/contacts/{contact}` | `contacts:read` |
| `POST` | `/contacts` | `contacts:write` |
| `PATCH` | `/contacts/{contact}` | `contacts:write` |
| `DELETE` | `/contacts/{contact}` | `contacts:write` |
| `GET` | `/contacts/{contact}/notes` | `contacts:read` |
| `POST` | `/contacts/{contact}/notes` | `notes:write` |
| `GET` | `/notes/{note}` | `contacts:read` |
| `PATCH`, `DELETE` | `/notes/{note}` | `notes:write` |
| `GET` | `/companies`, `/companies/{company}` | `companies:read` |
| `POST`, `PATCH`, `DELETE` | `/companies`, `/companies/{company}` | `companies:write` |
| `GET` | `/tasks`, `/tasks/{task}` | `tasks:read` |
| `POST`, `PATCH`, `DELETE` | `/tasks`, `/tasks/{task}` | `tasks:write` |
| `GET` | `/lists`, `/lists/{list}` | `lists:read` |
| `GET` | `/lists/{list}/contacts` | `lists:read` and `contacts:read` |
| `GET` | `/broadcasts`, `/broadcasts/{broadcast}` | `broadcasts:read` |
| `GET` | `/sequences`, `/sequences/{sequence}` | `sequences:read` |
| `GET` | `/sequences/{sequence}/enrollments` | `sequences:read` |
| `GET` | `/reports/email`, `/reports/audience`, `/reports/reps`, `/reports/funnel` | `reports:read` |

### Contacts

Filters: `email`, `owner_id`, `company_id`, `lifecycle_stage`, `tag`, `updated_since`.

Fields: `email` (required, unique), `name`, `job_title`, `company_id`, `reports_to_id`, `owner_id`, `lifecycle_stage`, `source`, `tags` and `custom_fields`.

- Email is unique regardless of case.
- A new contact belongs to the token's user unless the request sends `owner_id`. Send `null` to leave it unowned.
- `lifecycle_stage` is one of `subscriber` (the default), `lead`, `mql`, `sql`, `opportunity`, `customer`, `evangelist` or `other`. Every change is stored with its time and user.
- `tags` is a list of names. It replaces the contact's tags, and names that don't exist yet are created. Names match regardless of case.
- `reports_to_id` must be another contact at the same company. Moving a contact to another company clears its own link and unlinks the contacts that reported to it.

### Companies

Filters: `domain`, `owner_id`, `updated_since`.

Fields: `name` (required), `domain` (unique, stored in lowercase), `owner_id` and `custom_fields`. New companies belong to the token's user unless you send `owner_id`.

### Notes

Field: `body` (required). The author is the token's user.

### Tasks

Filters: `assignee_id`, `contact_id`, `status` (`open` or `completed`), `updated_since`.

Fields: `title` (required), `type` (`call`, `email` or `todo`, default `todo`), `assignee_id` (defaults to the token's user), `contact_id`, `note`, `due_at` and `completed_at`. Set `completed_at` to complete a task and `null` to reopen it.

### Lists and segments

Filter: `kind` (`static` or `segment`). A segment is a list with `rules`. Its contacts are as of its last hourly update, in `computed_at`.

### Broadcasts

Filters: `status` (`draft`, `scheduled`, `sending` or `sent`) and `list_id`. `opened_count` and `open_rate` include opens by mail apps that load images by themselves. The email report counts those apart.

### Sequences

Filters: `status` (`active`, `paused` or `draft`) and `owner_id`. Showing one sequence includes its `steps`. Enrollments filter by `status` and `contact_id`.

### Reports

Each report takes `range`: `30d` (the default), `90d` or `12m`. The email report also takes `source`: `all` (the default), `broadcasts` or `drips`. Days start at midnight in the install's timezone.

### Users

Filters: `role` (`admin`, `manager`, `marketing` or `member`) and `status` (`active` or `deactivated`).
