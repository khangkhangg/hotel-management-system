# Hotel PMS journeys, version 2

Status: written 2026-11-25. Replaces the data in `docs/journeys.html` (version 1, five journeys, written before the audit rounds). Targets come from `docs/target-model.md`. "Today" counts are read from code in `docs/research/internal-gap-review.md` and are plus or minus one click. A click budget counts clicks and taps, not typing. A journey passes only when an end-to-end test finishes it inside the budget.

How to read a row: **Trigger** starts it. **Today** is the current path and its clicks. **Target** is the path in the target model. **Budget** is the most clicks allowed. **Done when** is what the person sees at the end.

## Front desk (Lan, Mai)

| ID | Journey | Trigger | Today | Target | Budget | Done when |
| --- | --- | --- | --- | --- | --- | --- |
| F1 | Start the shift | Sign in | Calendar, then Arrivals, then Messages, then Payments: 4 screens | Today: needs you now, arriving, in the house, rooms not ready, money to collect | 0 clicks to know | The first screen says who needs attention and why |
| F2 | Check in, room ready, nothing owed | Guest at the desk | Arrivals row, Check in: 2 | Today row, Check in | 1 | Row moves to In the house |
| F3 | Check in, no room yet | Guest at the desk | Row, panel, pick room, Assign, Check in: 5 to 6 | Row, panel opens, footer "Assign 101 and check in" | 2 | Guest has a room and is checked in |
| F4 | Check in and take payment | Guest owes | Row, panel Money tab, pay, back, Check in: 4 to 5 | Panel footer "Take payment and check in" | 2 | Balance zero, checked in |
| F5 | Walk-in | Guest without a booking | New booking dialog, 7 fields, save, open, assign, pay, check in: 10 to 14 | `n`, one form (name, nights, room type auto-picked, price shown), "Book and check in" | 4 plus typing | Booked, roomed, paid or owing, checked in |
| F6 | Phone call about a booking | Phone rings | Guests, search, open: 3 | `/`, type name or code, Enter | 2 | Stay panel open |
| F7 | Change a stay | Guest wants another room or night | Calendar drag, or panel Change stay: 4 to 5 | Drag the bar, price change dialog, confirm, Undo toast | 3 | New dates or room, new total told |
| F8 | Extend or shorten | Guest decides at breakfast | Same as F7 | Drag the end of the bar | 2 | Done and priced |
| F9 | Check out | Guest leaving | Row, Check out: 2 (4 with balance) | Today row "Settle and check out" | 2 | Room goes to dirty, invoice available |
| F10 | Late check-out | Guest asks | Alert only, no action | Panel menu "Late check-out until 14:00", fee shown | 3 | Time set and fee on the folio |
| F11 | Guest message | Message arrives | Messages, open, type, send: 4 | Inbox (or Today row), template, send | 3 | Guest answered, row clears |
| F12 | Cancel with fee | Guest cancels | Panel, Cancel, confirm: 3 | Panel menu Cancel, fee preview, confirm, Undo | 3 | Rooms back to inventory, fee on folio |
| F13 | No-show | Guest never came | Alert or panel: 2 to 3 | Today row, "Mark no-show" (or automatic after cut-off, switchable) | 1 | Fee charged, room released |
| F14 | End of shift | Shift ends | Payments list only, on paper | Money, End of day: per-method totals, who took what, counted cash, Close | 3 | Day closed and locked |
| F15 | Register a foreign guest | Passport at the desk | Not possible | Panel Documents: scan or type passport, stay registration record | 3 | Registration saved and exportable |

## Manager (Daniel)

| ID | Journey | Trigger | Today | Target | Budget | Done when |
| --- | --- | --- | --- | --- | --- | --- |
| M1 | Start of day | Sign in | Overview: alerts, tiles, lists | Today: decisions, stuck today, arrivals, rooms and people, complaints | 0 | First row is the thing that costs most if ignored |
| M2 | Approve or reject a refund | Refund waiting | Overview or Payments: 2 to 3 | Today row, Approve | 1 | Refund decided, guest told |
| M3 | Room not ready for an arrival | Alert | Overview, Rooms: 3 to 4, no assign | Today row, "Send to Tuan" (assign task) | 2 | Housekeeper has it on their phone |
| M4 | Handle a complaint | Guest complains | Four screens, 8 or more clicks | Inbox thread with stay summary, "Create issue" and "Offer refund" in the same panel | 4 | Guest answered, issue linked, refund decision filed |
| M5 | Cover a gap | Someone is absent | Not possible | Rooms board by person, drag a room to another person | 2 | Tasks reassigned |
| M6 | Close the day | Evening | Payments list, paper | Money, End of day review and close | 3 | Closed, differences noted |
| M7 | Weekly numbers | Monday | Reports: one CSV | Today widgets and Money export, occupancy, ADR, RevPAR | 2 | The week against the last |

