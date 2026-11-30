# Calendar on tablet and phone, as Lan (front desk)

Date: 2026-11-25. Target: `docs/target-model.md` 4.3 and pain point FP11 (drag does nothing on touch). Seen in Neo with the demo hotel, at 390, 744 and 1280 px. Screenshots are in `docs/audit-shots/calendar-tablet/`.

## Findings and changes

1. Below 1024 px the board cannot be used by touch, because booking and moving are drags. Design system, Screen sizes: tablet and phone use a list and a detail, "drag is a desktop extra, never the only way". Change: under 1024 px the Calendar shows a day list (`DayList.svelte`) with a date control (previous, Today, next, the date), one row per stay that touches the day (room, guest, Arriving, In the house, Leaving or Left, what is owed, status badge), and a line of free rooms. A tap opens the existing Stay panel. Why: the desk can see the day and open a stay without dragging.
2. First look at 744 and 390: the "Bookings without a room" tray sat above the list and pushed it down by about 400 px. Always follow 1 (lead with what the role came to do). Change: under 1024 px the tray moves below the list. At 1280 it stays where it was.
3. First look: guests who had already left showed "Arriving". Always follow 8 and Must not 6 (colour or wording must not mislead). Change: the row word follows the status (checked in is In the house, checked out is Left). A test covers it.
4. The header buttons "Earlier week" and "Later week" step 7 days and mean nothing in a one-day list. Change: they show only at 1024 px and up, the day list has its own control. "New booking" stays at every width.
5. Touch: rows and date buttons are 44 px high (Always follow 4). Gaps between groups are 24 px, no sideways page scroll at 390 (Avoid 10).

## Seen at 1280

The board, tray, header and drag hint are unchanged. The existing `calendar.spec.ts` still passes.

## Not done

- `ai-design-check` could not run: the package `@enmara/ai-design-check` returns 404 from the registry here. `svelte-check` (0 errors, 0 warnings) and the token test were run instead.
- Right-to-left and 40% longer labels were not checked.
- Unassigned bookings are not rows, because a row is a room. They stay in the tray.
- A same-day turnover in one room shows as two rows (one per stay), not one row per room.
- Booking and moving a stay on touch is still done in the Stay panel ("Change dates or room"), not by drag.
