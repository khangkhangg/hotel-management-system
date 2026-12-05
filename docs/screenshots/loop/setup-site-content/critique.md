# Critique: /setup/site-content (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Texts per language, search engines, policies, amenities, photos, rooms.
First impression (2 seconds): Long page of cards.
Three biggest weaknesses: 1 language rows had buttons of different widths so the badges did not line up; 2 room size split across lines; 3 inline link 19 px.

## Element log (by eye)
- rows per language (name, state badge, Edit button) | write text | 10 rows with 'Edit Tiếng Việt'-style buttons of unequal width | FIX: short Edit button, language in its accessible name | site-content commit |
- button Translate into the other languages | drafts | disabled until a text exists; reason in the note | SKIP | - |
- switches Search engines, Policy acceptance | options | ok | - |
- card Amenities + Edit amenities | list | ok | - |
- card Photos: Caption field, Add a photo | upload | upload not driven | - |
- card Rooms: room rows (thumb, name, beds and size, photo count, Edit) | per room text | '24 m²' broke across lines | FIX: nbsp | site-content commit |
- inline link Rooms | to Rooms screen | 19 px high inside a sentence | SKIP | - |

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
| h1 | Site content | ok |
| link | See the page as a guest | ok |
| h2 | Text in each language | ok |
| button | Edit English | ok |
| button | Edit Tiếng Việt | ok |
| button | Edit 简体中文 | ok |
| button | Edit हिन्दी | ok |
| button | Edit Español | ok |
| button | Edit Français | ok |
| button | Edit العربية | ok |
| button | Edit বাংলা | ok |
| button | Edit Português | ok |
| button | Edit Русский | ok |
| button | Edit اردو | ok |
| button | Translate into the other languages | ok; disabled (reason in nearby text or step order) |
| h2 | Search engines | ok |
| toggle | Let search engines list my booking page | ok |
| h2 | Policy acceptance | ok |
| toggle | Guests must tick that they read the hotel policies | ok |
| h2 | Amenities | ok |
| button | Edit amenities | ok |
| h2 | Photos | ok |
| field:text | Caption | ok |
| button | Add a photo | ok |
| h2 | Rooms | ok |
| link | Rooms | ok |
| column | Rooms | ok |
| column | Photos | ok |
| column | Description | ok |
| column | Edit | ok |
| button | EditEdit Deluxe | ok |
| button | EditEdit Suite | ok |
