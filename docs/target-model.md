# Target model: the Hotel PMS in one page

Status: proposal, written 2026-11-25 from `docs/research/competitors.md`, `docs/research/internal-gap-review.md` and three audit rounds. It replaces the screen-by-screen shape of the app. `docs/design-system.md` still says how things look. This file says what the product is.

## 1. Philosophy: ten rules a screen can fail

1. **Work happens in one place.** A stay is opened in one panel, from anywhere, and everything about it is done there.
2. **The next step is the button.** The panel's footer button follows the stay (Assign 101 and check in, Take payment and check in, Check out). It chains steps instead of sending the person to another tab.
3. **Today is the home.** Each role opens on a list of what their shift needs, in order, and every row finishes its job in one click.
4. **Search from anywhere.** One box, key `/`, finds a guest, a booking code, a phone number or a room.
5. **The calendar is the work surface.** Book, move, resize, split and room-change by dragging. The price effect is shown before it commits, and Undo follows.
6. **The system does what it safely can.** Switchable automatic actions (no-show after the cut-off, room-ready message, review request after check-out). Alerts are for decisions, not chores.
7. **A fact lives in one place.** Money in Money, messages in Inbox, prices in Prices. Other screens link, they do not copy.
8. **Every action can be undone, or says why not.** Undo toast for cancel, no-show, move, room status, message sent in error window.
9. **Phone first for the floor.** Housekeeping works on a phone with poor signal. Front desk works at a desk and on a tablet.
10. **Jobs are measured.** Every journey has a click budget, and a test fails when the screen goes over it.

## 2. The seven concepts

| Concept | What it is | Replaces today |
| --- | --- | --- |
| **Today** | A per-role checklist of the shift. Row actions, no navigation. | Overview, Arrivals, owed part of Payments |
| **Stay panel** | One side panel for a reservation: room, dates, guest, money, extras, messages, documents, history. | `ReservationPanel` and five other doors into a stay |
| **Calendar** | The main board with header search, drag to book and change, unassigned and group panels. | Calendar, New booking dialog |
| **Inbox** | Guest messages, review replies and alerts that need a reply, in one list, with templates and channels. | Messages, Reviews, Review queue |
| **Money** | Folios, payments, refunds, end-of-day close with per-method totals and who took what, invoices. | Payments, Payouts, part of Reports |
| **Rooms and tasks** | Housekeeping board by person, maintenance and lost items on the same list, phone first. | Rooms, Issues, Lost and found |
| **Prices** and **Setup** | Prices: rates, plans, promos, rules, suggestions, channels and sync as tabs. Setup: property, rooms, staff, site, branding, activity as a checklist. | about 14 screens |

Global pieces: search (`/`), new booking (`n`), notification bell, property switcher, Undo toast.

## 3. Menus (4 to 5 items per role)

| Role | Menu | Home |
| --- | --- | --- |
| Front desk (Lan, Mai) | Today, Calendar, Inbox, Money | Today |
| Manager (Daniel) | Today, Calendar, Inbox, Rooms, Money | Today |
| Owner (Linh) | Today, Calendar, Money, Prices, Setup | Today |
| Revenue (Rita) | Prices, Calendar (read only), Inbox (reviews only) | Prices |
| Housekeeping (Tuan) | My rooms | My rooms |
| Guest (Ana) | Public booking site and a link in her email | Booking, Manage, Check-in |

Staff and Activity move inside Setup. Promo codes, Chain plans, Yield rules, Price suggestions, Channels and Sync log become tabs of Prices.

## 4. Screen specs

Each spec lists what is on the screen, top to bottom. If a thing is not listed, it is not there.

### 4.1 Today (per role)

Common shape: header with the date and shift; a list of sections, each a short table of rows; every row has one main button and an overflow menu. Counts in section titles. A section with nothing to do is hidden. Section order follows the persona's decisions first.

