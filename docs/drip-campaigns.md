# Drip campaign architecture

Design for the [implementation roadmap](roadmap.md). Drip campaigns are built: start types, enrollment, sending, tracking, pause, lock, archive, removing a contact, conditional emails, the visual editor, the contact path preview and stored delivery bodies.

## Product boundary

| Feature | Who receives the email | Clock | Delivery |
| --- | --- | --- | --- |
| Broadcasts | Everyone in one list or segment | One send time | Amazon SES |
| Drip campaigns | Every member of one static list | Each contact's join time or a date field | Amazon SES |
| Sequences | Contacts the sequence's author enrolls | Rep's business hours and tasks | Microsoft 365 |

A drip campaign uses one static list. A list can feed any number of drip campaigns. A contact can be in several drip campaigns at once, and drip campaigns don't count toward the one active sequence per contact. Drip campaigns don't need a Microsoft mailbox.

## Start types

| Type | When emails send |
| --- | --- |
| After joining | Each email has a delay, counted from when the contact joined the list |
| On a date | Once, from a date in a contact date field |
| Every year | Every year, from the month and day in a contact date field |

When a drip campaign starts, every current member of its list is added, and so is everyone who joins later. For members already on the list, an after-joining clock starts when the drip campaign starts.

A date-based drip campaign can hold several emails, each sent a number of hours, days or weeks before, on or after the date, at the drip campaign's send time in the install timezone. A Feb 29 date sends on Feb 28 in other years. A contact with no date stays enrolled and gets nothing until the field has a value.

A contact who leaves the list ends their enrollment. Rejoining doesn't restart it.

## Example

The **Funded customers** list holds everyone who has funded an application. A custom date field, **Funded date**, holds their most recent funding.

```mermaid
flowchart TD
    A[Joins Funded customers] --> B[Wait 1 day]
    B --> C[Send welcome email]
    C --> D[Wait 30 days]
    D --> E{Funded date more than 3 years ago?}
    E -->|Yes| F[Send the long-time customer email]
    E -->|No or empty| G[Send the standard check-in email]
```

The condition is checked when the email sends. If someone's funded date changes during the 30-day wait, the new date decides which email they get. A contact with no funded date gets the default email.

## Emails and conditions

- An email can have a condition with two variants: the email sent when the condition matches, and the default email. A variant is either a whole different email or one template whose `{{#matches}}` and `{{#default}}` blocks show only to contacts on that side. Broadcasts and test sends show the default blocks.
- Conditions use the contact's fields: built-in fields, custom fields and tags. They support relative dates such as "more than 3 years ago", number comparisons, dropdown values and tags, grouped with AND and OR. Company fields are not available.
- Use the same condition rules as segment filters where the meanings agree. Distinguish an empty field from a deleted field. An empty value never matches, so the contact gets the default, even for "is none of", "not within the last" and "no". A condition on a deleted field skips the email and records why.
- Each delivery records which variant it used and the subject it sent. Reports show results per variant and for the email as a whole.

## Editing and locking

- Edits to emails, delays and conditions apply to contacts already partway through the drip campaign.
- Locking a drip campaign freezes it. Nothing in it can be edited. Anyone who can edit it can unlock it.
- The drip campaign editor has Canvas, List and Settings tabs. Canvas is the visual editor: a flow you can pan and zoom, built from the email order, where a conditional email splits into Matches and Default lanes and a + on any connector adds an email there. List is the Sendy-style list of emails. Both edit the same drip campaign, and the editor remembers the last tab. The list view shows a conditional email's condition with its Matches and Default variants indented underneath.

## Execution

Use Waystation's existing scheduler and queue workers. Keep enrollment progress in the application so the editor, activity timeline and recovery screen share one account of pending work.

