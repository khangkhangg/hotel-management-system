# Critique: /setup/food (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Element log read from the live page at 390 (clientWidth 390, scrollWidth 390). Columns: element | what it is | finding. Fixes made this round are listed in the round 2 notes below; "ok" means no fault seen by the checks (height, label, placeholder) and by eye in Neo.

| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Check-out rules | ok |
| tab | Cash float | ok |
| tab | Food budget and approvals | ok |
| tab | Long stay | ok |
| h1 | Food budget and approvals | ok |
| h2 | Budget | ok |
| field:text | Amount (VND) | ok |
| button | Week | ok |
| button | Month | ok |
| h2 | Needs approval | ok |
| column | Rule | ok |
| column | Limit a week | ok |
| column | Limit a month | ok |
| column | Approver | ok |
| column | Stand-in | ok |
| button | Purchase over budget | ok |
| button | Purchases within budget | ok |
| button | Large orders of 1 stay | ok |
| button | Free or discounted meals | ok |
| button | Dish cost change | ok |
| button | Price below margin floor | ok |
| h2 | Waiting | ok |
| field:text | Hours to answer | ok |
| field:select | Stand-in for the owner | ok |
| field:select | Stand-in for the manager | ok |
| h2 | Kitchen | ok |
| field:text | Kitchen names, separated by commas | ok |
| toggle | Kitchen sees ingredient cost | ok |
| button | Save budget | ok |

## Overall and fixes
First impression and weaknesses: Budget, six approval rules as rows, waiting, kitchen. Rows are buttons but show no edit hint.

Decision: SKIP: row click opens a side panel (checked in Neo); no chevron is added because DataTable rows do the same everywhere.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
