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
| owner-refund-panel, owner-price-panel | The row opens a side panel. | None. | Open: Money and Prices have no panel a row can open (no `?refund=` or price panel). The row action links to the owning screen. |
| owner-sync-failed | Channel sync failure as a needs-you row. | Alerts panel only. | Built: `channelRow` turns a failed `/api/channel/status` into an owner row that opens Channels (owner cannot open Sync log). Unit test. |
| manager | Needs you (stuck items), Suggested for you (not work items), tiles, arriving and leaving, who works today. | Stuck, moves, shift and issues sections. | Built: needs-you rows and who-works-today block added. Built: "Suggested for you" (Ruling: a suggestion is a cleaning task nobody holds, offered to the housekeeper with the fewest rooms, one tap applies it, nothing moves alone - clock fixes stay out until the owner names them). Unit test `suggestedAssignments`. |
| manager-nothing, -plan-panel, -tablet | Empty state, plan panel, 744 layout. | None. | Built: empty state and 744. Built: "See the plan" side panel, who holds which rooms and what Give all would add (`planAfter`, unit test). Ruling: no new room-plan API, the plan is the open tasks and housekeepers the page already loads. |
| desk (1280) | "Needs you now (n)" ranked, then arriving, leaving, in the house, money to collect. | Same lists, no wait-past-target and no "Leaving" block. | Built: "Past target" on a waiting chat (from `/api/team/now`, `lateChats`) and a Leaving line, "n of m gone" (`leavingToday`). Unit tests. Built: a Leaving block with a row per guest, room and "Leaves 12:00" or "Left" (`leavingRows`, unit test). Ruling: the leave time is the property check-out time from `/api/checkout-rules`, because no per-guest late check-out is stored. |
| desk-nothing, -loading, -error, -long, -offline, -rtl, -tablet, -phone | States. | Shared states. | Built through shared components. Offline banner belongs to the shell (Task 1). |
| desk-checkin-panel, -payment-panel, -message-panel | Row opens a panel. | The Stay panel opens. | Built: check-in and payment open the Stay panel on its Booking or Money tab. Open: the message panel, because the Stay panel has no messages tab and Reply goes to Inbox. |
| hk (all hk boards) | Today is "Your rooms (n)", arrivals first, one Start button each. Off day: "You are off today." | Housekeeping could not open Today. | Built: `HousekeepingToday`, plus the planned shift from the published week (`/api/schedule/mine`, `/api/duty/me`): before clock-in, clock in, on shift, shift over, off (`shiftState`, unit test). The earlier note "no feed" was wrong. Route open: "Your rooms" is in More (`nav.ts`, unit test). |
| rev (all rev boards) | Safe price changes first with "Apply n safe changes", next 14 nights, channels line. | Revenue could not open Today. | Built: `RevenueToday`. Route open: Today is in More. Built: "took today's prices at 10:40" line and a failed-send line from `/api/channel/status`. Built: "Why" side panel from the suggestion's reasons, competitor price and allowed range. Open: confidence column, because the API has no confidence value and one is not invented. Open: bar popover, because it is hover only. |

## Calendar

| Board | What the board decides | State in the app before | Status |
| --- | --- | --- | --- |
| Calendar (1280) | Attention strip first, then filters, free rooms per night, room-type headings, bars. | Grid and day list. No strip, no filters, no free-room row. | Built: attention strip, filters, free rooms per night. |
| filtered | "n of m stays tonight match". | None. | Built (`filterStays`, unit test). |
| empty, error, loading | States. | Shared states. | Built. |
| tablet, tablet-panel | 744 layout, 480 px panel. | Existing. | Built before. |
| phone, phone-filters, phone-empty, phone-offline, phone-sheet, phone-mon30 | Day list, filter sheet. | Day list. | Built: under 640 px the filters open from one Filters button in a side panel (Ruling: reuse `SidePanel`, full screen on a phone - a new bottom sheet adds a component for the same job). Open: the offline banner (shell). |
| block, block-clash, block-panel | Block a room, clash named. | None. | Built: Block a room panel (manager and owner) opens a maintenance ticket with dates, which the API already used to take the room out of sale; `/api/calendar` now lists open blocks, the grid draws them as a bar and free rooms drop. A clash names the guests, nothing moves (Ruling: a block never moves a stay - the desk decides where the guest goes). Test `TestTheCalendarListsRoomBlocksUntilTheyAreClosed`, Playwright spec as Mai. Earlier note "no room-block API" was wrong. |
| noroom-popover, free-popover*, bar-popover, type-popover | Popovers. | None. | Open: the board's popovers need hover cards on empty cells, and the panel already shows the same facts. |
| held, group | Held group rooms and the Groups tab. | None. | Built: `/api/calendar` lists open group bookings with rooms not yet linked (`holds`), drawn as a bar per group. Test `TestCalendarListsHeldGroupRoomsUntilReleased`. Open: the Groups tab (Guests owns group pages). |
| move-confirm | Confirm a move with effects. | Move works with a toast and Undo. | Built: Ruling: a move to a room of another type asks first (the rate can change), same-type moves keep the toast and Undo. Unit test `changesRoomType`. |
| stopsell, prices-failed, search, noaccess | Stop-sell, prices failed, search, no access. | None. | Built: stop-sell runs per room type (every rate plan closed, `stopSells`, test `TestCalendarListsStopSellRunsPerRoomType`) drawn as bars. Prices failed: a banner for managers and owners from `/api/channel/status`. No access: a 403 shows who to ask. Search: the stay search and the "n of m stays match" line already cover it. All in `calendar-wave2.spec.ts`. |
