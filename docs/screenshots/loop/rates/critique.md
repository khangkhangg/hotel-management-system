# rates: Rates grid and list, night panel, set-rates panel
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- FIX bug1 override save (done, vitest + Neo as owner: grid shows 20,000 after save with reason)
- FIX revenue no override box (done: effectiveRole; Neo as revenue: no box, Save disabled)
- FIX tabs scroll sideways (done: Set prices / Automatic / Results groups)
- FIX past night read-only (done)
- SKIP phone list is 2,600 px with no sticky Save: list rows open a panel per night, Set rates is at the top; needs a design decision
- SKIP effect sign and suggestion count: w7-staff
- SKIP undo does not restore the suggestion (backend rule, needs owner ruling)
- SKIP the red 'maximum is 15,000' notice still shows to Owner after the reason is typed: it reads as a block; reword for override roles next pass

## Element log
- grid cells (price, booked of total, new-suggestion dot) ok
- Grid/List toggle 35x44 ok
- Select Fridays and Saturdays ok
- Review N suggestions button ok
- Set rates button + panel ok
- night panel: Booked, Suggested and why, Limits, Effect, price, min stay, closed checkbox, reason box (Owner/Manager only), Cancel, Save ok
- notice text FIX later
- toast 'Price changed' ok

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2 (Neo on w7-s3.localhost:5803, widths verified by clientWidth)
Fixed: reason typed by an Owner turns the red limit block into 'Outside your limits. Saved with your reason.'; phone list folds into Monday weeks (first two open) and the Review action sits in a sticky bar above the bottom bar; header Review button hidden on phone so it is not shown twice; Undo returns the suggestion to the open list (Go test red then green, Neo: list 6 to 7 after Undo).
Element log: grid cells (price, booked, suggestion dot) ok; Grid/List toggle ok; Select Fridays and Saturdays ok; night panel sections Booked, Suggested and why, Limits, Effect, Price, Minimum stay, Closed, reason (owner/manager), Cancel, Save ok; toast 'Price changed' ok; Set rates panel (desktop) not re-opened in round 2.
Owner question: plan-level limits (not built, per lead).
