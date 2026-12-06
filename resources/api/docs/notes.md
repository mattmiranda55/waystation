# Notes

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.

## List contact notes

`GET /api/v1/contacts/{contact}/notes`

Requires the `contacts:read` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `contact` | integer (int64) | Yes | The contact's ID. |

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [NoteCursorPage](schemas.md#notecursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Create contact note

`POST /api/v1/contacts/{contact}/notes`

Requires the `notes:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `contact` | integer (int64) | Yes | The contact's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `body` | string | Yes | At most 65535 characters. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 201 | Object with `data` ([Note](schemas.md#note)) | Created |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Show note

`GET /api/v1/notes/{note}`

Requires the `contacts:read` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `note` | integer (int64) | Yes | The note's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Note](schemas.md#note)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update note

`PUT /api/v1/notes/{note}`

Requires the `notes:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `note` | integer (int64) | Yes | The note's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `body` | string | No | At most 65535 characters. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Note](schemas.md#note)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update note

`PATCH /api/v1/notes/{note}`

Requires the `notes:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `note` | integer (int64) | Yes | The note's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `body` | string | No | At most 65535 characters. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Note](schemas.md#note)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Delete note

`DELETE /api/v1/notes/{note}`

Requires the `notes:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `note` | integer (int64) | Yes | The note's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 204 | None | No Content |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
