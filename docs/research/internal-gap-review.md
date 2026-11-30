# Internal gap review: design philosophy, structure and features

Date: 2026-11-25. Read-only audit of `C:\Projects\Hotel PMS` (branch `milestone-2-core-pms`). No source file was changed.

How this was done, and what I could not verify:

- Read in full: `docs/personas.md`, `docs/design-system.md`, `web/src/lib/nav.ts`, `+layout.svelte`, `TopBar.svelte`, `ReservationPanel.svelte`, Arrivals page. Read in part: `docs/ux-audit.md` (first 200 lines plus open-item lines), Overview, Rooms, Issues, Calendar, `BookingDialog`, `alerts/checks.go`.
- Endpoints come from a grep of `HandleFunc` in `api/internal`. The output was cut at about 250 lines, so a few routes may be missing.
- Click counts are read from code, not measured in a browser. Treat them as plus or minus one.
- I did not open the running app. Screens I only skimmed (Rates, Pricing, Yield, Channels, Reviews, Site content) are rated from `personas.md` and the route list.

---

## Short answer: why the owner is still unhappy

Three polish rounds fixed how each screen looks. The product is still 30 separate screens that each report on one table, not a hotel day. A stay is reached through 6 different doors, there is no search across the app, no shift view, no end-of-day, and the system does almost nothing by itself: 16 alert kinds propose an action and wait for a click. The design system says "lead with the one thing this role came to do" once (rule 4.1) and spends the other 200 lines on radii, spacing and tokens.

---

## A. Is there a design philosophy?

Verdict: mostly visual rules. There is one real principle and a few fragments. A hotel philosophy is missing.

Lines that are visual or mechanical (the bulk of the file):

| Where | Quote | Type |
| --- | --- | --- |
| Section 1 | "Radius: Badge: full. Control ... 12px. Card: 16px." | visual |
| Section 1 | "Type scale: 12, 14, 16, 20, 28 px only." | visual |
| Section 1 | "Spacing: 4px grid" | visual |
| Cards 2 | "Every card has a 1px border, a 16px radius, 16px padding and no shadow." | visual |
| Section 5 | "More than 3 text sizes on one screen." | visual |
| Section 6 | "Do not use gradients, glows, blurred blobs, side stripes or heavy shadows." | visual |
| Section 6.13 | "Do not ship a screen that has not passed `tokens.test.ts`, the axe test, the overflow test and `ai-design-check`." | the only gate is visual and technical |

Lines that come close to a philosophy, and where they are lost:

| Quote | Where | Problem |
| --- | --- | --- |
| "Lead with the one thing this role came to do or decide. Everything else is quiet and one click away." | 4.1 | Right idea, but it is rule 1 of 13 next to "use logical CSS properties", and no test enforces it. |
| "Smart defaults fill every field they can" | Form 4 | Good, applies to forms only, not to flows. |
| "A change that affects money, rooms or prices shows its effect before saving" | Form 7 | Good, not tested. |
| "Toast ... offers Undo where the action can be undone" | Components | Written, not built. Section 7 lists undo as "Open". |
| "Global search (header) jumps to a guest, a booking or a room." | Search 5 | Written, not built. `TopBar.svelte` has no search. |
| "Shortcuts for search (`/`), new booking (`n`), close panel (`Esc`)" | Section 7, "Next" | Not built. Only Escape handlers exist (`CalendarGrid.svelte`, `HoverCard.svelte`). |
| "Each role's home screen ... must show that role's decisions first" | `personas.md` 3 | Role-aware and good, but it orders a report. It does not define a finished job. |

`personas.md` is the best document. Its screen table still gives most screens a "main action" that is a form submit ("Save", "New code", "Choose the period"), not a finished job.

Philosophy statements that are missing (each one is a test a screen could fail):

