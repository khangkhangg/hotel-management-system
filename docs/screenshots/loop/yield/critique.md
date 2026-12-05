# yield: Yield rules
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- FIX duplicate 'Results are from the last 90 days' removed from the Rules in force section
- tab bar fixed

## Element log
- header, New rule, Rules in force empty state, Prices on the booking sites; rule panel not opened, second pass needed

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2
Fixed: the New rule panel with no booking-site history says 'No booking-site sales in the last 90 days, so there is nothing to compare yet.' instead of 'Closed 0 nights ... Net 0'. Panel read at 1280: Rule select (Auto close), description, Room type, Close when fewer than N rooms left, When (from/to, weekdays), Status switch, Effect before you save, Add rule.
Not opened: rule edit panel with an existing rule, minimum-stay rule type.
