# Long stay audit A

Method: khang-design-audit sections 1, 2, 2b, 3, 4. Boards looked at in Edge through Playwright at 1280, 744 and 390 wide, in right-to-left, and with every label 40 percent longer. Screenshots were retaken after the fixes. Rule numbers are the 39 rules in `long-stay-design-brief.md` (B) and the sections of `docs/design-system.md` (DS). Numbers come from `long-stay-facts.md`.

Test note: the static server on port 4185 serves `.css` as `application/octet-stream`, so Edge ignores the stylesheets. The scripts force `text/css`. The boards are fine when opened any other way.

### Guest: Monthly stay price, all-in (guest/long-stay-book-allin.html) as guest at 1280, 744, 390
Purpose: show the whole stay price and what is due today before the guest pays.
Role and actions: Marta Silva, guest. Read the total, check what is included, pay 1,960.00.
Visual gate: pass. Eye lands on 4,260.00 first, then the Pay now button. 5 named blocks plus one primary button. Gaps and edges are even.
Design system rules:
- B1, B2, B6: pass, tokens only.
- B5, DS 3 Cards: pass, 1px border, 16px radius, no shadow.
- B8, DS 2: pass, button 44px, text 16px on the phone frame.
- B10: pass, 3 monthly bills are one line group.
- B28 (390): fail before, pass after. The page scrolled sideways (504px in 390px) because `.desk` had a fixed 480px minimum.
- B33, B31: pass. Long labels wrap, nothing is cut. Right-to-left keeps money in order.
- Numbers (facts): fail before. "You save 33%" is wrong, 6,300 against 4,260 is 32.4%. Pass after. 1,400 plus 60 plus 500 is 1,960. 4,260 is 3 x 1,400 plus 60.
- Glossary: pass. No tenant, lease, invoice.
- No hidden fee: fail before. Cancel said "Set by the owner, shown here in one line before you pay", which hides the rule.
Findings:
1. Saving figure 33% is wrong (numbers, high).
2. Cancel rule is a placeholder, not the rule (no hidden fee, high).
3. Page scrolls sideways at 390 (C, high).
Changes:
1. Now "so you save 32%" - Why: the guest can check the sum and it matches.
2. Cancel row now "Free until 7 days before move in, then the first month of rent is kept" - Why: the guest knows what cancelling costs before paying.
3. `.desk` minimum is now `min(480px,100%)` and `.phone` has `max-inline-size:100%` - Why: no sideways scroll on a phone.
Not done: no empty or error state (the board claims none). Payment failure screen is another board.

