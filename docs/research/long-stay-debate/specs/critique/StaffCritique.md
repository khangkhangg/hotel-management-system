# Staff critique, long stay (critic round 1)

Checked against RULINGS.md (R1 to R6), facts, design-system (DS), design-rules, personas, target-model, and the real app at http://127.0.0.1:5401 (Playwright with msedge, lan@hotel.com, 1280 wide; 744 and 390 checked from code and the day-list fallback). Seed hotel is VND.

What I measured or read in the real app:
- Reservation panel at 1280 is 544px (34rem). It is `wide` only at 1024px and up (ReservationPanel.svelte `wide = desktop.matches`, SidePanel `dialog.wide`). Below that it is 30rem (480px), and full width at 640px and under.
- Panel tabs: Booking, Money (n = number of payments), Documents, Notes. Money tab holds Folio table, Invoice block (Issue invoice, Void invoice), Payments, Refund, footer "Take payment" with an amount field.
- Footer strings in en.json: "Take {amount} and check in", "Assign {rooms}, take {amount} and check in", "Pay later", "More actions", "Next step: give a room.", "Room assigned. Money not taken. Next step: take payment." There is no amount in the real next-step line.
- Real late check-out fee with a waive reason exists in the panel (`lateFee`, `waive-late-fee`).
- Real refund over a limit waits for a manager ("The refund is above your limit, so it waits for a manager."), with a "Refunds waiting" list and Withdraw on /payments.
- Money shell is 3 tabs: Payments, End of day, Invoices. Payments already shows "Still to collect" (4 guests) and "See who owes".
- Money is formatted symbol first, 0 decimals for VND (`₫12,000`). Revenue cannot see the Money tab (`canMoney = effectiveRole !== 'revenue'`).
- Calendar grid only at 1024px and up, 14 days. The page hint reads "Drag a stay to move it, or drag its ends. Alt and arrow keys move a stay, Shift and arrow keys change its last night."
- Payments tiles are 2 columns at 390 and no page overflow at 390.

## StayMoveIn

1. Spec: "Real tabs ... Booking tab, width 34rem" and cross spec "34rem at 1280 and 744". Objection: at 744 the real panel is 30rem (480px), not 34rem. Evidence: ReservationPanel `wide` follows `(min-width: 1024px)`; `--side-panel-width` is 30rem. A 744 board at 544px would be wrong, and the footer chain text has less room than the board shows. Alternative: 544px at 1280 and 1133 only, 480px at 744, full width at 390. Severity major. Verdict CHANGE.

2. Spec: "the real bold next-step line: 'Next step: take $1,800.00.'" Objection: the real line has no amount ("Room assigned. Money not taken. Next step: take payment."). It is also not marked as a proposed change. Evidence: en.json `panel.stepTake`. Alternative: mark it "proposed change: add the amount", with the reason (money before facts, DS Detail 5). Severity minor. Verdict CHANGE.

3. Spec: header "To take now $1,800.00". Objection: the real header says "Balance due {amount}" from the folio. A deposit is its own ledger, not a folio balance (the spec says so itself), so "To take now" is a new label that disagrees with the real one on the same panel after the first payment. Evidence: ReservationPanel line 292. Alternative: keep "Balance due" for rent and show "Deposit to take $1,500.00" as a second quiet fact, or rename both everywhere with a reason. Severity minor. Verdict CHANGE.

4. Spec: "'Pay later' is removed for long stays because a deposit must be held" and method "Bank transfer" default for Priya. Objection: the desk cannot know a transfer has arrived. The real Payments page already has an "Expect a transfer" button. The spec invents "Deposit 1,500.00 received Nov 20" without saying who marks it received. Evidence: /payments at 1280 shows "Expect a transfer". Alternative: reuse "Expect a transfer"; the footer says "Move in when the deposit is received" with the expected-transfer line. Severity major. Verdict CHANGE.

5. Spec: "Missing readings shows a warning line and does not block". Objection: R1 stops the desk from typing, and the warning has no action. Scenario: Lan, 18:00, Priya arrives, Tuan (housekeeping) has gone. Nobody records the first readings, so the December meter bill has no start value and the guest gets the line "reading missing" or a free month. Alternative: a quiet button "Ask housekeeping to read" that creates a task for the Rooms screen, plus the warning stays on the stay until read. Severity major. Verdict CHANGE.