## Owner (Linh)

| ID | Journey | Trigger | Today | Target | Budget | Done when |
| --- | --- | --- | --- | --- | --- | --- |
| O1 | Morning look | Opens the app | Overview: decisions, month, 14 nights, changes | Today for the owner, same content, shorter | 0 | She knows if anything needs her |
| O2 | Decide a large refund or a risky booking | Decision waiting | Overview then Payments or Risk: 2 to 3 | Today row, Approve or Reject, reason shown | 1 | Decision filed |
| O3 | See who changed what | A surprise | Activity: 1 | Setup, Activity, search and staff filter | 2 | The change and the person found |
| O4 | Give or remove access | New hire or leaver | Staff: 3 | Setup, Staff, invite or deactivate | 3 | Access changed and logged |
| O5 | Change a price strategy | Season change | Rates, Rate plans, Yield: 3 screens | Prices tabs | 4 | Rule or rate saved, effect shown first |
| O6 | Update the public site | New photos | Booking site, Site content, Branding: 3 screens | Setup checklist items | 3 | Site updated, languages flagged |
| O7 | Compare properties | Several hotels | All properties | Property switcher and group Today | 2 | Side by side numbers |

## Revenue (Rita)

| ID | Journey | Trigger | Today | Target | Budget | Done when |
| --- | --- | --- | --- | --- | --- | --- |
| R1 | Daily pace check | Sign in | Rates, with booked share | Prices home: next 30 days, price, booked share, rules, suggestions waiting | 0 | She sees where nights are thin |
| R2 | Raise a weekend | Weekend filling | Rates side panel: 4 | Select Fri and Sat in the grid, price, effect line, save | 3 | New price and its effect shown |
| R3 | Apply a suggestion | Suggestion waiting | Price suggestions: 3 | Prices, Suggestions row, Apply | 1 | Rate changed, channels told |
| R4 | Close a night or set a minimum stay | Event in town | Rates: 4 | Select nights, rules, save | 3 | Restriction saved |
| R5 | Fix a channel problem | Alert | Sync log, Channels: 2 | Prices, Channels tab with the error and Fix | 2 | Channel in sync |
| R6 | Create a promo | Campaign | Promo codes: 3 | Prices, Promos | 3 | Code live, limits shown |
| R7 | Check parity | Weekly | Channels parity | Prices, Channels, parity table | 2 | Differences listed |

## Housekeeping (Tuan)

| ID | Journey | Trigger | Today | Target | Budget | Done when |
| --- | --- | --- | --- | --- | --- | --- |
| H1 | Start the shift | Phone in hand | Rooms list, no "mine" | My rooms: my cards, arrivals first | 0 | The next room is on top |
| H2 | Clean a room | Room finished | Row, Mark clean: 1 to 2 | One tap on the card | 1 | Room clean, front desk sees it |
| H3 | Send for inspection | Needs a check | 1 | One tap | 1 | Inspector notified |
| H4 | Report a problem | Broken lamp | Rooms, Issues: 3 | Card, Report, photo, send | 3 | Ticket with room and photo |
| H5 | Do not disturb or refused service | Guest sign on door | Not possible | Card, status Do not disturb or Refused, reason | 2 | Front desk and manager see it |
| H6 | Log a lost item | Item found | Lost and found: 3 | Card, Lost item, photo, save | 3 | Item logged with room |
| H7 | Work with poor signal | Basement corridor | Not possible | Cached list, taps queue and sync | 0 extra | Nothing lost |

## Guest (Ana)

