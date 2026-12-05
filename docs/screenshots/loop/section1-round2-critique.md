# Section 1 round 2 (w8-s1): element log, desk at 390/744/1280, manager/housekeeping/owner Today, vi at 390
Shots: docs/screenshots/loop/<screen>/r2*, r2after*, r2b*, r2c*, role-*, vi-*, rtl-*.
| element | finding | FIX/SKIP | commit |
| --- | --- | --- | --- |
| Rate plan and Room type choices (new booking) | labels broke mid-word ("Non-/refundable") | FIX chips layout (Segmented chips flag) | see log |
| Bookings status chips at 390 | "Checked / in" broke | FIX many-class chips under 640 px | |
| Bookings rows at 390 | two 44 px main lines, tall gaps | FIX guest is detail line | |
| Bookings search | heavy focus ring on load | FIX no autofocus | |
| Inbox and Messages tabs/cards | cards narrower than tab bar (capped width) | FIX cap removed | |
| Messages notes | 3 hints far apart | FIX grouped tight | |
| Kiosk stale box | title repeated the name shown below, "Desk team, 10" | FIX | |
| Side panel footer at 390 | lone button at right | FIX buttons share rows | |
| Manager Today | "Decisions: Nothing needs attention" under Refunds waiting; indented quiet links | FIX "No other decisions", bordered buttons | |
| Rail hotel name "Hotel Riverside..." truncated | shell is section 9 | SKIP | |
| Calendar names "Quinn ..." in one-night cells | tooltip exists, width fixed | SKIP | |
| stay/[code] invalid link | no hotel name (no token to look up) | SKIP | |
| Housekeeping Today | one card with link, not dead | SKIP | |
| ar RTL of new-booking panel | panel rendered English/LTR in my script, not verified | NOT DONE | |
Pass 1 only. Not reached: pass 2, 320 px, tooltips/popovers (Revenue why, hover cards), welcome wizard states, kiosk PIN, toasts.
