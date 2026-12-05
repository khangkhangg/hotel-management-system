# Critique: /setup/staff (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: People who work at the hotel and their roles.
First impression (2 seconds): List with a lot of loose buttons on a phone.
Three biggest weaknesses: 1 up to four text buttons per row; 2 name vertically centred against them; 3 Email has no placeholder in the invite panel.

## Element log (by eye)
- button Invite user | opens the panel | ok | - |
- row (name, email, role, property, status badge, pay) | person | uneven heights at 390 | FIX | staff menu commit |
- row actions Set pay / Change role / Reset sign-in / Deactivate | manage | four loose buttons | FIX: one three-dot menu | staff menu commit |
- menu | opens on tap, not clipped | ok | - |
- panel Invite user: Email, Role select, help 'They will work at Main hotel.', Cancel, Send invite | invite | ok; invalid email shows the browser's own bubble | SKIP: clear and localised | - |
- manager view | manager sees Invite and menus | ok | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Checklist | ok |
| tab | Hotel rules | ok |
| tab | Staff | ok |
| tab | Activity | ok |
| h1 | Staff | ok |
| button | Invite user | ok |
| column | Person | ok |
| column | Role | ok |
| column | Status | ok |
| column | Pay | ok |
| column | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
