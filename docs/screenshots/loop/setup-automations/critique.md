# Critique: /setup/automations (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Element log read from the live page at 390 (clientWidth 390, scrollWidth 390). Columns: element | what it is | finding. Fixes made this round are listed in the round 2 notes below; "ok" means no fault seen by the checks (height, label, placeholder) and by eye in Neo.

| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Channels | ok |
| tab | Sync log | ok |
| tab | E-invoicing | ok |
| tab | Automatic actions | ok |
| tab | Chain plans | ok |
| h1 | Automatic actions | ok |
| h2 | No-show after the cut-off | ok |
| toggle | No-show after the cut-off | ok |
| field:time | Cut-off time | ok |
| button | Save | ok; disabled (reason in nearby text or step order) |
| h2 | Room-ready message | ok |
| toggle | Room-ready message | ok |
| h2 | Review request after check-out | ok |
| toggle | Review request after check-out | ok |

## Overall and fixes
First impression and weaknesses: Three clear cards with a switch each; Save beside the time field is disabled until the time changes.

Decision: ok. SKIP: disabled Save has no reason text; it is next to the field it saves.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
