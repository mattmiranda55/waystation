# Lists

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.
Authenticate with an `Authorization: Bearer <token>` header. Token format: wsk_ lead source key.

## List lists

`GET /api/v1/lists`

Static lists and segments, or one kind of them. A segment's rules say which contacts it matches.

Requires the `lists:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `kind` | string, one of `static`, `segment` | No |  |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [ListCursorPage](schemas.md#listcursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Show list

`GET /api/v1/lists/{list}`

Requires the `lists:read` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `list` | integer (int64) | Yes | The list's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([List](schemas.md#list)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
