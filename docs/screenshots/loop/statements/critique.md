# Money > Statements (/money/statements), pass 1

Only shown for hotels that sell a long stay plan (tab hidden otherwise; the demo hotel has none). Empty state looked at in Neo. The data state uses a mocked /api/statements in Playwright (4 bills: late, draft with missing reading, paid, open with late fee), widths 390, 744, 1280, front desk and owner. Revenue, housekeeping and kitchen get no access.

## Overall and first impression
Three tiles, filter chips, one table. Eye goes to the Late figure, which is the right thing. On phone the Late figure "11,000,000" ran past the tile edge, and "124% of billed" read as an error.

## Usability, hierarchy, consistency, words
- Desk can take payment on a late or open bill in one tap, from the row. Draft bills go to a check dialog. Good.
- Row action wording is clear. Hidden labels name the guest for screen readers.
- Dialogs hold forms (take payment, waive fee, check bill): Avoid 4. SKIP, one change for all Money dialogs, flagged to lead.
- Late tile now says "1 late bill" in place of a percent.

## Element log
| Element | What for | Finding | Decision |
| --- | --- | --- | --- |
| Title and note | say what this is | ok | ok |
| Billed in month tile | what was billed | ok | ok |
| Late tile | what is overdue | figure overflowed at 390; "124% of billed" | FIXED: one tile per row on phone, "N late bills" |
| Deposits held tile | held, not taken | ok, owner and manager only | ok |
| Filter chips All, Late, Open, Paid, Draft | narrow the list | 42 px wide targets | SKIP, 44 px high and spaced |
| Search | guest, room, reference | ok | ok |
| Bill row | one monthly bill | 5 lines on phone | FIXED: due date is extra (hidden below 1024), 4 lines |
| Due date | when | "Nov 1" wrapped in two lines at 1280 | FIXED: no-break space |
| Status badges | late, draft, open, paid, reading missing | ok, two badges stack | ok |
| Row click | open the stay | worked through name only | FIXED by shared DataTable change |
| Waive late fee, Take payment, Check bill | row actions | wrap to two lines on 1280 for Open with fee | SKIP, taste |
| Take payment dialog | take money | form in dialog | SKIP, see above |
| Waive dialog, Check bill dialog | decisions | ok content, form in dialog | SKIP |
| Empty state | no bills | says when bills appear; no button | SKIP, nothing to do here |
| Tooltips, popups | none | n/a | ok |

## After
390 and 1280 re-read: no sideways scroll, Late figure inside its tile, due date on one line. Test: page.test.ts "1 late bill" (was "22% of billed").
