# Critique: /setup/rules (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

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
| h1 | Hotel rules | ok |
| h2 | Country and tax | ok |
| field:select | Country | ok |
| field:text | Region (optional) | ok |
| field:text | VAT percent | ok |
| button | Save rules | ok; disabled (reason in nearby text or step order) |
| h2 | Asks for changes | ok |
| h2 | Check-out | ok |
| link | Check-out rules | ok |

## Overall and fixes
First impression and weaknesses: Country and tax, asks for changes; manager sees Ask for a change instead of Save.

Decision: ok. SKIP: Save rules disabled until a change.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