### Guest: Monthly stay price, itemized (guest/long-stay-book-itemized.html) as guest at 1280, 744, 390
Purpose: show what is fixed, what depends on use, and what the guest pays today.
Role and actions: Daniel Okafor, guest. Choose parking, read the total, pay.
Visual gate: pass after, fail before. Before, the parking switch did nothing, so the Pay now total could not be trusted.
Design system rules:
- B8, DS 2: fail before. Yes/No switch was 32px high. Pass after, 44px, keyboard and screen reader roles added.
- B21 (effect before saving): fail before. Pass after, 3,040.00 with parking off, 3,070.00 with parking on (1,500 + 15 + 25 + 1,500 + 30). Both frames follow the switch.
- B13 (compared with): fail before. "A typical month: about 40.00" had no source. Pass after, "214 kWh and 9 m3 in a month cost 42.90" (32.10 plus 10.80, Ana's December readings).
- Facts, rent due: fail before. Text said "due 5 days after its period starts", which is the all-in rule. Itemized rent is due on the first day of the month.
- B28 (390): fail before (sideways scroll, same cause as above). Pass after.
- B1, B2, B5, B10, B31, B33: pass.
Findings:
1. Parking switch changes nothing (A, high).
2. Switch 32px high (C, medium).
3. Typical month figure has no source (H, medium).
4. Wrong rent due rule and placeholder cancel text (facts, high).
5. Sideways scroll at 390 (C, high).
Changes:
1. Inline script: switch updates the Parking row, the total and the button text, by click, Enter or Space - Why: the number on the button is what the guest pays.
2. Switch segments are 44px - Why: a thumb can hit them.
3. Example line with 42.90 - Why: the guest can see where the figure comes from.
4. "Rent is due on the first day of each month" and the 7 days cancel rule - Why: it matches the plan the owner approved.
5. Width fix as on the all-in board.
Not done: a "you save" line against nightly (38%) is not on this board, because the brief did not ask for it.

### Guest: Your bills (guest/long-stay-bills.html) as guest at 1280, 744, 390
Purpose: show what the guest owes, how to pay, and what leaving costs before notice is sent.
Role and actions: Ana Reyes, guest. Pay the December bill, check the deposit, give notice.
Visual gate: pass after. Before, the bill table at phone width had 3 columns and wrapped the line names into 3 to 4 lines. Now two columns, basis under the name.
Design system rules:
- B24, B25, B27: pass. Table, money right aligned. Phone has no sideways scroll after the fix.
- B30 (390 rows): fail before, pass after.
- B6: pass. Badges have a dot and a word (Due 1 Dec, Paid, Held, Not yet issued).
- B15, B38: pass. Notice shows its cost first and says nothing is sent yet.
- Facts: December bill 1,632.90 and its lines add up (1,500 + 15 + 30 + 25 + 20 + 32.10 + 10.80). Reference LS-101-1212 matches.
- Facts, bills list: fail before. "Dec to Mar, 4 bills, not yet issued" counted December twice, because December is the open bill above it. Pass after, "Jan to Mar, 3 bills" (2 paid + December + 3 = 6).
- Notice step: last night Fri 25 Dec 2026 and rent owed through 25 Dec shown (25 Nov plus 30 days). Row label was vague, now says "Rent owed through 25 Dec, already on your December bill".
- B31, B33: pass in right-to-left and with 40 percent longer text.
Findings:
1. Bill table too narrow on a phone (C, high).
2. Fold line counted December twice (numbers, medium).
3. Rent row label did not name the date (F, medium).
4. Sideways scroll at 390 (C, high).
Changes:
1. Table is Line and basis plus Amount - Why: each line reads on one or two rows.
2. "Jan to Mar, 3 bills" - Why: the six bills add up.
3. New row label - Why: the guest sees the date the rent runs to.
4. Width fix.
Not done: the facts file itself says "Dec to Mar, 4 bills". The lead should fix `long-stay-facts.md` line 55, and other boards that copy it (staff statements boards were not in my scope). The 1,500.00 owed through 25 Dec is the full December rent, not 25 of 31 days. The facts file gives no prorated figure, so I kept 1,500.00.

### Housekeeping: My rooms, long stay (housekeeping/long-stay-rooms.html) as housekeeping at 1280, 744, 390
Purpose: Tuan sees which long-stay room needs a clean and which meter is missing, and does both in one round.
Role and actions: Tuan, housekeeping. Read the Room 305 water meter, start the weekly clean, start an on request clean.
Visual gate: pass. One primary action per card, reading card is first, 3 cards, one left edge.
Design system rules:
- B8, DS 2: pass, controls 44px, input 16px at 390.
- B18: pass, short field for the reading.
- Personas: pass, no money, no prices, no guest names. The decision note says front desk may correct a reading and flags the open question.
- B12, B6: pass. Badges "Due 24 Nov", "Weekly", "On request" have a dot and a word.
- Accessibility: fail before. The reading "field" was a div with `role="textbox"`, so it could not be typed into. Pass after, a real number input with a name.
- B31, B33: pass. Right-to-left and 40 percent longer text wrap, nothing is cut.
- Facts: Room 305 water reading due 24 Nov matches. Last reading 41.8 m3 is not in the facts file (see below).
Findings:
1. Reading field not an input (E, high).
2. Last reading line said 24 Oct, but Tom and Grace moved in on 15 Nov (facts, medium).
Changes:
1. Real `<input>` with `inputmode="decimal"` - Why: Tuan can type the number on the phone.
2. "Last reading 41.8 m3 at move in, 15 Nov" - Why: the first reading of that stay cannot be from October.
Not done: 41.8 m3 is not in `long-stay-facts.md`. Add it there or remove the number. The board has no error state for an empty or lower reading. The bottom bar has 3 links, like the neighbouring boards.

### Revenue: New long-stay plan, desktop (revenue/long-stay-plan-editor.html) as revenue at 1280, 744, 390
Purpose: Rita sets rent, deposit, extras and rules, and sees what the guest will pay.
Role and actions: Rita, revenue. Pick the fee model, fill the plan, save.
Visual gate: pass with one note. The plans list sits above the form and pushes the form 400px down. It shows how the new row looks, so I kept it.
Design system rules:
- B17, DS 3 Form 1: pass, full page because of the extras table.
- B21: pass, "Guest pays 1,500.00 for 30 nights instead of 2,400.00, 38% less" is right (900 of 2,400 is 37.5%).
- B22: pass, savebar names the action. It is sticky in the browser (the full-page screenshot shows it mid-page).
- B37: pass, no guest names, preview has none.
- B8, DS 2 (controls 44px in forms, 14px text on desktop): fail before. Inputs were 40px high with 13.33px browser default text, segment 32px, Back to Plans 36px. Pass after, 44px and 14px.
- Facts, cleaning: fail before. Itemized plan showed "Cleaning every, days 7". Itemized cleaning is on request at 15.00 per visit.
- Cancellation: fail before. The editor had no cancellation field, yet the guest boards show a cancel rule.
- B13, B14: pass, the saving line says what it compares with.
- B31, B33: pass.
- Shell navigation links are 40px (mock.css `.nav a`). Not changed, shared by all staff boards.
Findings:
1. Inputs and buttons under 44px, default input font (B8, high).
2. Wrong cleaning rule for itemized (facts, high).
3. Cancellation rule has nowhere to be set (A, high).
Changes:
1. `.btn`, `.input` and `.seg span` use `--control-height`, inputs inherit the 14px body font - Why: bigger targets and the same text size as other boards.
2. "Cleaning per visit, USD 15.00" and a matching preview line - Why: matches the itemized plan.
3. "Free cancellation until, days before move in, 7" and "After that the first month of rent is kept" - Why: Rita sets the rule the guest reads.
Not done: Rent due is a fixed text box that looks like a field. It is not editable by design (facts say first day of the month). Plan list stays above the form.

### Revenue: New long-stay plan, phone (revenue/long-stay-plan-editor-phone.html) as revenue at 390 (also looked at 1280 and 744)
Purpose: same as the desktop board, from a phone.
Role and actions: Rita. Fix the empty Notice days field, then save.
Visual gate: pass. One column, preview last, save bar names the missing field. Disabled button gives its reason ("Add notice days to save") and the field shows an error under it.
Design system rules:
- B8, B9: fail before. Top "Plans" button and bottom bar links were 36 to 40px. Pass after (44px or more). Inputs are 16px and 44px.
- B16, DS 6.11: pass, the error is beside the field and not colour alone (text under the field).
- B22: pass, reason shown.
- Facts, cleaning: fail before. This is the all-in plan, but it showed "Extra cleaning per visit 15.00". All-in cleaning is every 7 days. Pass after.
- Cancellation: fail before, same as desktop. Pass after.
- Numbers: 1,400 for 30 nights instead of 2,100, 33% less is right (700 of 2,100). Preview 1,400 + 60 + 500 = 1,960 is right.
- B28, B31: pass. Right-to-left looks right, no sideways scroll at 390 (the first look was already clean).
Findings:
1. Touch targets under 44px (C, high).
2. Wrong cleaning rule on an all-in plan (facts, high).
3. No cancellation field (A, high).
Changes:
1. 44px minimum on the top button and bottom links - Why: easy to tap.
2. "Cleaning every, days 7" - Why: matches the all-in plan.
3. Cancellation field added.
Not done: Notice days is empty on purpose to show the off state, so the board never shows a saved plan on a phone.

## Report

| Board | Roles | Widths | Fails found | Fixed | Left and why |
| --- | --- | --- | --- | --- | --- |
| guest/long-stay-book-allin | guest | 1280, 744, 390, rtl, +40% | 3 | 3 | none |
| guest/long-stay-book-itemized | guest | same | 5 | 5 | no "you save" line, not asked |
| guest/long-stay-bills | guest | same | 4 | 4 | facts file line 55 still says "Dec to Mar, 4 bills"; 1,500.00 rent owed has no prorated figure in the facts |
| housekeeping/long-stay-rooms | housekeeping | same | 2 | 2 | 41.8 m3 is not in the facts; no empty or error state for the reading |
| revenue/long-stay-plan-editor | revenue | same | 3 | 3 | plan list above the form; shell nav links 40px; Rent due looks like a field |
| revenue/long-stay-plan-editor-phone | revenue | 390 (1280, 744 looked at) | 3 | 3 | none |

What I could not check: real touch on a phone, a screen reader, and the axe test. I did not run the checker `ai-design-check`, because the brief named Playwright measurements only. Edit's Playwright run measured heights, font sizes and sideways scroll, with 0 overflow and no control under 44px except the shared 40px shell nav on the desktop revenue board.

The 3 changes a person using the app would notice first:
1. On the itemized booking board the parking switch now changes the Pay now total, 3,040.00 off and 3,070.00 on.
2. On the all-in board "you save" now reads 32%, the true figure.
3. On the bills board the notice step shows the real cancel and notice rules, and the bill table reads on a phone without 4 line wraps. The guest boards also no longer scroll sideways at 390.
