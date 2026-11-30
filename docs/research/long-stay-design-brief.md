# Long stay: design brief

Status: written 2026-11-30. Input for the mockup boards. Read-only research, no code changed.

Scope. Guests book roughly 28 nights to 12 months. The hotel offers two fee models:

- (a) All-in: one rate, a cleaning fee and a deposit, like a hotel or Airbnb stay.
- (b) Mini-apartment: itemized monthly bills. Base rent, metered electricity and water, internet, parking, laundry, cleaning, service fee, deposit, late fee, damage.

Sources: `docs/design-system.md` (DS), `docs/design-rules.md` (R1 to R13), `docs/personas.md` (P), `docs/target-model.md` (TM), `web/src/lib/tokens.css`, `docs/mockups/assets/mock.css`, `docs/ux-audit-phase6-nav.md` (glossary), and the memory files `feedback-ui-ux-quality.md` and `design-four-questions.md`.

## 1. Rules a long-stay screen must pass

Tokens, radii and sizes (DS section 1, `tokens.css`)
1. Use layer 2 tokens only. No raw hex, no literal `px` in components (DS 6.1). Mockups read `tokens.css` through `mock.css`.
2. Text colours are `--color-text`, `--color-text-muted` (#666666) or `--color-text-subtle` for non-text only. Never a grey below 4.5:1 for text (DS 6.2).
3. Radius: badge `--radius-badge` (full), control `--radius-control` (12px), card `--radius-card` (16px), panel `--radius-panel` (16px on the open side). Table rows 0.
4. Type sizes 12, 14, 16, 20, 28 px. At most 3 text sizes on a screen, plus the 28px figure in a stat tile (DS 5.5).
5. Spacing on the 4px grid (`--space-*`). Cards: 1px border, 16px padding, no shadow. Only panel, popover, dialog and toast float (DS 1, 3).
6. Status uses the status tones (success, warning, danger, info, neutral), never `--brand`. Status is never colour alone: dot plus word (DS 5.6).
7. Weights 400 to 600 only. No gradients, glows, side stripes, emoji or tracked uppercase (DS 6.4 to 6.6). Icons: Font Awesome line set, one size.

Control height
8. Controls are 44px on touch widths and in forms. Compact tables may use 36px on desktop only (DS 2). Input text is 16px under 1024px, 14px above.
9. Every control has a visible focus ring, a name, and a 44px target on touch (DS 4.4, 6.7).

Section labels (R2, DS 4.3)
10. Every group has a label that names its subject, in sentence case. Fold repeats into ranges or counts: "12 monthly bills, Jan to Dec", never 12 flat rows (R2).
11. Headings name the subject. No greeting headlines, no tracked caps (DS 5.14).

Empty states (R7, DS 3)
12. An empty state says what belongs here and what to do next, with one button. Example: "No meter readings yet. Add the first reading."
13. Numbers say what they are compared with (R7). Example: "Electricity 214 kWh, 12% more than last month".
14. Every suggestion shows its reason (R7).

Toasts (DS 3, TM rule 8)
15. A toast confirms a finished action, lasts 5 seconds (`--duration-toast`), and offers Undo where the action can be undone. A deposit refund or a bill issued to a guest says why it cannot be undone.
16. A failed save is never hidden. The form stays open with the error and the data kept (DS 6.11).

Forms in side panels (DS 3 Form, R5)
17. A form with 6 fields or fewer opens in the 480px side panel. A longer one (the rate plan editor with itemized lines) gets a full page. Never above or below a list, never an inline `<details>` block, never a dialog (DS 3 Form 1, 5.3, 5.4).
18. Labels above fields. Short values (dates, counts, meter numbers) get short fields. The 2 column grid starts at 640px of panel width.
19. Group fields under labelled sections: who, when, how much.
20. Smart defaults fill what they can: today as move-in, hotel currency, last meter reading, the usual deposit (R6).
21. Show the effect before saving anything that changes money, rooms or prices: new monthly total, nights, balance (R6, DS 3 Form 7).
22. The Save bar is pinned to the panel footer, names the action ("Save rate plan"), and a disabled button shows why (DS 3 Form 6, 5.11).
23. Closing with unsaved changes asks first.

Tables versus cards (DS 3 List, Cards)
24. Records in a list (bills, readings, payments) use a table. Cards only for things people compare: rate plans, fee models, stat tiles (DS 5.1).
25. First column is the main name. Numbers and money align right with tabular figures. Rows are 40px, or 52px with a second line.
26. Long lists page at 25 rows with a count, grouped by purpose (DS 3 List 6, 8).
27. A wide table scrolls inside its own box with a fixed first column. The page never scrolls sideways (DS 5.10).

Widths (R10, DS 2, DS 4.12)
28. Check every board at 1280, 744 and 390px, then in right-to-left. 1280 gets the full sidebar. 744 gets the 68px rail. 390 gets the bottom bar and stacked rows.
29. 744px has no hover. Everything works by tap. Side panel 480px over the list.
30. 390px list rows show main text, one supporting line and a status badge, nothing more.

Right-to-left (R5, DS 4.6)
31. Use logical properties only: `inline-start`, `inline-end`, `block-start`, `margin-inline-start`, `inset-inline-end`. No `left`, `right`, `margin-left`.
32. Money and dates keep their own direction inside right-to-left text. Icons that point (arrows, chevrons) mirror.

German length (DS 4.13)
33. Every label survives 40% more length (German, Finnish) without cutting. "Monthly bill" becomes about 17 characters in German ("Monatsrechnung"). Buttons wrap to 2 lines at most or the layout gives them room.

Other (R1, R4, R8)
34. Lead with the one thing the role came to do (R1). Everything else is quiet and one click away.
35. A list that can grow has search and filters (R4, DS 3 Search).
36. Use shared components `Section`, `FormGrid`, `PageHeader`, `StatTile`, `SidePanel`, `DataTable`, `SearchBox`, `FilterChips`, `Segmented`, `StatusBadge`, `TabBar`, `EmptyState`, `Toaster`, `Dialog`. A new look is a new variant (R8, DS 4.2).
37. Do not show private data to more roles than before. Revenue never sees guest contact details (P, DS 6.8).
38. Do not refund a deposit or charge damage on one click. The dialog names the effect: "Refund 500.00 USD", "Keep the stay" (DS 6.9).
39. Show the hotel's currency and day, numbers in the person's locale (DS 4.5).

## 2. The four design questions and the 10 UI and UX rules

For every design area, answer these four (memory: `design-four-questions`):

1. What is the value? What does the role decide or do with it?
2. Is it user friendly?
3. Is it taking too much space for that value?
4. Is it intuitive without an explanation?

Also, the area must be smart: it surfaces a problem and offers the next action. If an answer is weak, remove or change the area and say so.

The 10 UI and UX rules (memory: `feedback-ui-ux-quality`, the same as R1 to R10):

| # | Rule | Long-stay check |
| --- | --- | --- |
| 1 | Lead with the one thing the role came to do or decide | Front desk opens on "Bills due" and "Move-ins", not on the stay history |
| 2 | Group by purpose with a label. Fold repeats | 12 monthly bills are one range line with a count |
| 3 | Each person sees their own view. Brand shows the role as a pill | No change to the shell |
| 4 | A list that can grow has filter and search | Bills and readings lists: search by guest or room, filter by status |
| 5 | Wide-screen grid, short inputs short, one left edge, logical CSS | Meter reading field is short. Header and table share an edge |
| 6 | Smart defaults. A disabled button says why. Show the effect first | Previous reading prefilled. "Issue bill" shows the total before it sends |
| 7 | Empty states say what and next. Numbers are compared. Reasons shown | "No bills yet" with "Create first bill". Each bill line says its basis |
| 8 | Shared components and tokens only | `DataTable`, `SidePanel`, `StatTile` |
| 9 | Words follow `no-ai-slop`: names, short plain labels, no help-desk text | See section 6 |
| 10 | Run `ai-design-check`, look at desktop, phone, right-to-left | Required before a board is done |

Also: R11 audit one role at a time, R12 write the change with its reason, R13 walk the journey from sign-in.

## 3. Personas and long-stay decisions

Source: `docs/personas.md` section 1. A long stay changes the shift from "one check-in" to "a month-to-month account". "Silent" means personas.md says nothing about it.

| Role | Answers for (P) | Long-stay responsibility | Decisions in a long stay | Where personas.md speaks | Silent |
| --- | --- | --- | --- | --- | --- |
| Owner (Linh) | "The hotel earns money and nothing goes wrong that she hears about from a guest first" | Which fee model each unit uses and the deposit policy. Risk of unpaid bills | Choose model (a) or (b) per room type. Refund a deposit above the manager limit. Approve a late fee waiver | "Decides refunds above what the manager may approve ... pricing strategy" | Whether she sees monthly recurring income. Who approves damage charges |
| Manager (Daniel) | "The day runs ... complaints are answered" | Handle bills in dispute, damage claims, move-out inspection result | Approve or reject deposit refund. Waive a late fee. Resolve a damage dispute | "Approve or reject refunds, resolve stuck problems" | Late fees and damage charges are not named. Not named: who sets the deposit |
| Front desk (Lan, Mai) | "Each arriving guest gets a room, pays and checks in in under a minute" | Move-in with a deposit. Take the monthly payment. Record the meter reading. Move-out and settle | Take the deposit now or later. Which room. Whether to charge a late fee | "whether to take a payment now" | Meter reading is not their listed job. A move-in takes more than a minute. Monthly collection is silent |
| Revenue (Rita) | "The right price reaches every channel at the right time" | Monthly rate and the fee model per plan. Rates for 28+ nights | Set monthly rent, utility rates and fees on a rate plan. Close nights | "Raise or lower rates ... which channel gets which room" | Itemized bills are not mentioned. She never sees guest contacts, so she sees bills without names |
| Housekeeping (Tuan) | "Every room that must be ready is ready" | Mid-stay cleaning schedule (weekly) and the move-out clean | Which long-stay room to clean on which day. Whether a fault blocks the room | "Which room to clean next" | A guest-occupied room cleaned weekly is silent. Reading the meter is not his job, and he has no money view |
| Guest (Ana) | "Booking a room, knowing the full price and the cancellation rule" | Know the full monthly cost and the deposit. Pay each month. Give notice | Which model. Pay now or at the hotel. Move out date | "total with taxes, what happens if she cancels" | Monthly payments, notice period and deposit return are silent |

Where personas.md is silent, the mockups must show the choice and flag it as a decision for the owner. Do not invent an answer.

Gaps that need an owner decision before building:
1. Who records the meter reading, front desk or housekeeping.
2. Who may waive a late fee, manager or owner.
3. Whether Revenue sees guest names on bills.
4. Notice period and what a deposit covers.

## 4. HTML mockup conventions

Boards are static pages in `docs/mockups/<role>/<name>.html`. Open them through any web server in that folder. `node web/scripts/mockup-check.mjs OUTDIR front-desk manager owner revenue housekeeping guest shared` loads each page at 1280 (phone pages at 390), logs requests that fail, and finds broken links and horizontal overflow (static server on port 4180).

Folders: `front-desk`, `manager`, `owner`, `revenue`, `housekeeping`, `guest`, `shared`.

Stylesheets. Every page links, in this order and with these relative paths:

```
<link rel="stylesheet" href="../assets/tokens.css">
<link rel="stylesheet" href="../assets/mock.css">
```

`mock.css` imports IBM Plex Sans and uses tokens only. It is not product code. A page adds a short `<style>` for what mock.css lacks (for example `.stage{min-height:720px}`), and still uses tokens.

Head. `<!doctype html>`, `<html lang="en">`, `<meta charset="utf-8">`, `<meta name="viewport" content="width=device-width, initial-scale=1">`, and a `<title>` of the form `Role: Screen` (for example `Front desk: Stay panel, Money tab`). Guest pages use `Guest: Your details`.

Board label. Every board carries a journey ID as a muted line: `<p class="muted">Journey F4.</p>` at the foot of `main` for staff boards, or `<p class="cap">Journey G1, step 2: ...</p>` above the frames for guest boards. IDs: F front desk, M manager, O owner and X shared, R revenue, H housekeeping, G guest. New long-stay journeys take the next free number, for example `F16`, `M8`, `O8`, `R8`, `H8`, `G6`.

Desktop shell, 1280px:

```
<div class="app">
  <aside class="side"><div class="brand">Sample Hotel</div><span class="role">Front desk</span>
    <nav class="nav"><a class="on" href="today.html"><span class="ico">&#9679;</span>Today</a>...</nav></aside>
  <div>
    <div class="top"><div class="search">Search guest, booking code, phone or room <span class="kbd">/</span></div>
      <div class="spacer"></div><button class="btn primary">New booking <span class="kbd">n</span></button><span class="muted">Lan Vo</span></div>
    <main class="main"> ...page... </main></div></div>
```

Page head. `<div class="head"><h1>Title</h1><p class="muted">Context.</p></div>`. The one primary action goes in the head or the top bar.

Panels. A side panel sits over the page: `<div class="stage">` wraps `main` content, then `<div class="scrim"></div>` and `<aside class="panel" aria-label="Stay panel">` with `.phead` (name, `btn quiet` close with `aria-label="Close panel"`, badges, `.timeline`), `.tabs` and `.pbody` (with `section.sec > h3` plus `dl.kv` or a table), and `.pfoot` (a quiet "More actions" button with `margin-inline-start:auto`, a secondary, then `btn primary`). The panel is 480px wide.

Classes to reuse:
- Panels and cards: `.card`, `.card.flush` for a table card, `.cardhead`, `.tiles`, `.tile` with `.label`, `.value num`, `.note`.
- Tables: bare `<table>`. `th`. `td.act` for the action cell, `.num` for figures, `tr.hot` for a row that needs action.
- Badges: `.badge` with `.ok`, `.warn`, `.bad`, `.info`. Each badge has a dot from `::before`.
- Buttons: `.btn`, `.btn.primary`, `.btn.quiet`, `.btn.big` (44px), `.btn.block`.
- Forms: `.field > label + .input`, `.grid2`, `.seg` (segmented control, with `span.on`), `.tabs > span.on`, radios as `label.row`.
- Layout: `.row`, `.row.between`, `.stack`, `.list`, `.spacer`.
- Calendar: `.cal` with `.h`, `.today`, `.wknd`, `.rm`, `.bar` with `.confirmed`, `.in`, `.pending`, `.ghost`.
- Notes: `.later` (dashed box for "Later") and `.note` for a warning on the mockup itself.

Tablet. 744 wide frame: `<div class="tab">` with `.rail` (icons only) and a `.stage`, panel 480px (`--panel-width`, 30rem). See `shared/tablet-shell.html`. A page may instead cap width: `max-width:768px;margin:24px auto;border:1px solid var(--color-border)`, as `front-desk/calendar-tablet.html` does.

Phone. A 390px frame: `<div class="phone">` with `.top`, `.main`, then `<nav class="bottombar">` of 4 links (`a.on` marks the current one). A floating action uses `.btn.primary.big.fab` over the bottom bar. Housekeeping and guest boards use the phone only. Guest boards place `.desk` (desktop frame) and `.phone` side by side inside `.wrap > .pair`, with a 16px font on the phone. Phone frames set font to 16px.

Index. Add one line per board to `docs/mockups/index.html`, in its role card, in the same form, and update the count in the last paragraph:

```
<div><a href="front-desk/stay-panel.html">Front desk: Stay panel</a> <span class="muted">stay-panel.html</span></div>
```

Skeleton to copy for a staff board with a side panel:

```
<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Front desk: Monthly bill</title>
<link rel="stylesheet" href="../assets/tokens.css"><link rel="stylesheet" href="../assets/mock.css">
<style>.stage{min-height:720px}</style></head>
<body><div class="app">
<aside class="side"><div class="brand">Sample Hotel</div><span class="role">Front desk</span>
<nav class="nav"><a href="today.html"><span class="ico">&#9679;</span>Today</a><a class="on" href="money-today.html"><span class="ico">&#36;</span>Money</a></nav></aside>
<div>
<div class="top"><div class="search">Search guest, booking code, phone or room <span class="kbd">/</span></div><div class="spacer"></div><span class="muted">Lan Vo</span></div>
<main class="main"><div class="stage">
<div class="head"><div><h1>Money</h1><p class="muted">Wednesday 25 November.</p></div></div>
<section class="card flush"><table><tr><th>Guest</th><th>Month</th><th class="act">Amount</th></tr>
<tr class="hot"><td><b>Ana Reyes</b><div class="muted">Room 101</div></td><td>December</td><td class="act num">$1,240.00</td></tr></table></section>
<div class="scrim"></div>
<aside class="panel" aria-label="Monthly bill">
<div class="phead"><div class="row between"><h2>Ana Reyes</h2><button class="btn quiet" aria-label="Close panel">&#10005;</button></div>
<div class="row"><span class="badge warn">Due 1 Dec</span><span class="strong num">$1,240.00</span></div></div>
<div class="pbody"><section class="sec"><h3>Bill lines</h3><table><tr><td>Rent, December</td><td class="num">$1,000.00</td></tr></table></section></div>
<div class="pfoot"><button class="btn quiet" style="margin-inline-start:auto">More actions</button><button class="btn primary">Take payment</button></div>
</aside></div>
<p class="muted">Journey F16.</p></main></div></div></body></html>
```

## 5. Existing components and patterns to reuse

| Need | Reuse | Where |
| --- | --- | --- |
| Price breakdown | The guest "Your booking" card: lines as `.row.between` with the label left and a `.num` right, a bold Total line, a block primary button. Add a "Per month" line group | `guest/book-details.html`, `guest/book-confirmed.html` |
| Price breakdown (staff) | Folio table: line, amount, bold Total, Paid, Balance | `front-desk/stay-money-tab.html` |
| Payment schedule | The `.timeline` (`.s.done`, `.s.now`, `.s`) for months as steps, plus a table with status badges. Fold paid months into a range ("Dec to Mar, paid") | `front-desk/stay-panel.html`, DS 3 List 8 |
| Itemized lines statement | The Folio table. One row per line type, Quantity and Amount columns, right-aligned `.num`, total in bold | `front-desk/stay-money-tab.html` |
| Meter reading entry | A panel with `.sec` groups, `.grid2` of short `.field`s (previous, current, usage), the effect line `.fx` ("214 kWh x 0.15 = 32.10 USD") | `revenue/prices-edit-panel.html` for `.fx`, `front-desk/stay-money-tab.html` for the field row |
| Deposit card | `.card` with title, one main fact ("Deposit held 500.00 USD"), 2 supporting lines, one action. Status in a `.badge` | DS 3 Cards |
| Rate plan editor | The "New rate plan" panel: sections Plan, Cancellation rule, Deposit rule, with `.seg` and radios. Extend with a fee model segment (All-in, Itemized) and a lines table. Long, so a full page | `revenue/prices-plans.html` |
| Rate plan list | The plans table: Plan, Room type, Meal plan, Cancellation rule, Deposit rule, Status | `revenue/prices-plans.html` |
| Take payment | `.seg` of methods, Amount field, Note, "Split this payment" quiet button | `front-desk/stay-money-tab.html` |
| Money by method | `.tiles` of `.tile` and the payments table | `front-desk/money-today.html` |
| Stay in calendar | `.bar` with `.confirmed`; a long stay is a bar that runs off the grid with a "Mar 2027" end label | `front-desk/calendar.html` |
| Phone list | Card rows with `.row.between`, a badge on the right | `shared/phone-shell.html` |
| Later features | `.later` dashed block | `revenue/prices-plans.html` |

Panel footer rule: the primary button follows the stay (TM 4.2). For a long stay, add states: "Record reading and bill", "Take December payment", "Move in", "Move out and settle deposit".

## 6. Words

Glossary (`docs/ux-audit-phase6-nav.md`):

| Word | Means | Use for the long stay |
| --- | --- | --- |
| booking | What a guest makes ("new booking", "booking site") | "Book a monthly stay" on the guest page |
| stay | The booking as staff see it, in the panel | "Stay panel", "Long stay" as a tag |
| guest | The person | "Guest", not "tenant" or "resident" |
| room | The unit | "Room 101". Not "apartment" or "unit" on screen |
| rate | The price of one night on one rate plan | A monthly price is "Monthly rent" |
| Prices | The screen where rates are set | Fee models live on a Prices tab (Plans) |

Words the glossary forbids or replaced: "Reservations" (use Stays or Reports), "Grid" (use Prices), "Chain rate plans" (use Chain plans), "Review queue", "Sync log", "Yield rules", "parity" (jargon, see `improvement-plan.md` XP4). Also avoid "reservation", "tenant", "lease", "folio" in the guest view, "ledger", "invoice line item", "accrual" and "billing cycle". The nav says Money, Prices and Inbox (TM 3).

Proposed plain labels (for review, not final):

| New thing | Label | Short form on a phone | Note |
| --- | --- | --- | --- |
| Stay of 28 nights or more | Long stay | Long stay | A tag, not a menu item |
| Fee model (a) | All-in rate | All-in | "One price, cleaning fee and deposit included in the terms" |
| Fee model (b) | Itemized bills | Itemized | "Rent and each bill listed on its own" |
| Monthly invoice | Monthly bill | Bill | Not "invoice", which stays the VAT document in Money |
| Meter entry | Meter reading | Reading | Fields: "Last reading", "This reading", "Used" |
| Base rent | Monthly rent | Rent | "Rent" is accepted by guests and Vietnamese owners |
| Deposit | Deposit | Deposit | Status: Held, Returned, Kept |
| Arrival | Move in | Move in | Keep "Check in" for hotel stays. Long stay uses "Move in" |
| Departure | Move out | Move out | Same |
| Late fee | Late fee | Late fee | Never "penalty" |
| Damage | Damage charge | Damage | Always with a reason and a photo |
| Utilities | Electricity, Water, Internet | Same | Name each line. Not "Utilities" alone |
| Cleaning | Cleaning | Cleaning | |
| Service fee | Service fee | Service | |
| Monthly payment | Monthly payment | Payment | The payment against a monthly bill |
| Notice | Move-out notice | Notice | Guest gives it, with a date |

Checks against the glossary: "stay", "booking" and "guest" keep their meaning. "Monthly bill" does not collide with "booking". "Move in" and "Move out" are plain and do not collide with "Check in". "Deposit" already appears on the rate plan board ("Deposit rule"). Each label is 12 characters or fewer in English, and German adds about 40% (R13).

## 7. Open points

1. The model (a) versus (b) choice lives on the rate plan. Revenue sets it, the owner approves.
2. "Move in" versus "Check in": confirm with the owner.
3. Late fee and damage charge decisions have no named owner in `personas.md`.
4. Print layout for the monthly bill is "Open" in DS 7.
