# plans: Rate plans list and form
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- SKIP: Non-refundable below floor, say whether limits apply per plan (needs product ruling)
- measured only: no overflow at 390/744/1280

## Element log
- table, plan form, rate-plan rows: measured, not read in detail; second pass needed

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2
Read at 390 (list cards, New rate plan panel) and 1280 (long-stay form). Fixed: Create plan, disabled while the name is empty, now says 'Give the plan a name to create it.' (rule 6).
Element log, New rate plan panel: Room type select, Name, Free cancellation days, After that select, Meal plan (no help text, SKIP), Cancel, Create plan. Cards: name, room type, Set rates link. No overflow at 320 vi, 390, 744, 1280.
Weakness left: on phone the nightly/long-stay choice is hidden, so a phone cannot create a long-stay plan (by design, not-phone).
