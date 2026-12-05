# longstay: Long-stay plan form
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- SKIP: not deeply tested in this pass; measured only

## Element log
- form fields not read; second pass needed

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2
Read at 1280 and 320 vi. Sections Plan (Name, Room type, All-in/Itemized), Rent (Monthly rent, Included), Money (Deposit Amount/Months toggle, Cleaning fee, Days between cleans with Every N days/On request), Terms (Rent due days, hotel rules line, Change hotel rules link), Guest sees preview (empty until rent typed), footer 'Enter a name.' + Cancel + Save plan (disabled with a reason, good). 'Pack default' hints under each field.
SKIP: Deposit toggle and Cleaning fee label sit on slightly different baselines (taste). Not saved with a real plan in this pass.
