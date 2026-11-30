# Audit: Today for the manager and owner (2026-11-25)

Seen in Neo with the demo hotel as Daniel (manager) at 1280, 744 and 390 wide, as Linh (owner) at 1280, and as Lan (front desk) at 744. Screenshots are in `docs/audit-shots/manager-today/`. Journeys M1 to M3 and pain points MP1 and MP2 of `docs/journeys.md`.

## What changed, and why

| Change | Reason |
| --- | --- |
| Manager and owner Today now reads: Decisions, Stuck today, Arriving and leaving, Rooms and people on shift, Complaints and open issues. | Design rule 1 and target model 4.1: lead with what costs most if ignored. The old page gave them the front desk lists. |
| Decisions leaves out the front desk chores (no room, unpaid, not ready, no-show risk). | The owner saw 9 alerts, 8 of them chores that Stuck today already shows by guest. A decision list must hold decisions (rule 1). |
| Stuck today has "Send to Tuan Le" on each row, which gives a cleaning task to the housekeeper with the fewest open rooms. | MP2 and journey M3: a room not ready could not be given to a person. The API already had `assignedTo`. |
| Rooms and people on shift shows rooms per housekeeper and rooms nobody holds. | Journey M5 needs the load before a manager can balance it. |
| Complaints and open issues lists open tickets, oldest first, with their age. | Journey M1: say how long it has waited. |
| Guest names stay on one line (`white-space: nowrap` on the main column) on Today. | At 744 "Ivan Petrov" wrapped to two lines (design system List 1 and 7). Seen again for the front desk. |
| `/arrivals` redirects to `/today` for every role, and the screen, its menu entries and the Payments link are gone. | Target model section 5: Arrivals is part of Today. |
| Issue age does not wrap ("24" over "h") at 390. | Found by eye at 390, fixed with `nowrap`. |

## Rule table

| Rule | Result |
| --- | --- |
| 1 One primary action per page | Pass. "New booking" is the only filled button. Row buttons are secondary. |
| 2 Groups labelled, with counts | Partly. Four groups carry counts. The Decisions panel is shared with other screens and shows no count. Not done. |
| 3 24px between groups, one left edge | Pass at 1280, 744 and 390. |
| 4 Touch targets 44px, no horizontal scroll | Pass. Page width equals viewport at 390 (389 of 389). |
| 5 Status badges | Pass. Two kinds (Arriving, Leaving) with dot and word. |
| 6 Money format | Not used in the new sections. Front desk figures unchanged ($240.00). |
| 7 Dates | Header reads "Wed Nov 25". Unchanged. |
| 8 Plain words, no dashes | Pass. Empty states for all five sections say what belongs there. |
| 9 Reason for every action | Pass. Stuck rows say "No room yet. Room 105 is dirty." next to the button. |
| 10 Undo or confirmation | Send to has a toast naming room and person ("Room 102 sent to Tuan Le."). The task can be reassigned on Rooms. No Undo button yet. |

## Seen in Neo

1. Manager 1280: Send to Tuan Le on Cy Dao gave room 102 to Tuan. Toast shown, Tuan's line became "1 room: 102", Nobody holds dropped to 105, 106, and Rooms showed 102 under Tuan Le.
2. Manager 744: names on one line. Front desk 744: "Ivan Petrov" on one line.
3. Manager 390: rows stack, buttons 44px. The issue age wrapped, so it got `nowrap` and was checked again.
4. Owner 1280: first screen showed 9 alerts, so chores were taken out of Decisions and checked again.
5. Assigning a dirty room from the stay panel is refused without a reason. So a stuck guest with a dirty room is a cleaning job, which is what Send to does.

## Not done

- Counts on the Decisions heading (the alert panel is a shared component outside this change).
- Undo for Send to.
- A guest complaint source. "Complaints" shows maintenance tickets only, because no complaint list exists in the API.
- Owner sections 2 to 5 of target model 4.1 (month against last month, next 14 nights, staff changes, channels). The owner gets the manager sections for now.
- Which room a no-room arrival gets from Send to: rows take the cleaning rooms nobody holds in room order, so after one is sent the next row shows the next room.
