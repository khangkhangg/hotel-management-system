# Long stay audit B: front desk Stay panel boards

Date 2026-11-30. Role: front desk (Lan). Widths 1280, 744, 390, plus right-to-left (1280 and 390) and labels lengthened 40 percent (1280). Screenshots by Playwright with Chrome, each one looked at after the last change. Sources: long-stay-facts.md, long-stay-design-brief.md, design-system.md (DS), design-rules.md, personas.md, target-model.md (TM 4.2), mock.css, stay-panel.html, stay-money-tab.html, stay-panel-states.html.

Setup note: the static server on 4185 sends CSS as application/octet-stream, so Chrome ignores it. I forced text/css inside Playwright only. Open the boards through a server that sends text/css, or they show unstyled.

Rules applied to all five boards (rule numbers are DS sections and brief items):
- DS 3 Detail 1, TM 4.2: footer primary follows the stay. Pass on all five.
- DS 5.11: disabled button gives its reason. Pass (move-in blocked state, allin Record payment, itemized e-invoice).
- DS 3 Form 7, brief 21: effect shown before money changes. Fixed on move-in (effect line was last, now first).
- DS 6.9: refund names its effect in a dialog. Pass on move-out.
- DS 2, brief 8: 44px targets. Failed before (buttons 36px, inputs 40px, tabs 42px). Fixed, measured 0 targets under 43.5px at all widths.
- DS 5.10, brief 27: no page scroll sideways. Failed at 390 on allin, itemized and bill-panel (11 to 114px). Fixed, measured 0.
- DS 4.6, brief 31: logical properties. mock.css `.num`, `td.act` and `.kbd` use physical right and left, so numbers did not mirror. Overridden in each board. Numbers and dates are wrapped so they keep their direction.
- DS 6.4 to 6.6: no emoji, no new icons, no tracked caps. Pass. Font Awesome is not used because the neighbour boards use text and entities.

### Move in (long-stay-move-in.html) as front desk at 1280, 744, 390
Purpose: let Lan move Priya in and take 1,800.00 once.
Role and actions: front desk. Check the room, take the deposit and first bill, record first readings. 1 click to open, 1 to confirm.
Visual gate: pass. Focal point is the blue effect line then the green button. One filled button per view. 4 named blocks. Would I ship it: yes, Lan can finish it in 2 seconds of reading.
Design system rules: DS 3 Form 6 pass (button names 1,800.00); DS 3 Form 7 pass after fix; DS 5.11 pass; brief 12 error text says what to do, pass; brief 33 German length, no clipping, tabs and segments wrap, pass; brief 28 no overflow, pass.
Findings:
1. The empty-reading state was a card drawn under the scrim in the page, not a panel (states, high).
2. Effect line was at the bottom of the panel (DS 3 Form 7, medium).
3. Two filled buttons in view: New booking in the top bar and the footer (one primary, medium).
4. Controls 36 to 40px (cannot use on touch, high).
5. Quiet buttons floated off the left edge (alignment, low).
6. Meter-reading owner not flagged as open (low).
Changes:
1. Blocked state is its own panel frame below, with the disabled button and its reason. Why: Lan sees exactly what the panel looks like when blocked.
2. Effect line moved to the top. Why: stop reading after one line.
3. New booking removed from the top bar on these boards. Why: an open panel is the one job.
4. 44px controls. 5. Negative inline margin on quiet body buttons. 6. One-line note "who reads the meters" was added on bill-panel and move-out, not here.
Not done: Priya's water photo upload is a mock label only.

### Money tab, All-in (long-stay-money-allin.html) as front desk at 1280, 744, 390
Purpose: show Tom and Grace's money for a 92 night stay.
Role and actions: front desk. See whether anything is due, record a payment, see the deposit.
Visual gate: pass. First line says nothing is due today and Month 2 is due 15 Dec. Would I ship it: yes.
Design system rules: DS 3 Detail 5 money first, pass after fix; DS 3 List 8 fold repeats, pass; DS 5.11 pass; DS 5.6 status has dot and word, pass; DS 5.10 table scrolls in its own box, pass.
Findings:
1. Month 2 and Month 3 dates were wrong (data, high). Facts: 30 nights each from 15 Nov.
2. "Move in" tab on a guest who moved in on 15 Nov (wrong tab, medium).
3. Footer "Record payment" looked enabled while the note said it was not available (disabled without a reason, high).
4. Deposit card came before the bills (first look, medium).
5. Statements list behind showed 3 of 5 rows (numbers add up, low).
6. "Not due yet" wrapped to 2 lines, Period column held "Due 15 Dec" instead of the period (medium).
Changes:
1. Month 1 15 Nov to 14 Dec 1,460.00 paid. Month 2 15 Dec to 13 Jan 1,400.00. Month 3 14 Jan to 12 Feb 1,400.00. Why: matches 30 nights from arrival.
2. Tabs are Stay, Money, Messages, History. 3. Primary is disabled with the reason. 4. State line first, bills, deposit, payment form. 5. Five rows as in the facts. 6. Badges do not wrap, due date is in the badge.
Short last period: the stay has 92 nights, so 90 are three months and 2 nights remain (13 to 15 Feb), not 3. The facts give no part-month rule for all-in, and the brief's 14.00 does not match 1,400.00 per 30 nights (3 nights would be 140.00). I did not invent a price. The board shows a folded row "Last 2 nights, Not priced".

