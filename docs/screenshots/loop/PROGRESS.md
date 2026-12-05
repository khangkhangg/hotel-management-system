# Loop progress (w7-s1)
- today: done (see today/critique.md). Second pass pending.
- inbox/messages/services: done (neo + playwright)
- calendar: done
- bookings: done
- bookings/new: done
- stay/[code]: done (room code state; token state not reachable)
- kiosk, welcome: done. Remaining: suites, second pass

## Second pass (partial)
Not done in full. Left for the next round: Today manager "Decisions: Nothing needs attention" under a refund; Inbox snooze menu repeats its reason; Revenue "Why" popover and calendar hover cards not opened with a pointer; Calendar filters panel on phone; room picker lists occupied rooms; Playwright journeys-front-desk spec did not run (web server start timed out on my ports, only the "Open balances" text changed there); stay page with a real booking token; kiosk PIN flow.
Suites: vitest 223 files / 1285 tests pass (3 unhandled rejections in guest/booking.test.ts predate this work); svelte-check 0 errors; Go `internal/booking` passes; Playwright screens specs today, today-roles, today-manager, inbox, messages, calendar, welcome, booking, calendar-tablet, calendar-wave2, today-calendar-pass5, inbox-offline pass after two spec edits.
