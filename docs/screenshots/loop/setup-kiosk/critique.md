# Critique: /setup/kiosk (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Element log read from the live page at 390 (clientWidth 390, scrollWidth 390). Columns: element | what it is | finding. Fixes made this round are listed in the round 2 notes below; "ok" means no fault seen by the checks (height, label, placeholder) and by eye in Neo.

| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Booking site | ok |
| tab | Guest page details | ok |
| tab | Site content | ok |
| tab | Branding | ok |
| tab | Self check-in | ok |
| tab | Services | ok |
| tab | Room QR codes | ok |
| tab | Arrival information | ok |
| h1 | Self check-in | ok |
| h2 | Check-in settings | ok |
| toggle | Let guests check in on a tablet | ok |
| field:textarea | House rules Shown as you write them, in one langua | ok |
| field:text | Where to get the key | ok |
| field:text | Wi-Fi name | ok |
| field:text | Wi-Fi password | ok |
| field:text | Breakfast times | ok |
| button | Save | ok |
| h2 | Pair a tablet | ok |
| field:text | Tablet name placeholder "For example: Lobby iPad" | ok |
| button | Get a pairing code | ok |
| h2 | Paired tablets | ok |
| h2 | No tablet is paired yet. Pair one to turn this on. | ok |

## Overall and fixes
First impression and weaknesses: Pairing and settings; title repeated in the card.

Decision: FIX: card reads 'Check-in settings'.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
