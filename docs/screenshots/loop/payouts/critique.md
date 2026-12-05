# Money > Payouts (/money/payouts), pass 1

Empty state in Neo (owner, 390). Data state, import panel at 390, 744, 1280 with a mocked /api/payouts (7 days, one with no report, one late; 2 commission bills) in Playwright, because the demo hotel has no online payments. Roles: owner and manager; front desk, revenue, housekeeping, kitchen get no access.

## Overall and first impression
Calm and useful: ranges and dates, one table, a plain summary line ("Taken, refunded", "Late: ... has not reached the bank", "Net for these dates"). Good plain words. Weak: raw ISO dates, the amount missing from phone commission bills, an import panel written in developer words with a silent disabled button.

## Usability, hierarchy, consistency, words
- Order: what came in per day, then totals, then commission bills. Right for an owner checking the bank.
- Dates read "2026-12-01" and wrapped as "2026-12-" / "01" in the date column at 1280. Now written as the person's locale reads dates (Dec 1).
- Phone commission bills showed channel, state, reference but not the amount. Amount is now a supporting line.
- Import: help text now says what the file is and which columns it needs; the disabled Import button now says what it waits for. The native file control is kept (the shared FileButton would hide the chosen file name; the panel already says how many lines were read).
- Totals paragraph under the table is four lines on phone. SKIP, they are separate facts.

## Element log
| Element | What for | Finding | Decision |
| --- | --- | --- | --- |
| Title and note | what, and that it is a guide | ok | ok |
| Import report (owner, manager) | add a settlement CSV | ok | ok |
| Export | CSV of every row | hidden with no rows | ok |
| Quick ranges This month, Last month, Last 30 days | pick range | ok | ok |
| From, To fields | custom range | ok | ok |
| Rows | one per day and provider | ISO date, wrapped | FIXED |
| Dash in Fees, Still to come, Late | no report imported | explained by a line below | ok |
| Show more | paging at 25 | not reached with 7 rows | ok |
| Summary lines | totals | ok | ok |
| Commission bills table | channel bills | amount hidden on phone | FIXED |
| Late state word | overdue bill | text only, red line elsewhere | SKIP, word is plain |
| Import panel help, Provider, Report file, Import | add data | developer words, silent disabled button | FIXED |
| Empty state | no online payments | has a button "Show the last 90 days" | ok |
| Tooltips, popups | none | n/a | ok |

## Tests
page.test.ts "days are written as dates the person reads, and the import button says what it waits for" (red, then green).

## After
390, 744, 1280 re-read: dates one line, amounts on bills, panel hint visible, no sideways scroll.

## Round 2 (w8-s4)
| Element | What for | Finding | FIX/SKIP | Fixed in |
|---|---|---|---|---|
| Range chips | quick ranges | three rows of big chips on a phone | FIX tighter chips, one row at 390 | QuickRanges |
| From / To | custom range | stacked full width | FIX two columns | payouts page |
| Empty state | no data | ok, one button | ok | |
| Table rows | list | unlabelled on phone | FIX labelled | |
| Import report panel | add a provider file | ok; raw CSV column names in the help are the spec | SKIP | |
Not done: import with a real file.

## Neo pass (owner checklist, 2026-12-06)
- Import with a 2-row fake CSV worked (toast, rows, late line). Export builds a text/csv blob named payouts-FROM-to-TO.csv with a header row and 2 data rows.
