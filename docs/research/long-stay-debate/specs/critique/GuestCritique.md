# Guest critique: index

Written by the critic, 2026-11-30. One file per spec, plus the cross file.

- Book-Search.md
- Book-Price.md
- Book-PayNow.md
- Manage-Bills.md
- Manage-PayBill.md
- Manage-Notice.md
- _cross-guest.md (ends with "What the designer got right")

Checked in the throwaway copy at 127.0.0.1:5401 (never 5300 or 8200), with Playwright on msedge, and in web/src/routes/book and api/internal. Competitor URLs are cited from `long-stay-market-3.md`; I did not re-open them.

## Verified facts about the real app

| Claim | Result |
| --- | --- |
| 60 night cap | True. 10 Jan to 11 Mar 2027 (60 nights) returns quotes (200). 61 nights returns 400 and the page says "Sold out for these dates?". |
| Cap lives in 5 places | False, it is in 7 or more: booking.go:140, calendar.go:222, reschedule.go:40, handlers.go:82, guestbooking/inbox.go:59 (guest change dates), guestcare.go:407 (waitlist), promo/board.go:140. |
| Manage has no language menu | True (no language control in manage/+page.svelte). Book has 10 languages in the header select. |
| Manage shows "Room" | It shows the room TYPE name ("Deluxe"), not a room number (manage.go:237). A room number is new data. |
| Link life | 1 hour (manage.go:29). |
| Seed hotel | Currency VND, payments `bank_transfer` and `hotel` only, no card. Cancel rule `first_night`. |
| Steps | 3 steps, no bottom bar on phone (spec 05 says 4 and a bar). |
