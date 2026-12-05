# Critique: /setup/kiosk (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Self check-in on a tablet: settings and pairing.
First impression (2 seconds): Settings card, pairing card, paired list.
Three biggest weaknesses: 1 title repeated (fixed); 2 empty state was one big sentence (fixed); 3 switch explanation sits far from the switch.

## Element log (by eye)
- page header 'Self check-in' | names the page | ok | - |
- card title (was repeated) | names the card | repeated | FIX: 'Check-in settings' | heading commit |
- switch Let guests check in on a tablet + help | turn on | ok | - |
- fields House rules, Where to get the key, Wi-Fi name, Wi-Fi password, Breakfast times | what guests read | ok | - |
- card Pair a tablet: Tablet name + Get a pairing code | pair | ok | - |
- card Paired tablets: empty state | list | whole sentence in heading size | FIX: title plus line | kiosk commit |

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