### Money tab, Itemized (long-stay-money-itemized.html) as front desk at 1280, 744, 390
Purpose: show Ana's December bill and let Lan take the payment.
Role and actions: front desk. Take 1,632.90, issue the e-invoice later, add a charge or reading.
Visual gate: pass. Bills come first, deposit second. Total 1,632.90 checked against the facts.
Design system rules: DS 3 Detail 1 pass; DS 5.11 pass; brief 10 and 25 pass (Oct and Nov folded, Jan to Mar folded, 8 rows); brief 13 meter line says "12% more than October", pass.
Findings: wrong "Move in" tab (medium); deposit before the bill (medium); the open More menu covered the deposit buttons and used a token that does not exist, `--space-5` (high); `Apply` and `Refund` had no object (low); statements list had 2 of 5 rows (low); 390 overflow 11px (high); controls under 44px (high).
Changes: tab removed; bills first; menu placed in free body space (static above the footer at phone), real tokens; buttons "Apply to a bill" and "Refund deposit"; 5 rows; overflow and targets fixed. Why: Lan can reach the payment without reading past the deposit, and nothing is hidden behind a menu.
Not done: nothing.

### Build monthly bill (long-stay-bill-panel.html) as front desk at 1280, 744, 390
Purpose: let Lan check and issue Ana's December bill.
Role and actions: front desk. Check lines, fix a reading, issue.
Visual gate: pass at 1280 and 744. At 390 the meter rows stack as label and value pairs.
Design system rules: brief 22 save bar names the action, pass; brief 15 toast says why there is no Undo, pass; brief 27 pass after fix.
Findings:
1. Meter table had 6 columns that wrapped ("214 kWh") and overflowed the page by 82px at 390 (high).
2. A made-up row "Water, example" sat inside Ana's real bill (truth, high).
3. The toast was drawn over the open panel, a state that cannot happen (medium).
4. "Board note" text inside the panel (mock chatter, low).
5. Add charge floated off the edge (low).
Changes:
1. Five columns, price moved under the meter name, rows stack at 640px and below. 2. The missing-reading case is its own frame on Ana's water row, total 1,622.10 (1,632.90 minus 10.80), water goes to the next bill. 3. Toast is its own state frame. 4. Replaced by one line "Open for the owner: who reads the meters." 5. Alignment fixed.
Not done: who reads the meters is left open on purpose.

### Move out (long-stay-move-out.html) as front desk at 1280, 744, 390
Purpose: close Marco's stay: readings, damage, final bill, deposit.
Role and actions: front desk. Confirm readings, charge damage, settle.
Visual gate: pass. Effect line first. Numbers match the facts (188 kWh 28.20, 8 m3 9.60, damage 45.00, final 82.80, refund 1,417.20).
Design system rules: DS 6.9 and 6.10 pass (dialog names effect, button is not next to a destructive one); DS 6.12 dialog is `alertdialog` with `aria-modal`; brief 38 pass.
Findings: the dialog covered the readings and hid the water row (high); the closing note was cut by the footer (medium); fields were `div` boxes with no input or label link (accessibility, medium); tabs missed Messages and differed from move-in (low); 390 overflow 90px (high); controls under 44px.
Changes: dialog is its own frame below the panel; real inputs with labels; tabs match the other boards; note shortened and body fully visible; one line on when the deposit comes back (within 7 days, from the facts); overflow and targets fixed.
Not done: Print final bill stays out, print layout is open (brief section 7).

## Not checked
Screen reader output. Real tablet touch. Landscape tablet (1133). The mock.css file itself (physical left and right) was not edited, so other boards still have those.

## Three changes a person will notice first
1. Tom and Grace's months now run 15 Nov, 15 Dec, 14 Jan, so the dates match the stay.
2. The blocked move-in and the missing meter reading are shown as real panels, and the refund dialog no longer hides the readings.
3. Every board fits at 390 and every button is 44px.
