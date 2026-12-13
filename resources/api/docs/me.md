# Me

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.
Authenticate with an `Authorization: Bearer <token>` header. Token format: wsk_ lead source key.

## Show me

`GET /api/v1/me`

Requires authentication.

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Me](schemas.md#me)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