| ID | Journey | Trigger | Today | Target | Budget | Done when |
| --- | --- | --- | --- | --- | --- | --- |
| G1 | Book direct | Searches | Public booking page | Same, with taxes, cancel rule and pay now or at hotel | 6 | Confirmation by email |
| G2 | Manage a booking | Email link | Manage page: view, cancel, message | Same, plus change dates request | 3 | Change or cancel done, rule shown |
| G3 | Check in online | Day before arrival | Not possible | Link: registration form, passport photo, arrival time, requests, signature | 5 | Registration saved, desk sees it as ready |
| G4 | Ask the hotel something | Question | Manage page message | Message on the manage page, answer by email and later Zalo or WhatsApp | 2 | Answer in the thread |
| G5 | Review the stay | After check-out | Review page | Same, with a one-tap star rating in the email | 2 | Review recorded |

## Whole-product journeys

| ID | Journey | Steps | Budget |
| --- | --- | --- | --- |
| X1 | A new hotel starts | Sign up, Setup checklist: property, rooms, rates, staff, site, payments | 40 clicks to first booking, no manual |
| X2 | A booking from an OTA arrives | Channel imports it, it shows as unassigned, Today lists it, desk assigns | 0 clicks to see, 2 to room |
| X3 | A day from morning to close | F1, F2, F4, F9, F11, F14 | Each inside its budget |

## Rules for these journeys

1. A journey has an end-to-end test with its budget as an assertion.
2. A screen is built for a journey. A screen with no journey is a candidate to remove.
3. Housekeeping journeys are tested at 390 px wide, front desk at 1280 and 768.
4. Version 1 (`journeys.html`) stays as history. Do not edit it.

---

# Pain points and opportunities

Severity: 3 = blocks the job or loses money, 2 = slows the job every time, 1 = annoys. Evidence is from `docs/research/internal-gap-review.md` and audit rounds 5 to 5l. "Phase" points to the improvement plan (`docs/improvement-plan.md`).

## Front desk

| ID | Pain point (today) | Journeys | Sev | Opportunity | Phase |
| --- | --- | --- | --- | --- | --- |
| FP1 | Check-in with a room to give or money to take is 4 to 6 clicks across a row, a panel and two tabs. The footer button does not chain. | F3, F4 | 3 | One footer button that follows the stay: "Assign 101 and check in", "Take payment and check in". | 1 |
| FP2 | No search from anywhere. A phone call means Guests, then search, then open. | F6 | 3 | Global search on `/` for guest, code, phone, room. | 1 |
| FP3 | The day starts on four screens (Calendar, Arrivals, Messages, Payments). | F1 | 3 | Today: needs you now, arriving, in the house, rooms not ready, money to collect. | 2 |
| FP4 | A walk-in is 10 to 14 steps with a seven-field dialog. | F5 | 3 | One form, room type and price picked automatically, "Book and check in". | 2 |
| FP5 | No end of day. The desk cashes up on paper. | F14 | 3 | Money: End of day with per-method totals, who took what, counted cash, close and lock. | 3 |
| FP6 | A guest message that was read but not answered used to disappear from the lists. (Fixed in round 5l for the lists.) Still no templates, no WhatsApp or Zalo. | F11 | 2 | Inbox with templates and channels. | 4 |
| FP7 | Late check-out is only an alert. No action, no fee. | F10 | 2 | Panel menu action with the fee preview. | 3 |
| FP8 | Nothing can be undone: cancel, no-show, move, refund. | F7, F12, F13 | 2 | Undo toast with a 5 second window for every reversible action. | 1 |
| FP9 | Foreign guests need a registration record the app cannot store or export. | F15 | 3 (legal) | Documents tab: passport, registration, export for local police registration. | 5 |
| FP10 | One stay has six doors (calendar bar, Arrivals row, Guests panel, Messages thread, Payments row, alert). State can disagree between them. | all | 2 | One Stay panel, opened by id from anywhere. | 1 |
| FP11 | Drag on touch does nothing; bars cannot be moved on a tablet. | F7 | 1 | Day list on tablet, tap to open, panel form for changes. | 2 |

## Manager

| ID | Pain point (today) | Journeys | Sev | Opportunity | Phase |
| --- | --- | --- | --- | --- | --- |
| MP1 | Overview is half report. The decisions share the page with tiles and lists. | M1 | 2 | Today for the manager: decisions first, then stuck items. | 2 |
| MP2 | A room not ready for an arrival cannot be sent to a person. | M3, M5 | 3 | Assign control and "Send to Tuan"; the API already has `assigned_to`. | 2 |
| MP3 | A complaint touches four screens and 8 or more clicks. | M4 | 2 | Inbox thread with Create issue and Offer refund in the same panel. | 4 |
| MP4 | Daily screens (Arrivals, Messages, Payments) sit under More; Staff and Activity take main slots. | all | 2 | Menu of five: Today, Calendar, Inbox, Rooms, Money. | 6 |
| MP5 | Reports is one CSV. No occupancy, ADR, RevPAR, pickup. | M7 | 2 | Weekly numbers on Today and Money, with export. | 5 |
| MP6 | No night audit or close review. | M6 | 3 | End of day review and approve. | 3 |

