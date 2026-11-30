# Stay panel, Money tab, All-in and Itemized

Boards: `front-desk/long-stay-money-allin.html`, `-itemized.html`, `-late.html`. Journeys F17.

1. Who and when. Lan or Mai (also Daniel) when a long-stay guest pays or asks what they owe. One decision: take this payment now.

2. First screenful. Real header, real tabs with Money selected. First block: the open bill. Ana: "December bill $1,632.90, due Dec 1". Tom and Grace: "Month 2 $1,400.00, due Dec 15. Nothing due until Dec 15" (rent is due on the first day of the period). Hugo: badge "Late, 24 days".

3. Sections.
- Open bill: card with total, due date, badge. Itemized shows 7 lines with a basis line ("214 kWh at 0.15, 12% more than October"). All-in shows "Rent, 30 nights" and "Includes weekly cleaning, wifi, water and electricity".
- Late fee (Hugo): its own line "Late fee 25.00" inside the total 1,605.40 (bill 1,580.40 plus fee 25.00). Quiet button "Ask the owner to waive" opens a real Dialog with a reason field and the buttons "Ask the owner" and "Keep the fee". After sending the row reads "Waiver asked, waiting for Linh" with Withdraw (R10, R15). Owner sees Waive.
- Paid and future bills: one fold ("Oct, Nov paid", "Jan to Mar, 3 bills, not yet issued"), opening to a 3 column table.
- Deposit: card "Deposit held $1,500.00, not rent". After a move out it shows the refund step (see MoveOutSettle).
- Payments: real list. A part payment shows "Paid 1,000.00, left 605.40".
- Take payment: real form. Amount defaults to total including the late fee (1,605.40).
- VAT invoice: the real block, titled "VAT invoice", one line "For the December bill. Issued after the bill is paid." The monthly bill itself is never called an invoice.

4. Controls. Method Choice, default last used. Amount default = open total including the late fee, or the rest after a part payment.

5. Interactions. Footer: "More actions" icon (Add extra, Refund), primary "Take payment $1,632.90" (real label plus the amount, marked as a change). Disabled with a reason when nothing is due. Tom and Grace: "Nothing due until Dec 15".

6. State boards.
- the three files above
- `-empty.html` ("No bill yet. The first bill comes Dec 1."), `-loading.html`, `-error.html`
- `-744.html`, `-390.html`, `-rtl.html`, `-long-text.html`
- `long-stay-money-itemized-vnd.html` (format proof, see cross spec)
- `-waiver-waiting.html`
- `-no-access.html` (housekeeping, Revenue: Money is hidden)

7. Edge cases. 12 bills: open and next show, rest fold. A missing reading shows "Reading missing" with "Ask housekeeping to read". Two open bills: oldest first.

8. Data. From facts: 1,632.90 = 1,500 + 15 + 30 + 25 + 20 + 32.10 + 10.80. Hugo 1,580.40 + 25.00 = 1,605.40.

9. Change versus today. Today one flat table titled "Folio" with Total, Paid, Balance. For long stays the section is "Monthly bills". Real footer is "Take payment". Old boards had the tabs Stay, Money, Messages, History and the footer "Record payment", both wrong.

10. Rejected alternatives. A 365 row folio. A month calendar.

11. Backend needed. Long-stay endpoint (bills, status, balance), payment pointed at a bill, late fee line, waiver request item for the owner, deposit balance. None exist.
