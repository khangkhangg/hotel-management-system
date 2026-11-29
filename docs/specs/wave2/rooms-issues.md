# Wave 2 task 4: Rooms, Issues, Lost and found, Inspection

Boards live in `scratchpad/boards` (`Rooms-*`, `Issues-*`, `Lost-*`, `Inspection-*`). Facts win: `docs/specs/wave2-facts.md`.
Status words: **Built** (done and tested in this task), **Had** (the app already showed it, not re-checked pixel by pixel), **Open** (not built yet).

## Rules this task pins (Review Focus 4)

| Rule | Where | Status |
| --- | --- | --- |
| Second save names who changed the row and keeps the typing | Room status, cleaning task, hold, issue close, lost item hand over | Built (API 409 `changed` / `already_closed` with `changedBy`, `at`, `current`; screens show it) |
| Housekeeping never sees guest names or contacts | Lost and found list | Built (API blanks them, Owner column hidden) |
| Rate and roster rows | Rates, Staff | Open (Task 8 and Task 10 sweep) |

## Rooms (33 boards)

| Board | Status | Note |
| --- | --- | --- |
| Rooms-manager, -tablet, -phone, -loading, -empty, -error, -noaccess | Had | By room and By person lists, side panel, empty and error states |
| Rooms-manager-changed (conflict) | Built | Alert names the person; list reloads to the new state |
| Rooms-manager-room-panel, -move-panel | Had in part | Room side panel and Assign exist; the panel layout of the board is Open |
| Rooms-manager-applied, -no-plan, -limit, -sick, -guest-late, -360, -frontdesk | Open | Needs the plan block (Today's plan, Apply plan, work limit, sick cleaner, at risk) on this screen; `/api/team/now` and `/api/team/rooms/{id}/order` already serve the data |
| Rooms-phone-390, -vi, -nothing, -loading, -error, -offline, -signin-queued | Had | Phone cards, offline banner and queue exist |
| Rooms-phone-refused-sync | Had | A refused queued change is dropped and reported |
| Rooms-phone-changed | Built | Same conflict text as the manager screen |
| Rooms-phone-alldone, -cleaning, -found, -request, -guest-in, -sentback, -problem | Open | Request, guest in the room, sent back from inspection and Found item states are not drawn as on the boards |

## Issues (15 boards)

| Board | Status | Note |
| --- | --- | --- |
| Issues, -tablet, -phone, -loading, -empty, -error, -report | Had | List, new problem panel, photo |
| Issues-clash | Had in part | Clash count shows in a toast; the board's clash panel with "Move him first" is Open |
| Issues-panel, -fixed | Had | Mark fixed panel |
| Issues-fixed conflict | Built | Panel stays open, names the person, keeps the typed fix |
| Issues-frontdesk, -stop-tonight | Built | Front desk sees Issues and can Stop selling tonight (one night, hotel date; closing the problem gives it back). Ruling: the night ends when the ticket closes, not at 08:00, because the facts file has no 08:00 rule. Count line "Deluxe left tonight 2 to 1" is Open |
| Issues-hold, -escalated, Waiting for you | Built | The row names who stopped the night (Stopped by Lan Vo). A problem still Open after 30 minutes is marked Asked the owner, and the owner sees a Waiting for you block on top of Issues with who asked, the minutes waited and I am on it (moves it to In progress). Rulings: the 30 minutes come from the facts file (a request unanswered after 30 min goes to the owner) and are counted from when it was reported; the hold ends when the ticket closes, not at 08:00 (see the stop-tonight ruling). The owner is told by this block only, not by email or push, because notifications are Task 10. The effect line (Deluxe left tonight 2 to 1) is Open |
| Issues-housekeeping | Open | The Mine view for a housekeeper (only the problems they reported) is not built; housekeeping sees every problem of the hotel |

## Lost and found (15 boards)

| Board | Status | Note |
| --- | --- | --- |
| Lost, -tablet, -loading, -empty, -error, -write, -panel | Had | List, log and hand over |
| Lost-housekeeping | Built | No guest names or contacts |
| Lost hand over conflict | Built | Panel stays open and names the person |
| Lost-log, -police, -giveback, -keep-passed, -search-none | Built | Keep until (30 days, valuable 90), valuable flag, police record number, ID check on a valuable, search, Keep date passed with Decide. Photo (one, up to 2 MB, PNG/JPEG/WebP, sniffed by the server), Found in, Kept in, Received by and Last guest are built. Ruling: Last guest is the guest of the latest checked-in or checked-out stay in the room named in Found in (matched by room number, stay starting on or before the found date), shown to desk, manager and owner only - housekeeping never gets it, as with Owner. Found in is free text, so a place that is not a room number has no Last guest |
| Lost-receive | Built | A valuable cannot be logged without a safe in Kept in, and the list shows Received by (the person who logged it). Ruling: the receiver is the logged-in user, no second sign-off - the facts file has no two-person rule, and a second step would stall a night-shift housekeeper. |

## Inspection (10 boards)

| Board | Status | Note |
| --- | --- | --- |
| Inspection-sheet, -list, -sendback, -empty, -setting | Built | Five-point sheet and send back, plus one photo of the problem (up to 2 MB, kept with the latest inspection of the room; needs a connection, so it is hidden with no signal), Fixed it myself per problem, and the line Sending it back adds 15 min. Rulings: a problem fixed on the spot is saved on the inspection record and passes the room; sending back stores 15 extra minutes on the room's cleaning task (`extraMinutes`) because the facts file has no figure and 15 min is the target on the boards; the Rooms plan block (another task) may read `extraMinutes` |
| Inspection-offline, -fixed-myself | Built | The sheet works with no signal: it is saved on the phone, the room shows Ready (not sent yet), and it is sent once with its own key when the connection is back, so a replay applies once. A stale or refused sheet is dropped and reported like other queued taps |
| Inspection-second, -frontdesk, -desk-panel | Open | Second inspector and the front desk view of inspections are not built |
