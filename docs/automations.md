# Marketing automation architecture

Design for the [implementation roadmap](roadmap.md). Automations are planned. The examples below describe the intended behavior. The internal contracts and defaults are proposals for review before implementation.

## Product boundary

Automations gets its own section. A marketer can start a series when someone joins a list, use their current owner in an email and check other list memberships before deciding what to send next. A rep's mailbox connection is optional.

| Feature | Who receives the email | Clock | Delivery |
| --- | --- | --- | --- |
| Campaigns | One audience per broadcast | One send time | Amazon SES |
| Automations | Each contact who qualifies | Each contact's entry and progress | Amazon SES |
| Sales sequences | Contacts enrolled for a rep | Rep's business hours and tasks | Microsoft 365 |

Keep the sales rule of one active sequence per contact separate from automation enrollment. A contact can be in multiple distinct automations. A change of owner can change personalization without changing the verified marketing sender.

## Example

An editor picks the **Free trial** list by name. Its link opens the list and its usage panel links back to this automation. The editor chooses **Product updates** as the subscription type.

```mermaid
flowchart TD
    A[Joins Free trial] --> B[Send welcome email]
    B --> C[Wait three days]
    C --> D{In Customers or Partners?}
    D -->|Yes| E[Finish]
    D -->|No| F{Has an active owner?}
    F -->|Yes| G[Send guide with owner details]
    F -->|No| H[Send general guide]
    G --> E
    H --> E
```

If Mia joins on Monday and becomes a customer on Tuesday, Thursday's branch sees her new membership. If another contact starts on Wednesday, their wait starts on Wednesday. A reassignment during the wait changes which owner appears in the guide. The timeline shows the actual branch taken and the reason.

## Definition and publication

- **Automation** holds the name, owner, lifecycle and pointer to the current published version. Editing creates a draft alongside the live version.
- **Version** contains a directed graph with stable node IDs, an entry rule, exit rules, re-entry policy and delivery settings. Freeze the graph and email content on publication. Keep links to source templates for editing and usage reporting. A template edit requires an explicit refresh and a new publication.
- **References** connect each version and node to its CRM resources by stable ID. Resolve display names at read time. Show draft, live and older versions with active contacts in usage panels. Prevent removal of a referenced resource while in use. A missing dependency blocks the affected action with a visible reason.
- **Enrollment** pins one contact to one version. Store its entry event, current node, step attempt identity, wake time, state and exit reason. Publication changes future entries only. Moving someone to another version requires an explicit exit and re-enrollment with a reviewed starting point.
- **History** records when each step ran, the rule outcome, resulting action and related delivery or CRM record. Preserve the evaluated facts needed to explain a decision without copying the entire contact.

Use one entry node with one or more alternative triggers. A step has one successor, a branch has labeled yes and no edges, and a terminal node has none. Branches may rejoin. Only one path advances at a time. Reject cycles, unreachable nodes, broken references, invalid delays and incomplete branches before publishing. Reject cycles across actions that start other automations. Support the branch structure in the first editor even if the first sending milestone uses a linear path.

## CRM inputs

| Source | Entry events | Conditions and links |
| --- | --- | --- |
| Static lists and segments | Joined or left | Member of any, all or none of the selected lists. Link each list and show membership history. |
| Forms | Successful submission | Form and submitted values from that event, linked to the lead |
| Contact and company | Tag added or removed, field or stage changed, owner assigned or changed | Current owner, team, company, lifecycle, tags and typed custom fields |
| Email and sales | Manual entry initially | Subscription state, engagement and current sales enrollment |

Use explicitly grouped all/any conditions. Compare typed values through the same rules as segment filters where meanings agree. Distinguish an empty field from a deleted field. An unassigned owner is a valid condition. If a message requires missing owner data, hold it for review and show the reason.

Entry uses the change that happened. Conditions, exit rules and merge fields use current CRM data when the step runs. A segment change takes effect when its membership refresh commits. Show the last refresh time. Do not recalculate every segment for every contact. Keep the original trigger context available separately from current facts.

## Execution

Use Waystation's existing scheduler and queue workers. Keep enrollment progress in the application so the editor, activity timeline and recovery screen share one account of pending work. A second workflow runtime would also need to stay in sync with manual pauses and edits.

