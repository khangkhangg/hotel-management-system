# Wave 2 shell and auth: gap table

Task 1 of `docs/superpowers/plans/2026-11-28-wave-2-screens.md`. Boards: Shell (38), Sign-in (12), Sign-up (6), Reset (4), Invite (7), 67 in all. Facts: `FACTS.md` and its addenda and rulings. Where a board and the facts disagree, the facts win.

Status words: Had means the app already did it. Built means this unit built it and a test covers it. Open means it is not built, with the reason.

## Shell

| Board | What the board decides | State in the app before | Status |
| --- | --- | --- | --- |
| owner, manager, front, housekeeping, revenue (1280) | Menu per role. Four main items and More on a phone. Owner: Today, Calendar, Prices, Reports. Manager: Today, Inbox, Rooms, Team. Desk: Today, Inbox, Calendar, Guests. Revenue: Prices, Channels, Reports. Housekeeping: Today (the rooms screen), Issues, Lost and found. | Five items per role, Inbox and Rooms in the owner bar, Setup in the revenue bar. | Built (`nav.ts`, `nav.test.ts`, `shell.spec.ts`) |
| owner-more | Rest of the hotel under labelled groups. | `More` groups existed, in a fixed list under the main items. | Had. Open: group names differ from the board (Hotel, Money) and More is not a closed row that remembers its state. |
| phone-owner, phone-front, phone-manager, phone-housekeeping | Bottom bar of 4 cells (3 for housekeeping and revenue) plus More, last cell named Menu for housekeeping. | Five cells. | Built |
| phone-320 | Cells 64 px, labels may wrap, hotel name at least 96 px, search icon moves into More under 360 px. | Cells grow with the width. | Open: search icon stays in the header at 320 px. The bar fits at 320 with 44 px targets and no sideways scroll for owner, front desk and housekeeping (e2e test). The 320 bar was already fine. |
| phone-more | Sheet with account rows first (View as, Language, Help, Sign out), then groups. | Sheet holds groups, name, role and Sign out. | Open: Language, Help and View as rows are in the account menu from the avatar, not in the sheet. |
| rail-744, rail-1133, rail-open-744, header-1133 | 80 px rail with icon and 12 px label, never icon only, More opens the 240 px menu over the page. Full menu from 1280. | 68 px rail with no labels, full menu from 1024. | Built (token `--rail-width` is 80 px, breakpoint 1280 for the menu). Open: the hotel time leaving the bar between 1024 and 1279 px, because the bar has no time yet (see header below). |
| chain | Owner with 2 properties: the sidebar head is the property switcher. | Property select was in the bar. | Built (switcher moved into the menu head), no test yet because the e2e seed has one property per sign-in. |
| header (owner, user-menu) | Hotel name once in the menu head with "by Miu Hotel Management". Bar: search, date and time, shift chip, bell, avatar. No View as or Help in the bar. | Bar held property, View as, Help, bell. Menu foot held name, role and Sign out. | Built: hotel name once, operator line, avatar menu with name, role, Language, Help and shortcuts, View as (owner only), Sign out last. Built: the date and time sit in the bar from 640 px, in the hotel `timeZone` that `/api/properties` now returns, with a Go test, a vitest and an e2e test. Open: the shift chip needs the duty unit. |
| user-menu | Menu below the avatar, aligned to the end, Sign out last behind a divider. | None. | Built |
| viewing-as | Warning strip under the bar with Back to Owner. | Banner with "Back to owner view". | Had. Open: wording "Back to Owner". |
| menu counts (owner, manager, rail, phone) | Prices 5, Inbox 11 (shown 9+ on the phone), Team "2 rooms late" in the danger tone, count in the link name. | No counts. | Open: needs one counts route for the menu (inbox waiting, prices needing a person, rooms late). |
| not-clocked-in, on-break, shift-popover, phone-shift-sheet, phone-home-tuan | Shift chip with On shift, On break, Not clocked in. Popover with Take a break and Clock out. | No shift chip. The shift data comes from the duty and schedule units, which are not in this branch. | Open: needs `api/internal/duty` on `milestone-2-core-pms`. |
| offline-390 | Chip beside the bell "Offline, 2 kept", one banner above the bar, page does not move. | Banner inside Rooms only. | Built (`connection` store, `OfflineChip`, `ConnectionBanner`, fixed). Rooms still shows its own banner too, so on that screen the person sees two. |
| offline-sheet-390 | Sheet with the changes kept and Send now. | None. | Built the list. Open: Send now, because only the Rooms screen can send the queue today. |
| offline-rejected-390, connection-lost | A change the server refused comes back as a row. On return a toast "Back online. 2 changes sent." | Rooms shows "Not applied: ..." inside its own banner. | Open: needs the queue to send from the shell (Task 5 builds `offline.queue` with an idempotency key). |
| signout-shared | Sign out with kept changes asks first, names the effect, Stay or Sign out anyway. | Sign out at once. | Built (tries to send first when online). |
| session-expired | Sign-in with a note that says the person was signed out and the typed text is kept. | Silent redirect. | Built (`/sign-in?expired=1`). Open: the note does not name the screen ("Your note on 112"), because the draft store does not hold a title. |
| error | "The app did not load", Try again, Sign out, changes kept. | Raw error as heading. | Built |
| no-access | "You cannot open Prices", who can, Go to Today, menu stays, item hidden not greyed. | "You do not have access to this page." | Built. The sentence says "Ask the owner" and not the owner's name, because the session does not carry it. |
| loading | Menu and bar draw at once, page shows skeleton rows. | Layout waits for the session. | Open: first paint waits for `/api/me`. |
| bell-open, bell-open-owner | Urgent and Needs action groups, Mark all read skips urgent items, escalation to the owner. | One flat list. | Open: needs an `urgent` flag and escalation in `api/internal/alerts`. |
| search-open | Combobox with Guests, Bookings and Rooms groups, "6 results", Enter opens the top row. | Reservation search only, below 1280 an icon. | Open: needs a search route that returns rooms and guests. |
| rtl-1280, rtl-390 | Menu at the inline start (right), bar order mirrors, times stay left to right. | Logical properties already used. | Built as a layout test (`dir="rtl"` set on the page). Open: staff screens are English only, so no Arabic labels ship. |

