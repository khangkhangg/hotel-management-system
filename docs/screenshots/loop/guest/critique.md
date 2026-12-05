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

## Pass 2 (Neo, host w8-s8.localhost:5818, CDP width override, clientWidth checked)
- retreat cover with no photo | 200 px (320 on desktop) empty water-coloured block | FIX: 80 px / 160 px
- busy hero with no photo | full-screen empty teal block at 744 | FIX: hero no longer forced to screen height when there is no cover
- tech header language select | "Tiếng Việt" cut to "Tiếng Vi" | FIX: min width 96 px, max 140 px
- tech nights pill | "1 đêm" wrapped to 2 lines at 390 | FIX: nowrap
- manage page while loading | blank 50vh white card, text hidden | FIX: visible "loading" line, 96 px card
- ar (RTL) retreat 320, manage 390 | read, direction and alignment correct; "1 king bed" number order is English-first inside Arabic text | SKIP: text comes from room data
- kiosk (modern, busy, tech at 744) | off state "Please go to the desk" fine | ok
Seen in Neo: retreat ar 320, 4 themes vi 744 (elegant, simple, busy, tech), tech vi 390, busy ar 390, manage ar 390, kiosk 3 themes 744.
- confirmation phone link (all themes) | 15 px tall target when a hotel has a phone, failed the 44 px theme checks at 320 | FIX: 44 px link in Confirmation.svelte
- tech nights nowrap | tried, caused sideways scroll at 320 | reverted; language select wider only from 360 px

## Pass 3 (Neo, real booking made through the UI, Riverside demo, fake guest)
- real confirmation (cookie set by booking in Neo), all 7 themes at 320 en: no sideways scroll, no target under 44 px
- real confirmation in ar at 390 (elegant, modern, retreat, simple): read, RTL correct
- home, manage, terms in en/vi/ar at 320, all 7 themes: no overflow, no target under 44 px
- 60-char hotel name at 320, all 7 themes: wraps, no overflow (checked by replacing the name text in the page)
- modern at 320 | wide search bar is drawn for a moment before the page hydrates and overflows to 365 px | SKIP: first paint only, settles at once; clipping the bar would cut its dropdown
- real confirmation in classic at 1280 | plain narrow card, bold sub-headings at body size | SKIP: fits the classic theme
Neo became unresponsive after about 40 calls (every run timed out), so the date picker, tooltips, menus, offers, PIN kiosk, reconfirm, email templates, booking/[code] and stay/[code] with a real code, and widths 744 and 1280 for vi and ar were not looked at.

## Pass 4 (Neo, tab 89, fresh E2E_DEMO=1 API, real booking R4Y8UTU3 made in the UI with a fake guest)
Element log, one line per screen element group (finding | fix or skip):
- rooms list, 7 themes, vi and ar at 744 and 1280, en/vi/ar at 320 | no overflow, no target under 44 px | ok
- real confirmation / booking/[code], 7 themes at 320 en, 744 vi and ar; classic at 390 and 1280; ar read at 390 | RTL right, no overflow | ok
- booking/[code] URL for the made booking | renders the confirmation with the hotel header | ok
- date dialog "Show rooms" on a phone | button filled half the width of a two-column form | FIX: spans the row under 640 px (test first)
- online check-in dialog (manage) | document photo was the browser's raw "Choose File" control | FIX: app FileButton, input stays hidden and labelled (vitest test first, journeys-registration passes)
- stay/[code] | with a fresh room code the page says the link is not valid, because no booking is in that room; plain "My stay" error with no hotel name | SKIP: error state, no hotel known
- manage while loading, retreat/busy no-cover heroes, tech language select | fixed in earlier commits, tests added
- not reachable in this data: offers (the demo hotel has none), PIN kiosk (kiosk is off), sold-out dates, extra-guest cap, promo notice, offline, reconfirm, email templates page, hover help text. Native date pickers and the language menu are the browser's own.
