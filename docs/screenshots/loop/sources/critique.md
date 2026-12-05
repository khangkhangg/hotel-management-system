# sources: Revenue sources
Looked with Playwright (390, 744, 1280; owner, rita/revenue, lan/front desk where they can open it) and, for rates and limits, Neo on w7-s3.localhost:5803.

First impression: header and tab bar lead, then the one primary button; before the tab fix the 7 tabs were cut off at 390 and 744.
Hierarchy: page title, note, primary action, content. Fine on desktop; on phone long lists dominate.
Three biggest weaknesses: see FIX / SKIP lines below.

## Findings
- SKIP: read at measurement level only; no overflow

## Element log
- not read in detail; second pass needed

## After
Re-shot after the tab fix: no horizontal overflow at 390, 744, 1280. Tooltips and popups not all opened; RTL and long-language not re-run (see PROGRESS.md).

## Round 2
Read at 1280: Period and compare controls (now labelled), tiles Revenue, You keep, Own channels, Sources table (Source, Revenue, Share, month columns, Change, Nights, Keep per night, Cancelled, Details), share-by-month chart (says 'Needs 2 sources to compare').
SKIP, owner question: amounts in millions show 0.02m for a small hotel; fine for real hotels, odd on demo data. Details side panel not opened in round 2.
