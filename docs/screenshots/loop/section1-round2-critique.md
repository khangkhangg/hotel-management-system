# Section 1 round 2 (w8-s1) critique and element log
Looked at in Neo (host *.w8-s1.localhost:5811, one host per role so each keeps its own cookie; clientWidth checked after the CDP width override). Playwright PNGs from pass 1 are in docs/screenshots/loop/<screen>/. Staff app has no Arabic locale (en, vi, es, zh, pt only), so my earlier "ar" run was English left-to-right on purpose; RTL is checked by setting dir=rtl, as the other specs do.
Neo checks done: desk 320/390 (overflow, h1, small controls on all 9 paths), 744 (all 9 paths), all roles 320 (reached pages only, some read before render, rerun partly); manager/owner/revenue/hk/kitchen sign-in and access pages at 390; RTL at 390 on bookings/new, bookings, calendar, inbox, messages, kiosk, today (no overflow); vi on bookings at 390.
Not fully done: a 1280 Neo run of every role (two runs timed out), vi/es/zh on every screen, 320 screenshots of every screen.

| screen | element | finding | FIX/SKIP | where |
| --- | --- | --- | --- | --- |
| today (desk) | page header, New booking | ok | ok | |
| today | Needs you now rows 390 | ok | ok | |
| today | In the house rows 390 | Leaves text crowded the button and name | FIX leaves is a detail line | today/+page.svelte |
| today | Open balances card | ok (label already fixed in round 1) | ok | |
| today (manager) | Decisions "Nothing needs attention" under Refunds waiting | contradiction | FIX "No other decisions." | AttentionPanel |
| today (manager) | Open Rooms / Open Issues / See the plan | indented quiet buttons | FIX bordered | ManagerToday |
| today (revenue) | Open Suggestions link | browser blue | FIX base link rule matched [class] only; every Svelte component link got the browser colour | base.css |
| today (revenue) | Why side panel | readable, closes with Esc | ok | |
| today (hk) | Your rooms card | works, one link | SKIP | |
| inbox | tab bar, filter rows, cards | cards narrower than tab bar | FIX cap removed | inbox |
| inbox | item panel: close reason + Close above the message | FIX moved below reply and other actions | inbox |
| inbox | More menu (snooze) | item and hint repeated twice when past target; menu opens, shows item, Esc closes | FIX one item "Snooze" with one hint | inbox |
| inbox | toast "The reply is sent." | above bottom nav, readable | ok | |
| inbox/services | empty state | fine | ok | |
| messages | hint lines | 3 lines far apart | FIX grouped | messages |
| messages | rows, toggles, View buttons | ok | ok | |
| calendar | header, filters, grid | ok | ok | |
| calendar | hover card (focus) | opens, not clipped | ok | |
| calendar | one-night cell names "Quinn ..." | cut off; hover card has the name | SKIP | |
| bookings | status chips 390 | "Checked / in" broke | FIX chips | Segmented |
| bookings | rows 390 | tall gaps | FIX | bookings |
| bookings | search focus ring on load | heavy ring | FIX no autofocus | bookings |
| bookings | past-start Confirmed rows | no flag | FIX "Arrival passed" badge | bookings |
| bookings/new | Room type / Rate plan | labels broke mid-word | FIX chips | RoomLine |
| bookings/new | monthly plans for 1 night | offered | FIX filtered by min/max nights | RoomLine |
| bookings/new | footer buttons 390 | lone button right | FIX | SidePanel |
| bookings/new | h1 | missing | FIX hidden h1 | new/+page |
| bookings/new | RTL 390 | mirrored, no overflow | ok | |
| room picker (Assign room) | listed occupied rooms | FIX lists the server's free rooms | ReservationPanel |
| kiosk | stale box title | repeated name | FIX | kiosk |
| kiosk | keypad, wrong PIN error, clock-out confirm, done screen (PIN set through the API as manager) | all fine at 390 | ok | |
| welcome | step 1 to 8 at 390 | step 3 Prices crashed to "The page is not answering" (props_invalid_value, bind on an unset price) | FIX | StepPrices |
| welcome | step 8 list | seven identical "Go to this step" | FIX hidden step name | StepGoLive |
| welcome | owner demo: country empty | seed | SKIP, owner decision |
| stay/[code] | room code page and booking code + last name sign-in | dates showed 2026-12-06 | FIX short date in guest language | MyStay |
| stay/[code] | "Policies and terms" quiet button indented | SKIP (guest theme) |
| no-access (hk, kitchen, revenue) | /bookings said "You cannot open this page" | FIX name Bookings | nav.ts |
| shell | rail name "Hotel Riverside..." cut | section 9 | SKIP |
Same unset-bind class (bind:value on a record entry, may crash when the entry is missing) was not checked or fixed in meals (CloseMealPanel, MealsBlock, ServeView), extras and limits pages (other sections).

## Follow-up 2 by-eye log (Neo, w8-s1.localhost:5811, demo data)
- 1280, all six roles, 9 desk paths and 4-6 paths for other roles: no overflow, one h1, no raw keys; denied screens read "You cannot open <Page>".
- vi, es, zh-Hans at 390 on today, inbox, messages, calendar, bookings, bookings/new, kiosk: no overflow, h1 translated, no raw keys.
- 744 messages and calendar: no overflow; calendar filters stack (search, room type chips, source, status), day list readable.
- Today Assign room picker: lists only free rooms, clean first, dirty marked (test: ReservationPanel.test.ts).
- Field unset-bind crash fixed at the root (Field.svelte); CloseMealPanel, MealsBlock, ServeView, extras and limits could not be made to crash.
- Not looked at in Neo this round: inbox offline state and server error states (covered by inbox-offline spec only).

## Round 3 (owner checklist, after merging integrate-wave8)
Merge was clean. Neo, desk role, demo data. Automated probes plus by-eye shots.
- Scroll to bottom, covered last rows, overflow: none at 390, 744, 1024 on today, inbox, inbox/services, messages, calendar, bookings, bookings/new, kiosk.
- Button rows: no misaligned or orphaned buttons found at 390, 744, 1024 on today, calendar, bookings, messages, inbox, bookings/new.
- Rows: bookings is paged at 25 with a Show 25 more button, calendar day list shows 21 rows. Left as is.
- Number format: deposit take/apply/refund, payment amount and welcome price fields were plain digits. Now they group thousands as you type and show the currency sign (tests added). Guests and room counts are small whole numbers and stay plain. Date fields use the browser's own date control, so their format follows the browser language.
- More sheet on a phone: Help and Sign out were centred while every other row starts at the left edge. Now left-aligned on the same edge as the account lines.
- Today Open balances: the Open Payments action was a bare text link; now a secondary button.
- Tried and reverted: moving the room number beside the guest name on In the house rows (it touched the action button).
- Not fixed: hotel name cut to "Hotel Riverside Da ..." in the top bar on a phone (shell, section 9). Phone rows in tables use 3 to 4 lines per row (DataTable layout shared by all sections).
- Not run: /design:design-critique and /ui-design-review:polish skills as skills (the browser was shared with other agents and slow); the checks above were done by hand against the checklist.
