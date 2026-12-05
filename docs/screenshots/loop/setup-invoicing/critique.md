# Critique: /setup/invoicing (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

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
| h1 | E-invoicing | ok |
| h2 | How invoices are made | ok |
| field:radio | ManualStaff make the invoice in the provider's own | ok |
| field:radio | SePay eInvoiceSePay makes the legal invoice at you | ok |
| field:radio | Custom endpointYour own system or integrator recei | ok |
| h2 | Connect Manual | ok |
| button | Save connection | ok; disabled (reason in nearby text or step order) |

## Overall and fixes
First impression and weaknesses: How invoices are made, connect a provider; Save connection is disabled for the manual provider.

Decision: ok. SKIP: disabled Save, nothing to save.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
