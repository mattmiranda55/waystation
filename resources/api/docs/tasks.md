# Tasks

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.

## List tasks

`GET /api/v1/tasks`

Requires the `tasks:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `assignee_id` | integer (int64) | No |  |
| `contact_id` | integer (int64) | No |  |
| `status` | string, one of `open`, `completed` | No |  |
| `updated_since` | string (date-time) | No |  |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [TaskCursorPage](schemas.md#taskcursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Create task

`POST /api/v1/tasks`

Requires the `tasks:write` scope.

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `assignee_id` | integer (int64) | No | Must exist in users.id. |
| `contact_id` | integer (int64) or null | No | Must exist in contacts.id. |
| `type` | string, one of `call`, `email`, `todo` | No |  |
| `title` | string | Yes | At most 255 characters. |
| `note` | string or null | No | At most 65535 characters. |
| `due_at` | string (date-time) or null | No |  |
| `completed_at` | string (date-time) or null | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 201 | Object with `data` ([Task](schemas.md#task)) | Created |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Show task

`GET /api/v1/tasks/{task}`

Requires the `tasks:read` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `task` | integer (int64) | Yes | The task's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Task](schemas.md#task)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update task

`PUT /api/v1/tasks/{task}`

Requires the `tasks:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `task` | integer (int64) | Yes | The task's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `assignee_id` | integer (int64) | No | Must exist in users.id. |
| `contact_id` | integer (int64) or null | No | Must exist in contacts.id. |
| `type` | string, one of `call`, `email`, `todo` | No |  |
| `title` | string | No | At most 255 characters. |
| `note` | string or null | No | At most 65535 characters. |
| `due_at` | string (date-time) or null | No |  |
| `completed_at` | string (date-time) or null | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Task](schemas.md#task)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update task

`PATCH /api/v1/tasks/{task}`

Requires the `tasks:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `task` | integer (int64) | Yes | The task's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `assignee_id` | integer (int64) | No | Must exist in users.id. |
| `contact_id` | integer (int64) or null | No | Must exist in contacts.id. |
| `type` | string, one of `call`, `email`, `todo` | No |  |
| `title` | string | No | At most 255 characters. |
| `note` | string or null | No | At most 65535 characters. |
| `due_at` | string (date-time) or null | No |  |
| `completed_at` | string (date-time) or null | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Task](schemas.md#task)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Delete task

`DELETE /api/v1/tasks/{task}`

Requires the `tasks:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `task` | integer (int64) | Yes | The task's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 204 | None | No Content |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
