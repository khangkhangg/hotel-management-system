# Wave 2, Task 3: Today and Calendar, gap table

Boards: Today-* (55) and Calendar (29), `docs/mockups/wave2-boards.zip`. Facts: `docs/specs/wave2-facts.md` (wins). First block per role: `docs/personas.md` section 3.

Status: Built means this unit built it and a test covers it. Open means it is not built, with the reason.

The e2e demo hotel runs on the real clock, not on Fri 27 Nov 11:00, so tests check structure and order, not the board numbers.

## Today

| Board | What the board decides | State in the app before | Status |
| --- | --- | --- | --- |
| owner (1280) | First block "Needs you (n)": only owner decisions (refund above the manager limit, price outside limits, held booking, review). Chores are one line each. Then tiles, next 14 nights, who works today. | Owner saw the front-desk page, or "Loading" with no list. | Built: `OwnerToday`, list from `/api/team/now` items with role owner; `ownerView` never returns a desk kind (unit test). |
| owner-nothing | "Nothing needs you" and the lines stay. | None. | Built. |
| owner-loading, owner-error | Skeleton rows then "Today did not load" with Try again. | `LoadState` only. | Built (shared `LoadState`). |
| owner-long | Needs-you list shows 5 rows and "Show all n". | None. | Built. |
| owner-rtl, owner-phone | Logical CSS, rows stack, 44 px buttons, no sideways scroll. | None. | Built, checked at 390 and 744. |
| owner-refund-panel, owner-price-panel | The row opens a side panel. | None. | Open: the panel needs the Money and Prices panels (Tasks 7 and 8). The row action links to the owning screen. |
| owner-sync-failed | Channel sync failure as a needs-you row. | Alerts panel only. | Open: needs the sync-log feed (Task 8). |
| manager | Needs you (stuck items), Suggested for you (not work items), tiles, arriving and leaving, who works today. | Stuck, moves, shift and issues sections. | Built: needs-you rows and who-works-today block added. Open: "Suggested for you" rows (room plan, clock fix) need the duty and schedule units on this branch. |
| manager-nothing, -plan-panel, -tablet | Empty state, plan panel, 744 layout. | None. | Built: empty state and 744. Open: plan panel (same reason as above). |
| desk (1280) | "Needs you now (n)" ranked, then arriving, leaving, in the house, money to collect. | Same lists, no wait-past-target and no "Leaving" block. | Built as before. Open: Past target text and Leaving block (need the work-item due times in the calendar feed). |
| desk-nothing, -loading, -error, -long, -offline, -rtl, -tablet, -phone | States. | Shared states. | Built through shared components. Offline banner belongs to the shell (Task 1). |
| desk-checkin-panel, -payment-panel, -message-panel | Row opens a panel. | The Stay panel opens. | Open: the Stay panel belongs to Task 2. |
| hk (all hk boards) | Today is "Your rooms (n)", arrivals first, one Start button each. Off day: "You are off today." | Housekeeping could not open Today. | Built: `HousekeepingToday`. Open: the route is blocked by `nav.ts` (Task 1 gives housekeeping the Today item), so Playwright cannot reach it yet. Shift times need the schedule unit. |
| rev (all rev boards) | Safe price changes first with "Apply n safe changes", next 14 nights, channels line. | Revenue could not open Today. | Built: `RevenueToday`. Same route block as housekeeping. Open: "Channels took today's prices at 10:40" (sync feed, Task 8). |

## Calendar

| Board | What the board decides | State in the app before | Status |
| --- | --- | --- | --- |
| Calendar (1280) | Attention strip first, then filters, free rooms per night, room-type headings, bars. | Grid and day list. No strip, no filters, no free-room row. | Built: attention strip, filters, free rooms per night. |
| filtered | "n of m stays tonight match". | None. | Built (`filterStays`, unit test). |
| empty, error, loading | States. | Shared states. | Built. |
| tablet, tablet-panel | 744 layout, 480 px panel. | Existing. | Built before. |
| phone, phone-filters, phone-empty, phone-offline, phone-sheet, phone-mon30 | Day list, filter sheet. | Day list. | Built: filters wrap on the phone. Open: bottom filter sheet and the offline banner (shell). |
| block, block-clash, block-panel, noroom-popover, free-popover*, bar-popover, type-popover | Block a room, popovers. | None. | Open: needs the room-block API and the Task 2 panel. |
| held, group | Held group rooms and the Groups tab. | None. | Open: Groups tab is Task 6. |
| stopsell, move-confirm, prices-failed, search, noaccess | Stop-sell, move confirm, prices failed, search. | Move works with a toast and Undo. | Open: stop-sell data (Task 8), confirm dialog for moves with effects (Task 2). |
