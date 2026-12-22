# Users

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.
Authenticate with an `Authorization: Bearer <token>` header. Token format: wsk_ lead source key.

## List users

`GET /api/v1/users`

Requires authentication.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `role` | string, one of `admin`, `manager`, `marketing`, `member` | No |  |
| `status` | string, one of `active`, `invited`, `deactivated` | No |  |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [UserCursorPage](schemas.md#usercursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Show user

`GET /api/v1/users/{user}`

Requires authentication.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `user` | integer (int64) | Yes | The user's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([User](schemas.md#user)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
