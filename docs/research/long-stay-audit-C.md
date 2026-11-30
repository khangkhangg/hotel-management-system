# Long stay audit C: statements, calendar, manager Today, meter prices

Written 2026-11-30. Method: `khang-design-audit` sections 1, 2, 2b, 3, 4. Rule numbers are from `long-stay-design-brief.md` section 1 (R-n) and `design-system.md` (DS). Names and numbers come only from `long-stay-facts.md`.

How it was tested. Edge at 1280, 744 and 390 through Playwright, full-page screenshots read with the Read tool, then again with `dir=rtl` and with every word lengthened by 40 percent. Screenshots were retaken after every change. The static server on port 4185 sends CSS as `application/octet-stream`, so a plain browser shows these pages without styles. The test routed the two CSS files as `text/css`. Fix is on the server, not in the boards.

Desktop boards (statements, calendar, Today, meter prices) claim 1280 only. The tablet board claims 744 and the phone board claims 390. All six pass the overflow check at their own width, before and after. Desktop boards overflow at 744 and 390 like their neighbours, which was not treated as a fail.

### Statements as front desk at 1280
Purpose: Lan sees which monthly bills are late or due and takes the payment.
Role and actions: front desk (Lan). 1 Take the late payment (1 click). 2 Find a bill by guest or room. 3 Open a bill or a move out.
Visual gate: pass. Eye lands on the three tiles, then the tinted Hugo Tran row with the one filled button. 4 blocks: header and tabs, tiles, filters, table. Would I ship it: yes, the late bill is visible in the first screen without scrolling.
Design system rules: R-4 pass (3 sizes plus the 28 figure). R-5 pass (cards 1px border, no shadow). R-6 pass (5 badges, dot plus word, none from the brand). R-8 pass (chips 36px compact, allowed on desktop). R-10 pass (a count in "5 of 5"). R-13 pass (each tile says what it is compared with). R-24 and R-25 pass (table, money right aligned, tabular). R-33 pass (lengthened text fits at 1280). R-31 pass (logical properties). R-35 pass (search plus status chips). R-9 fail, fixed (chips were `span`, no keyboard, no name). DS 5.6 pass.
Findings:
1. Status "Open" and button "Open" on the same row (words, slows the task).
2. Filter chips are not controls (E, accessibility).
Changes:
1. Button reads "Open bill" - Why: a person reading "Open" next to "Open" cannot tell the status from the action.
2. Chips are buttons with `aria-pressed` - Why: keyboard and screen reader users can filter.
Not done: no "New booking" button in the top bar like `money-today.html`, because it would be a second filled button next to "Take payment". Revenue never sees names: not applicable, this is a front desk board. Facts check: Billed 7,290.00, Late 1,605.40 (22%), Deposits held 5,500.00 and 7,000.00 once Priya Nair moves in. All recomputed and equal.

### Statements as front desk at 744 (tablet board)
Purpose: same as above, from a tablet at the desk.
Role and actions: front desk. 1 Take payment, Hugo Tran. 2 Filter. 3 Tap a row.
Visual gate: pass. One filled button under the list, rows are 73px, tinted late row. Would I ship it: yes.
Design system rules: R-8 and R-9 fail, fixed (rail icons were 20px wide and had no name, tab row was 42px). R-24, R-29 pass (no `:hover` rule, tap only). R-30 pass (name, one line, amount and badge). DS section 2 tablet pass (3 tiles in one row, chips wrap).
Findings:
1. Rail icons: 20px targets, no accessible name (cannot use).
2. Tab row 42px high (slows the task on touch).
3. Chips were spans.
Changes:
1. Rail links are 44px, carry `aria-label`, and Money has `aria-current` - Why: a thumb can hit them and a screen reader says where they go.
2. Tabs are 44px - Why: 44px is the touch target.
3. Chips are buttons.
Not done: the 13px size in `.tile .label` comes from `mock.css` and was not edited.

### Statements as front desk at 390 (phone board)
Purpose: find the late bill and take the payment from a phone.
Role and actions: front desk. 1 Take payment. 2 Filter by status. 3 Open a bill.
Visual gate: pass after fixes. Before: the active "Statements" tab was off screen (tab ended at 475 of 373 visible) and the Search button was 36px. Now the tab row starts scrolled so Statements is fully inside (259 to 373) and the strip still scrolls. Would I ship it: yes.
Design system rules: R-8 fail, fixed (Search 36px, tabs 42px, bottom bar links 40px by 30px). R-30 pass (main text, one line, badge, plus the amount on the right). R-25 fail, fixed (amount sat inside the sentence and wrapped, now right aligned over the badge). R-8 input text: no input on this board, chips are 16px. R-27 pass (chip strip scrolls inside its own box, page width 390).
Findings:
1. Active tab hidden (cannot use the tab it opened on).
2. Targets under 44px.
3. Money inside the supporting line.
4. Chip text was 13.33px after turning spans into buttons (caught in the retest).
Changes:
1. A 2 line script scrolls the tab strip to the end, also after the font loads - Why: Lan sees which tab is open without a swipe.
2. Search, tabs and bottom bar links are 44px - Why: touch targets.
3. Amount right aligned in its own column - Why: figures line up and the date no longer wraps.
Not done: with 40 percent longer text the supporting line wraps to 2 lines for two rows. Allowed (wraps, nothing is cut).

