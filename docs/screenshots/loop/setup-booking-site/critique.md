# Critique: /setup/booking-site (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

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
| h1 | Booking site | ok |
| link | See the page as a guest | ok |
| h2 | What guests see | ok |
| link | Change | ok |
| button | Choose cover photo | ok; disabled (reason in nearby text or step order) |
| button | Edit legal details | ok |
| button | Edit footer contact | ok |
| h2 | Pay at the hotel | ok |
| field:checkbox | Offer this to guests | ok |
| button | Save | ok |
| h2 | Bank transfer | ok |
| field:checkbox | Offer this to guests | ok |
| field:text | Hours to hold the room | ok |
| field:textarea | Bank details shown to the guest | ok |
| button | Save | ok |
| h2 | Card online | ok |
| field:checkbox | Offer this to guests | ok |
| button | Save | ok |

## Overall and fixes
First impression and weaknesses: Cards for theme, cover photo, legal details and footer; action buttons had three different widths and the cover button wrapped to the left.

Decision: FIX: buttons share one width and stay on the right. SKIP: cover button is disabled when no photo exists; the reason is printed under the label.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
