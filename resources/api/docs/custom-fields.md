# Custom Fields

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.
Authenticate with an `Authorization: Bearer <token>` header. Token format: wsk_ lead source key.

## List custom fields

`GET /api/v1/custom-fields`

Requires authentication.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `entity` | string, one of `contact`, `company` | No |  |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [CustomFieldCursorPage](schemas.md#customfieldcursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
