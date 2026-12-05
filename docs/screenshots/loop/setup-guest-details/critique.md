# Critique: /setup/guest-details (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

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
| h1 | Guest page details | ok |
| h2 | Contact, location and times | ok |
| field:textarea | Address | ok |
| field:text | Map link or point placeholder "https://maps.google.com/..." | ok |
| field:tel | Phone | ok |
| field:email | Email | ok |
| field:time | Check-in from | ok |
| field:time | Check-out until | ok |
| field:tel | WhatsApp | ok |
| field:text | Front desk hours placeholder "Open 24 hours" | ok |
| button | Add a distance | ok |
| button | Save contact | ok |
| h2 | VAT periods | ok |
| button | Add a period | ok |
| button | Save VAT periods | ok |
| h2 | Seller links | ok |

## Overall and fixes
First impression and weaknesses: Contact, location, times, VAT periods.

Decision: ok by checks.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
