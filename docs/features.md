# Features

What Waystation does and what's planned later, grouped by milestone. Some of it was built after Beta 1 and isn't in a release yet. The [changelog](changelog.md) records what has landed. The [scope document](waystation-scope.md) has the reasoning and open questions behind each item.

The [implementation roadmap](roadmap.md) groups work into beta builds. The v0.x headings below describe feature groups. Drip campaigns are part of the first stable release.

## v0.1: Contacts and broadcasts

### Contacts and companies

- Contacts and companies with tags and custom fields
- Admins define custom fields in Settings: text, number, date, dropdown or yes/no. A field's type is locked once records have a value, and its merge field keeps its name after a rename.
- Tags are created where they're used. Admins can rename and delete them in Settings, and renaming a tag to an existing name merges the two.
- Email is required and unique on every contact. Creating and importing contacts dedupes on the normalized email.
- Each contact has an owner and a lifecycle stage: subscriber, lead, MQL, SQL, opportunity, customer, evangelist or other
- Every lifecycle stage change is stored with its time, for funnel reporting later
- A contact belongs to one company at most. Companies are unique by domain.
- New contacts join the company that matches their email domain, skipping free-mail domains. This can be turned off.
- Activity timeline per contact: emails sent, opens, clicks and notes
- CSV import and export

### Importers

- **HubSpot:** contacts, companies, custom properties, notes, owners (matched to users by email) and static lists. Contacts without an email are skipped and listed in the import report.
- **Sendy:** lists, subscribers and templates. Each Sendy list becomes a static list, and Sendy unsubscribes, bounces and complaints go to the suppression list.
- The person who started an import gets an email with the counts and a link to the report when it finishes.
- Stalled imports resume from the last saved step. Importing a contact leaves their subscription choices unchanged.

### Lists and segments

- Static lists
- Dynamic segments filtered on fields, tags, custom fields and engagement
- Engagement filters: opened, clicked or didn't open a broadcast or drip email; last opened or clicked within N days; never opened; bounced
- Membership is stored with join and leave dates, so list growth can be charted over time
- Segment membership is recomputed on a schedule and right before a broadcast sends

### Broadcasts

- A broadcast is one email sent once to a list or segment. Start one from the list or segment.
- HTML template editor with a plain-text part and merge fields
- Test sends to chosen addresses. Changes to the message, sender or tracking settings require a fresh test.
- Scheduling in the install's timezone. Scheduling freezes the tested email. Cancel the schedule to change it.
- Sending to a list or segment through Amazon SES, throttled to the account's send rate across every worker and server
- Each broadcast has a subscription type. Workers recheck opt-outs and suppressions before delivery and report late exclusions as skipped.
- Unsubscribe link and the one-click List-Unsubscribe header that Gmail and Yahoo require
- Bounce and complaint handling through SES and SNS, with automatic suppression
- Open and click tracking, on by default and optional per broadcast. Likely machine opens are flagged.
- Filter or export stalled recipients and contacts skipped at send time. Delivery detail explains each skip. Contacts excluded before queueing appear only in the overall skipped count.
- The scheduler retries unstarted work. Uncertain deliveries wait for review without an automatic resend.

### Subscription preferences

- Admin-defined subscription types, such as Newsletter or Product updates. Admins can delete one that nothing uses.
- Broadcasts and drip campaigns require an explicit opt-in for each email type by default. Admins can allow contacts with no recorded choice in Settings > General. Opt-outs and suppressions still apply.
- Signup forms record consent only for checked boxes. Saving preferences changes only the types the reader edited.
- A preference center where a contact can opt out of single types or unsubscribe from all
- Unsubscribing from all adds the contact to the suppression list

### Suppression list

