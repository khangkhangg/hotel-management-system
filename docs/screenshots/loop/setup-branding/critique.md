# Critique: /setup/branding (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Theme, colour, logo and names guests see.
First impression (2 seconds): Radio list of 7 themes, then colour, logo and names.
Three biggest weaknesses: 1 theme preview strips are grey placeholder blocks; 2 Change colour and Change logo buttons stand alone in big cards; 3 Name on the guest site has no placeholder.

## Element log (by eye)
- page header + note | names the page | ok | - |
- radio list Theme (7) | choose a theme | ok; row is the target | - |
- links 'Add a cover photo' 'Add a description' 'n room types have no photo' | missing-content hints | ok | - |
- button Preview | open the guest page | ok | - |
- card Colour + Change colour | opens a panel | ok | - |
- card Logo + Change logo | file picker, 2 MB | could not be driven in Neo (file chooser blocked); the e2e site.spec covers it | - |
- fields Hotel name, Name on the guest site + Save names | names | ok; second field has no placeholder | SKIP | - |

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
