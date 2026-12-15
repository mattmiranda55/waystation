# Implementation roadmap

Waystation is in development. The [feature list](features.md) defines scope. The [changelog](changelog.md) records what has landed. This document proposes the order of work through the first stable release. The beta names below are planning checkpoints, not published versions or dates.

## Starting point

The app has CRM records, imports, scheduled broadcasts, sales sequences, lead intake, Slack and API integrations. Campaigns select an audience for one send. Only sales sequences currently advance individual contacts through a series. Marketing drips through SES need their own enrollment system. See the [automation architecture](automations.md) for the design.

Keep the existing Go binary and Vue interface. An installation can use the CRM before connecting either email provider. Marketing automation must work without a Microsoft mailbox. No company-specific migration or hosted service is required.

## Beta 1. Trustworthy email and drafts

**Release evaluation pending.** The [unreleased changes](changelog.md#unreleased) include opt-in rules and [recovery for interrupted work](development.md#background-work-and-recovery). Before tagging a beta, exercise the scenarios below with a queue worker and scheduler running.

1. Establish one subscription policy for forms, imports, preference links and marketing sends. Represent unspecified separately from consent. Recheck eligibility at delivery and show why recipients were skipped.
2. Separate campaign audience selection from message delivery. Freeze reviewed content when scheduling, invalidate stale test sends and let cancellation return a campaign to draft. Refresh segment membership at send time.
3. Make deferred work recoverable. Distinguish a failed dispatch from a failed delivery. Surface stalled campaigns and imports. Preserve uncertain send outcomes for review. Count first engagement events atomically.
4. Align editor behavior. Only mark the submitted revision saved. Keep edits made during a save, warn before leaving and show failed inline edits. Separate draft fields from scheduling choices.

**Beta 1 release checks**

- Import a contact with no recorded choice. Confirm the default campaign audience excludes them. Opt in, queue a send and opt out before delivery. Check the skip reason.
- Edit a shared template after scheduling. Confirm the scheduled email keeps the tested content and uses current segment membership.
- Interrupt an import between steps. Confirm it resumes at its saved position. Interrupt a campaign dispatch and confirm only unstarted mail returns to the queue.
- Interrupt a worker during delivery. Confirm the recipient appears under Needs review and closing the review leaves the outcome unknown. Check that a later delivery event updates the report.
- Change a contact’s email address. Check that an earlier preference link cannot change the new address’s subscriptions.
- Edit a draft during a save. Confirm the later edits stay unsaved or the editor blocks input until the save completes.

## Beta 2. A working marketing series

Depends on the marketing delivery and recovery work in Beta 1.

1. Add the Automations section, draft graph and immutable published versions. Start with a visual editor for entry, email, delay and exit. Give nodes stable IDs and validate the whole graph.
2. Connect manual enrollment and static list joins. Add the event dispatcher, enrollment history, timed waits and guarded queue jobs. Support pausing a series and removing a contact.
3. Route automation mail through the shared marketing delivery path. Connect tracking and preference links. Add usage links to lists and templates and show current progress on contacts.
4. Add the first branch using current membership or owner. Compare a preview with the recorded decision. Expose per-step outcomes and blocked work.

**Ready when** two people joining the same list on different days receive their own series. Changing one person's owner or membership during a wait changes their next action. Publishing an edit leaves both existing runs on their original version.

## Beta 3. CRM automation and sales continuity

Build on the entry and version rules from Beta 2. Sales fixes can proceed independently once those rules are agreed.

- Add segment transitions, form submission, list removal and property changes. Cover tags, owners and lifecycle changes. Add grouped conditions, wait deadlines, exit criteria and controlled re-entry.
- Add CRM actions in order of impact. Begin with list and tag changes, then fields, assignments and tasks. Add cross-automation enrollment after loop prevention and permission checks cover indirect changes.
- Show dependencies on forms and segments. Add version comparisons, exit reports and links from analytics. Explain skips and blocked actions on the contact timeline.
- Pin sales enrollments to a sequence version. Preserve outstanding tasks and waits on reassignment. Match replies to the relevant rep or thread, including replies from another address. Keep automatic replies out of reply counts. Guard mailbox limits when workers overlap.

**Ready when** a form can start a series, a later CRM change can end it and a repeated event cannot duplicate a send. A reordered sales sequence cannot repeat a completed step for existing contacts.

## Beta 4. Complete the planned product

Reconcile every pre-stable item in [features.md](features.md) against the app and changelog. Include the remaining reporting and dashboard views, branding, signed CRM embeds and MCP OAuth consent. Separate the existing token-based MCP connection from planned OAuth. Review large exports, imports and the experience of starting with an empty database. Remove each mockup route as its working page lands.

**Ready when** every pre-stable feature has an implemented workflow and an accurate help or setup path. Publish known limitations with each beta. Items under Later remain outside this release.

## Release candidate and stable

Use the existing [prerelease process](development.md#releases) for beta and release candidate builds. Include upgrade notes, recovery instructions and explicit version selection. Keep the public installer off the promotional page until a stable release is available.

Review fresh installs and upgrades across the supported databases. Include interrupted upgrades, campaign recovery, queue restarts, large audience handling and backup restoration in release evaluation. Preserve existing tracking URLs and historical reports. For active sales enrollments, capture the current sequence as their first version before switching workers. Do not invent past step history. Flag ambiguous records for review.

**Stable release** follows completion of the planned scope and resolution of outstanding delivery or data-loss issues. Publish the release before enabling latest-release install links.

## Decisions to settle before implementation

| Decision | Recommended starting point | Why it matters |
| --- | --- | --- |
| Entry on imports or publication | Future events only, with an explicit enrollment preview for imports and existing members. | A list import could otherwise launch a large send. |
| Repeat entry | Once per contact unless enabled. Never overlap runs of the same automation. | Moving in and out of a segment can repeat emails. |
| Pause behavior | Freeze remaining waits and ignore new entries until resumed. | Avoid accumulating a burst of delayed sends. |
| CRM write authority | Use the publisher's current permissions with an admin transfer path. | Owner changes and staff departures can change access. |
| Enrollment edits | Pin versions for both types of enrollment. Broadcasts already freeze content at scheduling. | The reviewed message and step order stay reproducible. |

The reference points for these proposals are HubSpot's [subscription states](https://knowledge.hubspot.com/marketing-email/set-up-email-subscription-types), [reply rules](https://knowledge.hubspot.com/sequences/unenroll-from-sequence), [active sequence editing](https://knowledge.hubspot.com/sequences/edit-an-active-sequence) and [scheduled email cancellation](https://knowledge.hubspot.com/marketing-email/cancel-a-scheduled-or-processing-marketing-email). The proposed defaults above are Waystation product choices.
