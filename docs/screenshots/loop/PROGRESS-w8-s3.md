# Progress, branch w8-s3 (section 3, prices), round 2

Seen at 320/390/744/1280 as owner, plus revenue, front desk, housekeeping, manager at 390/744. vi at 320. ar is not offered in the staff app.
Screenshots: docs/screenshots/loop/prices-<screen>/ and prices-states/.

## Element log (findings)
- Sources table on phone: values had no names | FIX labelled table, revenue moved to detail rows | a4983b02, 1a2cf8af
- Sources/trend charts: text scaled to 40% on a phone, points 24 px | FIX drawn at real width, points 44 px, axis labels hidden when they would touch | 1a2cf8af, a4983b02
- Sales channel list: Share had no name | FIX label | a4983b02
- Sales trend table, Suggestions tables: values had no names on phone | FIX labelled | a4983b02
- Rates phone list: "1 nights" | FIX new key ratesScr.weekOne in en and 4 staff files, test | a4983b02
- Promo and yield panels: weekday boxes wrapped with a lone Sun | FIX 4-column grid | a4983b02
- Suggestions: "Limits and rival prices" looked like a heading | FIX secondary button | a4983b02
- Revenue on /prices/sales: "You cannot open Prices, open to owner and manager" | FIX names the tab, test | latest commit
- Tab groups: current group and tab marked, deep links open the right group, focus order Search, Set prices, Automatic, Results, tabs | OK
- Floor/ceiling override save, Revenue override box, promo percent over 100: no longer reproduce | OK
- Plans, promo list, yield list: own cell labels already; labelled would double them | SKIP (tried, reverted)
## Skipped, with reason
- Rates "Review N suggestions" (grid live count) vs Suggestions page (engine queue) can differ until "Check prices now" runs (74 vs 76): two sources, needs an owner decision.
- Per-plan floor/ceiling: owner decision, not built.
- Sales trend "Week of Nov 30" label in a month report: data periods, not changed.
- Sources "m" units: note says millions; kept.
## Not looked at
Neo (BrowserOS) was not used; Playwright shots only. ar/RTL (not offered), de/fi. Yield rule save, rate plan creation, long-stay save with data, 1000-char text states.
