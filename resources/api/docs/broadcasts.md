# Broadcasts

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.
Authenticate with an `Authorization: Bearer <token>` header. Token format: wsk_ lead source key.

## List broadcasts

`GET /api/v1/broadcasts`

Requires the `broadcasts:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `status` | string, one of `draft`, `scheduled`, `sending`, `sent` | No |  |
| `list_id` | integer (int64) | No |  |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [BroadcastCursorPage](schemas.md#broadcastcursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Show broadcast

`GET /api/v1/broadcasts/{broadcast}`

Requires the `broadcasts:read` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `broadcast` | integer (int64) | Yes | The broadcast's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Broadcast](schemas.md#broadcast)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