6. Spec: "Evidence: the real facts list. Each line carries a quiet source ('set in Prices, Plans') per R4." Objection: the readings row says "Read by housekeeping, photo" but does not say where "who reads meters" is set and what its default is. R4 says every board shows both. Alternative: "Housekeeping reads meters. Set in Setup, Long stay rules" on the row. Severity minor. Verdict CHANGE.

7. Spec: Take now table "First bill Nov 25 to Nov 30 (6 of 30 days) 300.00" plus "Deposit 1,500.00 ... held, not rent". Objection: no tax line and no line for R3 (tax after N nights). The real Invoice block carries VAT, so the total 1,800.00 will not match the later e-invoice. Evidence: InvoiceBlock shows `vat` in the effect line. Alternative: one quiet line "Tax: none. Rule: exempt after 30 nights (unverified), set in Setup, Tax by nights". Severity major. Verdict CHANGE.

8. Spec: boards list (default, missing, no-room, error, 744, 390, rtl, long-text, no-access). Objection: no board for "deposit by transfer not yet received", the most likely state for Priya (facts say deposit by bank transfer). Alternative: add `-transfer-pending`. Severity minor. Verdict CHANGE.

9. Spec: "A separate Move in tab: adds a fifth tab and splits the chain from the footer" (rejected). Objection: none. Real tabs are 4 and the footer chain is the real pattern. Verdict KEEP (no Move in tab is warranted).

10. Spec: footer "Assign 102, take $1,800.00 and move in" at 390. Objection: 38 characters at 16px in a 358px footer wraps to 2 lines, and German is 40% longer. The real equivalent ("Assign {rooms}, take {amount} and check in") has the same length, so I have not measured a failure. Alternative: allow wrap to 2 lines, no truncation, button height grows; show it on `-long-text`. Severity minor. Verdict KEEP, condition: the long-text board must show the wrap.

11. Spec (cross): "Move in" and "Moved in" for long stays only. Objection: real Arrivals, Today, Calendar colours and the status badge say "Check in" and "Checked in". The desk sees "Check in" on the Arrivals row and "Move in" in the panel for the same guest. Evidence: real badge "Checked in" on Fay Nguyen's panel; en.json `panel.checkIn`. Facts open decision 5 is still the owner's. Alternative: boards show "Move in" in the panel, and a note lists the other screens that must change with it (Arrivals row, Today, Calendar legend), or keep "Check in" until ruled. Severity major. Verdict CHANGE.

## StayMoneyTab

1. Spec: "Old footer said 'Record payment'; real one says 'Take {amount}'". Objection: the real Money tab footer says "Take payment" with an amount field. "Take {amount}" is the later-chain string on the Booking tab. Evidence: ReservationPanel line 314, en.json `panel.takePayment`, `panel.laterTake`. Alternative: write "Take payment (proposed: add the amount, with reason)". Severity minor. Verdict CHANGE.

2. Spec: "Paid and future bills: one folded line ... opens to a 3 column table." and "Open bill: one card". Objection: Hugo's case (late 24 days, fee 25.00 posted, who may waive) has no board. The state list is allin, itemized, empty, error, loading, no-access. Hugo is the reason Lan opens this tab. Alternative: add `long-stay-money-late.html` showing "Late, 24 days", the 25.00 fee line, and "Ask the owner". Severity major. Verdict CHANGE.

3. Spec: "Amount field default = open bill, not total folio." Objection: facts show Hugo's bill 1,605.40 and a posted fee 25.00. The spec does not say if the fee is a line on the bill, so the default amount could leave 25.00 behind and the bill stays "late". Alternative: the late fee is a line on the bill, default amount is bill plus fee, and the card shows both. Severity major. Verdict CHANGE.

4. Spec: "Invoice: the real InvoiceBlock, once per paid bill, quiet note 'Issues after the bill is paid'." Objection: facts forbid "invoice" for the monthly bill, and the same panel keeps "Invoice" for the same period. A guest and desk then see "Monthly bill" and "Invoice" for one month. The real block issues a VAT e-invoice (Issue invoice, Void invoice), a legal document in Vietnam. Alternative: call the block "VAT invoice", show it under the paid bill row, and state the link in one line. Severity major. Verdict CHANGE.

5. Spec: "Deposit: a card ... Apply and Refund live in Move out only." Objection: no place for the deposit when a stay is cancelled before move in. Facts: cancellation is free until 7 days before, then the first month of rent is kept. Marta pays 1,960.00 now; if she cancels 5 days before, the desk must keep 1,400.00 and return 560.00. No board shows it, and the real "Cancel booking" fee preview (`cancelFee`) does not know about deposits. Alternative: add a cancel board with the kept month and the deposit returned. Severity major. Verdict CHANGE.