1. Enroll from list membership. Starting a drip campaign enrolls current members in chunks. Adding a contact to a list enrolls them in that list's running drip campaigns in the same transaction, through the shared membership operations in [lists.go](../actions/lists.go). Imports and API writes use the same operations.
2. A date-based drip campaign stores each enrollment's next due time. An hourly sweep recomputes them so changed dates are picked up.
3. Permit at most one open enrollment per contact and drip campaign.
4. A minute sweep in [schedule.go](../commands/schedule.go) claims due work with expiring leases. Queue IDs and the expected enrollment revision through [jobs.go](../jobs/jobs.go). A worker must claim that revision, confirm the current email and recheck pause and exit state. Stale jobs do nothing. A lease never replaces the intended send time.
5. Store due instants in UTC and show them in the install timezone. A periodic sweep recovers missed wakeups.
6. Persist pending dispatches with the change that creates them. Laravel for Go v0.2.0 pushes queued jobs after commit. A failed push can leave committed work behind. Retry pending dispatches and reclaim abandoned work without repeating completed sends. Process bulk changes in chunks.

### Lifecycle

| Action | Proposed behavior |
| --- | --- |
| Start | Enroll current list members and begin accepting new ones. |
| Pause | Stop new sends. Hold remaining waits. Show already submitted email separately. |
| Resume | Restore remaining waits, then check eligibility before continuing. |
| Lock | Freeze emails, delays and conditions. |
| Remove a contact | From the contact's page. End their enrollment and invalidate outstanding work. Rejoining doesn't restart it. |
| Archive | Stop new enrollments. Require a choice to let current contacts finish or end their enrollments. A paused drip campaign's waits carry on from where they stopped. An archived drip campaign can't be edited, locked or restarted. Keep history. |
| Block | Record the reason and allow a reviewed retry or removal. A deleted contact ends the enrollment. |

## Delivery

Extract the shared marketing delivery path from [broadcast sending](../actions/broadcast_sending.go). Keep broadcast audience selection separate. Each delivery belongs to a broadcast recipient or a drip enrollment's email. Use the same tracking and preference links as broadcasts. Associate events, including provider feedback, with the drip email and variant that sent them.

- Immediately before sending, check the actual recipient address against suppression and the chosen subscription type. Distinguish subscribed, unsubscribed and unspecified. An installation policy determines whether unspecified is eligible.
- Require a verified sender, working unsubscribe destination and valid content. Share rate limiting, tracking, unsubscribe handling and bounce processing with broadcasts. Bind preference links to the address that received the message. Recheck after a retry or long wait.
- Record a skipped delivery and the reason. Never retry a policy exclusion as a transport error.
- Store the HTML and text each delivery was sent with, after sections are chosen and before merge tags are filled in. Deliveries with the same content share one stored body, found by its SHA-256 hash. The web version and the sent email view in the report use the stored body, so later template edits don't change them. The view in the report sends unsubscribe and preference links nowhere.
- Reserve one delivery per enrollment and email before contacting the provider. Keep a stable correlation ID. Retry known transient failures with bounded backoff. If acceptance is uncertain after a timeout or crash, reconcile with delivery events or request operator review before resending.

## Operator experience

Show each drip campaign's list, start type, status, lock state, enrollment counts, current waits and blocked work. Preview a selected contact's path without sending mail, from the report or the editor. The preview lists emails already handled and the ones still to come, with the variant and any skip reason as of the current time, and labels that time because later evaluations may differ. For a contact who isn't enrolled, upcoming emails count from now, as if the drip campaign started or they joined the list now.

From a contact, show their drip campaigns, emails sent so far, next email and when it's due, or the date field they're waiting on. From a list, show the drip campaigns that use it. Respect the viewer's existing access on every linked screen.

For each email show attempts, skips, failures, accepted mail and delivery outcomes, per variant and in total. Count unique opens and clicks once per delivery, preserve machine-open indicators and name each rate's denominator.

## Later

These come with the CRM and segment work:

- Starts from segments, forms, tags, owner changes and other field changes
- CRM actions: list and tag changes, field updates, owner assignment and tasks
