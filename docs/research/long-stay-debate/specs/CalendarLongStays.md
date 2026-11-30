# Calendar with long stays

Board: `front-desk/long-stay-calendar.html`. Journey F20.

1. Who and when. Lan or Mai all day. One decision: which room is free for the next arrival, and which long stay has a late bill.

2. First screenful. The real Calendar: Board and Groups toggle, "New booking", the attention banner, filters, the grid. At 1280 it shows 14 days (real `DAYS = 14`). A long stay is a bar that runs off the right edge.

3. Sections. No new section.
- Bar: real `.bar` with the guest name and status colour. At a cut end (real `cutLeft`, `cutRight`) a small arrow icon and "to Mar 31, 2027" when the bar has room (year shown when the stay crosses a year).
- Hover card (real `HoverCard`): adds "Long stay, month 2 of 6" and "Next bill Dec 1, $1,632.90". The money line shows for Owner, Manager and Front desk only; Revenue has the calendar but not guests' debts.
- Late marker: a Font Awesome triangle icon named "Bill late", a different shape from the real notes dot.
- Attention banner: new kind "Bill late", "Hugo Tran Bill late 24 days. Owes $1,605.40".
Left out: month tick marks (6 per bar, no decision).

4. Controls. None new. Long-stay bars have no drag, no end grips and no Alt or Shift arrow moves (the real page hint offers them for other stays). Changing the room goes through the panel "Change room", which shows the price and meter effect, because a move changes room type, price, meters and deposit. A focused long-stay bar announces "Long stay. Open to change."

5. Interactions. Click or tap opens the real panel. Hover is an extra. At 744 and 390 the real calendar is a day list, so the same facts are a second line: "Long stay, month 2 of 6. Owes $1,632.90", or "Bill late, 24 days", plus the real badge. Touch and keyboard reach the same facts through the panel.

6. State boards.
- `long-stay-calendar.html` (1280)
- `-744.html`, `-390.html` (day list)
- `-hover.html`, `-late-bill.html`, `-keyboard-focus.html`
- `-empty.html`, `-loading.html`, `-error.html`, `-no-access.html`, `-rtl.html`

7. Edge cases. A 365 night bar clipped on both sides shows both arrows. A stay ending today shows its square end. 30 character names truncate and show in full in the panel.

8. Data. Dates from the stay. Ana moved in Oct 1: Oct is month 1, Nov is month 2. Dec 1 starts bill 3 of 6. The real calendar API caps a request at 62 days and a stay at 60 nights, so long bars need those limits lifted.

9. Change versus today. Real bars show only the name, grips and a notes dot. There is no unpaid dot today. The old board put month labels and an arrow inside every bar; the arrow now appears only at cut ends.

10. Rejected alternatives. A separate long-stay calendar. A month ruler on each bar.

11. Backend needed. Lift the 60 night and 62 day limits and the 400 day inventory window. Calendar returns `longStay`, `month`, `monthsTotal`, `lateBill`. A "Bill late" banner kind (unverified: the banner may need a backend change). None exist.

Sources searched, snippets only, not opened: help.mews.com/s/article/Managing-long-stay-services, community.withairbnb.com Monthly Stays guide.
