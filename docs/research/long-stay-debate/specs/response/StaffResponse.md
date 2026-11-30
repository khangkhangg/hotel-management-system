# Staff response, round 1

Numbers follow `critique\StaffCritique.md`. "No change" means the critic agreed with the spec.
Measured on screen (Edge, lan@hotel.com, 127.0.0.1:5401) the stay panel is 390 at 390, 544 at 640, 744, 1023, 1024, 1133 and 1280. `ReservationPanel` passes a fixed `wide`, so it is 34rem at every width above 640.

## StayMoveIn
1 REJECT. Measured above: 544 at 744 and 1023. The critic read `wide = desktop.matches`, which belongs to the Calendar page, not to the panel. Board stays 544 at 1280 and 744.
2 ACCEPT. Line is marked "proposed" and now reads "Next step: take $300.00 rent and $1,500.00 deposit", reason: money before facts.
3 ACCEPT. Header keeps "Balance due $300.00" (real folio) and adds "Deposit due $1,500.00" as a second fact.
4 ACCEPT. Bank transfer uses the real "Expect a transfer". Footer says "Move in when the transfer arrives". Invented "received Nov 20" removed.
5 ACCEPT. Button "Ask housekeeping to read" beside a missing reading, creating a Rooms task (R9). Move in is not blocked.
6 ACCEPT. Row says "Housekeeping reads meters. Set in Setup, Long stay rules" (R4). All-in plans hide the section (R7).
7 ACCEPT. Take now table gets "Tax: none. Rule: Setup, Tax by nights (unverified)" (R3).
8 ACCEPT. Board `-transfer-pending.html` added.
9 ACCEPT (no change).
10 ACCEPT (no change). `-long-text.html` shows the 2 line wrap.
11 COUNTER. Badges keep the real words Checked in and Checked out, so no new status kinds (DS 5). Buttons say Move in and Move out. Cross spec lists the screens a full rename would touch. Question 2 below.

## StayMoneyTab
1 ACCEPT. Footer "Take payment $1,632.90".
2 ACCEPT. Board `long-stay-money-late.html` (Hugo Tran): "Late, 24 days", bill 1,605.40, own line "Late fee 25.00", owner waiver request (R10, R15).
3 ACCEPT. Amount defaults to bill plus late fee, 1,630.40. The late fee is its own line.
4 ACCEPT. Block is titled "VAT invoice" with one line linking it to the paid bill.
5 ACCEPT. Cancel before move in is a board (see StayMoveIn More actions): Marta keeps 1,400.00, refund 560.00.
6 ACCEPT. Card shows "Paid 1,000.00, left 630.40"; footer default becomes the rest.
7 ACCEPT. Tom and Grace: "Nothing due until Dec 15". Corrected facts: rent is due on the first day of the period.
8 COUNTER. Facts stay USD. Add one VND proof board for the itemized Money tab. Rule in cross spec.

## BuildMonthlyBill
1 ACCEPT. Bills to check show as a Draft chip in Statements and a "Bills to check" kind in the attention banner. Ana's bill was issued Nov 25, 6 days before due, so the build window is a setting, default 7 days.
2 ACCEPT. Footer "Issue and send to Ana". Effect line "Ana gets an email now: $1,632.90, due Dec 1". No Undo after sending, the toast says why.
3 ACCEPT. Meter replaced shows two cells: old final and new start.
4 COUNTER. One price per bill, the tariff in force on the end reading date (code-fit section 5). Quiet note "Price from Oct 1". No split, because no reading exists on the change date.
5 ACCEPT. Same Ask housekeeping button on the missing row.
6 ACCEPT. Tax line as StayMoveIn 7.
7 ACCEPT (no change).
8 ACCEPT. Nested header names the parent: "Ana Reyes, December bill".

