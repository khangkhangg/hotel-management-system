# Stay panel, Move out and deposit return

Boards: `front-desk/long-stay-move-out.html`, `-deposit-return.html`, `-waiting.html`. Journey F21. The move-out board is labelled "Friday 27 November" (R16).

1. Who and when. Lan or Mai on move-out day (Marco Lindt, Fri Nov 27), then again after the room check. One decision on the day: settle the final bill. The deposit refund is a separate later step (R8).

2. First screenful. Real stay panel on a checked-in stay. Footer primary "Apply $82.80 and move out" opens a nested side panel "Move out, Marco Lindt" (544px). First line is the effect: "Final bill 82.80, paid from the deposit. The refund of 1,417.20 comes after the room check."

3. Sections.
- Final readings: Electricity 5,232.0 to 5,420.0, 188 kWh at 0.15 = 28.20. Water 77.2 to 85.2, 8 m3 at 1.20 = 9.60. Read-only for the desk. Missing: "Ask housekeeping to read" and the footer says "Waiting for readings". Manager and owner get "Move out without the reading" (R9).
- Damage charge: "Broken lamp, 45.00, photo", read-only for the desk. Housekeeping adds damage from the room check on a phone, the manager can edit.
- Final bill: 82.80 = 28.20 + 9.60 + 45.00. One line: "Rent paid to Nov 30. No refund of unused nights."
- Deposit: held 1,500.00, apply 82.80, left 1,417.20.

4. Controls. None to type. Move out confirm is a real Dialog naming the effect: "Move out Marco Lindt. Apply $82.80 from the deposit to the final bill." Buttons "Move out" and "Keep the stay".

5. Interactions. After move out the stay is "Checked out". Its Money tab Deposit card shows "Refund after the room check, within 7 days". When housekeeping marks the room checked, the card button "Refund $1,417.20" turns on. If damage turns up first, it is applied before the refund. The refund opens a real Dialog: reason prefilled "Deposit return", field "Bank details from the guest", amount 1,417.20. Over the desk limit the buttons are "Ask the manager" and "Go back". The request then shows "Waiting for the manager" with Withdraw, like the real Refunds waiting list.

6. State boards.
- `long-stay-move-out.html`, `-dialog.html`
- `-deposit-return.html` (room checked, refund Dialog)
- `-waiting.html` (waiting for the manager)
- `-no-damage.html`, `-reading-missing.html`, `-unpaid-bills.html`, `-damage-after-check.html`
- `-error.html`, `-no-access.html`, `-744.html`, `-390.html`, `-rtl.html`, `-long-text.html`

7. Edge cases. Final bill above the deposit: "Still owed 120.00", Take payment appears. Deposit 0: card hidden. Notice not given: "Notice ended Dec 25, rent owed to Dec 25".

8. Data. Facts: 82.80, 1,417.20. The desk limit is the existing refund limit setting; its value is not in facts, so boards say "above the front desk limit".

9. Change versus today. Today: Check out button, late check-out Dialog, free-form Refund block. The real "Late fee" is a late check-out fee, so for long stays the bill fee is "Late fee" and the real label should become "Late check-out fee" (a change, owner to rule). Old board refunded on the day and put an add-damage form with photo on the desk.

10. Rejected alternatives. One-click refund (DS 6.9). A separate refund screen.

11. Backend needed. Deposit ledger (hold, apply, refund), room-check event that unlocks the refund, damage by housekeeping, final bill. None exist.
