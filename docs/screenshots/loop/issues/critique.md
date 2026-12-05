# Issues (/issues), roles: owner, manager, front desk, housekeeping (no access: revenue, kitchen)
Looked with Playwright (saved PNGs here, 390/744/1280, 320 housekeeping) and Neo at w7-s6.localhost:5806 (390, 744, panel).

## Overall / first impression
Plain, calm list. At 390 the eye goes to the heading then the long grey text of a 1000-character report, which pushed the rows 400 px tall and hid the room's actions. At 744 the Problem column grew to the width of the unbroken text, so Status and the action buttons sat off-screen.

## Findings (FIX/SKIP)
1. Long text had no clamp, unbroken text ran past the card (390) and widened the table (744). FIX: new ClampText (3 lines, wraps anywhere, Show more/less). Test added.
2. Table buttons 36 px high at 744 (system: 36 only at desktop). FIX: DataTable compact buttons start at 1024. Show more is 44 px.
3. Problem is a one-line input for 1000 characters. FIX: 4-row textarea.
4. Empty Save was disabled with no reason (rule 6, 11). FIX: Save stays enabled, field error "Say what is wrong."; test added.
5. Native "Choose File / No file chosen" in the panel (rule 2). FIX: FileButton "Add a photo" plus chosen file name (capture kept).
6. Room select lists all 62 rooms (rule 12 says use choices for 5 or fewer). SKIP: native select has type-ahead on room number, no shared combobox; needs its own design.
7. No-access for revenue/kitchen shows the standard message with owner pointer: ok.
8. Stop selling tonight acted in one tap with no confirmation (rule 9). FIXED in pass 2: a dialog names the room and says the night comes back when the problem is closed. Test added.

## Element log
Header title Issues | ok. Subtitle (role based) | ok. Report a problem button | ok, primary. Empty state card + button | ok. Waiting section (owner, escalated) | ok, not seen with data. Table columns Room, Problem, Photo, Status, Blocks, Actions | Photo column empty header at 744, ok. Row badge Open | ok. Stop selling tonight | see 8. Mark fixed | ok 44 px. Panel Report a problem: Room select | see 6; Problem | fixed; Photo | fixed; help text | ok; date pair | ok (browser date input); Cancel | ok; Report problem | fixed. Panel Mark fixed: What was done field | ok, optional; Cancel, Mark fixed | ok. Clash panel (booking clash) | covered by unit test, not seen live. Toasts opened/stopped | not opened live yet.

## After
390 and 744 re-read in Neo: no overflow, rows short, Show more works, panel error shown. Still to do in pass 2: finding 8, RTL and vi at 390.

## Round 2 (w8-s6), look at 320/390/744/1280 with data (4 tickets incl. a 900-char text and a 90-char unbroken string)
First impression: a plain list. On a phone the room number sat on the left, "Stop selling tonight" and "Mark fixed" stacked on the right and the description fell under both, so each row was 140 px with a ragged middle.
Hierarchy: room number first, then state, then what is wrong, then the two actions. Round 1 got the order right but the phone grid put the status between the name and the buttons.
Three biggest weaknesses before this round: (1) phone rows squeezed the name beside status and buttons (shared DataTable), (2) 62-room dropdown in the report panel, (3) "What was done" was a one-line box for up to 1000 characters.
ELEMENT LOG (round 2)
Header Issues + note | what the page is for | ok | - | -
Report a problem button (primary, plus icon) | opens panel | ok | - | -
Table row: room number | name of the row | ok at every width; now on its own line on a phone | FIX | DataTable phone grid
Row badge Open / Escalated | status | ok | - | -
Row problem text (ClampText, 3 lines, Show more) | long text | ok, unbroken string wraps | - | round 1
Row Photo | thumbnail | none seeded, not seen | SKIP | -
Stop selling tonight (quiet) + Mark fixed (secondary) | row actions | were two loose buttons stacked; now one wrapping row | FIX | row-actions span
Report panel: Room select | pick the room | 62 options, no search | FIX: "Find a room" box above it when there are more than 12 rooms; the chosen room follows the search | test added
Report panel: Problem, Add a photo, help text, dates | form | ok; native date shows mm/dd/yyyy by browser locale | SKIP (browser)
Mark fixed panel: What was done | resolution | one line for 1000 chars | FIX rows=4 | -
Stop selling dialog | confirm | ok at 390, text clear | - | -
Clash panel | bookings that clash | covered by unit test, not seen live | SKIP | -
Empty state | first report | ok | - | -
No access (kitchen, revenue) | message | ok | - | round 1
Not seen: RTL by eye (page is flex and grid with logical properties; dir=rtl capture taken), 744 panel.
