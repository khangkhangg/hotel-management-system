# Calendar (owner, manager, front desk; others get the no-access screen)

Looked at with Neo at 390 and 1280 (clientWidth checked). The 744 board was walked in the earlier audit; the Playwright wave-2 spec covers it. The 390 "before" and "after" shots are `neo-*.png`.

## Overall impression
The phone day list is the right first view. The desktop board gives rooms down, days across, today marked, free count per night. Problems were at the foot of the phone page: a 54-number wall and a hidden sideways strip of 33 bookings.

## First impression
Phone: a yellow "Needs attention today (3)" card, then the day. Right.

## Usability
Open a stay, give a room, start a booking from any empty cell. Drag is an extra. Filters sit behind one button on phone.

## Hierarchy
Needs attention, day, free rooms, bookings without a room. The last two were the weakest.

## Consistency, accessibility, words
Phone and tablet controls 44 px. Desktop board cells and chips under 44 px (29 controls) as the design system allows on desktop. Stay names truncate in one-night cells.

## What works
Attention card first, status badges with words, free count under each date.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | Free tonight listed an out-of-order room (202) | FIX with test: out-of-order rooms and rooms with a block that night are not free |
| 2 | Free tonight is a 54-number wall | FIX with test: runs fold, "107-157, 203, 204" |
| 3 | 33 unassigned bookings sat in a hidden sideways strip and were cut off | FIX: wrapping buttons, first 5, "Show all 33" |
| 4 | Imported bookings that began in the past look like normal rows | SKIP: seed data; a past-start flag is a feature for the owner to decide |
| 5 | Room picker lists occupied rooms | SKIP: refused safely on save, second pass |
| 6 | Monthly plans offered for 1 night | SKIP: may be on purpose |

## Element log
Header (title, range, Board/Groups segmented, New booking) ok. Attention card (names, Open, "2 more. Today lists them all.") ok. Filters button and panel (search, room type chips, source, status) ok on desktop, panel not opened on phone (second pass). Day nav (previous, Today, next, date) ok 44 px. Day list rows (room, guest, line, badge) ok. Free tonight FIX 1, 2. Bookings without a room FIX 3. Board header (dates, Free per night), room rows (number, state text Dirty / Needs inspection), stay bars ok. Hover cards: free-count cell has a hover card (title, badge, note), seen in code, not opened with a pointer in Neo (second pass). No title attributes.

## After
Neo 390: free line "107-157, 203, 204" (202 gone), tray shows 5 and "Show all 33", scrollWidth equals clientWidth.
