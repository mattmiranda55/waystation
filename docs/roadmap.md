# Implementation roadmap

Waystation is in development. The [feature list](features.md) defines scope. The [changelog](changelog.md) records what has landed. This document proposes the order of work through the first stable release. The beta names below are planning checkpoints, not published versions or dates.

## Starting point

The app has CRM records, imports, broadcasts, sequences, lead intake, Slack and API integrations. Drip campaigns, sales templates, the visual editors, analytics, dashboards, branding, signed embeds and MCP OAuth sign-in are built too, so Betas 2 to 4 below describe work that has landed and still needs release evaluation. The Docker image and the outgoing webhook events beyond suppressions and subscriptions aren't built.

Keep the existing Go binary and Vue interface. An installation can use the CRM before connecting either email provider. Drip campaigns must work without a Microsoft mailbox. No company-specific migration or hosted service is required.

## Beta 1. Trustworthy email and drafts

**Release evaluation pending.** The [unreleased changes](changelog.md#unreleased) include opt-in rules and [recovery for interrupted work](development.md#background-work-and-recovery). Before tagging a beta, exercise the scenarios below with a queue worker and scheduler running.

1. Establish one subscription policy for forms, imports, preference links and marketing sends. Represent unspecified separately from consent. Recheck eligibility at delivery and show why recipients were skipped.
2. Separate broadcast audience selection from message delivery. Freeze reviewed content when scheduling, invalidate stale test sends and let cancellation return a broadcast to draft. Refresh segment membership at send time.
3. Make deferred work recoverable. Distinguish a failed dispatch from a failed delivery. Surface stalled broadcasts and imports. Preserve uncertain send outcomes for review. Count first engagement events atomically.
4. Align editor behavior. Only mark the submitted revision saved. Keep edits made during a save, warn before leaving and show failed inline edits. Separate draft fields from scheduling choices.

**Beta 1 release checks**

- Import a contact with no recorded choice. Confirm the default broadcast audience excludes them. Opt in, queue a send and opt out before delivery. Check the skip reason.
- Edit a shared template after scheduling. Confirm the scheduled email keeps the tested content and uses current segment membership.
- Interrupt an import between steps. Confirm it resumes at its saved position. Interrupt a broadcast dispatch and confirm only unstarted mail returns to the queue.
- Interrupt a worker during delivery. Confirm the recipient appears under Needs review and closing the review leaves the outcome unknown. Check that a later delivery event updates the report.
- Change a contact’s email address. Check that an earlier preference link cannot change the new address’s subscriptions.
- Edit a draft during a save. Confirm the later edits stay unsaved or the editor blocks input until the save completes.

## Beta 2. Drip campaigns

Depends on the marketing delivery and recovery work in Beta 1.

1. Add drip campaigns with one static list each, the Sendy-style email list editor, and start, pause, lock and archive.
2. Enroll current list members when a drip campaign starts and new members as they join. Add enrollment history, timed waits and guarded queue jobs. Support removing a contact.
3. Route drip mail through the shared marketing delivery path. Connect tracking and preference links. Show the drip campaigns on each list page and current progress on contacts.
4. Add the two date-based start types, on a date and every year.
5. Add conditional emails: two variants or conditional sections, conditions on contact fields checked at send, and reports per variant.

**Ready when** two people joining the same list on different days each get their own schedule. A contact whose funded date changes during a wait gets the variant that matches the new date. Editing an email changes what contacts partway through get next, and a locked drip campaign refuses edits.

## Beta 3. Sales templates and visual editors

Sequence work can proceed alongside Beta 2.

- Add the sales template bank: versions, tags, private copies with sharing, and stats per template and version.
- Add fillable steps with required defaults. Let the rep swap templates, add fillable steps and remove fillable steps for one contact until each step sends. Apply the version rules for author-set steps and rep picks, including version locks.
- Recommend templates by matching template tags to the contact's tags and field values.
- Add open and click tracking to sequence emails with a switch per sequence. Break fillable step results down by template in sequence reports.
- Add the visual editor for drip campaigns and sequences, with a switch to the list editors.
- Preserve outstanding tasks and waits on reassignment. Match replies to the relevant rep or thread, including replies from another address. Keep automatic replies out of reply counts. Guard mailbox limits when workers overlap.

**Ready when** a rep swaps one fillable step for a single contact and the rest of the sequence continues unchanged. A reordered sequence cannot repeat a completed step for contacts already enrolled.

## Beta 4. Complete the planned product

Reconcile every pre-stable item in [features.md](features.md) against the app and changelog. Include the remaining reporting and dashboard views, branding, signed CRM embeds and MCP OAuth consent. Separate the existing token-based MCP connection from planned OAuth. Review large exports, imports and the experience of starting with an empty database. Remove each mockup route as its working page lands.

**Ready when** every pre-stable feature has an implemented workflow and an accurate help or setup path. Publish known limitations with each beta. Items under Later remain outside this release.

## Release candidate and stable

Use the existing [prerelease process](development.md#releases) for beta and release candidate builds. Include recovery instructions and explicit version selection. Keep the public installer off the promotional page until a stable release is available.

Review fresh installs across the supported databases. Include broadcast and drip campaign recovery, queue restarts, large audience handling and backup restoration in release evaluation. The upgrade path between releases is decided later.

**Stable release** follows completion of the planned scope and resolution of outstanding delivery or data-loss issues. Publish the release before enabling latest-release install links.

## Decisions to settle before implementation

| Decision | Recommended starting point | Why it matters |
| --- | --- | --- |
| Re-entry and exits | Leaving the list ends the enrollment. Rejoining doesn't restart it. | Leaving and rejoining a list could repeat emails. |
| Existing members on "after joining" drip campaigns | Their clocks start when the drip campaign starts. | Counting from an old join date could send several emails at once. |
| Pause behavior | Freeze remaining waits until resumed. | Avoid a burst of delayed sends. |

The reference points for these proposals are HubSpot's [subscription states](https://knowledge.hubspot.com/marketing-email/set-up-email-subscription-types), [reply rules](https://knowledge.hubspot.com/sequences/unenroll-from-sequence), [active sequence editing](https://knowledge.hubspot.com/sequences/edit-an-active-sequence) and [scheduled email cancellation](https://knowledge.hubspot.com/marketing-email/cancel-a-scheduled-or-processing-marketing-email). The proposed defaults above are Waystation product choices.
