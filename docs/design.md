# Design

Waystation's brand is called Junction. It's meant for companies running their own CRM, so it aims to look like a dependable business tool with a little character from the name. The three directions considered are in [brand-directions.html](design/brand-directions.html); open it in a browser to compare them in light and dark.

## Logo

A station marker: a white stop on a green track, ringed in signal orange. The wordmark is "Waystation" in Instrument Serif. The mark is in [design/logo.svg](design/logo.svg) and the `AppLogo` component.

## Color

| Name | Light | Dark | Used for |
| --- | --- | --- | --- |
| Station green | `#1F5C45` | `#4FB38A` | Primary buttons, links, focus, selection |
| Signal orange | `#C2410C` | `#F06A2F` | Logo, active navigation marker, page-load bar. Nothing else. |
| Ink | `#0F1211` | `#F7F7F5` | Headings and highlighted text |
| Canvas | `#F7F7F5` | `#0F1211` | Page background |
| Panel | `#FFFFFF` | `#161A18` | Cards, tables, sidebar |

Full scales live in `resources/css/app.css`: `station` (primary), `signal` (secondary) and a gray scale that replaces Tailwind's `mist` (neutral). Status colors use Tailwind's emerald, blue, amber and red through Nuxt UI's success, info, warning and error.

Status badges use the `StatusBadge` component with a tone:

| Tone | Color | Examples |
| --- | --- | --- |
| `accent` | Primary | SQL |
| `ok` | Success | Customer, Sent, Verified |
| `info` | Info | Lead, Scheduled, Manual |
| `warn` | Warning | Spam complaint, Sending, Opportunity |
| `danger` | Error | Hard bounce, Failed |
| `neutral` | Gray | Unsubscribe, Draft |

## Type

- **Geist** for all interface text and headings
- **Geist Mono** for email addresses, IDs, headers, code and section labels in the sidebar
- **Instrument Serif** for the wordmark only

Fonts are bundled through Fontsource, so nothing loads from a font CDN. Icons are Lucide, bundled at build time from `@iconify-json/lucide`.

## Themes

Light and dark are both supported. The default follows the operating system. The sun and moon button beside the logo in the sidebar shows the current theme and switches to the other one. Once someone uses it, their choice is saved in the browser and the OS setting no longer applies.

## Branding

An admin can set a brand color and logo in Settings > Branding. `lib/brand.ts` turns the color into an 11-step OKLCH scale and sets it as Nuxt UI's `--ui-color-primary-*` variables on `<html>`. Each step has a fixed lightness, so text on primary keeps its contrast whatever hue is picked; only the hue and chroma come from the brand color. Signal orange and the grays stay as they are.

## Navigation

The sidebar has four sections (CRM, Sales, Email and Reports) and a Settings link. It collapses to an icon rail. Hovering a section opens a small menu with its pages. The collapsed state is saved in a cookie.

### Planned drip campaigns and editors

Give drip campaigns their own page in the Email section. Show a contact's next drip email and the list that enrolled them. On each list page, link to the drip campaigns that use it.

Drip campaigns and sequences each have a list editor (Sendy-style for drip campaigns, HubSpot-style for sequences) and a visual editor, with a switch between them. Use labeled paths in the visual editor. Provide keyboard controls to insert or move steps and a linear view of the selected path on small screens. Review visual options for showing conditions in the list editors before building them. See the [drip campaign example](drip-campaigns.md#example).

### Settings and mobile navigation

Admin pages live in Settings as tabs: General, Branding, Users, Fields and tags, Email sending, Subscription types, Lead routing, Webhooks, Slack, Embedding and Imports. Each user's own mailbox connection and preferences are on the Account page, reached from their name at the bottom of the sidebar.

At phone width the sidebar becomes a slideover from the menu button, and tab rows scroll sideways instead of wrapping. A grid that is one column on phones needs `grid-cols-1`, or long values push it wider than the screen.

## Emails

Emails Waystation sends to users use one plain layout: the product name, a heading, a short message, one button for the action and the link written out for clients that block buttons. The footer says "Sent by Waystation". Views are in `resources/views/mails/` and extend `mails.base`.

## Components

The UI is built on [Nuxt UI](https://ui.nuxt.com), which is MIT licensed and runs on Tailwind v4 and Reka UI. Its components are auto-imported with a `U` prefix (`UButton`, `UTable`, `UModal`). Waystation adds a few of its own in `resources/js/components/`:

- `PageHeader`: page title, description, back link and actions
- `StatusBadge`: colored badge with a dot, by tone
- `StatCard`: a number with a label and an optional trend bar
- `SortHeader`: sortable table column header
- `TablePagination`: table footer with the row range, a rows-per-page menu (25 by default) and page links
- `SettingsLayout`: the Settings header and tab bar shared by every settings page
- `SettingsSection`: a full-width settings row, with the section name on the left and its fields on the right
- `CopyTextButton`: copy a value with a confirmation tooltip
- `BroadcastStatusBadge`: draft, scheduled, sending or sent
- `AuthShell`: the centered logo, title and card used by the sign-in, password reset, invite and setup pages
- `MicrosoftButton`: the Microsoft sign-in button
- `PasswordInput`: password field with a show and hide toggle

## Writing

Interface copy should read like a person wrote it: plain, specific and short. Buttons name the action ("Save segment", not "Done"). Empty states and errors say what happened and what to do next. No em dashes, exclamation marks or emoji.

Page headers carry a title and, at most, a count. Skip subtitles that explain what the page is for. Don't name the services behind a feature (SES, Mandrill) in the interface; record values like DNS targets are data and stay as they are.
