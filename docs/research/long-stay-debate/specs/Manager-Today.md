# Manager > Today: long-stay rows

1. Who and decision. Manager (Daniel), desktop at shift start. Decision: ask the owner to waive a late fee, approve a deposit refund, or send a missing reading to housekeeping. The owner sees the waiver request on her own Today.

2. First screenful. The real order stays: Refunds waiting, Decisions, Stuck today, Suggested for you (3), Arriving and leaving, Rooms and people on shift. Long-stay rows go into these and add no section, and they sit after "Suggested for you" only where it applies (Arriving and leaving).

3. Rows (board date Wed 25 November, facts).
- Stuck today: "Hugo Tran, Room 210. November bill 1,605.40, 24 days late. Late fee 25.00 posted." Buttons "Open bill" (primary), "Ask the owner". The waiver is owner only by default (R2), so the manager sees why: "Only the owner can waive late fees." If the owner lets the manager waive, the button reads "Waive late fee". Also "Room 210, water reading was due 24 Nov." Button "Send to Tuan Le", or "Record reading" if the manager may (R7, default all three).
- Arriving and leaving: Priya Nair (102) "Move in", with a "Long stay" badge.
- Refunds waiting and Marco Lindt are NOT on this board. Marco moves out Fri 27 Nov and his refund waits for the room check (R8). They are on the Friday board.
- Decisions stays what the manager decides: a deposit refund above the desk limit.
- Left out: money totals (Money > Statements) and plan terms.
Words: "Late fee", "Move in", "Move out", "Meter reading".

4. Controls. Open bill, Ask the owner or Waive late fee (secondary), Send to housekeeper, Approve and Reject (as today).

5. Interactions. "Ask the owner" opens a Dialog: "Ask the owner to waive the 25.00 late fee for Hugo Tran?" [Send request] [Cancel]. The owner's Decisions row reads "Waive request: Hugo Tran 25.00, asked by Daniel" with [Waive 25.00] [Keep the fee] (R15). "Waive" opens a Dialog naming the effect, "Waive the 25.00 late fee for Hugo Tran?" [Waive 25.00] [Keep the fee], then a toast with Undo (5 seconds). A deposit refund approve says "Refund 1,417.20 to Marco Lindt by bank transfer" and the toast says it cannot be undone. Popover does not exist in web/src/lib/ui (R17).

6. STATE BOARDS (manager/ unless noted).
- long-stay-today.html (Wed 25 Nov, redo)
- long-stay-today-friday.html (label "Friday 27 November": Marco refund waiting, move out)
- long-stay-today-ask-dialog.html, long-stay-today-owner-can-waive.html
- owner/long-stay-today-waive-ask.html (owner side: the request in Decisions)
- long-stay-today-empty.html, -error.html (request failed, row stays)
- long-stay-today-noaccess.html (front desk: row shows "Ask the owner", no refund Approve)
- long-stay-today-tablet.html, -phone.html, -long.html (German), -rtl.html

7. Edge cases. 1 late bill, 40 late bills: show 5, then "35 more late bills" opens Money > Statements filtered to Late. Long names truncate, room stays. Rows update without moving under the cursor.

8. Data. Late days from due date (first day of the period plus 5 days grace). Late fee from the bill. Refund 1,417.20 is 1,500.00 minus 82.80.

9. Change versus today. The real Today has no bill rows and the seed has no long stay. We add rows to Stuck today and Arriving and leaving only.

10. Rejected. (a) A "Long stays" section: a fourth place to look. (b) A disabled Waive button with a tooltip: hover is never the only way.

11. Backend needed. A waiver request record and endpoint with an owner Decisions row (the real asks API covers hotel rules only). Today rows for late bills and missing readings.