- Suppressions are permanent until someone removes them in Waystation. Nothing expires, and no outside service can remove them.
- Search by full or partial email, or by domain
- Filter by reason, source, date range and the broadcast, drip campaign or sequence that caused it. Filters are kept in the URL so a view can be bookmarked or shared.
- Summary counts by reason and source, and suppressions over time
- A detail page per address with every add and remove, who or what did it, and the raw provider payload
- Bulk add from a paste or CSV, export of the filtered view, and removal of selected addresses
- Removing a suppression requires a note and is limited to admins, managers and marketing users

### Webhooks

- Incoming webhooks add to the suppression list and never remove from it. Each source gets its own URL and signing secret. Mandrill's webhook payloads are also accepted, so transactional bounces and unsubscribes sync without extra code.
- Outgoing webhooks send `suppression.added`, `suppression.removed` and `subscription.changed` to URLs an admin registers, each signed with its own secret
- Every delivery and its response is stored and can be resent
- An event from a source is never sent back to that same source

### Accounts and settings

- Sign in with Microsoft or with email and password. People who sign in with Microsoft have no Waystation password.
- First-run setup creates the first admin. It asks for a one-time setup code printed in the server log, so nobody else can claim a new install.
- Invites by email, valid for 7 days. The invited person signs in with Microsoft or sets a password.
- Password reset by email, with throttled login attempts. Reset links work once, for 60 minutes.
- Roles: admin, manager, marketing and member. Everyone can view all contacts; members and marketing users edit the contacts they own. Admins, managers and marketing users manage lists, segments, broadcasts, drip campaigns, marketing templates and suppressions.
- Sending-domain setup that shows the DKIM, SPF and DMARC records to add and checks them
- Install timezone for broadcast scheduling and date-based drip campaigns
- Branding: a brand color and logo that replace Waystation's green and mark in the app, on public pages and in emails
- CSV export from every table: all rows, the filtered view or the selection, with a choice of columns. Exports download as they're written, at any size.

## v0.2: Sequences

- An admin connects the company's Microsoft 365 tenant once through an Entra app with admin consent. Each rep then connects their own mailbox through Microsoft Graph.
- Sequences send from any domain verified in the Microsoft 365 tenant. No extra DNS setup in Waystation.
- Sequence builder with email, wait and task steps, and stop-on-reply. Waits sit between steps and count business days; only email and task steps are numbered.
- The builder has a HubSpot-style step list and a visual editor, with a switch between them.
- A sequence belongs to the rep who built it. Only that rep, their managers and admins can edit or pause it. Anyone can enroll contacts they can edit in any active sequence.
- Enroll contacts by hand or from a segment. A contact can be in one active sequence at a time.
- Everything in a sequence belongs to the contact's owner: emails send from the owner's mailbox, tasks go to the owner, and sends follow the owner's business hours. Contacts whose owner hasn't connected a mailbox are skipped at enrollment.
- If a contact's owner changes mid-sequence, the remaining steps move to the new owner, and the next email starts a new thread from their mailbox.
- Emails are threaded as replies
- Each rep sets a signature on their Account page, and sequence emails add it through the `{{owner.signature}}` merge field. Mail sent through Microsoft Graph doesn't get the signature set in Outlook.
- Every send checks the suppression list. The unsubscribe link is optional, as in HubSpot.
- Open and click tracking on sequence emails, turned on or off per sequence
- With stop-on-reply enabled, a thread reply or a new email from the contact to a rep who sent that sequence ends enrollment. Automatic replies and mail before the first send stay on the timeline only.
- Bounces are read from the delivery reports in the rep's mailbox. An address that doesn't exist ends the enrollment and joins the suppression list. Full mailboxes and other temporary failures only show on the contact's timeline.
- Optionally unenroll other contacts at the same company when one replies
- Replies and other mail from known contacts appear on the contact's timeline
- Per-mailbox daily send limits and business-hours sending in the rep's timezone
- Tasks for calls, emails and to-dos, with a task list per user
- When a rep leaves, enrollments for their contacts pause until an admin reassigns the contacts
- If a mailbox loses its connection, its sends wait and the rep gets an email with a link to reconnect
- Sequence reports: enrolled, replied, bounced and finished, with opens and clicks per step. Fillable steps break results down by the template sent.

