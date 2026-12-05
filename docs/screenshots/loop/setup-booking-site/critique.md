# Critique: /setup/booking-site (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: What guests see on the booking site and how they pay.
First impression (2 seconds): Cards for theme, cover, legal and footer, then one card per payment method.
Three biggest weaknesses: 1 three different button widths; 2 cover button wrapped to the left; 3 six near-identical Save buttons down the page.

## Element log (by eye)
- page header + note | names the page | ok | - |
- button 'See the page as a guest' | opens the preview | ok | - |
- row Theme + Change | link to Branding | ok | - |
- row Cover photo + Choose cover photo | pick the cover | disabled when no photo; reason printed in the row; sat on the left after wrapping | FIX: stays on the right | booking-site commits |
- row Legal details + Edit legal details | opens a panel | different width from the others | FIX: one width | booking-site commit |
- row Footer contact + Edit footer contact | opens a panel | same | FIX | same |
- cards Pay at the hotel / Bank transfer / Card online: heading, note, 'Offer this to guests' checkbox, Save | payment methods | ok; checkbox row is 44 px | - |
- field Hours to hold the room, textarea Bank details | bank transfer settings | ok, labelled | - |
- Card online note 'needs the provider keys' | explains why it cannot be offered | ok | - |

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
