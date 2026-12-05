# Guests (/guests), roles front desk, manager, owner, revenue, housekeeping, kitchen

Looked at with Playwright saved shots (390/744/1280, 320 list) and rechecked in Neo (1280, manager panel). Pass 1.

## Overall and first impression
Search comes first and has focus, then three tabs, then the table. Right for front desk (find a guest fast). The eye goes to the search box, correct. The sentence above the search read as if it described the list, but it describes Export registrations.

## Usability, hierarchy, consistency, accessibility, words
- Panel: contact first, care needs, notes, stays, Book again pinned. Good for the desk.
- Merge/Forget sat in the footer beside the primary button (DS Must not 10). Now in an "Other actions" group.
- Notes had no limit or counter and one 600 character word pushed the panel sideways (R/DS Form). Now maxlength 2000 with the shared counter, wraps anywhere.
- Care needs had no limit. Now 500 in UI and API.
- "Possibly the same guest" listed anyone who shared a phone number (Ana and Ben). Merge is irreversible. Now needs same name or email and says which.
- Contact links were 18 px tall. Now 44 px.
- No count under the list (DS List 6). Now "Showing N guests".
- Table row name buttons 20 px tall at 744 and 1280, tablet drops the Phone column: SKIP here, shared DataTable change touches every screen; reported to lead.
- Registrations column shows 0 for everyone in the sample hotel; it is true (none recorded). A missing-registration flag is new scope: SKIP.
- Tab "Here today" name: taste, SKIP. Rail label "Calendar" wraps at 744: shell, not this section, reported.

## Element log (pass 1)
| Element | Purpose | Finding | Fix |
| --- | --- | --- | --- |
| Page header, title, subtitle | name the screen | ok | |
| Group bookings button | go to groups | ok | |
| Export registrations button | file for local registration | ok, 44 px | |
| Export note line | explain the export | read as list help | FIX reworded to start with "Export registrations" |
| Search box | name, email, phone | ok, focus on arrival | |
| Tabs All, Here today, Arriving in 30 days | filter | wrap to 2 lines at 390, ok | SKIP |
| Table header, rows | list | row button 20 px | SKIP (shared) |
| Empty state (no match) | says what was searched, Clear search | ok | |
| Count line | how many shown | missing | FIX |
| Load more guests | next page | ok | |
| Panel title, close | | ok | |
| Contact links | mail and call | 18 px | FIX 44 px |
| Possibly the same guest + Merge | duplicates | phone only, no reason | FIX |
| Care needs field | | no limit | FIX 500 + counter |
| Consent switch, Save care and consent | | ok | |
| Tell housekeeping button | care task | ok (appears after save) | |
| Notes list | history | long word overflow | FIX |
| Add a note, Save note | | no limit | FIX 2000 + counter, 3 rows |
| Stays list with status and money | | ok | |
| Other actions: Merge, Forget guest | | next to primary | FIX |
| Book again (footer) | primary | ok | |
| Forget dialog | confirm | names what goes and stays, ok | |
| Merge dialog | pick duplicate | ok | |
| Privacy dialog (owner) | switch, photo days | ok | |
| No-access screens revenue, housekeeping, kitchen | | ok, says who to ask | |
| Toasts | photo days saved, care task | ok | |

## After
Panel at 1280 in Neo: no merge suggestion for Ana, counter field with 3 rows, Book again alone in the footer. Tests: guests-loop.spec.ts (6), Go: TestSameNumberAloneIsNotASuggestedMerge, TestCareNeedsStopAt500Characters. Existing guests specs pass (17).

## Pass 2 (Neo, 390 and 744, demo data)
Found: stay code link in the panel was 20 px tall. FIXED (44 px, tested). Nothing else new: no sideways scroll, panel fits 390, count line and Load more read well. Still open and reported: table name buttons are 20 px tall at 744 and 1280 (the shared DataTable row-wide target broke many specs that click inside rows, so it was reverted); Phone column is dropped on tablet.

## Round 2 (w8-s2)
Search box no longer grabs focus on touch (ring and keyboard on arrival); Stays and Email carry labels on a phone; tab "Arriving in 30 days" wrapped, now "Next 30 days"; stay dates use the localised range (vi showed "to"). Name button is 36 px only on desktop, the whole row opens (checked in DataTable). Not covered: panel states for front desk after round 1, 1000-char note (guests-loop covers 2000 limit), de.

## ELEMENT LOG (round 2)
- Header, Group bookings, Export registrations, intro line | actions | ok | - |
- Search box (focus on load) | find a guest | ring and keyboard on touch | FIX | first commit |
- Tabs All, Here today, Next 30 days | filter | label wrapped | FIX | first commit |
- Table: name button, Stays, Email, Phone, Registrations | list | Stays unlabelled on a phone | FIX labelled | first commits |
- Showing N guests, Load more | paging | ok | - |
- Panel: contact links, care needs, consent switch, Save care, registration line, notes, add note, stays, other actions, Book again | guest | 1000-char note wraps inside the panel at 390 | ok | - |
- Stay dates | per stay | English "to" in vi | FIX | groups commit |
- Forget guest / Merge dialogs | irreversible | seen in round 1, ok | - |
- No-access (kitchen) | explain | ok | - |
