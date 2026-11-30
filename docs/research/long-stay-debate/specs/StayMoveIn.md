# Stay panel, Move in (front desk)

Board: `front-desk/long-stay-move-in.html`. Journey F16. Today on the board: Wednesday 25 November.

1. Who and when. Lan or Mai at the desk (desktop or iPad) when a long-stay guest arrives. One decision: can Priya Nair move in now.

2. First screenful. The real stay panel, Booking tab, 544px at 1280 and 744 (measured), full width at 390. Header: name, badge "Confirmed", code, "Long stay" tag, "Balance due $300.00" (real folio) and "Deposit due $1,500.00". Bold step line (proposed change, reason: money before facts): "Next step: take $300.00 rent and $1,500.00 deposit."

3. Sections.
- Stay: real facts list plus Plan "Itemized bills", Monthly rent 1,500.00, Notice 30 days, each with a quiet source ("set in Prices, Plans", R4).
- Meter readings (Itemized only; All-in plans have none, R7): Electricity 1,042.0 kWh, Water 63.5 m3, "Housekeeping reads meters. Set in Setup, Long stay rules." Missing: warning plus quiet button "Ask housekeeping to read", which makes a task on Rooms (R9). Move in is not blocked.
- Take now: First bill Nov 25 to Nov 30 (6 of 30 days) 300.00. Deposit 1,500.00, "held, not rent". Tax: none, "Rule: Setup, Tax by nights (unverified)" (R3). Total 1,800.00. Then the real method Choice.
- Guest: real email and phone.

4. Controls. Method Choice: Cash, Card terminal, Bank transfer, Other; default last used. No "Pay later" (a deposit comes first). Room select only if no room is assigned (real). Checkbox "Written agreement on file" with a short date field, per stay (R27). It shows only when a tax rule for that place needs an agreement (Setup, Tax by nights), is unticked by default, and does not block move in. Board `-agreement.html`.

5. Interactions. Footer: "More actions" icon (Cancel booking), primary "Take $1,800.00 and move in", or "Assign 102, take $1,800.00 and move in" (real chain strings). With Bank transfer the desk uses the real "Expect a transfer"; the primary is disabled with "Move in when the transfer arrives". Cancel opens the real Dialog: "Marta Silva cancels 5 days before. Keep $1,400.00, the first month of rent. Refund $560.00 (deposit 500.00, cleaning fee 60.00)." Buttons "Cancel the stay" and "Keep the stay". Free until 7 days before move in.

6. State boards.
- `long-stay-move-in.html`
- `-reading-missing.html`, `-no-room.html`, `-transfer-pending.html`, `-error.html`
- `long-stay-cancel-dialog.html`
- `-744.html`, `-390.html`, `-rtl.html`, `-long-text.html` (German, footer wraps to 2 lines), `-no-access.html`

7. Edge cases. Arrival after today: footer "Move in opens Nov 30" (real). Names of 60 characters wrap. Deposit already received: row shows who recorded it and the total drops.

8. Data. 1,500.00 / 30 x 6 = 300.00 (facts). Deposit from the plan. Readings from housekeeping tasks.

9. Change versus today. Today: Check in chain, one payment, no deposit. Old board had tabs Stay, Move in, Messages, History and a 480px panel; real tabs are Booking, Money, Documents, Notes and the panel is 544px. Badges keep the real words Checked in and Checked out (no new status kind, DS 5). Only the buttons say Move in and Move out; the cross spec lists the screens a full rename would touch.

10. Rejected alternatives. A Move in tab (fifth tab, splits the footer chain). A wizard dialog (forms stay out of dialogs).

11. Backend needed. Take-payment-and-check-in with `deposit`; payment `purpose`; deposit step in stay-state; reading task; cancel preview that keeps the first month and returns the deposit. None exist: the app has no long-stay code.
