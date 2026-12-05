# limits: Limits and competitor price
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- FIX floor above ceiling now marks the ceiling field and saves nothing (done, test, Neo)
- SKIP saved confirmation exists via toast

## Element log
- floor/ceiling per room type, Save, competitor date/name/price, Save price

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2
Verified in Neo: a floor above the ceiling shows 'The lowest price must be below the highest price.' on the ceiling field; valid limits save with a toast.
