# sales: Channels and sales
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- SKIP Nov 30 style period labels: periods are rolling windows, needs a wording ruling
- SKIP dash in Rooms a night and Valid for every seller: data gap, not UI
- tab bar fixed

## Element log
- price ladder, period and compare toggles, channel table (empty state), trend table, line chart: read at 1280

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).
