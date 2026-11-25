# Rooms on a phone: audit round (2026-11-26)

Screen: Rooms (`/rooms`). People: Tuan (housekeeping, phone) and Daniel (manager, desktop). Looked at in Neo at 390, 744 and 1280 with the demo hotel. Screenshots are in `docs/audit-shots/rooms-phone/`. The open items (a) to (e) come from rounds 8 and 9 in `docs/ux-audit.md`.

## What was wrong and what changed

| Open item | Change | Rule and reason |
| --- | --- | --- |
| (a) Buttons ragged on a phone (two in one row, one below) | Under 1024px the buttons of a row are one stack of full-width buttons. From 1024px they sit in one row. | Screen sizes: controls 44px on touch. A narrow cell must never wrap buttons raggedly. At 744px a row layout was tried first and wrapped as 2 plus 1, so the stack now also covers tablet. |
| (b) Filled "Mark clean" on every row | Row buttons are secondary. For housekeeping only, the next room to clean (first open task, Yours first) keeps the one filled "Mark clean". The manager has none, because Add room is already the filled button of the page header. | Button: one primary. Always 1: lead with the one thing this role came to do. `my-rooms.html` shows one filled button for the room to do next. |
| (c) Two layouts for the same job | "Yours", "Cleaning today", "To clean" and "Other rooms" all use the shared table with one row shape. | Always 2: shared components. List 7: on a phone a row is main text, one supporting line, status badge, then actions. |
| (d) "Yours" hard to find | A housekeeper gets a first group "Yours (n)" with a heading in the action colour and a "Yours" badge on each row. Tested in `yoursAndRest`. | Always 1, List 8: group by purpose with a label. |
| (e) Targets, edge, gaps | See measurements below. | Screen sizes, Always 4, Always 11, Always 12. |

Also fixed on the way:

1. The first column was headed "Room type" and the second "Floor". It is now "Room" and "Room type", and the floor is in the second column text. Rule: Always 7, headings name their subject.
2. "Out of_order" showed in the status badge, because only the first underscore was replaced. Now "Out of order".
3. Rooms that are out of order had a "Mark clean" button. It shows only for dirty and inspect rooms, as before this round.
4. The Assigned to select was squeezed to "Nobo" at 744px. It has a minimum width now.
5. The Assigned to column shows only in the task list, not in the other tables, where it was empty.

## Measured

| Check | 390 | 744 | 1280 |
| --- | --- | --- | --- |
| Buttons in rows | 44px, stack | 44px, stack | 36px, one row |
| Sideways scroll | none | none | none |
| Cut labels ("Needs inspection", "Report problem") | none | none | none |
| Heading and table box on one left edge | yes (16px) | n/a | n/a |
| Filled buttons in rows | 1 (housekeeping) | 1 (housekeeping) | 0 (manager) |

## Tests

1. `housekeeping.test.ts`: `yoursAndRest` (written first, failed because the function was missing). Changing `yours` to the whole list makes it fail again.
2. `e2e/rooms-phone.spec.ts` (new): Tuan at 390 and 744, Daniel at 1280. It needs the demo hotel (`HOTEL_DEMO=1`) because the test hotel has no cleaning tasks, and skips without it. Writing the 44px rule with the shared table's own selector (`.button`) made it fail with 37 short buttons, which is how the table's `.button.button` override was found.
3. `e2e/roles.spec.ts`, `e2e/a-journeys.spec.ts`, `e2e/screens.spec.ts` and the other existing specs were run on a fresh server without demo data.

## Not done

1. Photo upload on Report problem: it needs file storage.
2. The phone stack makes rows tall (about 200px for a task with Start). A swipe action would be shorter but is not in the design system.
3. Right-to-left and long German or Finnish labels were not looked at by eye.
4. `my-rooms.html` shows Start cleaning and Finish cleaning as one button that changes. The screen still has Start and Mark clean as two buttons, because the API has both steps.