## MoveOutSettle
1 ACCEPT. Blocker conceded (R8). Move out applies 82.80 to the final bill. The refund is a later step after the room check.
2 ACCEPT. Missing reading: "Ask housekeeping to read". Desk footer says "Waiting for readings". Manager and owner get "Move out without the reading" (R9).
3 ACCEPT. Buttons are "Ask the manager" and "Go back".
4 ACCEPT. Board `-waiting.html`: stay "Moved out", refund "Waiting for the manager", with Withdraw.
5 ACCEPT. Damage is added by housekeeping from the room check or by the manager. The desk reads it only.
6 ACCEPT. Reason prefilled "Deposit return".
7 ACCEPT. Refund Dialog has a field "Bank details from the guest".
8 ACCEPT. Rename to "Late check-out fee" goes into the cross spec as a change with the owner's ruling.
9 ACCEPT. One line: "Rent paid to Nov 30. No refund of unused nights."

## MoneyStatements
1 COUNTER. Payments is scoped to today. "Still to collect" counts guests here today and "See who owes" links to Today (checked in `payments/+page.svelte`). A monthly bill has a due date weeks away or past, so it needs its own list. I keep Statements as its own tab, shown only when the hotel has a long-stay plan. Payments "Still to collect" excludes monthly bills and adds "plus $X in monthly bills, see Statements" (no double count). Board `-390-4tabs.html` proves 4 tabs fit, with German.
2 ACCEPT. Filter: All, Late, Open, Paid, plus Draft for roles that build bills. Open = issued, unpaid, not late. "Not due" dropped; the Due column says it.
3 ACCEPT. Tile note "5 bills".
4 ACCEPT. Deposits tile for owner and manager only. The desk sees each stay's deposit.
5 ACCEPT. Row button names the guest in its aria-label.
6 ACCEPT. Search always shows.
7 ACCEPT. "26 to 50 of 500".
8 ACCEPT. Revenue board cut. Revenue has no Money.
9 ACCEPT. Row reads "1,605.40 + 25.00 late fee". Late tile note "plus $25.00 late fee".
10 ACCEPT (no change).

## CalendarLongStays
1 ACCEPT. Claim removed. Sources I did search: help.mews.com/s/article/Managing-long-stay-services and community.withairbnb.com Monthly Stays guide, snippets only.
2 ACCEPT. Long stays lose drag, grips and Alt or Shift arrows. Change room goes through the panel with price and meter effect.
3 ACCEPT. Late marker is a Font Awesome triangle icon with the name "Bill late", a different shape from the notes dot.
4 ACCEPT. Money lines on the hover card for Owner, Manager and Front desk only.
5 ACCEPT. Ana is "Month 2 of 6, next bill 3 of 6 on Dec 1".
6 ACCEPT. Attention banner gets a "Bill late" kind with the amount. Unverified: the banner may need backend changes.
7 ACCEPT (no change).
8 ACCEPT (no change).

## Cross and facts
1 REJECT. Measured, see top. 544 at 744.
2 ACCEPT. Desk and manager request, owner decides, "Waiting for Linh" with Withdraw (R10, R15).
3 COUNTER. Facts stay USD. Rule: a tariff keeps up to 3 decimals when the currency has 2 digits and none for VND. VND proof board uses 3,500 per kWh and 25,000 per m3.
4 ACCEPT. Tax line on Move in and bill panel.
5 ACCEPT. End of day gets two lines, "Deposits taken" and "Deposits returned". "Taken today" excludes deposits.
6 ACCEPT. Year shown when a stay crosses a year ("Mar 31, 2027").
7 COUNTER. See StayMoveIn 11.
8 ACCEPT. Tom and Grace due Dec 15 (corrected facts). Ana month fixed.
9 ACCEPT. Dead ends fixed by Ask housekeeping, waiver request and the waiting board.
10 ACCEPT. Named row buttons, 5 filters, noted tile comparisons, focus and tap alternatives to hover.

Counts: ACCEPT 56, REJECT 2, COUNTER 6.

## Open for the lead
1. Does the 25.00 late fee sit inside the 1,605.40? Option A: separate, amount to take 1,630.40. Option B: inside. Recommend A, as R10 says its own line.
2. Full rename to Moved in and Moved out? Option A: buttons only. Option B: every screen. Recommend A.
3. Does Payments "Still to collect" exclude monthly bills? Recommend yes.