### Calendar with long stays as front desk at 1280
Purpose: see which rooms are held for months, when the next bill falls and which stay has a late bill.
Role and actions: front desk. 1 Read the board. 2 Open a stay by tap. 3 New booking (top bar).
Visual gate: pass after fixes. The open tip covered Priya Nair's label and the grid was honest only in part. Would I ship it: yes.
Design system rules: R-6 pass (dot plus word in the legend). R-24 and the arrows mirror in right-to-left (checked). R-33 fail, fixed (Dara Pham bar cut its label at 40 percent more text). R-35 fail, fixed (filter said "Long stays" while a nightly stay showed). DS 3 Calendar pass (today marked, tap opens).
Findings:
1. Ana Reyes bar said "Month 3 of 6". Facts: moved in 1 Oct, so on 25 Nov she is in month 2 of 6 and her next bill is 1 Dec (wrong data).
2. Hugo Tran and Priya Nair had no end, which is honest, but did not say so.
3. Marco Lindt moves out Fri 27 Nov but his bar ran one day past Dara Pham's bar that also leaves Fri 27.
4. The open tip hid the Priya Nair bar.
5. Dara Pham label cut when text grows.
6. Filter "Long stays" with a nightly stay shown.
Changes:
1. "Ana Reyes, Month 2 of 6, next bill 1 Dec", tip adds "Stay ends 31 Mar 2027" - Why: the label now matches the bill she will get.
2. "Hugo Tran, continues" and "Priya Nair, moves in today, continues", no end date - Why: the facts give none.
3. Marco bar ends where Dara's does - Why: one rule for the last night.
4. Open tip moved to Hugo Tran, drawn above his bar over empty cells - Why: it hides no label.
5. Dara bar uses the long bar label with ellipsis and a tip, label "Dara Pham" - Why: a short name fits at normal size and the tip holds the rest.
6. "All" is on - Why: the board shows a nightly stay for contrast, so the filter must not say otherwise.
Not done: no tablet or phone calendar board exists for long stays. Dara Pham is not dimmed by the "Long stays" filter because there is no token for dimming.

### Manager Today with long stays as manager at 1280
Purpose: Daniel sees the 3 things stuck on long stays and decides the money one first.
Role and actions: manager. 1 Approve or reject the 1,417.20 refund. 2 Waive the late fee. 3 Add the missing reading.
Visual gate: pass after fixes. Eye lands on the refund row with the one filled button. 3 blocks plus the dialog. Would I ship it: yes.
Design system rules: R-15 and DS 6.9 fail, fixed (Approve refund had no confirm step). R-38 pass for the waiver dialog (names 25.00). R-6 pass. R-24 pass (tables, no cards). R-31 and R-33 pass (checked in right-to-left and lengthened).
Findings:
1. No confirm step for Approve refund (wrong, a money action on one click).
2. The late fee waiver answered an open question: "manager" was presented as settled.
Changes:
1. A second state under the page: "Approve refund for Marco Lindt?" with the amount, "Pays back 1,417.20 of the 1,500.00 deposit by bank transfer, after the final bill of 82.80 is taken from it", the reason it cannot be undone, and the button "Approve refund 1,417.20" - Why: the person sees the amount and the effect before money leaves.
2. One line note above the list: "Open decision: who may waive a late fee, the manager or the owner. Shown as the manager until you decide." - Why: the board no longer claims a decision nobody made.
Not done: the refund limit amount is not in the facts, so the row says "above the front desk limit" without a figure.

### Meter prices as owner (Setup) at 1280
Purpose: Linh sets the price of electricity and water once, sees which meters exist and decides who reads them.
Role and actions: owner. 1 Save the electricity price. 2 Confirm who reads the meters. 3 See missing readings.
Visual gate: pass after fixes. A side panel over the page, tables one on top of the other. Would I ship it: yes.
Design system rules: R-17 pass (6 fields or fewer in the 480px panel). R-21 pass (the effect line is above Save). R-22 pass ("Save price"). R-35 fail, fixed (the meter list can grow and had no search). R-14 pass (the effect line shows a reason). R-24 pass. R-31 pass in right-to-left, the panel moves to the left edge.
Findings:
1. Room 102 showed 4,210.0 kWh and 118.4 m3, copied from room 101. Facts: first readings 1,042.0 kWh and 63.5 m3 (wrong data).
2. "Who reads the meters" was a pre-ticked radio pair, an answer, and the note was cut by the panel.
3. The effect line said "12% more than last month", which is about usage, not about the price.
4. The column "Effective from" held "Until 30 Sep 2026" in two rows.
5. "Journey O8" appeared twice (panel head and foot).
6. Meters list had no search or filter.
Changes:
1. Room 102 reads 1,042.0 kWh and 63.5 m3 - Why: they are the numbers on Priya Nair's move in.
2. One line note, "Open decision: who reads the meters. Shown as housekeeping until you choose." - Why: an open decision is not an answer, and it fits left of the panel.
3. "Ana Reyes, December bill: 214 kWh x 0.15 = 32.10 USD, 12% more than October" - Why: it says whose bill the example is and what 12 percent compares.
4. Header "Dates", cells "From 1 Oct 2026" and "Until 30 Sep 2026" - Why: each cell fits its header.
5. Journey label only at the foot.
6. Search box and chips "All 5" and "Missing 1" over the meters - Why: with 40 rooms the list needs them.
Not done: "Setup" tab row. This board already has "Meter prices" in its tab row, and the other Setup boards show a tab row without it, so nothing was added to them (they are other boards). Not drawn: close with unsaved changes. Font Awesome: no board in this set loads it, so the entity glyph icons stay.
