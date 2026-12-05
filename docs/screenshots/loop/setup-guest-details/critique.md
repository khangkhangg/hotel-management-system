# Critique: /setup/guest-details (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Contact, location, times, VAT periods, seller links.
First impression (2 seconds): Long form in three cards.
Three biggest weaknesses: 1 only some fields have placeholders; 2 two primary buttons in the VAT card; 3 empty Seller links card.

## Element log (by eye)
- card Contact, location and times: Address, Map link, Phone, Email, Check-in from, Check-out until, WhatsApp, Front desk hours | footer data | ok, labelled | - |
- button Add a distance + Save contact | more rows, save | ok | - |
- card VAT periods: text, Add a period + Save VAT periods | rate periods | ok | - |
- card Seller links: note only | agency links | ok | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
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
