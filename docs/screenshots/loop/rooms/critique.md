# Rooms (/rooms), roles front desk, manager, owner, housekeeping (revenue and kitchen: no access), pass 1

Looked at in Neo: front desk 1280 (62 rooms), manager 1280 with the demo working day, housekeeping 390, Details panel, Add room panel. Shots read inline, not saved; this file is the record.

## First impression and hierarchy
The top of the page is right for each role (Cleaning today, To clean, the plan for a manager). Under it, 62 identical clean rooms made one tall wall with Report problem on every row, so the real exceptions (202 out of order) hid in the middle. Weakest points left: five controls per manager row wrap onto two lines in different ways; "Nobody is on shift" gives no next step (owned by w7-staff, not touched); out of order rows show no reason.

## Findings
| Finding | Verdict |
| --- | --- |
| Flat wall of 62 clean rooms, repeated Report problem (R2 fold repeats, R4 search) | FIX: rooms that need a person stay in a table, clean rooms fold into one line per floor ("Floor 1: 52 clean rooms"), a Find a room search lists matches flat, empty match says what was searched |
| A finished and now clean room listed twice for the front desk (Done and Clean) | FIX for the read only list: listed once (unit test) |
| Add room, Add room type and Found something had a disabled button with no reason (DS Form 6) | FIX: button always enabled, reason beside the field |
| Add room field called "Room" | FIX: "Room number" |
| Manager row has 5 controls wrapping in two lines | SKIP: moving service state and Report problem into the Details panel changes many specs and the cleaning flow; recommend as its own piece |
| Today's plan has no next step | SKIP: w7-staff changes the on-shift source |
| Out of order rooms without reason | SKIP: needs issue data, covered in section 1 |
| Arrival marker for rooms in Other rooms | SKIP: arrival data comes with tasks only |
| Per-room Report problem missing on phone | SKIP: one Found something button works |
| Floor in the type label ("Deluxe, Floor 1") | SKIP: seed shows floor 1 for a floor 3 type name, the label is built from the room, not the type |

## Element log (pass 1)
| Element | Purpose | Finding | Fix |
| --- | --- | --- | --- |
| Header, note, Found something (desk), Add room type and Add room (manager) | | ok | |
| Today's plan block (manager) | who cleans what | no next step | SKIP |
| By room / By person segmented control | view | ok | |
| Cleaning today table or cards | day's work | ok | |
| To clean table | dirty rooms | ok | |
| Other rooms heading, new search, attention table, floor folds with chevron | | wall | FIX |
| Row buttons Mark clean, Inspect room, Start, Details, Mark dirty, Report problem, service select | | crowded | SKIP |
| Assigned to selects | | ok, 44 px | |
| Room panel: status badge, type, Other actions list, footer main action | | ok | |
| Add room panel: type chooser, number, floor | | label, disabled | FIX |
| Add room type panel | | disabled | FIX |
| Found something panel (description, location, valuable, photo file, hint) | | disabled; native file input | FIX disabled, file input SKIP (needs the camera capture attribute) |
| Inspection panel, sick panel | | not walked in pass 1 | pass 2 |
| Room types list with Edit and Set prices | | ok | |
| Offline banner, toasts | | not triggered | pass 2 |
| No-access screens | | ok | |

## After
Neo: front desk phone shows the attention rooms, then 3 floor lines with a chevron, search above. Tests: rooms-loop.spec.ts (5), rooms.test.ts (new case). Existing rooms, inspection and lost and found specs pass on a fresh demo server except three that need a fresh database each run (see the final report).

## Pass 2 (Neo, front desk 744 and 390, manager 1280)
No new finding after the fold: nothing under 44 px, no sideways scroll, chevron turns when a floor opens. Not walked and still open: inspection and sick panels, offline banner, the tablet rail label "Calendar" wraps to "Calenda r" (shell, not this section).