6. Spec: "No 'Split payment' (not in the real app)". Objection: partial payment of a bill is normal (Hugo pays 1,000.00 now). The spec does not say where a partial payment is applied or what the card shows after. Alternative: card shows "Paid 1,000.00, left 630.40" and the footer default becomes the rest. Severity minor. Verdict CHANGE.

7. Spec: "Footer primary ... disabled with the reason 'Nothing due until Dec 15' for Tom and Grace". Objection: the real footer button appears only when balance is above 0; the reason line is new but allowed by DS 5.11. The date conflicts with facts: all-in rent is due 5 days after the period starts, and period 2 starts 15 Dec, so the due date is 20 Dec (Selin's bill follows that rule: due 14 Nov). Alternative: "Nothing due until Dec 20" or fix the rule in facts. Severity minor. Verdict CHANGE.

8. Spec: boards in USD "$1,632.90". Objection: the seed hotel and the main market are VND. See `_cross` item 3. Severity major. Verdict CHANGE.

## BuildMonthlyBill

1. Spec: "Draft", filter and "Needs readings" or "Ready to check" flagged 3 days before. Objection: the Statements Segmented has no Draft option (see MoneyStatements 3), and Today (target model "Needs you now") is not named as an entry. The flag has nowhere to appear. Also facts say Ana's December bill was issued 25 Nov, six days before it is due, not 3. Alternative: bills to check show in Today under "Needs you now" and in Statements as a counted tile. Align the day count with facts. Severity major. Verdict CHANGE.

2. Spec: footer "Cancel" and "Issue monthly bill", and "Issue shows a toast with the real Undo only before the bill is sent to the guest; after that Undo is gone." Objection: DS 6.9 forbids sending a message to a guest on one click with no confirmation that names the effect. The label "Issue monthly bill" does not say Ana gets an email, or when. Undo that vanishes at an unseen moment fails design-rules 6 (show the effect before an action). Alternative: footer "Issue and send to Ana", with the effect line "Ana gets it by email now, due Dec 1", and no Undo after sending, said before. Severity major. Verdict CHANGE.

3. Spec: "A lower reading than last is refused unless 'Meter replaced' is ticked." Objection: a replaced meter needs the old final reading and the new start reading; the spec has one cell. Alternative: ticking shows two cells (old final, new start) and the effect line. Severity minor. Verdict CHANGE.

4. Spec: "A tariff change inside the period splits the row at the effective date." Objection: a split needs a reading on that date, and there is none. Evidence: readings are monthly. Alternative: say "split by days, estimate" with a quiet note. Severity minor. Verdict CHANGE.

5. Spec: "Front desk sees the cells read-only with 'Housekeeping reads meters'." Objection: honours R1 but the desk has the same dead end as StayMoveIn 5. Alternative: same "Ask housekeeping" button on the missing row. Severity major. Verdict CHANGE.

6. Spec: "Total and due: 'Total 1,632.90, due Dec 1, reference LS-101-1212'." Objection: no tax line (R3). Alternative: as StayMoveIn 7. Severity major. Verdict CHANGE.

7. Spec: "Compared with last month: '12% more than October'". Objection: none. It is a stated comparison (DS 4.8) and matches facts. Verdict KEEP.

8. Spec: "Nested side panel (the real pattern: InvoiceBlock opens its own SidePanel)". Objection: both panels are 544px and share the same edge at 1280, so the Money tab behind is hidden. I saw the nested Issue invoice dialog open over the real panel. Alternative: keep it, but show the parent name in the nested header ("Ana Reyes, December bill"). Severity minor. Verdict KEEP.

## MoveOutSettle

1. Spec: "Apply 82.80 and refund 1,417.20 ... Refund 1,417.20 by bank transfer" on move-out day. Objection: facts say "Deposit comes back within 7 days after move out, once the room is checked." The board refunds before the room is checked. If housekeeping finds the lamp broken after Marco leaves, the deposit is gone. Evidence: facts, "Rules the boards show". Scenario: Marco, 204, Friday; Tuan inspects at 15:00; damage found after the refund. Alternative: Move out applies the final bill and creates "Refund 1,417.20 after the room check", visible to the desk and housekeeping, approved by the manager when checked. Severity blocker. Verdict CHANGE.

2. Spec: "Final readings ... Read-only for the desk (Read by housekeeping, photo)". Objection: Marco leaves Friday and the final bill needs his readings. If they are missing the desk is stuck with no action. Alternative: "Ask housekeeping to read" button, and the footer says "Waiting for readings". Severity major. Verdict CHANGE.

3. Spec: "Buttons 'Ask the manager' and 'Keep the stay' (max two)." Objection: this is a move-out, not a cancellation, and "Keep the stay" is the risk-queue wording (`risk.cancelKeep`). It reads as undoing the stay. Alternative: "Ask the manager" and "Go back". Severity minor. Verdict CHANGE.

4. Spec: the over-limit state. Objection: no board for "refund waiting for the manager". This is the likely case here (1,417.20 is above the desk limit). The room status, the guest's stay status and what the desk sees are not shown. Evidence: the real Payments page shows "Refunds waiting ... Withdraw". Alternative: add `long-stay-move-out-waiting.html`: stay is "Moved out", refund shows "Waiting for the manager" with Withdraw. Severity major. Verdict CHANGE.

5. Spec: "Adding one needs a reason and a photo." Objection: the desk is on a desktop with no camera path; the app has no damage or photo upload (spec admits). Damage is found by housekeeping after the guest leaves (Issues screen is theirs per personas). Alternative: housekeeping adds damage from the room check on a phone; the desk sees it read-only unless the manager edits. Severity major. Verdict CHANGE.

6. Spec: "Refund ... opens the real Dialog naming the effect and the approver". Objection: the real refund requires a reason ("Write a reason to refund."); the Dialog has none. Alternative: prefill "Deposit return" as the reason. Severity minor. Verdict CHANGE.

7. Spec: "Refund 1,417.20 by bank transfer" with Choice. Objection: nobody captured the guest's bank account. Alternative: take "Refund to" details at move in, or show "ask guest" on this panel. Severity minor. Verdict CHANGE.

8. Spec: "the word 'Late fee' today means a late check-out fee ... the real label should become 'Late check-out fee'". Objection: none; the real panel has a late check-out fee and waive flow, so the clash is real. Verdict KEEP, but the real strings and the Dialog must be named in the cross spec as a change with the owner's ruling.

9. Spec: facts show Marco's November bill 1,214.40 and a move out on 27 Nov, with no line for rent already paid for 28 to 30 Nov. Objection: a desk person will ask if unused nights are refunded. Alternative: one line "Rent paid to Nov 30. No refund of unused nights (notice rule)". Severity minor. Verdict CHANGE.

## MoneyStatements

1. Spec: "Statements folded into Payments (rejected): payments are money taken, statements are money owed, so two jobs." Objection: the real Payments page already shows "Still to collect 129,000, 4 guests here today" and "See who owes", so money owed already lives there. Evidence: /payments at 1280 and 390. A fourth tab (Payments, Statements, End of day, Invoices) also adds to a tab row that has 3 today; not tested at 390 or with German text. Alternative: extend "See who owes" with a Long stay group and the Late filter; add Statements as a tab only if the owner wants it. Severity major. Verdict CHANGE.

2. Spec: "Status Segmented: All, Late, Open, Not due, Paid" and "Draft" in bill panel. Objection: no Draft option, so draft bills cannot be found. "Open" and "Not due" have no stated rule: Ana (due in 6 days) is Open, Tom (due in 20) is Not due. Alternative: drop "Not due" (the Due column says it), add Draft only for roles that build bills. Severity major. Verdict CHANGE.

3. Spec: "Billed in November $7,290.00". Objection: the tile has no comparison (DS 4.8). Evidence: tile 2 and 3 have one. Alternative: "Billed in October" on the note, or "6 bills". Severity minor. Verdict CHANGE.

4. Spec: "Deposits held $5,500.00 ... 'Held, not money taken'" in the desk list. Objection: the desk does not chase deposits; Lan's decision is "whose bill do I chase". Persona rule 3: not the chore of this role. Alternative: keep on Manager and Owner, and show the deposit on each stay. Severity minor. Verdict CHANGE.

5. Spec: "Row action is a quiet button 'Take payment' on late and open rows only." Objection: repeated identical labels in a list; ai-design-check expects a name per row ("Take payment from Hugo Tran"). Alternative: aria-label with the guest name. Severity minor. Verdict CHANGE.

6. Spec: "A search box ... above 25 rows." Objection: design-rules 4 and DS 4.10 say every list that can grow has search. A list of 7 long stays may reach 300. Alternative: always show it. Severity minor. Verdict CHANGE.

7. Spec: "500 rows: page at 25 with '26 to 50 of 312'". Objection: the board is named 500 rows and shows 312. Evidence: the count in the footer must match the board name. Alternative: "26 to 50 of 500". Severity minor. Verdict CHANGE.

8. Spec: Revenue board "names hidden, see cross spec". Objection: Revenue has no Money menu item (target model, personas) and the real panel hides the Money tab from Revenue. A board for a role that cannot reach the screen is a proposal for a feature nobody asked for. Facts decision 3 is open. Alternative: cut the Revenue variant, show "Ask the front desk" no-access board for Revenue only. Severity minor. Verdict CUT.

9. Spec: "Hugo Tran Room 210, November, 1,605.40". Objection: stats. Late tile 1,605.40 and 22% match (1,605.40 / 7,290.00 = 22.0%); but the late fee 25.00 is not in the tile or the amount. Alternative: show "1,605.40 + 25.00 fee" on the row. Severity minor. Verdict CHANGE.

10. Spec: "At 744 the table keeps 4 columns ... tiles use the real 2 column grid" at 390. Evidence: /payments tiles are 2 columns at 390 and there is no page overflow. Verdict KEEP.

## CalendarLongStays

1. Spec: "Evidence: Airbnb and Mews show a stay continuing". Objection: no URL given, so I cannot check it, and I did not browse either. Alternative: add the page URLs. Severity minor. Verdict CHANGE.

2. Spec: "Dragging a long stay's end is off ... no end grip appears." Objection: the real page also moves and shortens stays with Alt and Shift plus arrow keys, and drags the whole bar to another room. The spec turns off one path only. A drag to another room changes room type, price, meters and deposit. Evidence: real hint text and `CalendarGrid` grips. Alternative: for long stays, disable drag-move and the keyboard shortcuts too, and route "Change room" through a panel action that shows the price and meter effect. Severity major. Verdict CHANGE.

3. Spec: "a small danger dot with a name ('Bill late') on a bar whose bill is late". Objection: a dot is colour alone on a 1280 bar (DS 5.6); the real bar already has a notes dot, so two dots can be confused. Alternative: icon (Font Awesome) plus the accessible name, a shape unlike the notes dot. Severity major. Verdict CHANGE.

4. Spec: "Hover card ... 'Next bill Dec 1, $1,632.90'". Objection: Revenue has Calendar read-only (target model) and must not see money or guests' debts (DS 6.8). The spec does not gate the hover line. Alternative: the line shows for Owner, Manager and Front desk only. Severity major. Verdict CHANGE.

5. Spec: "Long stay, month 3 of 6" for Ana on Nov 25. Objection: on 25 Nov Ana is in month 2 (moved in 1 Oct; Oct is 1, Nov is 2). Month 3 is the bill still to come. Evidence: facts. Alternative: "Month 2 of 6, next bill 3 of 6 on Dec 1". Severity minor. Verdict CHANGE.

6. Spec: "Bills late show 'Bill late, 24 days' in that line." Objection: the real attention banner ("Needs attention today (3)", kinds `owes`, `leaves_owing`) is where Lan looks first and the spec does not touch it. Hugo, 24 days late, would only show as a dot on a bar. Alternative: add a "late bill" kind to the banner with the amount. Severity major. Verdict CHANGE.

7. Spec: "A 365 night bar clipped at both ends shows arrows at both." Objection: none. Matches real `cutLeft` and `cutRight`. Verdict KEEP.

8. Spec: "Calendar API caps a request at 62 days and a stay at 60 nights ... lift the limits." Objection: none, and I saw `DAYS = 14` in the real page. Verdict KEEP.

## FACTS-staff and _cross-staff

1. Cross: "Panel. ... 34rem at 1280 and 744." Wrong at 744 (see StayMoveIn 1). Severity major. Verdict CHANGE.

2. FACTS-staff 7: "Late fee waiver: owner only (R2)". Objection: facts line 82 and open decision 2 say the manager; the new line wins by ruling R2 (a setting, default owner). But persona Linh "does not do day to day work" and the waiver is 25.00. Daniel sees "Ask the owner" with no way to ask. Alternative: "Ask the owner" creates a waiting item like the real refund wait, and the Money tab shows "Waiting for Linh". Severity major. Verdict CHANGE.

3. Cross item 10 "Dates and money follow the real formatters" and facts "USD". Objection: the seed hotel and the main market are VND (`₫12,000`, no decimals). A tariff of "0.15 per kWh" cannot show in VND, which has no minor unit; real tariffs are whole numbers such as 3,500 per kWh. The boards would teach a layout that breaks at the first real hotel. Alternative: keep USD facts, and add one VND proof board (itemized Money tab) plus a rule: unit prices show with 3 decimals when the currency has 2 and 0 when it has 0. Severity major. Verdict CHANGE.

4. Cross: R3 tax after N nights. Objection: no staff board shows a tax line or "no tax" with its rule. Severity major. Verdict CHANGE (see StayMoveIn 7).

5. Deposits and End of day. Objection: deposits are taken in cash or card and refunded from the drawer. The real End of day close counts cash; the spec says nothing about the deposit in the counted cash, and "Taken today" would count deposits as revenue. Scenario: Mai counts 1,800.00 for Priya and the report shows 1,800.00 taken against 300.00 rent. Alternative: End of day lists deposits apart: "Deposits taken 1,500.00" and "Deposits returned". Severity major. Verdict CHANGE.

6. Dates. Objection: facts "Dec 1" with no year on a stay that crosses a year (Ana, Oct to Mar). Alternative: show the year when the stay crosses a year ("Mar 31, 2027"). Severity minor. Verdict CHANGE.

7. Status vocabulary. Objection: cross item 10 "Moved in / Moved out" adds two more words to a badge set that already has Confirmed, Checked in, Pending (DS 5: 5 kinds). Severity minor. Verdict CHANGE with MoveIn 11.

8. Facts stats. Objection: Tom and Grace's "due 15 Dec" breaks the all-in rule (5 days after period start, so 20 Dec). Ana "month 3 of 6" on 25 Nov. Facts say Ana's December bill was issued 25 Nov; the Build spec says Draft 3 days before. I checked the other sums and they add up: 1,632.90, 7,290.00, 22%, 5,500.00 and 7,000.00 deposits, 82.80, 1,417.20, 300.00, 4,260.00, 3,040.00, 181 nights, 92 nights. Severity minor. Verdict CHANGE.

9. R1 to R4 check. R1 honoured on every staff board (desk read-only), but it creates three dead ends (StayMoveIn 5, BuildMonthlyBill 5, MoveOut 2). R2 honoured on text, not as a flow. R3 not shown. R4 shown for plan lines, not for the reader or waiver rules on the boards. Severity major. Verdict CHANGE.

10. Foreseeable ai-design-check findings: repeated "Take payment" row buttons without a name; a status Segmented with a mix of 5 plus Draft; dot-only markers; tile with no comparison; hover-only card on the 1280 grid (touch and keyboard get it only at 744 and 390). Severity minor. Verdict CHANGE.

## What the designer got right

- No Move in tab; the chain stays in the footer, matching the real panel (4 tabs, footer chain, More actions at the start).
- Panel width 544px at 1280, nested side panel for the bill, and no dialog for a form. The nested Issue invoice panel is real.
- The real tab names (Booking, Money, Documents, Notes) and the note that old boards used tabs that do not exist.
- "Take payment" as the Money tab footer pattern, amounts through the real `formatMoney` (symbol first, tabular, right aligned).
- Folding paid and future bills into one line (R2 of the fold rule) and showing only the open and next bill.
- Seeing the "Late fee" versus late check-out clash before it shipped.
- Calendar: real `cutRight` bar, no month ticks, day list at 744 and 390, 14 day grid, API limits named.
- Facts sums are right (every total I recomputed adds up, except the two dates above).
- Statements: tiles 2 columns on a phone (real), row click opens the Money tab (real), 4 columns at 744.
- Every spec names its rejected alternatives and the backend that does not exist yet.

## Points I expect the designer to resist

- Deposit refund timing (MoveOut 1). They will say desks refund on the day. Facts are binding: 7 days after the check.
- Statements as its own tab (MoneyStatements 1). They will say owed and taken are two jobs. The real Payments page already shows both.
- "Move in" wording (StayMoveIn 11). They will say it is the owner's to rule; I accept, if the board lists what else changes.
- The VND board (cross 3). They will say facts are USD. I say a seed hotel in VND is what the owner opens.
- Cutting the Revenue board and the deposits tile (MoneyStatements 4, 8). Minor, I can lose these.

## Could not verify

- Competitor claims (Airbnb, Mews) in CalendarLongStays: no URL given, not opened.
- Panel width at 744 and 390 measured from code, not on screen (no stay bar reachable in the day list during my run).
- Footer text wrap at 390 and German length; Money tab row at 390 with 4 tabs.
- The "existing refund limit setting" value and where it is set; the nested panel width in the real app; whether the real Calendar attention banner can hold a new kind without a backend change.
