# Risk (/risk, "Review queue"). Roles: owner, manager. No access: front desk, housekeeping and others.
Looked with Playwright PNGs here (list, data, noaccess at 390/744/1280). The demo has no risky bookings, so "data" is the real page with the four API answers replaced by sample rows (2 queue items, 12 likely cancellations, 1 hint, 1 waiting guest). The stay panel and the Cancel stay dialog were not opened live (they need a real booking in the queue); they have unit tests.
Owned by branch w7-staff and not touched: the 390 px sideways scroll (447 px wide, long rows) and the refund list in the cancel dialog.

## Overall / first impression
Queue first, then lists: right order for the manager's job. Dates in the lists were ISO ("2026-12-09") while every other screen says "Dec 9", and the 12 likely-cancellation rows all read "Imported guest" so only the code told them apart.

## Findings (FIX/SKIP)
1. ISO dates in likely cancellations, overbooking hints and the waiting list. FIX: shared formatDay. Test.
2. 390 px sideways scroll. w7-staff.
3. The check button repeats the guest name in its label ("Check Nguyen Thi Hong ... Khoa's booking"), long at 744. SKIP: the label names the guest on purpose (unit tests rely on it, and screen readers need which booking).
4. 12 rows are one flat list with no grouping. SKIP: sorted by arrival, shown with date; grouping by day is taste.
5. Risk level is only words in the row. SKIP: a badge needs a row redesign; the words are the same size as the rest.
6. Brief expects approve or cancel from the queue; the stay panel holds the buttons. KEEP.

## Element log
Title and note | ok. Queue cards: heading with code and guest, score line, check button | ok. Empty queue (Nothing to review, Go to Today) | seen. Likely cancellations count in heading, note, rows that open the stay panel | dates fixed. Empty state | seen. Overbooking hints (count, note, lines) | dates fixed. Waiting list | dates fixed. Stay panel, Ask / Approve / Cancel stay / refund dialog | not opened live. Load error state for upcoming | in code, not seen.

## After
744 and 1280 re-run: no overflow; lists read with short dates.

## Round 2 (w8-s6), mocked 2 risky bookings, 1 likely cancellation, 1 hint, 1 waiting
First impression: four stacked cards, clear.
FIXED: the Likely cancellations line was centred bold like a call to action; it now reads from the left. The stay panel's headings Why / Evidence / What each choice does had a large blank gap under them; they now use the shared PanelSection.
ELEMENT LOG (round 2)
Review queue cards + Check <guest>'s booking | open panel | long name wraps inside the button | - | -
Stay panel: Why, Evidence, What each choice does, Keep, Ask to confirm, Cancel stay | decide | FIX spacing | -
Ask panel: message, Also send by email, notes, Back, Send | ask | ok | - | -
Cancel dialog | confirm cancel with refunds | not opened this round | SKIP | -
Likely cancellations, Overbooking hints, Waiting list | information | FIX left alignment | -
