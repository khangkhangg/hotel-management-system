# Housekeeping > Rooms: long-stay jobs

1. Who and decision. Housekeeping (Tuan) on a phone, often offline. Decision: which room next. He never sees money.

2. First screenful. The real screen opens on "Cleaning today", arrivals first. Long-stay jobs are more rows or cards in the same list. At 1280 the real screen is a table (Room, Room type, Status, Actions) with Details, "Service for room" (Normal, Do not disturb, Refused service) and Report problem. At 390 it shows cards, then "To clean (1)", then 44 rooms flat (card shape at 390 Not verified by screenshot).

3. Content (board date Wed 25 November).
- Cleaning today, grouped by kind with a count, floor order inside: Move in (1): "Read meters, Room 102 (Priya Nair)". Readings (1): "Read water, Room 210, due 24 Nov". Cleans (2): "Stay-over clean, Room 308 (All-in, weekly)" and "Clean on request, Room 101".
- All-in rooms have no meters (R7): 305 and 308 get cleans only.
- "Clean on request, Room 101": Done posts the 15.00 visit to the bill. Tuan never sees the price.
- Reading sheet (full phone screen): "Last reading 52.6 m3 on 24 Oct" for Room 210, field "This reading" (short number, comma accepted in German, "52,6"), photo button, "Used" live in units, Save reading. Move in readings: electricity and water as 2 steps.
- A lower reading: "Lower than 52.6. Send to the manager." [Send to manager] makes a Stuck today row. Manager and owner have "Meter was replaced" with the old final and new first reading.
- Long stays (4): folded group above "Other rooms": 101, 210, 305, 308 with the next job.
- Room with Do not disturb or Refused service: badge, no Start, never overdue.
- Left out: any price, bill, deposit, contact.

4. Controls. Start (as today). Number input 44px, 16px text. Photo button. Save reading primary. Send to manager.

5. Interactions. Offline: the real banner plus "Saved on this phone. Sends when you are online." On sync, a newer reading online shows "Mai recorded 44.2 on 24 Nov. Review your reading." in the room row. Front desk cannot record, so "Ask housekeeping to read" lands here as a Read card (R9).

6. STATE BOARDS (housekeeping/).
- long-stay-rooms.html (default, redo, 390)
- long-stay-rooms-table.html (1280 rows in the same table, test at 375)
- long-stay-rooms-reading.html (sheet)
- long-stay-rooms-lower.html (lower reading, Send to manager)
- long-stay-rooms-empty.html ("No long-stay jobs today")
- long-stay-rooms-noreader.html (owner narrowed readers: cleans only)
- long-stay-rooms-offline.html, -refused.html
- long-stay-rooms-tablet.html, -long.html (German), -rtl.html

7. Edge cases. 1 job and 40 jobs (group by kind, count in each heading). No photo is allowed and noted. 2 meters in one room are 2 steps.

8. Data. Last reading and date from the meter record. Used is new minus last.

9. Change versus today. Today: no meter or stay-over job, a flat 44-room list. We add job rows grouped by kind and one folded group. Default readers are all three (R7).

10. Rejected. (a) A Meters screen: a second place to start the round. (b) Showing the cost: it breaks the no-money rule.

11. Backend needed. A meter_read task kind, stay-over and on-request tasks that post the 15.00 charge on Done, meter and reading endpoints, a reader role check, a send-to-manager flag, and photo upload through the offline queue.
