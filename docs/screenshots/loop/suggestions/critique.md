# suggestions: Suggestions list and review
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- SKIP count and effect: w7-staff
- FIX tab bar (done)
- SKIP empty state title repeats its sentence ('No suggestions now'), low value

## Element log
- empty state, Check prices now button read at 390; list state not re-read

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2
Fixed: empty state no longer repeats its title; lead time reads tonight / 1 day out. Read at 1280 with 8 open: header summary, Limits and rival prices link, search, Inside your limits (empty text), Needs a person table (What, Now, Suggested, Effect, Confidence, Reason, Limit, Approve), confidence badge, limit badge. Approve then Undo works and the night returns to the list.
SKIP (w7-staff owns count and effect sign): the Effect column mixes k and m units (-4k next to -0.06m).
