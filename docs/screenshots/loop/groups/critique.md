# Group bookings (/guests/groups), roles front desk, manager, owner (edit); revenue, housekeeping, kitchen (no access)

Looked at in Neo (390 list and New group form with errors, 744 panel, 1280 earlier via audit), pass 1. Neo shots were read inline and could not be saved to disk, so this file holds the description.

## Overall and first impression
A plain list of parties with "0 of 5" on the right, and one primary button New group. Clear job. The weak parts were all inside the form and the panel.

## Findings (FIX / SKIP)
| Finding | Verdict |
| --- | --- |
| Save disabled on an empty form with no reason (DS Form 6, Avoid 11) | FIX: Save always enabled, errors beside the field |
| Errors: one generic line, red outline on the optional release date | FIX: client checks name, email, arrival, departure after arrival, 1 to 500 rooms, each beside its own field. Server message shows as an alert at the end of the form |
| Departure had no default | FIX: arrival plus 1 day (R6) |
| Panel said "0 of 5" after Add booking: the detail API never counted rooms taken | FIX in API (roomsTaken now counted) with a Go test |
| Panel line "0 of 5" had no label (R8) | FIX: "Rooms taken: 0 of 5" |
| Wrong code answered "There is nothing at this address." | FIX: "No booking has this code." (API) |
| Link error and rooming/release errors all went into the code field | FIX: link error on the code field, others in their own alert |
| No way to remove a wrongly linked booking | FIX: Remove next to each booking, dialog names the effect, API DELETE gives the room back to the hold. Needs migration 0985 (grant delete) |
| Released group looked like any other row | FIX: Status column shows Released |
| Native "Choose file" control | FIX: shared FileButton |
| Name and contact fields had no length limit | FIX: 200 with the shared counter |
| Date outside the group dates accepted without a warning | SKIP: staff see both dates, critic round agreed |
| List has no search or filter (R4) | SKIP: capped at 200 groups, a hotel has a handful open |
| Hold off sale is a select with 3 to 4 options | SKIP: room types are not a fixed small set |
| Add booking is disabled when the code is empty | SKIP: reason is plain (empty field) |
| Page title equals access screen title for revenue | SKIP: shell wording |

## Element log (pass 1)
| Element | Purpose | Finding | Fix |
| --- | --- | --- | --- |
| Header, note, Guests button, New group button | frame | ok, 44 px | |
| List rows (name, dates, rooms of), new Status column | scan groups | released unmarked | FIX |
| Empty state, one button | | ok | |
| New group panel: Group name, Contact name, Contact email, Arrival, Departure, Rooms in the block, Hold these rooms off sale, Release unused rooms on | create | errors, defaults, limits | FIX |
| Save group footer button | | disabled without reason | FIX |
| Panel Details: dates, rooms taken, held, status badge, release note, contact | | unlabeled count | FIX |
| Revenue block | money total | ok | |
| Bookings in this group list (code link, guest, money) | | no Remove | FIX |
| Booking code to add, Add booking | link | wrong error words, stale count | FIX |
| Rooming list file + note, result line and bad lines | bulk link | native control | FIX |
| Release rooms footer button and dialog | closes block | dialog names effect, ok | |
| Remove booking dialog | new | names effect, Cancel and Remove booking | new |
| No-access screens | | ok | |

## After
Neo at 390: empty name, bad email and past departure each get their own message beside the field. Tests: groups-loop.spec.ts (5), Go TestGroupDetailCountsRoomsTakenAndANotFoundCodeSaysSo, TestRemovingALinkedBookingPutsItsRoomBackInTheHold. group-bookings.spec.ts updated (new wording, FileButton) and passes.

## Pass 2
Found: the booking code link in the panel was 20 px tall. FIXED (44 px, tested). Nothing else new in the form, the panel, the remove dialog or the list.

## Round 2 (w8-s2), Neo 390/320, front desk, vi
| Element | Finding | Verdict |
| --- | --- | --- |
| Header New group + empty state New group | two buttons for one job | FIX: header button only when groups exist |
| New group panel | errors stayed after the field was fixed | FIX |
| Status badge in panel | stretched the panel width | FIX |
| Linked booking row | code, guest, amount and Remove on different baselines | FIX: centred, Remove at the end |
| List row "1 of 5" | no label on a phone | FIX: labelled |
| Dates line | English "to" inside vi | FIX: common.dayRange in en, vi, es, pt, zh |
| Remove booking dialog | names the booking and the effect | ok |
| Add booking disabled until a code is typed | no reason line | SKIP: the label above is the reason |
Not covered: rooming list upload with a real file, release rooms confirm at 320, ar/de.

## ELEMENT LOG (round 2)
- Header title and note, Guests link | context | ok | - |
- New group (header, only when groups exist) | open form | duplicated the empty-state button | FIX | groups commit
- Empty state: title, text, New group | first run | button skipped the form defaults | FIX openNew | last groups commit
- List: name, dates, rooms taken, status | find a party | "Rooms" unlabelled on a phone, English "to" in vi | FIX | groups commit
- New group panel: name, contact, email, arrival, departure, rooms, hold type, release date, Save | create | errors stayed after the fix; departure empty from the empty state | FIX | both
- Group panel: details, status badge, revenue, bookings, add code, Add booking, Rooming list file, note, result lines, Release rooms | manage | badge stretched; rows misaligned | FIX | groups commit
- Rooming list upload (real CSV, 3 lines) | bulk add | "2 bookings added" and "Line 3, ZZZZZZZZ: no booking has this code" | ok | - |
- Remove booking dialog | confirm | ok | - |
- Release rooms dialog at 320 | confirm | ok | - |
- Add booking (disabled until typed) | link by code | no reason line | SKIP |
- Revenue and Reconfirm tabs: no-access page | explain | ok | - |
