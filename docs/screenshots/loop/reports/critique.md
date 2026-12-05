# Money > Reports (/money/reports), pass 1

Neo at 390, 744 and 1280 as owner (Month, compare with last year, seeded hotel), and at 390 as revenue. Owner and manager see Rooms and Food and the export button; revenue sees Rooms only. Front desk, housekeeping, kitchen get no access. Not looked at: Food tab, Day and Year periods beyond the unit test, the CSV downloads (needs permission), the pick-a-point sentence under the chart.

## Overall and first impression
Strong top: three plain questions in one blue band, then four figures with what each is compared with. The eye lands on "Ahead of last year?" which is right. The page is long (4,786 px on a phone at the start of this pass, 4,450 after).

## Usability, hierarchy, consistency, words
- The decision comes first: answers, then figures, then the trend, then detail. Good (always follow 1).
- Phone trend chart: month names overlapped into one smear and "Tet 5 to Feb 9" ran over "Today". Names are now thinned to fit and the holiday note drops below 640 px (it is also in the sentence under Next 3 months).
- Phone "Next 3 months": six bare numbers per month with no names. Now month, forecast on the right, then "Likely range: ..." and "Last year: ..." (a labelled table row). Other columns show from 1024 px.
- Weekly numbers: 14 nights, 9 of them empty. A run of empty nights is now one row ("Dec 10 to Dec 18").
- "same 1 days": the day report now says "for the same day" in 5 languages.
- Stays block: the note said the block shows every stay; it only downloads. Now reads "Download every stay that touches these dates...".
- Reports Stays CSV for the Revenue role: header has code, status, guest name, dates, rooms, total, paid, currency. No email or phone. A test now guards that.
- Audit bug 2 (Month ADR 5.05m, RevPAR 1.22m): NOT reproduced. On the demo data revenue, ADR and RevPAR agree (Month ADR 657,773, Day 12,000, weekly 693,429; all from the same night rows and the same sold-night rule). The audit's data had monthly guests; I could not build those on the local hotel. Suspects for the lead: nights left unused after an early move-out counted in revenue but not in rooms sold, and extras (monthly charges) in Revenue but not ADR. Needs the live data to confirm.
- Revenue (stays, cash basis) next to payments taken (cash basis) differ by design; neither screen says so. SKIP for now: a one-line note would be the fix, owner decision on wording.

## Element log
| Element | What for | Finding | Decision |
| --- | --- | --- | --- |
| Export (owner, manager) | download the report | ok | ok |
| Rooms, Food switch | two reports | owner and manager only | ok |
| Period segmented | day to year | 44 px high at 390 and 744 | ok |
| Compare with | off, previous, last year | ok | ok |
| Period sentence | what is compared | ok | ok |
| Three answers band | the verdict | ok | ok |
| Four figure tiles | revenue, occupancy, ADR, RevPAR with comparison | ok, ADR name explained | ok |
| Trend chart and switch | revenue, occupancy, ADR over a year | names overlapped on phone | FIXED |
| Chart points | tap for numbers | named for screen readers | ok |
| What to change | open suggestions with money effect | empty state fine | ok |
| Next 3 months | forecast table | bare numbers on phone | FIXED |
| Weekly tiles | occupancy, ADR, RevPAR, pickup | ok | ok |
| Weekly nights table | 14 nights | repeated zero rows, words repeated in each cell | FIXED (fold); words stay for phone |
| Download weekly CSV | export | ok | ok |
| Stays: ranges, dates, Download CSV | export of stays | note misleading | FIXED |
| Tooltips, popups | none besides the point sentence | n/a | ok |

## Tests
- page.test.ts "a one day report says same day" (red, then green).
- src/lib/money/nights.test.ts (fold), src/lib/reports/TrendChart.test.ts (names thinned on a phone), ui.test.ts "labelled table".
- api reports_test.go: export header has no contact column.

## After
390 re-read: chart names readable, Next 3 months labelled, weekly table 6 rows. 744: no control under 44 px, no sideways scroll.

## Round 2 (w8-s4)
| Element | What for | Finding | FIX/SKIP | Fixed in |
|---|---|---|---|---|
| Next 3 months rows (phone) | forecast | "Likely range759 to 900m" run together | FIX label and value on one line each side | DataTable |
| Weekly numbers table | pickup | cells said "0 the 7 days before", "8 in the last 7 days" under headers that said the same | FIX plain numbers, labelled on phone, Booked beside the date | reports page |
| Trend chart points | read a value | 8 px buttons, 15 points | FIX tap anywhere picks the nearest point; test added | TrendChart |
| Stays quick ranges | CSV range | chips right aligned, dates stacked | FIX left, two columns | reports page |
| Metric panel (Revenue) | breakdown | ok | ok | |
| Food tab | food reports | ok (empty state) | ok | |
| No access (front desk) | role | ok | ok | |
Not done: ADR vs RevPAR on a monthly stay (needs live data, not reproduced), CSV downloads, Compare previous at all widths beyond 390.

## Neo pass (owner checklist, 2026-12-06)
- Day, Year, Compare Previous and Last year checked at 744 and 1280: no overflow, headlines change.
- Bug 2 (ADR against RevPAR): with 21.7% against 50% occupancy and equal revenue, ADR is 2.3 times and RevPAR is equal, which is consistent. Not a defect.
- Trend axis shows Dec at both ends (last year and this year): not fixed, needs a year on the first label.
- Food tab and weekly CSV opened, not stress tested.