## Owner

| ID | Pain point (today) | Journeys | Sev | Opportunity | Phase |
| --- | --- | --- | --- | --- | --- |
| OP1 | 23 to 26 screens grouped by data type, not by job. | all | 3 | Five menu items, Staff and Activity inside Setup. | 6 |
| OP2 | Setup is spread over eight screens, no checklist. A second hotel starts from nothing. | X1 | 2 | Setup checklist with progress and a sample-data option. | 6 |
| OP3 | Rates, plans, yield, suggestions, promos and channels are six screens for one job. | O5 | 2 | Prices with tabs. | 6 |
| OP4 | All 16 alerts wait for a click. Nothing is done for her. | O1 | 2 | Switchable automatic actions (no-show after cut-off, review request). | 4 |
| OP5 | No invoice or VAT e-invoice. | O2 | 3 (legal) | Invoices tab in Money through a provider. | 5 |

## Revenue

| ID | Pain point (today) | Journeys | Sev | Opportunity | Phase |
| --- | --- | --- | --- | --- | --- |
| RP1 | Prices, plans, rules, suggestions, promos, channels and sync log are separate screens. | R1 to R7 | 2 | One Prices screen with tabs; home is the next 30 days. | 6 |
| RP2 | Suggestions apply row by row with no guard rails shown. | R3 | 2 | Min and max rates, apply checked, effect line first. | 3 |
| RP3 | No calendar-style bulk edit. | R2, R4 | 2 | Select nights in the grid, edit in the side panel. | 3 |
| RP4 | A channel error is found in a log, not fixed where it shows. | R5 | 2 | Fix button on the channel row. | 3 |
| RP5 | No derived rates or packages. | O5 | 1 | Later phase. | 8 |

## Housekeeping

| ID | Pain point (today) | Journeys | Sev | Opportunity | Phase |
| --- | --- | --- | --- | --- | --- |
| HP1 | A room list for everyone. No "mine". | H1 | 3 | My rooms; the API has `assigned_to`. | 2 |
| HP2 | No offline use; a basement corridor loses taps. | H7 | 2 | Cached list, queued taps, sync when back. | 4 |
| HP3 | No do-not-disturb, refused service or inspection checklist. | H3, H5 | 2 | Extra statuses with reasons and a short checklist. | 4 |
| HP4 | Report a problem takes three screens and has no photo. | H4 | 2 | Two taps and a photo from the card. | 2 |
| HP5 | Phone layout is checked less than desktop in every audit round. | all | 2 | Phone tests at 390 px for every housekeeping journey. | 2 |

## Guest

| ID | Pain point (today) | Journeys | Sev | Opportunity | Phase |
| --- | --- | --- | --- | --- | --- |
| GP1 | No online check-in, so every guest fills forms at the desk. | G3 | 3 | Link with registration, passport photo, arrival time, signature. | 5 |
| GP2 | The manage page cannot ask for a date change. | G2 | 2 | Change request that the desk sees as a task. | 4 |
| GP3 | Only email for messages; no Zalo or WhatsApp. | G4 | 2 | Channel adapters into the Inbox. | 8 |
| GP4 | Review is a page, not a one-tap star in the email. | G5 | 1 | One-tap star email. | 4 |

## Across roles

| ID | Pain point | Sev | Opportunity | Phase |
| --- | --- | --- | --- | --- |
| XP1 | No test measures a journey. Polish passed screens that took too many clicks. | 3 | Click budgets as end-to-end test assertions. | 1 |
| XP2 | Browser checks of populated states were thin; seeded hotels have no messages, channels or payments. | 2 | A rich demo hotel seed for tests and mockups. | 1 |
| XP3 | Mixed patterns: side panel, dialog, full page, inline details for forms. | 2 | One pattern rule: details in the side panel, decisions in a dialog. | 1 |
| XP4 | Jargon: Yield rules, Chain plans, Review queue, Sync log, parity. | 1 | A language pass with a glossary. | 6 |
