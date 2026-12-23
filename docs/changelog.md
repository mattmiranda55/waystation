# Changelog

Notable changes to Waystation. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## Unreleased

## 0.1.0-beta.2 - 2026-12-22

### Upgrading from Beta 1

- Install Beta 2 with a new database. Upgrading a Beta 1 database runs, but its campaigns and their reports don't carry over to broadcasts, and scheduled campaigns won't send.

### Added

- Drip campaigns send an email series through Amazon SES to everyone on a static list, each on their own schedule. They start after someone joins the list, on a date in a contact field, or every year on that date. Current members can start in groups.
- A drip email can have a condition on contact fields and tags, checked when it sends. Contacts who match get a different email or different sections of the same one.
- Drip campaigns can be paused, locked against edits and archived, and a contact can be removed from one. Preview a contact shows the path that contact would take. Reports break results down by email and by variant.
- A canvas editor for drip campaigns and sequences, with a switch to the list editor.
- A sales template bank with versions, tags and stats per version. Reps can copy a template, edit their private copy and share it to the bank. Templates are recommended from a contact's tags and fields.
- Fillable sequence steps. The author marks which email steps a rep can swap, add or remove for one contact.
- Open and click tracking on sequence emails, turned on or off per sequence.
- Marketing emails have a web version, and templates accept Sendy's tags.
- Analytics shows email trends for broadcasts and drip campaigns, audience growth, rep activity by team and the lifecycle funnel over the last 30 days, 90 days or 12 months. Deleted contacts count in past totals until the day they were deleted.
- Dashboards hold analytics widgets. The owner edits the layout. Managers can share a dashboard with their team and admins with everyone, and anyone who can see one can duplicate it.
- Other apps can embed a contact, a company with its org chart, a dashboard or a single widget. Admins register each host app with its allowed origins and get a signing secret shown once. The host app's server signs a JWT (HS256, 10 minutes at most) that names a Waystation user or none for read-only, and each token loads one view. User views can add notes. Read-only views show any contact or company and only dashboards shared with everyone.
- `embed:token` signs a 10 minute token for a host app, for trying embedded views locally.
- MCP clients connect with OAuth. They find the authorization server from the MCP server's 401, identify themselves with a client metadata document or register themselves, and send the user to a consent screen that lists what they can and can't do. Access tokens last 1 hour and refresh tokens rotate and last 90 days. Connected apps on the Account page lists each connection and can revoke it.
- Saving a dashboard layout keeps each widget's ID, so embedded widget URLs keep working.
- Branding settings save a brand color and PNG logos for light and dark mode. The app, public pages and Waystation's own emails use them, and email templates can use the `{{brand.logo_url}}` and `{{brand.color}}` merge tags.
- Companies can be edited and deleted from their page, and contacts can be added there. Edit properties on the contact page changes the email, name, company, tags, source and custom fields.
- Segments filter on email activity: opened, didn't open or clicked a chosen broadcast or drip email, last opened or clicked within a number of days, never opened, and bounced. Opens by mail apps that load images by themselves don't count.
- The segment page lists the broadcasts that use the segment and can delete it.
- The suppression list shows the broadcast, drip campaign or sequence behind each address, and filters and sorts on it. Unsubscribing from all email now records which email the link was in.
- Suppression counts follow the current filters, with a chart of addresses added over time. Searching for @domain lists that domain only.
- The API and the MCP server read lists, segments, their contacts, broadcasts, sequences, enrollments and the four analytics reports. The `lists:read`, `broadcasts:read`, `sequences:read` and `reports:read` scopes now do something.
- Sequence emails that bounce are recognised from the delivery reports in the rep's mailbox. When the address doesn't exist, the enrollment ends as Bounced and the address is suppressed everywhere. Full mailboxes, delays and policy refusals are only logged on the contact's timeline. Bounce reports used to count as automatic replies, so the sequence kept sending.
- Rejecting a lead hides the contact it created. Hidden contacts are left out of the contacts list, segments, static lists, pickers, API lists, counts and sends, and leave their sequences and drip campaigns. Moving the lead back to New or Qualified, or a new submission from the same address, shows the contact again and puts it back on its static lists. Contacts that were in Waystation before the lead stay visible. Upgrading hides the contacts of leads that were already rejected
- A bell in the sidebar shows unread notifications: leads assigned to you, replies to your sequence emails, your mailbox being disconnected, and your imports finishing or stopping. They're kept for 90 days
- Search for contacts, companies and pages from any page with the search box in the sidebar or Ctrl+K.
- Duplicate a sequence into a new draft, and delete one nobody has been enrolled in.
- Delete draft broadcasts, forms, webhook endpoints and incoming webhook sources. Incoming sources can also be paused.
- Edit and delete notes on a contact's timeline, and rename dashboards.
- Edit a list's description, an API source's name and a user's name.
- Delete a subscription type nothing uses.
- Clear a contact's owner from the contact page.