1. Record an event with the originating change in one transaction. Capture old and new values, event ID, time, origin and a causal ID. Start with the shared membership operations in [lists.go](../actions/lists.go) and the successful submission path in [leads.go](../actions/leads.go). Include imports, API writes and segment refreshes when mapping producers. Emit changes only when values actually change.
2. A dispatcher reads committed events in bounded batches. Match by trigger kind and resource, then evaluate the entry rule. Resolve the version active at event time. Ignore events before activation. Existing members enter only through an explicit backfill with a count preview. Make import enrollment an explicit choice.
3. Deduplicate by event, automation and contact. Atomically permit at most one open enrollment per contact and automation across versions. Proposed default is one entry ever. Optional repeat entry requires a fresh event after exit. Carry the causal ID through CRM writes to prevent chains from enrolling the same contact in the same automation again.
4. A minute sweep in [schedule.go](../commands/schedule.go) claims due work with expiring leases. Queue IDs and the expected enrollment revision through [jobs.go](../jobs/jobs.go). A worker must claim that revision, confirm the current node and recheck pause and exit state. Stale jobs do nothing. A lease never replaces the intended wake time.
5. Advance one node at a time. Record internal changes, history and the next cursor together. A timed wait starts when reached. Store due instants in UTC and show them in the install timezone. Condition waits wake on relevant changes or a deadline, with an explicit timeout path. A periodic sweep recovers missed wakeups.
6. Persist pending dispatches with the change that creates them. Laravel for Go v0.2.0 pushes queued jobs after commit. A failed push can leave committed work behind. Retry pending dispatches and reclaim abandoned work without repeating completed actions. Process bulk changes in chunks.

### Lifecycle

| Action | Proposed behavior |
| --- | --- |
| Publish | Activate a validated version for future triggers. Show what changes for current contacts. |
| Pause | Stop new entries and new actions. Hold remaining wait durations. Show already submitted email separately. |
| Resume | Restore remaining waits, then evaluate exits and eligibility before continuing. No automatic catch-up for missed entry events. |
| Exit | End the enrollment and invalidate outstanding work. Show whether it finished, met an exit rule or was removed manually. |
| Archive | Stop entry. Require a choice to let existing contacts finish or end their enrollments. Retain history. |
| Block | Record the reason and allow a reviewed retry or exit. A deleted contact ends the run. |

## Delivery and permissions

Extract the shared marketing delivery path from [campaign sending](../actions/campaign_sending.go). Keep broadcast audience selection separate. Each delivery belongs to a campaign recipient or an automation enrollment step. Preserve existing tracking and preference URLs. Associate new events with their originating version and step, including provider feedback, without manufacturing a campaign per contact.

- Immediately before sending, check the actual recipient address against suppression and the chosen subscription type. Distinguish subscribed, unsubscribed and unspecified. An installation policy determines whether unspecified is eligible. A form with an unchecked box never records affirmative consent. Preserve prior choices when no change was requested.
- Require a verified sender, working unsubscribe destination and valid content. Share rate limiting, tracking, unsubscribe handling and bounce processing with campaigns. Bind preference links to the address that received the message. Recheck after a retry or long wait.
- Proposed default for a marketing series is to exit on suppression or loss of eligibility. Record a skipped delivery and the reason. Never retry a policy exclusion as a transport error.
- Reserve one delivery per enrollment and step execution before contacting the provider. Keep a stable correlation ID. Retry known transient failures with bounded backoff. If acceptance is uncertain after a timeout or crash, reconcile with delivery events or request operator review before resending. A local transaction cannot guarantee exactly one external send.
- Offer CRM actions in stages. Reuse existing operations for tags, fields, list changes, owner assignment and tasks. Each action records its origin. Check the publisher's current authority over the affected resource when executing. Block if permission is lost or the publisher is deactivated. Allow an admin to review and transfer responsibility. Marketing permissions alone must never grant unrestricted contact edits.

## Operator experience

Show draft and published versions, enrollment counts and blocked work in Automations. Preview the path for a selected contact without sending mail or changing records. Label the preview with the current time because later evaluations may differ. Before publication show the sender, subscription type, entry scope, exit rules and any backfill count.

From a contact, show the entry source, current wait, next action and timeline with links back to the automation. From lists, segments, templates and forms, show which automations use them and why. Link owner conditions to the corresponding user where permitted. Respect the viewer's existing access on every linked screen.

Report entries, unique contacts, exits by reason and current waits separately. For each email show attempts, skips, failures, accepted mail and delivery outcomes. Count unique opens and clicks once per delivery, preserve machine-open indicators and name each rate's denominator. Keep results filterable by version.
