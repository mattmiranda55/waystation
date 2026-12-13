# Schemas

> The objects that requests and responses in the Waystation API use.

## APIToken

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `user_id` | integer (int64) | Yes |  |
| `kind` | string, one of `personal`, `oauth` | Yes |  |
| `name` | string | Yes |  |
| `scopes` | Array of string or null | Yes |  |
| `expires_at` | string (date-time) or null | Yes |  |
| `last_used_at` | string (date-time) or null | Yes |  |
| `revoked_at` | string (date-time) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `user` | [User](#user) or null | No |  |

## Company

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `domain` | string or null | Yes |  |
| `owner_id` | integer (int64) or null | Yes |  |
| `custom_fields` | Map of string to Any | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `owner` | [User](#user) or null | No |  |

## CompanyCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Company](#company) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## Contact

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `email` | string | Yes |  |
| `name` | string or null | Yes |  |
| `job_title` | string or null | Yes |  |
| `company_id` | integer (int64) or null | Yes |  |
| `reports_to_id` | integer (int64) or null | Yes |  |
| `owner_id` | integer (int64) or null | Yes |  |
| `lifecycle_stage` | string, one of `subscriber`, `lead`, `mql`, `sql`, `opportunity`, `customer`, `evangelist`, `other` | Yes |  |
| `source` | string or null | Yes |  |
| `custom_fields` | Map of string to Any | Yes |  |
| `last_activity` | string or null | Yes |  |
| `last_activity_at` | string (date-time) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `company` | [Company](#company) or null | No |  |
| `owner` | [User](#user) or null | No |  |
| `tags` | Array of [Tag](#tag) | Yes |  |
| `notes` | Array of [Note](#note) | No |  |

## ContactCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Contact](#contact) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## CustomField

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `entity` | string, one of `contact`, `company` | Yes |  |
| `key` | string | Yes |  |
| `label` | string | Yes |  |
| `type` | string, one of `text`, `number`, `date`, `dropdown`, `boolean` | Yes |  |
| `options` | Array of string or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |

## CustomFieldCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [CustomField](#customfield) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## Error

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `message` | string | Yes |  |

## InboundLead

InboundLead is one submission from a lead source, waiting in the lead inbox until someone qualifies or rejects it.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `contact_id` | integer (int64) | Yes |  |
| `lead_source_id` | integer (int64) | Yes |  |
| `status` | string, one of `new`, `qualified`, `rejected` | Yes |  |
| `existing` | boolean | Yes |  |
| `routing` | string, one of `rule`, `fallback`, `existing_owner`, `reassigned` | Yes | LeadRouting says how the lead's owner was chosen. |
| `routing_rule_id` | integer (int64) or null | Yes |  |
| `routing_label` | string or null | Yes | RoutingLabel keeps the rule's name, or who reassigned the lead, after the rule or user is gone. |
| `fields` | Array of [LeadField](#leadfield) | Yes |  |
| `rejection_reason` | string or null | Yes |  |
| `rejection_note` | string or null | Yes |  |
| `received_at` | string (date-time) | Yes |  |
| `page_url` | string or null | Yes |  |
| `referrer` | string or null | Yes |  |
| `ip_address` | string or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `contact` | [Contact](#contact) or null | No |  |
| `lead_source` | [LeadSource](#leadsource) or null | No |  |

## LeadField

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `key` | string | Yes |  |
| `label` | string | Yes |  |
| `value` | string | Yes |  |

## LeadSource

LeadSource is a form or another system that sends inbound leads. API sources sign in with their own key.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `kind` | string, one of `form`, `api` | Yes |  |
| `key_hint` | string or null | Yes |  |
| `created_by_id` | integer (int64) or null | Yes |  |
| `last_received_at` | string (date-time) or null | Yes |  |
| `deleted_at` | string (date-time) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `created_by` | [User](#user) or null | No |  |

## Me

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `email` | string | Yes |  |
| `email_verified_at` | string (date-time) or null | Yes |  |
| `role` | string, one of `admin`, `manager`, `member`, `marketing` | Yes |  |
| `status` | string, one of `active`, `invited`, `deactivated` | Yes |  |
| `timezone` | string | Yes |  |
| `manager_id` | integer (int64) or null | Yes |  |
| `team` | string or null | Yes |  |
| `last_active_at` | string (date-time) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `token` | [APIToken](#apitoken) | Yes |  |

## Note

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `contact_id` | integer (int64) | Yes |  |
| `user_id` | integer (int64) or null | Yes |  |
| `body` | string | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `contact` | [Contact](#contact) or null | No |  |
| `user` | [User](#user) or null | No |  |

## NoteCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Note](#note) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## Tag

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |

## TagCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Tag](#tag) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## Task

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `assignee_id` | integer (int64) | Yes |  |
| `contact_id` | integer (int64) or null | Yes |  |
| `type` | string, one of `call`, `email`, `todo` | Yes |  |
| `title` | string | Yes |  |
| `note` | string or null | Yes |  |
| `due_at` | string (date-time) or null | Yes |  |
| `completed_at` | string (date-time) or null | Yes |  |
| `enrollment_id` | integer (int64) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `assignee` | [User](#user) or null | No |  |
| `contact` | [Contact](#contact) or null | No |  |

## TaskCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Task](#task) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## User

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `email` | string | Yes |  |
| `email_verified_at` | string (date-time) or null | Yes |  |
| `role` | string, one of `admin`, `manager`, `member`, `marketing` | Yes |  |
| `status` | string, one of `active`, `invited`, `deactivated` | Yes |  |
| `timezone` | string | Yes |  |
| `manager_id` | integer (int64) or null | Yes |  |
| `team` | string or null | Yes |  |
| `last_active_at` | string (date-time) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |

## UserCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [User](#user) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## ValidationError

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `message` | string | Yes |  |
| `errors` | Map of string to Array of string | Yes | The messages for each invalid field, keyed by its path, such as address.city or tags.0. |