### Changed

- Campaigns are now called broadcasts, in the app, the API and Slack. Start one from a list or segment.

### Fixed

- Overlapping queue workers stay under a mailbox's daily limit.
- Reordering a sequence no longer sends a step to contacts who already got it.
- Export contact on the contact page downloads the contact. It only showed a message before.
- The contact list and company page mark suppressed addresses.
- A backed-up queue no longer skips a sequence's waits or sends a step twice, and a lost answer from Microsoft no longer sends the email again.
- Changing a contact's owner in any way, including bulk edits, imports and the API, resumes the sequences that were paused over the previous owner.
- Replies to the last email of a sequence count, and a reply step starts a new thread when the first email was deleted.
- Tracked links in sequence emails leave out quotes and brackets around the URL.
- Incoming webhook events are retried when recording them fails.
- Broadcasts and drip campaigns wait and try again when the email service is busy or over its quota, instead of marking the contact as failed.
- Raising the delay of a drip email that already went out no longer sends it again.
- Scheduled broadcasts no longer show section tags from the template.
- Large numbers in custom fields show in full in emails, pages and exports.
- A custom field that a segment, drip campaign, sales template, routing rule or form uses can't be deleted or change type until it's removed there.
- Renaming or merging a tag updates the segments and conditions that use it.
- One broken segment no longer stops the others from refreshing, and it opens with the condition to fix marked.
- Deleting an email template that a drip campaign uses explains why it can't be deleted.
- CSV files saved by Excel in Windows text encoding import with accents intact, and rows with values that are too long are skipped with a reason instead of stopping the import.
- Running a HubSpot import again no longer duplicates notes or companies without a domain.
- A brief loss of connection to Sendy no longer ends the import.
- Leads with a name, job title or company over 255 characters get a clear error.
- Contacts can't report to someone who already reports to them.
- Duplicated dashboards keep their widgets in order.
- Leads worked counts a lead in the period its status changed, and contacts hidden with a rejected lead no longer count in the funnel, contact totals or a company's last activity.
- New companies belong to the person who adds them, so members can edit the companies they create.
- Contacts, companies and tasks can't be given to deactivated or invited users.
- The Users page shows who signs in with Microsoft.
- Owners who are no longer managers can stop sharing a dashboard.
- The slash command refuses requests when no Slack signing secret is set.
- Two people claiming the same lead in Slack at once can't both get it.
- The API's `role` filter on users accepts `marketing`.
- Pages only show buttons and links the viewer can use: editing, pausing and unenrolling on sequences, task checkboxes on contacts, and links into Settings and segments.
- Selecting everyone on the Contacts page and changing their owner changes the contacts you can edit and leaves the rest.
- Rejected leads show their reason and note, and Undo keeps them.
- Searches no longer pull you back to a page you just left.
- Searching inside a page with unsaved changes no longer asks whether to leave.
- Forms say so when the visitor's connection drops instead of doing nothing.
- The fallback owner for leads can be cleared.
- The Contacts page no longer loads every company up front.
- Links from a broadcast to the segment it was sent to work.
- Settings show how many broadcasts went out per subscription type and per sending domain. Both always said none.
- A sending domain can't be removed while a drip campaign sends from it, or after broadcasts were sent from it.
- Tasks added through the API without a contact can be edited and rescheduled.
- Branding and dashboard layouts warn about unsaved changes.
- Delete buttons in the sequence and drip builders show on touch screens.
- Signup forms fill in only the blank fields of a contact that already exists. API sources can also replace custom field values.
- A lead or form submission from a known contact now updates the contact: blank name, job title, company and custom fields are filled in, and an unowned contact gets the routed owner. The lead was saved before, but the contact stayed as it was.
- Editing a lead routing rule saves the change. The app said it was saved but kept the old rule.

