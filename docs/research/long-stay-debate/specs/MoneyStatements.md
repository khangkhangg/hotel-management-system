# Money, Statements (1280, 744, 390)

Boards: `front-desk/long-stay-statements.html`, `-tablet.html`, `-phone.html`, `-390-4tabs.html`, `long-stay-end-of-day.html`. Journey F19.

1. Who and when. Lan or Mai (also Daniel, Linh) at the start of a shift. One decision: whose bill do I chase or take today.

2. First screenful. Real Money shell: tab bar, PageHeader "Statements", the filter, tiles, table. The tab bar is Payments, Statements, End of day, Invoices, and Statements shows only when the hotel has a long-stay plan.

Why a separate tab (evidence, real app): Payments is scoped to today. "Still to collect" counts guests here today and "See who owes" links to Today. A monthly bill is due weeks away or already late, so it needs its own list. Payments "Still to collect" excludes monthly bills and adds "plus $1,632.90 in monthly bills, see Statements" so nothing is counted twice.

3. Sections.
- Tiles (real StatTile): Billed in November $7,290.00 "5 bills"; Late $1,605.40 "22% of billed, includes $25.00 late fee"; Deposits held $5,500.00 "Held, not money taken", shown to Owner and Manager only.
- Filter, Segmented (5 options): All, Late, Open, Paid, Draft. Draft shows for roles that build bills. Open means issued, unpaid and not late. A search box always shows.
- Table, 52px rows: Guest and room, Bill, Amount, Due, Status badge, row action. Hugo Tran, Room 210, November, "1,605.40, includes 25.00 late fee", Nov 1, "Late, 24 days". Order: late, open, due on move out, paid. Row buttons are named for the guest ("Take payment from Hugo Tran").
- End of day (separate board): two lines under the methods, "Deposits taken $1,500.00" and "Deposits returned $0.00". "Taken today" excludes deposits. Expected cash includes cash deposits, with the line, because the drawer holds them.
Left out: charts, export, print.

4. Controls. Filter default All. Row click opens the stay Money tab. No bulk select.

5. Interactions. At 744 the table keeps Guest, Amount, Due, Status. At 390 rows show name, one supporting line and a badge, and tiles use the real 2 column grid. Tab bar at 390 with 4 tabs is proved on its own board, also in German.

6. State boards.
- the files above
- `-empty.html`, `-loading.html`, `-error.html`, `-rtl.html`, `-long-text.html`, `-500-rows.html`
- `-draft.html`
No Revenue board: Revenue has no Money.

7. Edge cases. 1 row: tiles still show. 500 rows: "26 to 50 of 500". 40 character names truncate. Missing reading: second badge "Reading missing".

8. Data. Billed in November: Hugo 1,605.40, Ana 1,610.20, Selin 1,400.00, Tom and Grace 1,460.00, Marco 1,214.40 = 7,290.00. Tom and Grace Month 2: 1,400.00, due Dec 15, Open.

9. Change versus today. Real desk tabs are Payments, End of day, Invoices (no Today or Folios). Real tiles are big figures, 2 columns on a phone. The old phone board merged them and used a chip strip; the real Segmented replaces it.

10. Rejected alternatives. Statements folded into Payments. A new top menu item.

11. Backend needed. Statements list with days late and tile totals, "excludes monthly bills" on Still to collect, deposit lines on End of day. None exist.