| Role | Sections, in order |
| --- | --- |
| Front desk | 1 Needs you now (arrivals with no room or owing, late check-outs, guests waiting for an answer) 2 Arriving (room, balance, main button) 3 In the house (leaving today first) 4 Rooms not ready for an arrival 5 Money to collect today |
| Manager | 1 Decisions (refunds, risky bookings, forced room use) 2 Stuck today (not ready, unpaid, no room) 3 Arrivals and leaving with names 4 Rooms and people on shift (who cleans what) 5 Complaints and open issues |
| Owner | 1 Decisions 2 This month against last month (money, occupancy) 3 The next 14 nights (bars, weekend marked) 4 What staff changed (last 5) 5 Channels and reviews that need attention |

Revenue and housekeeping have no Today: Prices and My rooms are already their shift lists.

### 4.2 Stay panel

Header: guest name, status badge, code, source, balance due. Under the header, a one-line timeline (booked, arrived, paid, leaving). Tabs: Stay, Money, Messages, Notes and documents, History. Footer: one primary button that follows the stay, one secondary, a three-dot menu (Change dates or room, Cancel with fee preview, No-show, Print). Keyboard: Esc closes, Ctrl+Enter confirms the primary.

Primary button by state: no room (Assign suggested room and check in), room not ready (Assign anyway and check in), owing (Take payment and check in), ready (Check in), in house with balance (Settle and check out), in house (Check out), left (Print invoice).

### 4.3 Calendar

Top bar: date range, Today, search, filters that dim non-matches, New booking. Left strip: Unassigned bookings and Groups (collapsible). Grid: rooms by days, today column marked, Friday and Saturday marked. Bars show guest name, a dot for unpaid, an icon for no room or not ready, a bell for new message. Drag to book, move, resize, change room; price change dialog before commit; Undo toast. Select several nights across rooms for a group. Phone and tablet: day view list, tap to open the panel.

### 4.4 Inbox

Left: list filtered Needs reply, All, Reviews, Alerts. Each row: guest, stay dates, last message, how long waiting, channel icon. Right: the conversation with the stay summary on top (dates, room, balance), template picker, reply box, Send. Reviews show stars and a reply box. Channels: in-app thread and email now; Zalo and WhatsApp later.

### 4.5 Money

Tabs: Today (taken by method, still to collect, refunds waiting, who took each payment), End of day (close with counted cash against expected, lock), Folios (search a stay, split lines), Invoices (issue VAT e-invoice, reprint), Payouts (owner and manager). Day range picker, so a close can span midnight.

### 4.6 Rooms and tasks

Phone first. My rooms: cards in order (arrivals first), swipe or one tap to start, finish, send for inspection; Do not disturb and refused service; Report a problem with photo; Lost and found. Manager view: the same board by person with an Assign control and Not ready for arrivals pinned on top.

### 4.7 Prices

Tabs: Rates (prices by date with weekdays, how full, rules; select days to edit), Plans (rate plans, derived rates later, chain plans), Suggestions (reason, apply), Rules (yield), Promos, Channels (connect, parity, sync log). Home shows the next 30 days. Calendar-style bulk edit opens as a side panel with the price effect first.

### 4.8 Setup

A checklist with progress: Property, Rooms and types, Rates, Staff and roles, Booking site, Branding, Payments and taxes, Messages templates, Channels. After setup the same screen holds the settings. Activity (audit) is a tab. Staff has an assign-roles table.

### 4.9 Guest (public)

Book (search dates, choose room, price with taxes, pay now or at the hotel, confirmation). Manage (view, cancel with rule shown, message). Pre-arrival check-in (registration form, ID upload, arrival time, requests, digital signature). Review after stay.

## 5. What leaves, what stays

| Leaves as a screen | Becomes |
| --- | --- |
| Overview, Arrivals | Today |
| Messages, Reviews, Review queue | Inbox |
| Payments, Payouts | Money |
| Rooms, Issues, Lost and found | Rooms and tasks |
| Rates, Rate plans, Chain plans, Yield rules, Price suggestions, Promo codes, Channels, Sync log | Prices tabs |
| Staff, Activity, Booking site, Site content, Branding | Setup |
| Guests | Search results and a guest card inside the Stay panel and Inbox |
| Reports | Money and Today widgets, plus an export button where the data is |

## 6. Not in this model yet, on purpose

Door locks, a native mobile app, split folios and city ledger, group blocks with a rooming list, derived rates and packages, forecast and pickup. They are listed in the improvement plan under later phases.
