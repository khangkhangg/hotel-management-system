# Lost and found (/lost-and-found). Roles: owner, manager, housekeeping log + hand over; front desk read only; revenue, kitchen no access.
Looked with Neo (w7-s6.localhost:5806, 390/744/1280) and Playwright PNGs here (handover-tuan-390/744).

## Overall / first impression
Short list with search; the eye lands on the bold item names. With one 300-character item the card was clipped at the right edge, the status badge and Hand over button were pushed out of view and the row had a large empty block.

## Findings (FIX/SKIP)
1. Long item name and place clipped, actions hidden. FIX: ClampText for item and place columns (wraps, 3 lines, Show more). Test added.
2. Panel and dialog titles repeated the full 300-character name, causing sideways scroll inside the panel. FIX: title shows the first 40 characters, titles wrap anywhere (SidePanel, Dialog).
3. Item name is a one-line field for 300 characters. FIX: 3-row textarea.
4. Empty Log item gave only the generic "Check the item" message, no mark by the field. FIX: field error "Say what the item is.". Test.
5. Mark returned worked with Given back to empty, one click, no record of who. FIX: field error "Write who it was given back to." before saving. Test. Thrown away and police paths already had a dialog or required field.
6. Native Choose File control. FIX: FileButton "Add a photo" with the chosen name.
7. 36 px Hand over at 1280: allowed for tables at desktop. SKIP.
8. Intro says housekeeping "marks them returned or thrown away" but the row action is only Hand over. SKIP for now: the words describe the panel outcomes; revisit in pass 2.

## Element log
Title, note | ok. Log an item button | ok. Search box | ok, no clear button seen (browser type=search clear). Table: Item, Place, Found in, Last guest (owner, manager), Photo, Where/when, Received by, Keep until, Owner, Status, Actions | ok; extra columns hidden below 1024. Badge On the shelf / Returned / Thrown away / Passed (red) | ok. Hand over button | ok 44 px below 1024. Decide button (kept item past its date) | not seen live, unit-level only. Empty state and no-match state | ok in code, not seen live. Panel Log an item: fields item, where found, room, date, photo, valuable checkbox + hints | fixed. Panel Hand over: Given back to, Their contact, valuable ID check, buttons Mark thrown away (quiet) and Mark returned | fixed. Dialog discard and decide, police panel | titles shortened. Toasts lost.added, done | not opened live.

## After
Neo 390: rows now 3 lines with Show more, badges and buttons visible; no sideways scroll at 390, 744, 1280. Hand over panel title wraps at 390.

## Round 2 (w8-s6), with 3 logged items
First impression: calm list with a search box; fine on a desktop.
Weakness found: on a phone the title was squeezed into a 130 px column between the badge and the Hand over button (6 lines for the passport holder). The Log an item panel was broken: two columns with a half-width description, a lone Valuable checkbox and help text beside the photo button.
ELEMENT LOG (round 2)
Header + note | purpose | ok | - | -
Log an item button | opens panel | ok | - | -
Search items | filter list | ok at all widths | - | -
Row: description | name | now full width on a phone | FIX | DataTable phone grid
Row badge On the shelf | status | ok | - | -
Row Hand over | opens panel | ok | - | -
Row location | detail | ok | - | -
Log an item panel: What is it | description 300 | was half width | FIX class wide | -
Kept in, Found in | two short fields side by side | ok | - | -
Found on | date | FIX wide | -
Add a photo + help text | file | FIX wide | -
Valuable + hint | checkbox | FIX wide | -
Hand over panel: Given back to, Their contact, Checked their ID, Mark thrown away, Mark returned | close an item | ok; Mark returned is disabled until the form is complete, the reason is the "Required for valuables" hint | SKIP | -
Police record panel, discard confirm | not opened this round | SKIP | -
