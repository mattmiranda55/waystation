# Reports

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.
Authenticate with an `Authorization: Bearer <token>` header. Token format: wsk_ lead source key.

## Get audience report

`GET /api/v1/reports/audience`

Contact totals and how each list and segment grew.

Requires the `reports:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `range` | string, one of `30d`, `90d`, `12m` | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([AudienceAnalytics](schemas.md#audienceanalytics)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Get email report

`GET /api/v1/reports/email`

Totals, a series over time and each broadcast's results. Source is broadcasts, drips or all.

Requires the `reports:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `range` | string, one of `30d`, `90d`, `12m` | No |  |
| `source` | string, one of `all`, `broadcasts`, `drips` | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([EmailAnalytics](schemas.md#emailanalytics)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Get funnel report

`GET /api/v1/reports/funnel`

How contacts moved through the lifecycle stages.

Requires the `reports:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `range` | string, one of `30d`, `90d`, `12m` | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([FunnelAnalytics](schemas.md#funnelanalytics)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |

## Get rep report

`GET /api/v1/reports/reps`

Sequence emails, replies, tasks and leads worked for each rep.

Requires the `reports:read` scope.

### Query parameters

| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `range` | string, one of `30d`, `90d`, `12m` | No |  |

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 200 | Object with `data` ([RepAnalytics](schemas.md#repanalytics)) | OK |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 403 | [Error](schemas.md#error) | The request isn't allowed to do this. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
