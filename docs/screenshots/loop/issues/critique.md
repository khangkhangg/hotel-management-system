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
