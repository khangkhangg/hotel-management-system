# Critique: /setup/activity (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Who did what, grouped by day, with search, person and action filters.
First impression (2 seconds): Plain list, easy to scan; first filter row is crowded.
Three biggest weaknesses: 1 raw alert kinds; 2 system rows had an empty gap; 3 rows 42 px.

## Element log (by eye)
- page header 'Activity' + note | names the page | ok | - |
- search box | find entries by text | ok, label present | - |
- Staff member select | filter by person | ok | - |
- Show select | filter by action | wraps alone on a second row at 390 | SKIP: two filters per row do not fit at 390 | - |
- count line '4 entries shown' | how many | ok | - |
- day heading 'Dec 6 (4)' | group | ok | - |
- entry row (actor, sentence, role, time) | open details panel | alert rows read 'opened alert unpaid arrival' (raw kind); 42 px high; system rows indented differently from staff rows | FIX | activity commit |
- entry panel | who, when, device, place, IP, trace | ok when opened by script; not opened with a pointer | - |
- empty states | no match / nothing yet | ok by test | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Checklist | ok |
| tab | Hotel rules | ok |
| tab | Staff | ok |
| tab | Activity | ok |
| h1 | Activity | ok |
| field:search | Search placeholder "Search" | ok |
| field:select | Staff member | ok |
| field:select | Show | ok |
| h2 | Dec 6 (4) | ok |
| button | The system raised an alert: Ana Reyes arrives toda | ok |
| button | The system raised an alert: Ana Reyes arrives toda | ok |
| button | Linh Nguyen created reservation G48ETYJ9 Owner Dec | ok |
| button | Linh Nguyen created reservation XJ6XQMBC Owner Dec | ok |
