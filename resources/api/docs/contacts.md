# Contacts

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.

## List contacts

`GET /api/v1/contacts`

Requires the `contacts:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `email` | string | No |  |
| `owner_id` | integer (int64) | No |  |
| `company_id` | integer (int64) | No |  |
| `lifecycle_stage` | string, one of `subscriber`, `lead`, `mql`, `sql`, `opportunity`, `customer`, `evangelist`, `other` | No |  |
| `tag` | string | No |  |
| `updated_since` | string (date-time) | No |  |
| `limit` | integer (int64) | No |  |
| `cursor` | string | No | The cursor of the page to read, from next_cursor or prev_cursor. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | [ContactCursorPage](schemas.md#contactcursorpage) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Create contact

`POST /api/v1/contacts`

Requires the `contacts:write` scope.

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `email` | string (email) | Yes | Must be unique in contacts.normalized_email. At most 255 characters. |
| `name` | string or null | No | At most 255 characters. |
| `job_title` | string or null | No | At most 255 characters. |
| `company_id` | integer (int64) or null | No | Must exist in companies.id. |
| `reports_to_id` | integer (int64) or null | No | Must exist in contacts.id. |
| `owner_id` | integer (int64) or null | No | Must exist in users.id. |
| `lifecycle_stage` | string, one of `subscriber`, `lead`, `mql`, `sql`, `opportunity`, `customer`, `evangelist`, `other` | No |  |
| `source` | string or null | No | At most 255 characters. |
| `tags` | Array of string | No | At most 50 items. Each item: At most 100 characters. |
| `custom_fields` | Map of string to Any | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 201 | Object with `data` ([Contact](schemas.md#contact)) | Created |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Show contact

`GET /api/v1/contacts/{contact}`

Requires the `contacts:read` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `contact` | integer (int64) | Yes | The contact's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Contact](schemas.md#contact)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update contact

`PUT /api/v1/contacts/{contact}`

Requires the `contacts:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `contact` | integer (int64) | Yes | The contact's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `email` | string (email) | No | Must be unique in contacts.normalized_email. At most 255 characters. |
| `name` | string or null | No | At most 255 characters. |
| `job_title` | string or null | No | At most 255 characters. |
| `company_id` | integer (int64) or null | No | Must exist in companies.id. |
| `reports_to_id` | integer (int64) or null | No | Must exist in contacts.id. |
| `owner_id` | integer (int64) or null | No | Must exist in users.id. |
| `lifecycle_stage` | string, one of `subscriber`, `lead`, `mql`, `sql`, `opportunity`, `customer`, `evangelist`, `other` | No |  |
| `source` | string or null | No | At most 255 characters. |
| `tags` | Array of string | No | At most 50 items. Each item: At most 100 characters. |
| `custom_fields` | Map of string to Any | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Contact](schemas.md#contact)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Update contact

`PATCH /api/v1/contacts/{contact}`

Requires the `contacts:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `contact` | integer (int64) | Yes | The contact's ID. |

### Request body

Send `application/json` with these fields.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `email` | string (email) | No | Must be unique in contacts.normalized_email. At most 255 characters. |
| `name` | string or null | No | At most 255 characters. |
| `job_title` | string or null | No | At most 255 characters. |
| `company_id` | integer (int64) or null | No | Must exist in companies.id. |
| `reports_to_id` | integer (int64) or null | No | Must exist in contacts.id. |
| `owner_id` | integer (int64) or null | No | Must exist in users.id. |
| `lifecycle_stage` | string, one of `subscriber`, `lead`, `mql`, `sql`, `opportunity`, `customer`, `evangelist`, `other` | No |  |
| `source` | string or null | No | At most 255 characters. |
| `tags` | Array of string | No | At most 50 items. Each item: At most 100 characters. |
| `custom_fields` | Map of string to Any | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([Contact](schemas.md#contact)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 422 | [ValidationError](schemas.md#validationerror) | The input failed validation. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Delete contact

`DELETE /api/v1/contacts/{contact}`

Requires the `contacts:write` scope.

### Path parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `contact` | integer (int64) | Yes | The contact's ID. |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 204 | None | No Content |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 404 | [Error](schemas.md#error) | A record in the path doesn't exist. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
