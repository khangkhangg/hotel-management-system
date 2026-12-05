# Guest pages and 7 themes, round 2 pass 1 (w8-s8)

Looked at: 7 themes x home, details, confirmation at 390 and 1280 (en); ar and vi at 320 and 744 (overflow and tap-size measured, no horizontal overflow); privacy, terms, kiosk, manage, booking/[code], stay/[code] for classic at 390 and 1280.

ELEMENT LOG (findings only)
- modern room band, no photo | a 4:5 navy block filled a phone screen and repeated the room name | FIX: no block, band is one column | commit 1
- retreat room, no photo | empty water arch with the name in italics, name repeated | FIX: arch only when a photo exists, band centred on desktop | commit 1
- retreat payment choices | 2 pill columns squeezed long text at 390 | FIX: 1 column under 640 px | commit 1
- guest footer on details step | empty footer with 2 rules and an empty line | FIX: footer renders only with content | commit 1
- privacy and terms | back link in browser-default blue, 18 px tall | FIX: action ink, 44 px | commit 1
- skip link, radios and checkboxes under 44 px | skip link is hidden until focus; whole option row is the target | ok
- booking/[code] and stay/[code] error states | no hotel header | SKIP: error pages, no hotel known

Not covered this pass: every theme at 744, kiosk and manage in the 6 non-classic themes, long hotel names, offers, email templates, offline. Left for pass 2.