## 0.1.0-beta.1 - 2026-12-14


### Development setup

- Run the pending migrations and restart the queue worker and [scheduler](development.md#background-work-and-recovery). Campaigns need a saved test copy before scheduling. Cancel and retest any development schedules that lack one.
- Sequence messages now store the recipient email. Older development messages without a recorded address cannot open the preference center.

### Fixed

- Campaign and sequence preference links stay tied to the original email address. Changing a contact’s address prevents older links from editing their current subscriptions.
- General settings keep edits made while a save is in progress.
- Campaign workers recheck the recipient address, suppression and subscription before delivery. A late exclusion appears as skipped in the recipient report.
- Scheduling uses the tested email. Changes to the email require a fresh test. Subsequent edits to a shared template leave scheduled mail alone.
- Concurrent tracking requests use the latest recipient activity when counting unique opens and clicks.
- A sequence reply must follow a send from the receiving mailbox. Reassignment preserves future waits and moves pending sequence tasks to the new owner.
- Campaign, form, sequence and template editors warn about unsaved changes. Campaign delivery choices apply at confirmation. Failed inline contact edits restore the saved values and offer a retry.

### Added

- Scope and feature document covering v0.1 through v0.3
- Laravel for Go application scaffold with an Inertia and Vue 3 frontend
- Junction brand: station green and signal orange, Geist type, light and dark themes that follow the OS by default
- Design mockups with fake data for the v0.1 screens, served only in local and testing environments
- README and documentation in `docs/`
- Mockups for the v0.2 sequence screens: sequence list, builder and report, task list, and the Account page with the Microsoft 365 mailbox connection
- Rows-per-page menu on every paginated table, 25 by default
- Collapsible sidebar with hover menus
- Mockups for password reset, accepting an invite, first-run setup, the Fields and tags settings tab, and the error page
- Mockups for the session expired page, the import report, and sequence enrollment, open tasks and replies on the contact page
- Previews of the emails Waystation sends: invite, password reset, disconnected mailbox and finished import
- Sun and moon theme toggle in the sidebar header
- Design mockups are complete for v0.1 and v0.2, which closes the first design phase
- Mockups for the v0.3 screens: the lead inbox and lead routing rules, the form builder with its submissions page and hosted form, Slack notifications and commands, embedding for host apps, API tokens and the OAuth consent screen for MCP clients, managers and teams with org charts, analytics, and dashboards
- CSV export from contacts, companies, lists, suppressions, campaigns, sequences, tasks, leads and form submissions, with a choice of columns
- Branding settings tab: brand color and logo, applied to the app, hosted forms and emails
- Leads and Forms in the Sales section of the sidebar, and a new Reports section with Analytics and Dashboards
- REST API under `/api/v1` for contacts, companies, notes and tasks, with read-only users, tags and custom field definitions. It isn't connected to the app's screens yet. See [the API docs](api.md).
- Personal access tokens with scopes, a rate limit of 120 requests a minute per user, and cursor pagination on every list
- Users have a role (admin, manager or member), a status and a timezone
- Development seeder with an admin, a manager and a member, each with an API token
- OpenAPI spec, Markdown docs and `llms.txt` generated from the code with [openapi-go](https://github.com/mattmiranda55/openapi-go), served under `/api/v1`, plus a Bruno collection. `npm run api:docs` regenerates them.
- MCP server at `/api/v1/mcp` with one tool per API operation, except deletes, authenticated with personal access tokens. See [the MCP docs](mcp.md).
- Encryption rule: AES-256 only, with `APP_CIPHER` pinned to `AES-256-GCM`, and TLS 1.3 with ML-KEM at the proxy. See Encryption in the [scope document](waystation-scope.md).
- Sign-in with email and password, password reset by email, and a first-run setup page that creates the organization and the first admin. Setup asks for a one-time code that Waystation writes to the server log.
- The contact list, contact page, company list and company page run on real data: search, filters and sorting, creating contacts and companies, editing contact properties, notes, completing tasks, changing owners in bulk, and deleting contacts
- Contacts keep their latest activity, which the contact and company lists show and sort by. The API returns it as `last_activity` and `last_activity_at`.
- The development seeder adds sample companies, contacts, notes and tasks
- General settings save for real: organization name, timezone, tracking defaults, and linking new contacts to the company with their email domain. Free-mail domains such as gmail.com are skipped, and admins can edit that list.
- Settings are for admins only. Other users don't see the Settings link.
- Admins can invite people by email. The invite link lasts 7 days and can be resent or canceled. Invited people pick their own name and password.
- Admins can change roles, set each user's manager and team, deactivate and reactivate users, and send a password reset from the Users tab
- Users show when they were last active and how many contacts they own
- Admins can add, edit and delete contact and company fields. A field's type is locked once records have a value, and deleting a field clears its values.
- Admins can rename and delete tags. Renaming a tag to an existing name merges the two.
- The Account page saves your profile, password, email signature and business hours, creates and revokes API tokens, and lists apps connected through OAuth
- Sign out on all devices ends your sessions in every browser
- Static lists and segments run on real data. People create static lists and add contacts by pasting email addresses, which creates any contact that doesn't exist yet, or from the contact list and contact page. Each list keeps a history of who joined and left, and shows its size over time.
- Segment rules match contacts by their fields, tags and custom fields, with a live count and sample while you edit. Segment members refresh every hour and whenever the rules are saved.
- Admins, managers and a list's owner can change a list. Members only change the lists they own.
- Email templates save for real, with HTML and plain-text parts, merge fields for contact, company and custom fields, a preview filled from a real contact, duplicating, and test sends. A merge field that doesn't exist is rejected when you save.
- Suppressions are real. Add addresses by hand, filter by reason, source and date, and see each address's history. Managers and admins can remove addresses with a note.
- Admins can add and rename subscription types. Campaigns require opt-in by default. Settings > General controls whether contacts with no recorded choice are eligible. Contact pages distinguish unanswered choices from opt-outs.
- The scheduler resumes stalled imports and requeues unstarted campaign emails. Campaign reports flag uncertain sends for review and exclude them from the sent count.
- Lists and segment previews count members whose address is suppressed.
- Admins can add sending domains for campaigns. Waystation registers each domain with Amazon SES, shows the DKIM, MAIL FROM, SPF and DMARC records to add, and rechecks them every hour or on request.
- Campaigns save as drafts with a sender, audience, subscription type and template, send tests, and send now or at a scheduled time in the install's timezone. Sending skips suppressed contacts and those who opted out of the subscription type, stays under the SES account's send rate across all workers, and adds open and click tracking and one-click unsubscribe headers.
- A template that campaigns use can't be deleted.
- Campaign emails count opens and clicks. Opens from mail scanners, or seconds after sending, count as machine opens.
- The unsubscribe link and one-click List-Unsubscribe opt the contact out of the campaign's subscription type. The preference center lets contacts change each type, unsubscribe from all email, or subscribe again. Admins can preview it at /preferences/preview.
- SES delivery, bounce and complaint events arrive through Amazon SNS at /api/v1/webhooks/ses. Set SES_SNS_TOPIC_ARN to the topic, with SignatureVersion 2. Hard bounces and complaints suppress the address and link the suppression to the campaign.
- Each campaign has a report with opens, clicks, bounces, unsubscribes and complaints, a timeline in the install's timezone, top links and a filterable recipient list. Campaigns can be duplicated, and a scheduled send can be cancelled until it starts.
- The dev seeder adds a verified sending domain, a newsletter template and a sent campaign with activity.
- Admins add incoming webhook sources in Settings, Webhooks. Each gets a URL and signing secret. Senders post `{"events": [{"type", "email", "detail"}]}` signed with `Waystation-Signature: t=<unix>,v1=<hex HMAC-SHA256 of "t.body">`. Mandrill posts are detected and checked against the sender's signing key. Reported hard bounces, complaints and unsubscribes are suppressed under the source's name, and the suppression list filters by source.
- Outgoing endpoints get `suppression.added`, `suppression.removed` and `subscription.changed`, signed the same way with the endpoint's secret. Failed deliveries retry five times over about nine hours. The endpoint page lists deliveries with their request and response, and can resend one, send a test event, rotate the secret or stop sending.
- Every TLS connection, including the proxy in front of Waystation, offers ML-KEM first and falls back to classical key exchange only when the other side can't do ML-KEM. Stored data stays AES-256-GCM only.
- Sample Nginx, Apache and Caddy configs in `deploy/` serve Waystation and Reverb on one hostname with ML-KEM preferred. Waystation now trusts forwarded headers from a proxy on the same server, so links in emails use `https://`.
- Admins import contacts from CSV files in Settings, Imports. Columns are matched to fields from their names and can be changed before starting, including custom fields. Contacts are matched on email and updated unless that's turned off, and every imported contact can go on a static list. Imports run in the background in steps with no file size cap, can be canceled, and email the person who started them when they finish. The report lists skipped rows with the reason, and they download as CSV with the original columns.
- Export to CSV works on contacts, companies, list members, suppressions and campaign recipients. Exports use the page's current filters, or only the selected rows, and the chosen columns, including custom fields. They stream as they're written, so there's no size limit and no emailed link. Dates are in your timezone, and cells that look like spreadsheet formulas are written as text.
- Admins import from HubSpot with a private app access token. The import brings in owners, custom properties as custom fields, companies, contacts, notes and static lists, in that order, one page per step. HubSpot owners map to Waystation users with the same email. A company whose domain another imported company already used is skipped, and its contacts go to the first. The token is encrypted while the import runs and deleted when it ends.
- Admins import from Sendy by connecting to its MySQL database. Test connection checks the details and counts lists and subscribers first. Each Sendy list becomes a static list, subscribers become contacts on those lists, and templates come over with Sendy's name, email and unsubscribe tags swapped for merge fields. Unsubscribes, bounces and complaints go to the suppression list. The connection uses TLS when the server offers it, and the password is deleted when the import ends.
- New marketing role. Marketing users edit the contacts they own, as members do, and manage lists, segments, campaigns, templates and suppressions along with admins and managers. Members can still view all of those but no longer change them, and the buttons that would are hidden.
- Admins, managers and marketing users rename and delete static lists from the list page. A list a scheduled or sending campaign uses can't be deleted. The list page now names the campaigns that use it.
- Upload a CSV instead works when adding suppressions or list members. It reads every email address in the file and adds them to the box.
- `install.sh` sets up Waystation on a Linux server from a release tarball: database, `.env`, systemd services for the web server, queue worker and scheduler, and the proxy config. It runs interactively or from flags, upgrades an existing install when run again, and `--dry-run` prints every step without changing anything.
- Pushing a `v*` tag builds linux/amd64 and linux/arm64 tarballs and publishes them as a GitHub release with `install.sh` and `checksums.txt`. Tags with a dash are published as pre-releases.
- Sequences run on real data. The builder saves drafts and activates a sequence once every step is complete, and sequences can be paused and resumed.
- Sign in with Microsoft, and accept an invite with it. Admins grant consent for the Microsoft 365 tenant from Email sending, and each rep connects their mailbox on the Account page. Mailbox tokens are encrypted.
- Enroll contacts in a sequence by hand or from a segment, from the sequence page or the contact page. Deactivating a rep pauses their contacts' enrollments until an admin or manager reassigns them.
- Sequence emails send from the contact owner's mailbox through Microsoft Graph, within the owner's business hours and daily limit, and same-thread steps go out as replies. A mailbox that loses its connection pauses its enrollments and emails the rep a link to reconnect.
- Replies stop the sequence and can also unenroll others at the same company. Out-of-office replies are logged and don't. Mailboxes are checked every five minutes, and within seconds when the server has an https address.
- Sequence emails and replies show on the contact's timeline, and the contact page lists the sequences the contact is or was in
- The task list runs on real data: overdue, today, upcoming and completed tabs in your timezone, a team view for managers and admins, and adding, editing, rescheduling, completing and deleting tasks. New tasks go to the contact's owner.
- Task steps create a task for the contact's owner, and the sequence waits until it's done or deleted
- Export to CSV works on tasks and sequence enrollments
- Inbound leads from API sources. Each source posts to `/api/v1/leads` with its own key, which shows once when it's added or rotated. A lead creates or updates the contact by normalized email and keeps every field it sent.
- Lead routing: rules tried in order, each matching on the source, contact fields, job title or email domain, and assigning a fixed user or round robin through a manager's team. Leads no rule matches go to the fallback owner. Contacts with an active owner keep them.
- The lead inbox runs on real data: new, qualified and rejected tabs, search, source and owner filters, qualify, reject with a reason, move back to new, reassign, and CSV export. People change only leads whose contact they can edit.
- Signup forms support contact and custom fields, a lifecycle stage for new contacts and a static list. Checked boxes record opt-ins. Unchecked boxes preserve prior choices. Forms can be paused.
- Each form has a hosted page at `/f/{id}` and embeds on other sites with a script tag, which sizes the iframe to the form, or a plain iframe. Allowed domains are enforced with CSP `frame-ancestors`.
- Form submissions go to the lead inbox and are routed like API leads. Each form's page lists its submissions with the page they came from, and exports them as CSV with a column for each field.
- Slack connects through a Slack app the admin creates from a manifest on the Slack settings tab. The bot token and signing secret go in `SLACK_BOT_TOKEN` and `SLACK_SIGNING_SECRET`.
- Slack channel rules post new leads, lead assignments, sequence replies, sent campaigns, new suppressions and overdue tasks. Rules can be paused, and each can send a test post built from the latest matching record.
- Slack people are matched to Waystation users by email. `/waystation` looks up a contact by email or name, or a company by domain or name, and replies only to the person who ran it.
- Slack message buttons claim and assign leads, complete tasks and enroll contacts in sequences, with the same permissions as in the app. Admins turn each kind of button on or off.

### Changed

- Added the [beta roadmap](roadmap.md) and [drip campaign design](drip-campaigns.md).

- Managers edit only what their team tree owns: contacts, companies, notes, tasks and sequences owned by anyone who reports to them, directly or through another manager, plus contacts with no owner. Admins still edit everything. The team task view, enrolling contacts in sequences and reassigning a departed rep's enrollments follow the same rule.
- Password sign-in is turned on or off with `PASSWORD_SIGN_IN` in `.env` instead of a database setting, so an admin can't lock everyone out from the app
- The starter welcome page is gone. `/` opens the contact list, or the sign-in page for guests.
- Imports, Webhooks, Subscription types, Users and Sending domains moved into Settings as tabs. Sending domains is now Email sending and covers both the SES domains for campaigns and the Microsoft 365 connection for sequences.
- Incoming webhook sources have one type in the interface. Mandrill payloads are detected in the backend.
- The proxy samples in `deploy/` no longer route `/app` and `/apps` to Reverb. Nothing broadcasts yet, so installs don't run Reverb.

- Replaced PrimeVue with Nuxt UI. PrimeVue 5 moved to a commercial license that needs a key, which conflicts with Waystation's AGPL license.
