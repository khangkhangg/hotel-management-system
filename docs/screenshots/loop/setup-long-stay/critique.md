# Critique: /setup/long-stay (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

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
| h1 | Long stay | ok |
| h2 | Generic pack | ok |
| link | Hotel rules | ok |
| h2 | Stay | ok |
| button | Edit Stay | ok |
| column | Rule | ok |
| column | Value | ok |
| column | Pack default | ok |
| h2 | Cancel and deposit | ok |
| button | Edit Cancel and deposit | ok |
| column | Rule | ok |
| column | Value | ok |
| column | Pack default | ok |
| h2 | Late and people | ok |
| button | Edit Late and people | ok |
| column | Rule | ok |
| column | Value | ok |
| column | Pack default | ok |
| h2 | Meter prices | ok |
| column | Meter | ok |
| column | Price | ok |
| column | From | ok |
| column | Actions | ok |
| button | Change price Electricity | ok |
| button | Change price Water | ok |
| h2 | Tax on long stays | ok |
| button | Add rule | ok |
| h3 | Other places | ok |
| column | Place | ok |
| column | Tax name | ok |
| column | Effect | ok |
| column | Switch | ok |
| button | Texas | ok |
| toggle | Hotel occupancy tax, Texas | ok |
| button | Washington | ok |
| toggle | State and local lodging tax, Washington | ok |
| button | New York State | ok |
| toggle | Sales tax on rooms, New York State | ok |
| button | Florida | ok |
| toggle | Transient rental tax, Florida | ok |
| button | United Kingdom | ok |
| toggle | VAT, United Kingdom | ok |
| button | Barcelona | ok |
| toggle | Tourist tax, Barcelona | ok |
| button | Dubai | ok |
| toggle | Tourism Dirham, Dubai | ok |

## Overall and fixes
First impression and weaknesses: Stay rules form; Save rule disabled until valid.

Decision: ok.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
