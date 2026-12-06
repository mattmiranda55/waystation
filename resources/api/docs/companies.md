# Companies

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.

## List companies

`GET /api/v1/companies`

Requires the `companies:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `domain` | string | No |  |
| `owner_id` | integer (int64) | No |  |
| `updated_since` | string (date-time) | No |  |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [CompanyCursorPage](schemas.md#companycursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Create company

`POST /api/v1/companies`

Requires the `companies:write` scope.

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | Yes | At most 255 characters. |
| `domain` | string or null | No | Must be unique in companies.domain. At most 255 characters. Matches `(?i)^([a-z0-9-]+\.)+[a-z]{2,}$`. |
| `owner_id` | integer (int64) or null | No | Must exist in users.id. |
| `custom_fields` | Map of string to Any | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 201 | Object with `data` ([Company](schemas.md#company)) | Created |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Show company

`GET /api/v1/companies/{company}`

Requires the `companies:read` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `company` | integer (int64) | Yes | The company's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Company](schemas.md#company)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update company

`PUT /api/v1/companies/{company}`

Requires the `companies:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `company` | integer (int64) | Yes | The company's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | No | At most 255 characters. |
| `domain` | string or null | No | Must be unique in companies.domain. At most 255 characters. Matches `(?i)^([a-z0-9-]+\.)+[a-z]{2,}$`. |
| `owner_id` | integer (int64) or null | No | Must exist in users.id. |
| `custom_fields` | Map of string to Any | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Company](schemas.md#company)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update company

`PATCH /api/v1/companies/{company}`

Requires the `companies:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `company` | integer (int64) | Yes | The company's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | No | At most 255 characters. |
| `domain` | string or null | No | Must be unique in companies.domain. At most 255 characters. Matches `(?i)^([a-z0-9-]+\.)+[a-z]{2,}$`. |
| `owner_id` | integer (int64) or null | No | Must exist in users.id. |
| `custom_fields` | Map of string to Any | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Company](schemas.md#company)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Delete company

`DELETE /api/v1/companies/{company}`

Requires the `companies:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `company` | integer (int64) | Yes | The company's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 204 | None | No Content |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
