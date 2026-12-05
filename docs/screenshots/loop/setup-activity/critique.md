# Critique: /setup/activity (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Element log read from the live page at 390 (clientWidth 390, scrollWidth 390). Columns: element | what it is | finding. Fixes made this round are listed in the round 2 notes below; "ok" means no fault seen by the checks (height, label, placeholder) and by eye in Neo.

| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Checklist | ok |
| tab | Hotel rules | ok |
| tab | Staff | ok |
| tab | Activity | ok |
| h1 | Activity | ok |
| field:search | Search placeholder "Search" | ok |
| field:select | Staff member | ok |
| field:select | Show | ok |
| h2 | Dec 6 (4) | ok |
| button | The system raised an alert: Ana Reyes arrives toda | ok |
| button | The system raised an alert: Ana Reyes arrives toda | ok |
| button | Linh Nguyen created reservation G48ETYJ9 Owner Dec | ok |
| button | Linh Nguyen created reservation XJ6XQMBC Owner Dec | ok |

## Overall and fixes
First impression and weaknesses: Plain list grouped by day. Weaknesses: alert rows read as raw kinds, system rows had an empty gap that indented them differently, rows were 42 px.

Decision: FIX: alerts read 'raised an alert: <text>'; no empty who span; rows 44 px (activity commit). SKIP: no date-range filter, not needed for the persona.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
