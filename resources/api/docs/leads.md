# Leads

> Reference for the Waystation API, version 1.0.0.

Base URL: `http://localhost:8000` (Local development).
Authenticate with an `Authorization: Bearer <token>` header. Token format: wst_ token.
Authenticate with an `Authorization: Bearer <token>` header. Token format: wsk_ lead source key.

## Creates a lead

`POST /api/v1/leads`

Sign the request with an API lead source's key. Send a JSON object with the lead's email and any other fields:
name or first_name and last_name, company, job_title and contact custom field keys fill in the contact, and every
field shows on the lead. A missing or invalid email returns 422.

Requires authentication.

### Responses

| Status | Body | Description |
| --- | --- | --- |
| 201 | Object with `data` ([InboundLead](schemas.md#inboundlead)) | Created |
| 400 | [Error](schemas.md#error) | Bad Request |
| 401 | [Error](schemas.md#error) | The request has no valid bearer token. |
| 429 | [Error](schemas.md#error) | Too many requests. Wait for the time in the Retry-After header. |
