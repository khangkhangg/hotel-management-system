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
| Rooms-manager-limit, -sick | Open | Work limit (48 h a week) needs weekly hours per person and Sick needs a mid-shift "off from 12:00" in the roster. Neither exists in the data. Open - the plan only uses people on shift now, so a cleaner who is off drops out of the next preview |
| Rooms-manager-guest-late | Open | Needs "guest still in the room" in the plan. Open - the phone shows it per room (see the phone rows), the manager block lists rooms at risk only |
| Rooms-manager-frontdesk | Open | Front desk has no Rooms item in the menu (facts ruling 30), so a front desk Rooms list is not built. Open - front desk reads the plan through the API only |
| Rooms-phone-390, -vi, -nothing, -loading, -error, -offline, -signin-queued | Had | Phone cards, offline banner and queue exist |
| Rooms-phone-refused-sync | Had | A refused queued change is dropped and reported |
| Rooms-phone-changed | Built | Same conflict text as the manager screen |
| Rooms-phone-cleaning, -sentback, -guest-in, -alldone, -found | Built | Card lines: "Started 11:19, usually 38 min" (new `started_at`, migration 0271; usual = median of timed cleanings of the room type, left out when none), "Sent back: <checklist items>. <note>" from the last failed inspection of the day, "Guest still in the room" with Start anyway when the guest who leaves today is checked in, an "All your rooms are done" state, and a Found something panel that logs a lost item. Left out - "leaves by 12:00" (no check-out time is stored), "Done today (5)" list, Found photo and the desk "Received" step (see Lost-receive) |
| Rooms-phone-request | Open | Guest requests such as "Add: baby cot" are not stored anywhere, so there is nothing to show. Open - needs a request record from the booking or the front desk |
| Rooms-phone-problem | Had | Report problem opens the Issues report panel (what is wrong, photo, can a guest use the room) |

## Issues (15 boards)

| Board | Status | Note |
| --- | --- | --- |
| Issues, -tablet, -phone, -loading, -empty, -error, -report | Had | List, new problem panel, photo |
| Issues-clash | Had in part | Clash count shows in a toast; the board's clash panel with "Move him first" is Open |
| Issues-panel, -fixed | Had | Mark fixed panel |
| Issues-fixed conflict | Built | Panel stays open, names the person, keeps the typed fix |
| Issues-frontdesk, -stop-tonight | Built | Front desk sees Issues and can Stop selling tonight (one night, hotel date; closing the problem gives it back). Ruling: the night ends when the ticket closes, not at 08:00, because the facts file has no 08:00 rule. Count line "Deluxe left tonight 2 to 1" is Open |
| Issues-housekeeping, -hold, -escalated | Open | Hold, escalation to the owner and "Waiting for you" are not built |

## Lost and found (15 boards)

| Board | Status | Note |
| --- | --- | --- |
| Lost, -tablet, -loading, -empty, -error, -write, -panel | Had | List, log and hand over |
| Lost-housekeeping | Built | No guest names or contacts |
| Lost hand over conflict | Built | Panel stays open and names the person |
| Lost-log, -police, -giveback, -keep-passed, -search-none | Built | Keep until (30 days, valuable 90), valuable flag, police record number, ID check on a valuable, search, Keep date passed with Decide. Photo is not built, and Found in, Kept in and Last guest columns are not built |
| Lost-receive | Open | Needs a "received by" step for a valuable and a safe location, which the facts do not settle |

## Inspection (10 boards)

| Board | Status | Note |
| --- | --- | --- |
| Inspection-sheet, -list, -sendback, -empty, -setting | Had in part | Five-point sheet and send back exist; photo, "Fixed it myself" and "adds 15 min" are Open |
| Inspection-offline, -second, -frontdesk, -desk-panel, -fixed-myself | Open | Offline sheet, second inspector, front desk view |