1. Work happens in one place: a stay is opened in one panel and everything about it is done there.
2. The next action is always obvious and chains: assign room, then pay, then check in, without leaving the panel.
3. The screen follows the shift: morning, afternoon and night have different first screens. Nothing in the code knows the time of day except alert hours (`checkInHour`, `checkOutHour`).
4. A job has a click budget. "Under a minute" is written in `personas.md`, but ux-audit round 5g admits "the one-minute flow with payment is still three steps".
5. What the system can do by itself, it does. Missing. Alerts only propose.
6. One fact lives in one place and is edited there. A stay is edited from Arrivals, Calendar, Guests, Messages, Payments and Alerts.
7. Every action can be undone, or says why not. Undo is "Open".
8. A new hotel can start without a manual. No onboarding (grep for onboard, wizard in `web/src`: nothing).
9. The phone is a first-class surface for housekeeping. Stated in section 2, but "phone and tablet not checked by eye" repeats in the audit rounds.
10. The language of the floor, not of the system. Partly done by hand ("Report a problem"); the glossary is "Next".
11. Jobs are verified, not pixels only. No test measures clicks per job.

---

## B. Jobs of a normal day, per role

Possible: yes, partly, no. Clicks: approximate, from the role's home screen, counting buttons not typing.

### Front desk (Lan, Mai). Home: Calendar

| Job | Possible | Screens | Clicks | Notes |
| --- | --- | --- | --- | --- |
| Check in, room ready, nothing owed | yes | Arrivals | 2 | Row button `check-in`, `arrivals/+page.svelte` 104-110. Best flow in the app. |
| Check in, no room yet | yes | Arrivals, panel | 5 to 6 | "Assign room", panel, pick in dropdown, "Assign", then "Check in" in footer (`ReservationPanel` 196-202, 305). Assign does not chain to check-in. |
| Check in with payment | yes | Arrivals, panel money tab | 4 to 5 | "Take payment" opens the panel, amount prefilled (line 64), submit, back to booking tab, "Check in". |
| Walk-in | partly | Arrivals or Calendar, BookingDialog, panel | 10 to 14 | "New booking" dialog (dates, type, plan, adults, name, email, phone), save, open stay, assign, pay, check in. No one-step walk-in. |
| Check out, balance zero | yes | Arrivals | 2 | |
| Check out with balance | yes | Arrivals, panel | 4 | "Settle", take payment, then "Check out". |
| Room change | partly | Calendar or panel | 5 to 6 | `<details>` "Change stay", room of the same type only, Save (lines 205-218). No upgrade with price change. |
| Extend stay | yes | Calendar or panel | 4 to 5 | Edit departure in the same form; price recalculated. |
| Late checkout | partly | alert only | n/a | `late_checkout` alert (`checks.go` 22). No "grant until 14:00 and charge" action. |
| Group booking | partly | BookingDialog | 8+ | Up to 10 room lines (`MAX_ROOMS`). No block, no rooming list, no master folio. `/group` is the multi-property view. |
| Split payment between payers | partly | panel | 2 per payment | Many payments on one folio work. One folio per stay, so no split bill. |
| Deposit | partly | panel | 3 | Just a payment. No deposit rule, state or reminder. |
| Refund | yes | panel, Payments | 4 | Request in panel, decision on Payments. |
| No-show | yes | Arrivals, panel, alert | 2 to 3 | `/no-show`. No fee charge. |
| Cancel with fee | partly | panel | 3 | Dialog names the effect; I found no fee line (unverified in `booking/handlers.go`). |
| Key issue | no | none | n/a | No door-lock or key concept in `api/` or `web/src`. |
| Check room is ready | yes | Arrivals | 0 | "Not ready" badge, line 90. |
| Reply to a guest | yes | Messages or panel thread | 3 | In-app thread only. No WhatsApp, Zalo or email-in. |
| Find a guest by name, phone, code | partly | Guests | 3 | Guests search only. No global search. |
| End-of-day cash-up | no | Payments | n/a | Taken-today list only. ux-audit 5k: no per-method totals, no "taken by", no span over midnight. |

### Manager (Daniel). Home: Overview