### Sales templates

- A template bank for sequence emails, separate from marketing templates
- Templates are versioned. Stats roll up across every sequence and contact that used a template, overall and per version.
- Tags on a template are matched against a contact's tags and field values to recommend templates for that contact.
- A rep can copy any template and edit the copy. Copies are private to the rep until they share them to the bank.

### Fillable steps

- The sequence author marks email steps as fixed or fillable when building the sequence. A fixed step uses a template from the bank or its own subject and body. A fillable step must have a default template from the bank.
- For one contact's enrollment, the rep can swap the template on a fillable step, add fillable steps and remove fillable steps, until that step sends. Fixed steps stay as the author built them.
- Templates come from the bank and can't be edited for one contact. To change the wording, copy the template and edit the copy.
- Recommended templates for the contact appear first when picking.
- Each step the author sets uses the template version the author picked. When the author changes that version, contacts already enrolled get the new one.
- A template the rep picks for a fillable step sends the version that's current at send time, unless the rep locks a version.

## v0.3: Leads, integrations and reporting

- **Sales hierarchy:** users have managers, which form teams. Managers edit contacts owned by their team, and reports roll up by team.
- **Contact org chart:** job titles and a "reports to" link between contacts at the same company
- **Inbound leads:** embedded forms and an API create or update contacts, land in a lead inbox and are routed to an owner or team. A form fills in only the blank fields of a contact that already exists. An API source can also replace custom field values. Rejecting a lead hides the contact it created from contact lists, segments and sends until the lead is moved back.
- **Notifications:** a bell in the sidebar for assigned leads, sequence replies, a disconnected mailbox and finished imports
- **Embedding:** signup forms on external sites, and contact, company and dashboard views inside other apps through signed embed tokens
- **Slack:** channel notifications, contact lookup commands and actions such as claiming a lead
- **Public API:** a documented REST API with personal access tokens. The first version is built early: see the [API docs](api.md).
- **MCP server:** read CRM data, lists, segments, broadcasts, sequences and reports, and write contacts, companies, notes and tasks from MCP clients, with OAuth sign-in. It can't send broadcasts, start drip campaigns or enroll contacts in sequences.
- **Analytics and dashboards:** email trends, audience growth, rep activity and the lifecycle funnel, on per-user and shared dashboards

## Drip campaigns

- Sendy-style email series through Amazon SES, without a Microsoft mailbox. Each contact moves through on their own schedule.
- Each drip campaign uses one static list. A list can feed any number of drip campaigns.
- Three start types: a delay after joining the list, once from a contact date field, and every year from a contact date field.
- Starting a drip campaign adds every current member of its list. People who join later are added as they join.
- An email can have a condition with two variants: a whole different email, or sections inside one email. Contacts with an empty field get the default.
- Conditions use contact fields and tags, checked at send: relative dates, number comparisons, dropdown values and tags, grouped with AND and OR.
- Edits apply to contacts partway through. Locking a drip campaign freezes it against edits.
- A Sendy-style email list editor and a visual editor, with a switch between them
- Reports per email and per variant. Show progress and history on the contact and the drip campaigns on each list.
- Apply subscription rules and check suppressions before every delivery.

The [architecture proposal](drip-campaigns.md) covers execution, delivery and recovery.

## Later

- Gmail inbox connection
- More sign-in methods, such as Google
- Double opt-in, consent records, and GDPR export and delete
- A/B subject-line tests
- Manual contact merge
- Custom tracking domains
- Audit log
- Deals and pipeline
- Lead scoring
- Sync with other CRMs
- Drip campaign starts from segments, forms, tags, owner changes and other field changes
- CRM actions in drip campaigns: list and tag changes, field updates, owner assignment and tasks
