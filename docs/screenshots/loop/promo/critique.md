# promo: Promo codes board, New code panel
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- FIX percent above 100 names the range (done, test)
- FIX tabs grouped (done)
- SKIP estimate for a new code not credible next to actuals (server preview rule)
- SKIP RUN3TEST leftover is demo data

## Element log
- board, Suggested table, Your codes empty state, New code panel (code, Percent/Amount toggle, value error, dates, weekdays, audience, limits, keep use on cancel, preview, Create code) read at 1280

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2
Fixed: gain and extra nights are hidden until a code has sold ('Shown after a code is used'), then labelled '(estimate)' with a hover card listing the assumption; New code panel shows a hint instead of +40 nights / +45.5m when there are no actuals. Read at 744: panel sections The code, Discount (Percent/Amount toggle, value with 1 to 100), When (dates, weekdays), Who can use it, Limit (month cap, max uses, start/end dates), Keep the use when cancelled, footer Create code. 
SKIP: 'Who can use it' appears as both a section heading and the group label (accessible name, small).
