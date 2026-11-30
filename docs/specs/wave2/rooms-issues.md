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
| Rooms-manager-applied, -no-plan, -360 | Built | "Today's plan" block above the list: each cleaner's rooms, count, time and finish, rooms at risk, Apply plan. `GET /api/team/plan`, `POST /api/team/plan/apply` (manager and owner; front desk can read). Apply gives each unassigned task to the planned cleaner, once, and writes one audit entry. Applied is derived (every room of the day has a cleaner), so no migration |
| Rooms-manager-limit, -sick | Done (30056d3, 8f1c5ce) | Limit: the plan adds up each housekeeper's scheduled shifts of the ISO week (`schedule_shift`) against `schedule_person.max_week_minutes` (48 h when there is no row). Someone at the limit gets rooms only when nobody else is on, and the plan block says "Daniel Tran works 48 of 48 hours this week, so gets rooms last". Sick: manager and owner mark a housekeeper off from a time of today (By person, "Mark X off sick", empty time = all day; `POST /api/team/sick`, `DELETE /api/team/sick/{id}`, migration 0272 `staff_sick` with forced RLS). The plan gives that person only rooms they can finish before that time and shows "Tuan Le is off sick from 12:30" with Back at work. Ruling: sick lasts for the hotel day it is set and is not a leave request (`schedule_leave` stays the leave tool) - one day is what a sick call means, and a leave record needs an approval the manager has no time for at 11:00 - cost if wrong: a two-day illness must be marked again on day two. Ruling: the limit counts scheduled shift hours, not clock-ins - clock-ins are not final until the week ends - cost if wrong: unscheduled overtime does not count |
| Rooms-manager-guest-late | Done (30056d3, 8f1c5ce) | Each plan room carries `guestIn` (the guest who leaves today is still checked in); the Rooms at risk lines show a "Guest still in room 205" badge |
| Rooms-manager-frontdesk | Done (30056d3) | Front desk opens Rooms from the More list and reads it: cleaning state, a Details panel with Inspections today, and no Start, Mark clean, Inspect, Hold or Assign buttons (the API already refuses front desk writes). Ruling: Rooms goes in the front desk More list, not in the five item menu, so facts ruling 30 (five items, Today first) still holds - cost if wrong: one extra link in More for front desk |
| Rooms-phone-390, -vi, -nothing, -loading, -error, -offline, -signin-queued | Had | Phone cards, offline banner and queue exist |
| Rooms-phone-refused-sync | Had | A refused queued change is dropped and reported |
| Rooms-phone-changed | Built | Same conflict text as the manager screen |
| Rooms-phone-cleaning, -sentback, -guest-in, -alldone, -found | Built | Card lines: "Started 11:19, usually 38 min" (new `started_at`, migration 0271; usual = median of timed cleanings of the room type, left out when none), "Sent back: <checklist items>. <note>" from the last failed inspection of the day, "Guest still in the room" with Start anyway when the guest who leaves today is checked in, an "All your rooms are done" state, and a Found something panel that logs a lost item. Done today (5) list and the Found something photo are built (9d80079): finished rooms leave Yours and show under Done today with room and type, and the panel takes one photo up to 2 MB that is saved with the item. Left out - "leaves by 12:00" (no check-out time is stored) |
| Rooms-phone-request | Done (1f86160, 30056d3) | The card shows "Add: baby cot" from the free text request on the guest's stay registration (`stay_registration.requests`, first 140 characters) of the guest who arrives in that room today, never the guest's name. Ruling: reuse the registration text, no new request table and no tick-off - the booking already stores it and nothing structured exists to tick - cost if wrong: a guest who skipped the registration form has no line, and the desk cannot add a request by hand yet |
| Rooms-phone-problem | Had | Report problem opens the Issues report panel (what is wrong, photo, can a guest use the room) |

## Issues (15 boards)

| Board | Status | Note |
| --- | --- | --- |
| Issues, -tablet, -phone, -loading, -empty, -error, -report | Had | List, new problem panel, photo |
| Issues-clash | Had in part | Clash count shows in a toast; the board's clash panel with "Move him first" is Open |
| Issues-panel, -fixed | Had | Mark fixed panel |
| Issues-fixed conflict | Built | Panel stays open, names the person, keeps the typed fix |
| Issues-frontdesk, -stop-tonight | Built | Front desk sees Issues and can Stop selling tonight (one night, hotel date; closing the problem gives it back). Ruling: the night ends when the ticket closes, not at 08:00, because the facts file has no 08:00 rule. The count line "Deluxe left tonight 2 to 1" is Done (7d27626, 9d80079): stop-tonight answers 200 with `roomType`, `before` and `after` (total less sold less blocked for tonight) and the toast says it |
| Issues-hold, -escalated, Waiting for you | Built | The row names who stopped the night (Stopped by Lan Vo). A problem still Open after 30 minutes is marked Asked the owner, and the owner sees a Waiting for you block on top of Issues with who asked, the minutes waited and I am on it (moves it to In progress). Rulings: the 30 minutes come from the facts file (a request unanswered after 30 min goes to the owner) and are counted from when it was reported; the hold ends when the ticket closes, not at 08:00 (see the stop-tonight ruling). The owner is told by this block only, not by email or push, because notifications are Task 10. The effect line (Deluxe left tonight 2 to 1) is Done, see Issues-frontdesk |
| Issues-housekeeping | Done (f3c053c, 9d80079) | A housekeeper gets only the problems they reported (the API filters by who reported; managers, owner and front desk see all) and the page says "The problems you reported". Ruling: the filter is on the API, not a tab, and there is no Whole hotel toggle - the board is called Mine - cost if wrong: a housekeeper may report a problem a colleague already reported, and the clash count on report catches only bookings, not duplicates |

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
| Inspection-second, -frontdesk, -desk-panel | Done (1f86160, 30056d3) | `GET /api/rooms/{id}/inspections` lists today's inspections of a room (inspector, time, result, failed points, fixed points, note, photo, second look), readable by front desk, manager, owner and housekeeping. The room panel shows Inspections today for the desk, manager and owner. When a room that was sent back is inspected again the sheet is titled "Second look" and says "Sent back by Mai Pham at 10:12: Bathroom". Ruling: a second look may be done by anyone who can inspect, including the person who sent it back, and every sheet is kept with the name - the facts file has no two-person rule (the same reason as Lost-receive) - cost if wrong: one person can pass their own send-back, which the desk can see in the list |
