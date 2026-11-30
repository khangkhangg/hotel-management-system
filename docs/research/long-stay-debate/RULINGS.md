# Long stay: rulings and decisions (binding, later entries win)

Workspace: `C:\Projects\Hotel PMS\docs\research\long-stay-debate\`. Sample facts: `C:\Projects\Hotel PMS\docs\research\long-stay-facts.md` (new facts go in `specs\FACTS-<area>.md` and must not contradict it).

## Owner decisions (2026-11-30)

R1. Who records a meter reading: housekeeping, manager or owner. Front desk does not. This is a setting (which roles may record a reading), with this value as the default.
R2. Who may waive a late fee: the owner. A setting (which role may waive), default owner.
R3. Tax rule after N nights, per country: seeded in the product from the research (each row marked "unverified, check with a local professional" until confirmed) and managed by the owner or manager. Columns to consider: country, region, tax name, applies after N consecutive nights, effect (exempt, reduced, capped nights), needs a written agreement yes or no, note and source, active from.
R4. Every long-stay rule is configurable, because the product serves many countries and regions. A hotel starts from a country pack (defaults for its market) and the owner or manager may change values. Rules that must be settings: minimum and maximum nights, deposit, cleaning fee and cadence, due timing, grace days, late fee and who waives it, notice days, part-period price, who reads meters, tariffs, tax rules by nights, billing basis. Every board must show where each rule is set and what the default is. No country is hard-coded.
R5. The boards must match the IMPLEMENTED app, not older mockups. Where a long-stay board differs from the real screen (a tab name, a panel, a footer, a control, a spacing, a badge), the real app wins unless the spec proposes the change on purpose and says why.
R6. Product philosophy and rules are binding: `docs\design-system.md`, `docs\design-rules.md` (13 rules), `docs\personas.md`, `docs\target-model.md`, `web\src\lib\tokens.css`, and the memory rules in `C:\Users\khang\.claude\projects\C--Projects-Hotel-PMS\memory\` (four design questions: value, friendly, space, intuitive; ten UI and UX quality rules). Run `npx @enmera/ai-design-check` on every board.

R7 (lead, clarifying R1). The default for "who may record a meter reading" is ALL THREE of housekeeping, manager and owner. It is not owner only. The owner may narrow it. Front desk can see readings but not record them. Readings matter only for Itemized bills, so All-in rooms have no meters by default.

R8 (lead, after critic A). The deposit is NOT refunded on move-out day. Move out settles bills and damage against it that day. The refund is a separate later step, due within 7 days once the room is checked, and a damage found after the room check can still be applied before the refund is paid.
R9 (lead). Front desk cannot record readings (R1), so every screen that needs a reading offers "Ask housekeeping to read" (a task to housekeeping) next to the field. Move in is not blocked by a missing reading. Move out and the monthly bill show "reading missing" and can proceed once a manager or owner enters it or accepts a bill without it.
R10 (lead). Late fee is its own line on the bill and is included in the amount to take. A waiver request from desk or manager goes to the owner through the same pattern as a refund that waits for approval (reason, amount, Approve or Reject). Hugo Tran (late bill) gets its own board.
R11 (lead). Rent is due on the first day of each period. The grace days come after that, before a late fee. The facts file is corrected.

R12 (lead, after critic B). All-in rooms have NO meters (R7). The missing reading in the facts is Room 210 water (Hugo Tran, Itemized), not Room 305. The facts file is corrected.
R13 (lead). A hotel in a country with no seeded pack is never blocked. Every country can start from a "Generic" pack (safe defaults, no tax rows) and Save is never disabled for lack of a pack. Packs are data, not code.
R14 (lead). Where a rule lives: hotel-level rules (Setup, long stay) hold who may record readings, who may waive a late fee, grace days, late fee, notice days, minimum and maximum nights, cancellation, deposit return days, what the deposit covers, part-period price. Per-plan rules (Prices, Plans editor) hold deposit amount, cleaning fee and cadence, due timing, billing basis and monthly extras. Each plan value shows "Pack default" or "Changed".
R15 (lead). Waiving a late fee is owner only by default. For a manager or desk user the late bill sits in Stuck today with "Ask the owner". The waiver request appears for the owner in Decisions. The owner sees Waive.
R16 (lead). A board may use a day other than Wednesday 25 Nov when its label says so (for example Marco's move-out board is "Friday 27 November"). Boards must not show a future event as if it is today.
R17 (lead). The designer must replace any word for a control that does not exist in `web/src/lib/ui` (for example Popover) with the real one (Dialog, side panel). New controls are listed as proposed.

R18 (lead, after critic C). The part-period price is a hotel setting with a pack default of rent divided by 30 times the nights, rounded. So an odd-length stay (45 nights, 365 nights) always has an honest total. "Not priced" is gone from boards. Boards show one odd-length example (for example 45 nights).
R19 (lead). The bank-transfer hold time is a hotel setting. For a long stay it never runs past one day before move in. A guest whose transfer lands after the hold gets a state board: "Hold ended" with a way to ask the hotel for more time. Boards show the setting name and its default, not a fixed "2 days".
R20 (lead). Guest bill links must work for the whole stay. The one-hour Manage link is too short for a monthly bill email. Propose a long-lived signed link per stay (or per bill) and list it as backend needed. Boards show an expired-link state with "Send me a new link".
R21 (lead). Hugo's 1,605.40 includes the 25.00 late fee (bill 1,580.40 plus fee). The facts file is corrected. The fee posts after the grace days (6 Nov).
R22 (lead). There is no Undo for a guest's move-out notice, because freed nights can be sold again. Give notice is a quiet button, opens a Dialog that names the effect and the upper bound of the cost, and the hotel (not the guest) can reverse it. DS 6.10: not the filled primary.
R23 (lead). The bank reference is a system code unique per bill (example LS-7K2M4), never built from room or date. Not shown before it exists (Marta has none until booked).
R24 (lead). A price page never shows another guest's data. A meter example is computed from the hotel's own tariff, labelled "Example", with its working (for instance 200 kWh at 0.15 = 30.00).
R25 (lead). The deposit is never added into a "total cost". Pay now, Then and Deposit are three separate lines. A saving percentage is shown only with its working on the same page, and only for the All-in rate. Itemized shows known fixed costs, not a percent.
R26 (lead). The 60-night cap is in 7 places (booking.go:140, calendar.go:222, reschedule.go:40, handlers.go:82, guestbooking/inbox.go:59, guestcare.go:407, promo/board.go:140). The backend list in every spec names them as slice 1.

R27 (lead). The per-stay "Written agreement on file" checkbox and date live on the Move in step (Stay panel), shown only when a tax rule for that place needs it. Designer A adds it to the Move in spec.
R28 (lead). Tax rows are selected by country and, where a rule is regional, by region. Add an optional region to the Property record (backend needed). Until a region is set, country-wide rows apply and regional rows show as "Set your region to use this".
R29 (lead). No plan approval flow in release 1: the owner did not ask for it and the real app has none. Revenue edits plans, and the Activity log records who changed what. The "New plans need owner approval" setting is dropped.
R30 (lead). Keep "Cap nights" as its own tax effect, one word per law.

R31 (lead). Move in and Move out are button words only. Badges keep the real Checked in and Checked out. No full rename.
R32 (lead). Payments "Still to collect" excludes monthly bills and links to Statements. The Statements tab shows only when the hotel has a long-stay plan.
R33 (lead). Panel width is 544px from 640 to 1280 and full width at 390 (measured by designer A). Old boards that said 480 are wrong. A VND proof board with sample tariffs (3,500 per kWh, 25,000 per m3) is allowed and labelled "sample".
R34 (lead). Hugo Tran owes 1,605.40 in total, of which 25.00 is the late fee line (R21). The Late tile counts 1,605.40.

R35 (lead). On a late cancel the cleaning fee is returned: Marta keeps 1,400.00 (first month) and gets back 560.00 (500.00 deposit plus 60.00 cleaning fee). Daniel gets back 1,540.00.
R36 (lead). Keep the quiet "Tell the hotel you sent it": it records a date and note only and changes no status or fee. Bank hold default is a hotel setting (pack default 3 days, never later than the day before move in). Paid rows show a Receipt only in release 1. An invoice request for a company is later.
R37 (lead). The phone bottom bar from spec 05 stays in the price step for a long stay: "Today 1,960.00, deposit 500.00 returned later", a tap opens Today, Later, Stay cost. Spec 05 gets a one-paragraph note.
R38 (lead). Boards link the REAL token file (a copy of `web/src/lib/tokens.css` in `build/project/assets/`) and `mock.css`. Long-stay overrides go in `build/project/assets/ls.css`, never in the shared mock.css. Panel width is 544px.

R39 (lead, after builders). Bank-transfer hold: the pack default is 3 days, never later than the day before move in, and R19 (a setting) stands. When move in is today (Priya), the room is held until the transfer arrives or the end of the hotel day, then the front desk decides. The 2 days in R19 was an example only.
R40 (lead). The part-period price is R18 everywhere: Tom and Grace's last 2 nights are 93.33. The facts file is corrected. "Not priced" appears nowhere.
R41 (lead). Statuses: a bill is Draft until the desk issues it. Ana's December bill is Draft on 25 Nov until Lan issues it that day, then Open. A bill is built 7 days before it is due (setting), so Tom and Grace's month 2 (due 15 Dec) is not listed on 25 Nov. Statements on 25 Nov list Hugo (Late), Ana (Draft, then Open), Marco (Due on move out) and Selin (Paid).
R42 (lead). The tile "Billed in November" is the sum of the bills issued in November (5 bills: Hugo, Ana, Selin, Tom and Grace, Marco: 7,290.00) and its note names them. It is not the sum of the table rows, which is a work list. The tile says so in one line.
R43 (lead). Where a rule lives follows R14 (hotel-level in Setup, Long stay rules; per-plan in the plan editor). Any spec line that says otherwise is wrong.
R44 (lead). Front desk boards use the real front desk menu. If a reviewer cannot see it because the real app crashes for lan, use the menu in web/src/lib/nav.ts.

R45 (lead). On the guest search, Show rooms stays the one filled button (real app and spec win, R5). Select room on a monthly card is secondary.
R46 (lead). Guests never see "Pack default" or "Changed" or any settings location. Those are staff-only. On guest boards the where-it-is-set captions are board notes outside the frame, labelled "Board note".

R47 (lead, after the numbers cross-check). A state board whose numbers differ from the facts file does not use a facts guest. It uses a clearly labelled "Example guest" with an Example room number (400 or above). This covers Marco's no-damage, damage-after-check and unpaid-bills variants, the two-bills and late-and-second-bill guest boards (Hugo has no December bill in the facts), and the reading-missing bill panels (the missing reading in the facts is Room 210 water, shown on Hugo's real boards only).
R48 (lead). The late-fee waiver request on 25 Nov is asked by Mai Pham (manager) and decided by Linh Nguyen (owner). The facts and FACTS-setup lines that say Daniel are wrong.
R49 (lead). One filled button per view everywhere. On the guest pay boards "Pay this bill" is the filled button and "Copy reference" is secondary.

R50 (lead, after the shells cross-check). The real shell has no role pill on the brand, so boards follow the real app. `docs/design-rules.md` rule 3 is stale on this point and needs a decision from the owner (add the pill to the real app, or drop it from the rule).
R51 (lead). "Due on move out" is a neutral badge. The sample clock 4:42 PM on boards is fine. Invented German and Arabic words in menus are labelled sample and need a native review.

## Earlier defaults still standing

Two fee models per rate plan (All-in rate, Itemized bills) on one engine. Move in and Move out for long stays. Rent in advance, meters in arrears on the next bill. Deposit is its own ledger, not rent paid. A late cancel costs the first month. Long stays are off all booking sites in the first release. One room per stay in the first release. Last part period price: rent divided by 30 times nights, shown "Not priced" until Revenue decides. Notice 30 days.

## Running the real app

A throwaway copy is at http://127.0.0.1:5401 (API 8301). Sign in with `http://127.0.0.1:5401/api/test/login?email=<who>@hotel.com` for owner, mai (manager), lan and daniel and minh (front desk), rita (revenue), tuan and hoa and bao (housekeeping). It resets when stopped, so you may click through it. DO NOT touch http://127.0.0.1:5300 or port 8200: that is the owner's permanent copy and its seed data must stay. Do not stop servers you did not start. Do not edit the repo outside your own output folder.

## Log
(append every fact or spec change: who, what, why)

- 2026-11-30, owner: confirmed the design foundation for this audit: `docs/design-system.md` (with `docs/design-rules.md`), `web/src/lib/tokens.css`, and `docs/target-model.md` with `docs/personas.md` and the memory design rules (four design questions, ten UI and UX quality rules). Nothing added.

R52 (owner, 2026-12-01). Refund approval: the owner approves in 1 click from the list, and can also open a panel to see the detail and approve there.
R53 (owner, 2026-12-01: "standard practice"). Front desk may use a held deposit against rent and charges on the bill. Using it for damage, or keeping it, needs a manager or owner. Every use records a reason. Which roles may do each is a setting.
R54 (owner, 2026-12-01). Guests can book a long stay online only if the hotel turns long-stay online booking on.