| Job | Possible | Screens | Clicks | Notes |
| --- | --- | --- | --- | --- |
| See what is stuck | yes | Overview | 0 | Alerts first. |
| Approve or reject a refund | yes | Overview or Payments | 2 to 3 | `/api/refunds/{id}/approve`. |
| Fix a room not ready for an arrival | partly | Overview, Rooms | 3 to 4 | The alert shows it. No "prioritise this room" action to housekeeping. |
| Move a stay | yes | Calendar | 4 | |
| Answer a complaint | partly | 4 screens | 8+ | audit journey: Overview, Issues, Messages, Payments, Activity. |
| Reply to a review | yes | Reviews (under More) | 3 | |
| Assign a task to a person | no in UI | none | n/a | `assigned_to` accepted by the API (`housekeeping/handlers.go` 182). No control on Rooms. |
| Daily report | partly | Reports | 3 | One reservations CSV (`reports/+page.svelte` 24). |
| Night audit | no | none | n/a | |

### Owner (Linh). Home: Overview

| Job | Possible | Screens | Clicks | Notes |
| --- | --- | --- | --- | --- |
| Month vs last month, next 14 nights | yes | Overview | 0 | |
| Decide a risky booking | yes | Overview alert, `/risk` | 2 to 3 | |
| Approve a large refund | yes | Overview, Payments | 2 to 3 | |
| See who changed what | yes | Activity | 1 | Search and staff filter. |
| Invite or deactivate staff | yes | Staff | 3 | Roles fixed at 5; no permission editor seen. |
| Change a rate | yes | Rates (under Revenue's menu; owner via More) | 4 | |
| RevPAR, ADR, pickup | no | none | n/a | |
| Compare properties | partly | All properties | 1 | Not read in depth. |

### Revenue (Rita). Home: Rates

| Job | Possible | Screens | Clicks | Notes |
| --- | --- | --- | --- | --- |
| Raise a weekend rate | yes | Rates | 4 | Side panel, equal nights folded. |
| Close a night, min stay, closed to arrival | partly | Rates | 4 | I did not find min-stay or CTA fields (unverified). |
| Apply a price suggestion | yes | Price suggestions | 3 | Reason shown. |
| See how full those nights are | partly | Rates | 0 | `personas.md` 3 calls this "gap: not shown yet". |
| Create a promo code | yes | Promo codes | 3 | |
| Plan with derived rate | no | Rate plans | n/a | No derived rates found. |
| Check a channel problem | yes | Sync log, Channels | 2 | `channel_trouble`, `price_parity` alerts. |
| Change a rate on an OTA | partly | Channels | 4 | Push exists; 11 managers wait for vendor approval. |

### Housekeeping (Tuan). Home: Rooms

| Job | Possible | Screens | Clicks | Notes |
| --- | --- | --- | --- | --- |
| See rooms to clean, arrivals first | yes | Rooms | 0 | `cleaningOrder`. |
| Start or finish a room | yes | Rooms | 1 to 2 | |
| Send for inspection | yes | Rooms | 1 | |
| Report a broken lamp | yes | Rooms, Issues | 3 | "Report" link keeps the room. |
| See my own tasks | no | none | n/a | Assignment has no UI. |
| Log a lost item | yes | Lost and found | 3 | |
| Work without signal | no | none | n/a | Section 7 "Poor connection ... Open". |
| Do-not-disturb, refused service | no | none | n/a | Statuses are clean, dirty, inspect, out of order only. |

---

## C. Navigation and information architecture

From `web/src/lib/nav.ts`. The main menu has 5 items; every other screen is under "More", grouped Hotel, Prices and money, Online and guests.

| Role | Main menu | Under More | Reachable | Home |
| --- | --- | --- | --- | --- |
| Owner | Overview, Calendar, Payments, Staff, Activity | 21 | 26 | Overview: decisions plus report |
| Manager | Overview, Calendar, Rooms, Staff, Activity | 18 | 23 | Overview |
| Front desk | Calendar, Messages, Arrivals, Guests, Payments | 1 | 6 | Calendar: work surface |
| Revenue | Rates, Rate plans, Channels, Sync log | 4 | 8 | Rates: work surface |
| Housekeeping | Rooms, Issues, Lost and found | 0 | 3 | Rooms: work surface |

Findings:

1. The owner and manager have 23 to 26 screens, grouped by data type, not by job.
2. The manager's five slots go to Staff and Activity (weekly) while Arrivals, Messages and Payments (daily) sit in More.
3. Overview is the only home that is half a report. The others are work surfaces.
4. Global search: none. `TopBar.svelte` holds property switcher, "Viewing as", bell, name, sign out.
5. Keyboard shortcuts: none beyond Escape. Command palette: none.
6. Bulk actions: only "Apply the checked prices". No bulk check-in, clean, message or rate change.
7. Undo: `toasts.show` accepts an `undo` callback (`rooms/+page.svelte` 58). Cancel, no-show, refund and move are not undoable.
8. Notification bell and SSE exist. Unread counts in the menu are "Not done" (ux-audit).
9. Property switcher shows only when there is more than one property. Good.

---

## D. Feature list review

### D1. What exists

| Screen | What it does | Main endpoints |
| --- | --- | --- |
| Overview `/` | Alerts, room tiles, money vs last month, 14-night bars, recent staff changes | `/api/calendar`, `/api/payments`, `/api/activity`, `/api/alerts` |
| Calendar | Rooms by days, drag to book or move, bookings without a room | `/api/calendar`, `/api/reservations`, `/{id}/assign|move|reschedule`, `/api/availability`, `/api/quote` |
| Arrivals | Arrivals, in house, departures; check in/out; guest messages; alerts | `/{id}/check-in|check-out|no-show` |
| Reservation panel | Room, dates, cancel, no-show, folio, payments, refund, extras, notes, thread | `/api/reservations/{id}`, `/folio`, `/api/folios/{id}/payments|lines`, `/api/payments/{id}/refunds`, `/{id}/extras|notes|messages|cancel|cancel-risk` |
| Guests | Search, panel, book again | `/api/guests`, `/api/guests/{id}` |
| Messages | Thread per stay | `/api/messages`, `/api/reservations/{id}/messages` |
| Payments | Taken, owed, refund decisions | `/api/payments`, `/api/refunds/{id}/approve|reject`, `/api/refund-limits` |
| Rooms | Cleaning list, status, add room and type | `/api/rooms`, `/api/room-types`, `/api/housekeeping/tasks`, `/api/rooms/{id}/status` |
| Issues, Lost and found | Maintenance tickets, found items | `/api/maintenance-tickets`, `/api/lost-items` |
| Extras | Add-ons | `/api/extras` |
| Rates, Rate plans, Chain plans, Promo | Prices, plans, shared plans, codes | `/api/rates`, `/api/rate-plans`, `/api/rate-plan-templates`, `/api/promo-codes`, `/api/price-limits` |
| Yield rules, Price suggestions | Auto close rules, suggested prices with reason | `/api/yield-rules`, `/api/price-suggestions`, `/api/competitor-rates` |
| Channels, Sync log | Connect, test, push, parity, log | `/api/channel`, `/api/channel/{map,sync,test,parity,providers,remote,log,yield-preview}` |
| Reports, Payouts | One CSV, payouts | `/api/reports/reservations.csv`, `/api/payouts` |
| Reviews, Review queue | Reply or hide reviews, risky bookings | `/api/reviews`, `/api/risk` |
| Booking site, Site content, Branding | Public page, text, photos, translation | `/api/site/*`, `/api/public/*` |
| Staff, Activity | Users, invites, audit | `/api/staff`, `/api/staff/invites`, `/api/activity` |
| Guest booking and manage pages | Search, quote, book, pay (VNPay), manage, cancel, message, review, reconfirm, waitlist | `/api/public/{slug}/*`, `/api/manage/{token}/*`, `/api/reconfirm`, `/api/webhooks/{provider}` |
| Alerts | 16 kinds: unassigned_arrival, room_not_ready, unpaid_arrival, unpaid_departure, late_checkout, likely_no_show, out_of_order_clash, repeat_issue, returning_guest, refund_waiting, paid_late, booking_review, reconfirm_missing, price_parity, channel_trouble, tag_not_answered | `alerts/checks.go`, `/api/alerts*`, `/api/check-settings` |
| Account | Sign-in, Google, code, reset, organisations, view-as | `/api/sign-in*`, `/api/me`, `/api/organizations`, `/api/view-as` |

### D2. What a small hotel expects in 2026

Missing means a grep over `api/internal` and `web/src` found nothing relevant.

| Feature | Status | Evidence |
| --- | --- | --- |
| Reservation calendar, drag | present | `CalendarGrid.svelte`, `drag.ts` |
| Rate plans, cancellation rule | present | `/api/rate-plans` |
| Derived rates | missing | no hit (weaker evidence) |
| Packages | partial | Extras sold after booking, not bundled into a plan |
| Housekeeping board, assignment, mobile | partial | Rooms cleaning list; `assigned_to` in API, no UI; phone not checked by eye |
| Inspection checklist | missing | no model |
| Maintenance work orders | partial | `/api/maintenance-tickets`: no assignee, priority, photo, cost |
| Online check-in, pre-arrival form | missing | manage page: cancel, message, reconfirm only |
| Digital registration card, signature | missing | no "registration" hit |
| ID or passport capture | missing | no "passport" hit |
| Vietnam police and foreigner stay registration | missing | no hit. A legal duty locally, so the largest local gap |
| Invoice, VAT e-invoice | missing | no "invoice" hit. `/api/tax-rules` and the folio exist, so the tax lines are computed |
| End-of-day, night audit | missing | only comments in `payments/+page.svelte` 21, 29 |
| Split folios | missing | one folio per stay |
| Deposits | partial | pay now at booking (VNPay); no rule, state or reminder |
| City ledger, corporate accounts | missing | no hit |
| Group blocks, rooming list | missing | 10 lines in one dialog only |
| OTA import and two-way sync | partial | `channels/*`, parity, sync log; 11 managers pending approval; reservation import not confirmed |
| Taxes and fees | present | `/api/tax-rules` |
| Extras, POS | partial | `/api/extras`; no POS or minibar |
| Door-lock integration | missing | no hit |
| WhatsApp, Zalo | missing | no hit. In-app thread and system email (`mail/smtp.go`) only |
| Message templates | missing | "template" hits are rate-plan templates only |
| Automations | partial | 16 alert checks that propose; no scheduled messages, no auto no-show |
| Occupancy, ADR, RevPAR | partial | Overview shows occupancy and money; no ADR, RevPAR |
| Pickup, forecast | missing | no hit (adjacent: `/api/overbooking-hints`, `/api/cancel-risk`) |
| Report export | partial | one CSV |
| Audit log | present | `/api/activity`, `audit/chain.go` |
| Roles and permissions | partial | 5 fixed roles with `access.Permission`; no editor |
| Multi-property switcher | present | `TopBar.svelte`, `/api/properties` |
| Mobile app, offline | missing | responsive web only |
| Setup wizard, data import | missing | no hit |
| Guest profile (stays, notes, VIP) | partial | `/api/guests/{id}`; stay count "needs an API change" |
| Print layouts | missing | no `@media print`; section 7 "Print ... Open" |
| Real-time updates | partial | SSE for notifications and threads; calendar is manual |
| Languages | present | 9 draft languages in `web/messages/` |
| Payment methods | present | cash, card terminal, bank transfer, VNPay (`payments/vnpay.go`) |
| Refund approval limits | present | `/api/refund-limits` |

---

## E. Structural design gaps, ranked by daily friction

| Rank | Gap | Why it hurts | Evidence |
| --- | --- | --- | --- |
| 1 | No single place to work a stay. Check-in with payment is 4 to 6 clicks across a row, a panel and two tabs. The footer action changes by state but does not chain. | The most frequent desk job is the slowest. | `arrivals/+page.svelte` 104-120; `ReservationPanel.svelte` 196-202, 296-308; ux-audit 5g |
| 2 | No global search. Finding a guest by name, phone, code or room means Guests (3 clicks) or hunting the calendar. | A phone call is the most common interrupt. | `TopBar.svelte`; design-system Search 5 |
| 3 | No shift view and no end-of-day. Payments cannot span midnight and has no per-method or per-person totals. | Desk and manager close the day on paper. | ux-audit 5k; `payments/+page.svelte` 21, 29 |
| 4 | Screens report instead of act. Overview is half report, Reports is one CSV, Payouts, Sync log, Activity are lists. | Readers walk to another screen to act. | Overview lines 44-80; `reports/+page.svelte` |
| 5 | Owner and manager have 23 to 26 screens by data type. Daily screens are under More; five slots go to Staff and Activity. | Every job is one extra click and a guess. | `nav.ts` 48-70 |
| 6 | One stay, six doors: calendar bar, Arrivals row, Guests panel, Messages thread, Payments row, alert "Do it". Message links open Messages, not the thread (ux-audit 5g open). | Six paths to learn, state can disagree. | `arrivals` `open()` line 68; `GuestMessages.svelte`; `Thread.svelte` |
| 7 | The system proposes but does not do. All 16 alerts wait for a click. | Small hotels have few staff, automation is where time is saved. | `alerts/checks.go` 18-33; only 3 action kinds (`assign_room`, `open`, `no_show`) |
| 8 | Housekeeping is a room list, not a board for a person. No "mine", no offline. | Tuan works on a phone with poor signal. | `rooms/+page.svelte` 127-154; `housekeeping/handlers.go` 150-182 |
| 9 | Mixed patterns: side panel, dialog, full page, inline `<details>` for forms (change stay, refund), hover cards. The design system itself says forms are not inline and dialogs are only for decisions. | Learning cost. | `ReservationPanel` 205, 284 |
| 10 | No onboarding or setup. Setup is spread over Rooms, Rates, Rate plans, Staff, Channels, Booking site, Branding, Site content. | First-day abandonment. | no onboarding code |
| 11 | Jargon: Yield rules, Chain plans, Review queue, Sync log, Payouts, parity. "Stay", "booking", "reservation" mix (glossary "Next"). | New staff read it like a manual. | `nav.ts` labels; design-system section 7 |
| 12 | Populated states are unchecked: the sample hotel has no messages or channels, so those screens were never reviewed with data. | Real-life quality unknown. | ux-audit "Not done" for Messages, Channels |
| 13 | No invoice, no police registration, no ID capture. | Cannot run a Vietnamese hotel legally on this alone. | greps, D2 |
| 14 | No undo, no bulk. | A wrong refund or message cannot be taken back. | section 7; one `undo` use |
| 15 | Process drift: rounds repeat "phone and tablet not checked by eye" and 5k records a screen check done in a background tab. Pixels are tested, jobs are not. | Why polish does not make the owner happier. | `ux-audit.md` 5g, 5k |

---

## F. A simpler model

### F1. Principles

1. One screen per role for the shift: Today. 2. One panel for everything about a stay. 3. One calendar as the work surface. 4. One inbox. 5. One Money screen. 6. One Setup area. 7. Search from anywhere. 8. Do it for them when safe, and show Undo.

### F2. Seven concepts

| Concept | What it is | Replaces |
| --- | --- | --- |
| Today | A per-role checklist of the shift: arrivals, in house, departures, rooms to ready, money to collect, messages, decisions. Each row finishes in one click and shows the next. | Overview, Arrivals, "owed" part of Payments |
| Stay panel | One place for a reservation: room, dates, guest, money, extras, messages, documents, history. Opens from anywhere by id. One footer button that chains assign, pay, check in. | `ReservationPanel` plus the other five doors |
| Calendar | The main board, with header search that jumps to a stay. Bars show unpaid, no room, not ready. | Calendar, New booking dialog |
| Inbox | Messages, reviews and alerts needing a reply in one list, with templates and channels. | Messages, Reviews, Review queue |
| Money | Folios, payments, refunds, end-of-day close with per-method totals and who took what, invoices. | Payments, Payouts, parts of Reports |
| Rooms and tasks | Housekeeping board by person, with maintenance and lost items on the same list. Phone first. | Rooms, Issues, Lost and found |
| Prices and Setup | Prices: rates, plans, promos, rules, suggestions, channels and sync log as tabs. Setup: rooms, staff, site, branding, as a checklist. | about 14 screens |

### F3. Menus (4 to 5 items)

| Role | Items |
| --- | --- |
| Front desk | Today, Calendar, Inbox, Money |
| Manager | Today, Calendar, Inbox, Rooms, Money |
| Owner | Today, Calendar, Money, Prices, Setup (Staff and Activity inside Setup) |
| Revenue | Prices, Calendar (read only), Inbox (reviews) |
| Housekeeping | My rooms (report a problem and lost items inside) |

### F4. Merge, remove, add

| Do | What |
| --- | --- |
| Merge | Overview, Arrivals and owed-today into Today. Rates, Rate plans, Chain plans, Yield rules, Price suggestions, Promo codes, Channels, Sync log into Prices. Staff, Activity, Booking site, Site content, Branding into Setup. Messages and Reviews into Inbox. Issues and Lost and found into Rooms. |
| Remove | Review queue as its own screen (it becomes an Inbox item). Hover cards that carry facts. |
| Add first | Global search with `/`. Stay panel that chains the next step. Today per role. End-of-day close. Housekeeping assignment and "mine". Undo toast. |
| Add next | VAT e-invoice via a provider, guest registration with passport capture and the Vietnam stay-registration export, message templates and auto messages, deposit rule on rate plans, setup checklist, print layouts, offline for housekeeping. |
| Add later | Split folios and city ledger, group blocks, derived rates and packages, door lock, Zalo and WhatsApp, mobile app, pickup and forecast. |

### F5. Build order

| Step | Build | Why now | Why cheap |
| --- | --- | --- | --- |
| 1 | Global search in `TopBar` (guest, code, room, phone), keys `/`, `n`, `Esc` | Highest friction, no new data | `/api/guests` and `/api/reservations` exist; add one `q` route |
| 2 | Chained stay panel: after assign the footer becomes "Check in"; "Take payment and check in" in one button | Front desk from 5 clicks to 2 | Panel and endpoints exist |
| 3 | Today per role from alerts, arrivals, rooms and payments, with row actions | Fixes the report-versus-work problem | Reuse `AttentionPanel` and Arrivals logic |
| 4 | Housekeeping assignment, "my rooms", phone layout, offline cache | Uses the existing `assigned_to` field | API done |
| 5 | End-of-day: per-method totals, taken by, close and lock | The desk cannot finish a day today | Needs `taken_by` and a close table |
| 6 | Undo for cancel, no-show, move, room status | Makes step 7 safe | `toasts.show` already takes `undo` |
| 7 | Switchable automatic actions: no-show after cutoff, room-ready message, review request after check-out | Alerts become work done | `alerts/checks.go` already finds each case |
| 8 | Merge navigation into Prices, Setup, Inbox | After Today exists | `nav.ts` plus tabs |
| 9 | Vietnam compliance: registration, stay-registration export, VAT e-invoice, printed invoice | Legal duty, needs outside integration | Folio and tax rules exist |
| 10 | Setup checklist, import of rooms and guests | Needed before a second hotel | Seed hotel exists |

### F6. Gate for every future screen

1. Name the job and the role. 2. Write a click budget (check-in: 2 when ready, 4 with room and payment). 3. Add an e2e test that fails over budget. 4. Check housekeeping on a phone and front desk at desk width. The pixel tests stay.

---

## Honest limits

- No browser was opened, so screens I did not read in full may differ from what I describe.
- The endpoint grep was cut near 250 lines. Rate restrictions (min stay, closed to arrival) and cancellation fees may exist in handlers I did not open.
- "Missing" is strong evidence for passport, invoice, Zalo, WhatsApp, police and door lock, and weaker for derived rates and fees.

## Corrections after review (2026-11-25)

Checked against code and earlier rounds in this session. These change the table above:

- Rate restrictions exist: the Rates screen and `/api/rates` carry minimum nights, closed, closed to arrival and closed to departure. Revenue "close a night, min stay, closed to arrival" is yes, not partly.
- Cancellation and no-show fees exist: `folio.penaltyLines` charges the fee the rate plan asks for. "Cancel with fee" and "No-show" are yes.
- The Calendar drag now covers book, move, resize, room change by drag and keyboard (round 5g and 5h); the audit's "Room change: partly" and "Extend stay" rows are older than that.
- The Messages screen was rebuilt in round 5l (needs-reply first, side panel, booking context); the audit's Messages rows predate it.
- Click counts are read from code, not measured.