## Round 2 (w8-s2), Neo at 390/320/1280, manager, front desk, housekeeping, vi
Impression: rows were the loudest fault (five controls wrapping on two lines), then the segmented control stretched over 1000 px and an empty "Today's plan" card.
| Element | Finding | Verdict | Commit |
| --- | --- | --- | --- |
| Manager row actions (1280) | five controls wrap in two lines | FIX: main action, Details, More (service, inspect, report) | rooms desktop row |
| More menu on a table row | opened above the button | FIX: below | same |
| By room / By person | stretched across the page | FIX: width cap in Segmented | same |
| Today's plan card | empty card, no next step | FIX: hidden when idle; link "Open the schedule" when nobody is on shift | plan card |
| Inspection panel | native Choose File; fixed-it rows not tied to their point | FIX: FileButton, indent | plan card |
| Found something panel | native file input | FIX: FileButton | plan card |
| Add room type amenities | one tall column on a phone | FIX: columns | plan card |
| Room type row buttons (phone) | indented from the name | FIX | first commit |
| Sick panel | ok; button stayed after marking sick | FIX: hidden for a person who is off | sick button commit |
| Offline banner | two lines (page and bar), consistent | ok | |
| vi at 320/744/1280 | no overflow, no raw keys | ok | |
| Long unbroken 60-char names | wrapped in DataTable cell and room cards | FIX (css), only partly verified | final commit |
Not covered: ar (staff app offers vi, es, zh-Hans, pt only), de, tooltips on rooms, 1000-char notes outside guests.

## ELEMENT LOG (round 2, Neo looks; element | for | finding | verdict | commit)
- Page header Rooms + note | title | ok | - |
- Add room type (manager) | open type panel | ok | - |
- Add room (manager) | open room panel | ok | - |
- Found something (desk, housekeeping) | log a lost item | ok | - |
- Today's plan card | who cleans what | empty card said nothing | FIX hidden when idle, link to schedule when nobody is on shift | plan card
- Plan: Back at work / Apply plan | undo sick, apply | ok | - |
- By room / By person | switch view | stretched 1000 px | FIX | segmented cap
- To clean heading + table (desk widths) | rooms to do | five controls on two lines | FIX main action, Details, More | first rooms commit
- Row: main action (Mark clean, Inspect room, Start) | do the job | ok | - |
- Row: Details | open the room panel | ok | - |
- Row: More menu (service, inspect, dirty, report) | the rest | opened above, covered content | FIX below | first rooms commit
- Row: assign select (manager) | give a room to a person | ok | - |
- Phone card (peek + main action) | same on a phone | ok, card opens the panel | - |
- Other rooms heading, Find a room | search | ok at 320/390/744/1280 | - |
- Floor fold | group clean rooms | ok | - |
- Room panel (status badge, type, other actions, footer action) | details | ok | - |
- Inspection panel: points, Fixed it myself, photo, note, footer | pass or send back | native file input, flat list | FIX FileButton, indent | plan card
- Found something panel: what, kept in, valuable, photo, hint | log item | native file input | FIX FileButton | plan card
- Sick panel: Off from time field, help, footer | mark off sick | ok; button stayed after saving | FIX | sick commit
- By person: person heading, Mark off sick, Move all, empty line | spread work | ok | - |
- Room types list: name, facts, Edit, Set prices | edit types | buttons indented on a phone | FIX | first rooms commit
- Add / edit room type panel: name, bed, size, base, max, amenities, footer | create | amenities one tall column | FIX columns | plan card
- Add room panel: type chooser, number, floor | create | ok | - |
- Offline banner and bar | state | two notes, consistent | SKIP |
- Toasts (sick, status) | feedback | overlap bottom bar at 390 only for 4 s | SKIP |
- No-access (revenue, kitchen) | explain | ok, one button | - |
- Tooltips: none exist on this screen | - | - | - |
- 1440 table and forced RTL (manager) | layout | mirrors, no overflow | ok | - |