## Sign-in

| Board | What the board decides | Before | Status |
| --- | --- | --- | --- |
| Sign-in 1280, 390, vi | Title, email or phone, password with Show, Google, Forgot, Start a new hotel. | Password had no Show. Label said Email. | Built: Show and Hide on every password field. Open: "Email or phone" label, because sign-in has no phone login in the API. Vietnamese copy waits for native review. |
| error | Wrong details notice. | Had. | Had |
| offline | Notice "No connection. Your details are kept on this phone." and Try again. | Generic error. | Built |
| slowed | "Wait 30 seconds", button held. | One message for 15 minutes. | Built for a `Retry-After` header. The API sends `Retry-After` (seconds until the oldest failure leaves the 15 minute window), with a Go test and a vitest. |
| code | Masked email, trust this device, resend in 60 seconds. | Full email, no resend timer. | Open: masking would break the e2e check that reads the address; resend timer needs the API cooldown. |
| code-limit | "Try again at 11:40 Vietnam time". | "Try again later". | Open: needs the time in the 429 body. |
| choose-hotel | Cards with role and last opened. | List of names. | Open: needs role and last opened in the organization list. |
| shift-ended | "Your shift ended at 14:00." | None. | Open: needs the duty unit. |
| switch | Shared desk, pick a name, type a PIN. | None. | Open: no PIN login in the API. |

## Sign-up, reset, invite

| Board | What the board decides | Before | Status |
| --- | --- | --- | --- |
| Sign-up 1280, 390 | Hotel name, country, email, derived time zone and currency with Change. | Free time zone text and currency select. | Open: needs the country rules from the facts (Task 6 sets the pluggable country rules). |
| country-change, many-zones, rules-missing | Zone list for countries with many zones, missing rules notice. | None. | Open: same reason. |
| sent | Masked email, resend after 60 seconds. | Full email, no resend. | Open: no resend route for sign-up. |
| Reset 390 | Request form. | Had. | Had |
| Reset sent | "Check your email or messages", resend after 60 seconds. | One line of text. | Built |
| Reset new password | New password with Show and a hint. | Had, no Show. | Built (Show) |
| Reset expired | "This link is not valid any more", 30 minutes, Send a new link. | One error line. | Built |
| Invite 1280, 390, rtl, vi | Name, password with Show and hint, Google. | Had, no Show, no Google. | Built: Show. Open: Google on an invite needs a route that binds the invite to the Google account. |
| expired, used, wrong-google | Names who invited, used link goes to sign-in, wrong Google account. | One line each. | Open: the invite preview does not return the inviter. |
