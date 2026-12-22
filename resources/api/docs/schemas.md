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

## AudienceAnalytics

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `totals` | [AudienceTotals](#audiencetotals) | Yes |  |
| `contacts` | Array of [ContactPoint](#contactpoint) | Yes |  |
| `list_growth` | [ListGrowth](#listgrowth) | Yes |  |
| `lists` | Array of [ListChange](#listchange) | Yes |  |

## AudienceTotals

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `contacts` | integer (int64) | Yes |  |
| `added` | integer (int64) | Yes |  |
| `removed` | integer (int64) | Yes |  |
| `joined` | integer (int64) | Yes |  |
| `left` | integer (int64) | Yes |  |

## Broadcast

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `status` | string, one of `draft`, `scheduled`, `sending`, `sent` | Yes |  |
| `from_name` | string | Yes |  |
| `from_local` | string | Yes |  |
| `from_domain` | string | Yes |  |
| `reply_to` | string or null | Yes |  |
| `subject` | string | Yes |  |
| `preheader` | string | Yes |  |
| `list_id` | integer (int64) or null | Yes |  |
| `subscription_type_id` | integer (int64) or null | Yes |  |
| `template_id` | integer (int64) or null | Yes |  |
| `track_opens` | boolean | Yes |  |
| `track_clicks` | boolean | Yes |  |
| `skipped_count` | integer (int64) | Yes |  |
| `scheduled_at` | string (date-time) or null | Yes |  |
| `started_at` | string (date-time) or null | Yes |  |
| `finished_at` | string (date-time) or null | Yes |  |
| `last_test_sent_at` | string (date-time) or null | Yes |  |
| `sent_by_id` | integer (int64) or null | Yes |  |
| `updated_by_id` | integer (int64) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `recipients_count` | integer (int64) | Yes |  |
| `opened_count` | integer (int64) | Yes |  |
| `clicked_count` | integer (int64) | Yes |  |
| `open_rate` | number (double) or null | Yes |  |
| `click_rate` | number (double) or null | Yes |  |
| `list` | [List](#list) or null | No |  |
| `subscription_type` | [SubscriptionType](#subscriptiontype) or null | No |  |
| `template` | [Template](#template) or null | No |  |
| `sent_by` | [User](#user) or null | No |  |
| `updated_by` | [User](#user) or null | No |  |

## BroadcastCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Broadcast](#broadcast) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## BroadcastPerformance

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `status` | string, one of `draft`, `scheduled`, `sending`, `sent` | Yes |  |
| `sent_at` | string (date-time) or null | Yes |  |
| `sent` | integer (int64) | Yes |  |
| `open_rate` | number (double) | Yes |  |
| `click_rate` | number (double) | Yes |  |
| `bounces` | integer (int64) | Yes |  |
| `unsubscribes` | integer (int64) | Yes |  |

## ChartCategory

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `key` | string | Yes |  |
| `label` | string | Yes |  |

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

## Condition

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `field` | string | Yes |  |
| `operator` | string | Yes |  |
| `value` | Any | Yes |  |

## ConditionGroup

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `match` | string, one of `all`, `any` | Yes |  |
| `conditions` | Array of [Condition](#condition) | Yes |  |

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
| `hidden_at` | string (date-time) or null | Yes | HiddenAt is when the contact's lead was rejected. Hidden contacts stay out of contact lists, segments and sends. |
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

## ContactPoint

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `label` | string | Yes |  |
| `contacts` | integer (int64) | Yes |  |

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

## EmailAnalytics

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `totals` | [EmailTotals](#emailtotals) | Yes |  |
| `daily` | Array of [EmailPoint](#emailpoint) | Yes |  |
| `broadcasts` | Array of [BroadcastPerformance](#broadcastperformance) | Yes |  |

## EmailPoint

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `label` | string | Yes |  |
| `sent` | integer (int64) | Yes |  |
| `opens` | integer (int64) | Yes |  |
| `opens_human` | integer (int64) | Yes |  |
| `clicks` | integer (int64) | Yes |  |
| `bounces` | integer (int64) | Yes |  |
| `unsubscribes` | integer (int64) | Yes |  |
| `complaints` | integer (int64) | Yes |  |

## EmailTotals

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `sent` | integer (int64) | Yes |  |
| `delivered` | integer (int64) | Yes |  |
| `unique_opens` | integer (int64) | Yes |  |
| `unique_opens_human` | integer (int64) | Yes |  |
| `unique_clicks` | integer (int64) | Yes |  |
| `bounces` | integer (int64) | Yes |  |
| `unsubscribes` | integer (int64) | Yes |  |
| `complaints` | integer (int64) | Yes |  |

## Enrollment

Enrollment is one contact's way through a sequence. NextPosition is the position of the next step to run.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `sequence_id` | integer (int64) | Yes |  |
| `contact_id` | integer (int64) | Yes |  |
| `enrolled_by_id` | integer (int64) or null | Yes |  |
| `status` | string, one of `active`, `paused`, `replied`, `finished`, `bounced`, `unsubscribed`, `unenrolled` | Yes |  |
| `next_position` | integer (int64) | Yes |  |
| `steps_done` | integer (int64) | Yes |  |
| `next_step_at` | string (date-time) or null | Yes |  |
| `note` | string or null | Yes |  |
| `replied_at` | string (date-time) or null | Yes |  |
| `finished_at` | string (date-time) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `sequence` | [Sequence](#sequence) or null | No |  |
| `contact` | [Contact](#contact) or null | No |  |

## EnrollmentCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Enrollment](#enrollment) | Yes |  |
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

## FunnelAnalytics

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `stages` | Array of [StageReport](#stagereport) | Yes |  |
| `lead_to_customer_days` | integer (int64) or null | Yes |  |
| `new_leads` | integer (int64) | Yes |  |
| `leads_won_over` | integer (int64) | Yes |  |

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

## List

List is a static list people add contacts to, or a segment whose members come from its rules.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `kind` | string, one of `static`, `segment` | Yes |  |
| `description` | string or null | Yes |  |
| `owner_id` | integer (int64) | Yes |  |
| `rules` | [SegmentRules](#segmentrules) or null | Yes |  |
| `computed_at` | string (date-time) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `owner` | [User](#user) or null | No |  |
| `members_count` | integer (int64) or null | No |  |

## ListChange

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `kind` | string, one of `static`, `segment` | Yes |  |
| `name` | string | Yes |  |
| `start` | integer (int64) | Yes |  |
| `end` | integer (int64) | Yes |  |
| `joined` | integer (int64) | Yes |  |
| `left` | integer (int64) | Yes |  |

## ListCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [List](#list) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## ListGrowth

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `categories` | Array of [ChartCategory](#chartcategory) | Yes |  |
| `rows` | Array of Map of string to Any | Yes |  |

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

## RepActivity

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `team_id` | integer (int64) | Yes |  |
| `emails_sent` | integer (int64) | Yes |  |
| `replies` | integer (int64) | Yes |  |
| `tasks_completed` | integer (int64) | Yes |  |
| `leads_worked` | integer (int64) | Yes |  |

## RepAnalytics

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `teams` | Array of [Team](#team) | Yes |  |
| `reps` | Array of [RepActivity](#repactivity) | Yes |  |

## SegmentRules

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `match` | string, one of `all`, `any` | Yes |  |
| `groups` | Array of [ConditionGroup](#conditiongroup) | Yes |  |

## Sequence

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `status` | string, one of `draft`, `active`, `paused` | Yes |  |
| `owner_id` | integer (int64) | Yes |  |
| `stop_on_reply` | boolean | Yes |  |
| `unenroll_company_on_reply` | boolean | Yes |  |
| `include_unsubscribe_link` | boolean | Yes |  |
| `track_opens` | boolean | Yes |  |
| `track_clicks` | boolean | Yes |  |
| `enrolled_count` | integer (int64) | Yes |  |
| `active_count` | integer (int64) | Yes |  |
| `replied_count` | integer (int64) | Yes |  |
| `bounced_count` | integer (int64) | Yes |  |
| `finished_count` | integer (int64) | Yes |  |
| `emailed_count` | integer (int64) | Yes |  |
| `reply_rate` | number (double) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `owner` | [User](#user) or null | No |  |
| `steps` | Array of [SequenceStep](#sequencestep) | No |  |

## SequenceCursorPage

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `data` | Array of [Sequence](#sequence) | Yes |  |
| `path` | string | Yes |  |
| `per_page` | integer | Yes |  |
| `next_cursor` | string or null | Yes |  |
| `next_page_url` | string or null | Yes |  |
| `prev_cursor` | string or null | Yes |  |
| `prev_page_url` | string or null | Yes |  |

## SequenceStep

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `sequence_id` | integer (int64) | Yes |  |
| `position` | integer (int64) | Yes |  |
| `type` | string, one of `email`, `wait`, `task` | Yes |  |
| `subject` | string | Yes |  |
| `body` | string or null | Yes |  |
| `same_thread` | boolean | Yes |  |
| `days` | integer (int64) | Yes |  |
| `task_type` | string, one of `call`, `email`, `todo` | Yes |  |
| `title` | string | Yes |  |
| `note` | string or null | Yes |  |
| `fillable` | boolean | Yes | Fillable email steps can be swapped or removed for one contact. Both kinds may send a bank template's TemplateVersion instead of their own subject and body. |
| `sales_template_id` | integer (int64) or null | Yes |  |
| `template_version` | integer (int64) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |

## StageReport

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `stage` | string, one of `subscriber`, `lead`, `mql`, `sql`, `opportunity`, `customer`, `evangelist`, `other` | Yes |  |
| `entered` | integer (int64) | Yes |  |
| `converted` | integer (int64) or null | Yes |  |
| `median_days` | integer (int64) or null | Yes |  |

## SubscriptionType

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `description` | string or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |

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

## Team

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `manager` | [TeamManager](#teammanager) or null | Yes |  |

## TeamManager

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |

## Template

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer (int64) | Yes |  |
| `name` | string | Yes |  |
| `subject` | string | Yes |  |
| `html` | string | Yes |  |
| `text` | string | Yes |  |
| `updated_by_id` | integer (int64) or null | Yes |  |
| `created_at` | string (date-time) | Yes |  |
| `updated_at` | string (date-time) | Yes |  |
| `updated_by` | [User](#user) or null | No |  |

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
