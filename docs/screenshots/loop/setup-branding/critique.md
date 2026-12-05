# Critique: /setup/branding (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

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
| h1 | Branding | ok |
| h2 | Theme | ok |
| field:radio | Classic Today’s look | ok |
| field:radio | Elegant Boutique, heritage and city luxury hotels | ok |
| field:radio | Modern New city and business hotels | ok |
| field:radio | Retreat Countryside, beach, spa and villas | ok |
| field:radio | Simple Guesthouses, hostels and weak connections | ok |
| field:radio | Busy Resorts with many rooms and offers | ok |
| field:radio | Tech Self check-in, capsule and digital hotels | ok |
| link | Add a cover photo | ok |
| link | Add a description | ok |
| link | 2 room types have no photo | ok |
| button | Preview | ok |
| h2 | Colour | ok |
| button | Change colour | ok |
| h2 | Logo | ok |
| button | Change logo | ok |
| h2 | Hotel name | ok |
| field:text | Hotel name | ok |
| field:text | Name on the guest site | ok |
| button | Save names | ok |

## Overall and fixes
First impression and weaknesses: Theme radio list, colour, logo, names. Theme preview strip is a grey placeholder block.

Decision: ok by checks. SKIP: radio inputs are 16 px but the whole row is the target (row is 44+).

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
