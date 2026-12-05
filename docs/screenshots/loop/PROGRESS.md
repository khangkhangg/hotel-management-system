# Loop progress (w7-s9, section 9)

Pass 1.
- Done: demo sign-in throttle (API, committed). Shell header and bottom nav (phone) with tests.
- Next: web message for a refused demo sign-in with wait time, then sign-in, sign-up, reset, invite, admin pages, install, dev/components, 404 and error pages.

## w7-s3 (Prices), pass 1 of at least 2
Done: override save, revenue box, tab groups, promo percent message, lead-time grammar, past night, limits floor/ceiling, yield duplicate note. Second pass NOT done: element logs for plans, long-stay, sources, yield rule panel, suggestions list are thin; RTL/long-language not run.

## w7-s3 (Prices), round 2
Done: lead rulings 1 to 5, 7, 8 (6 listed as owner question); plans, long-stay, yield panel, sources, suggestions list read in Neo; vi at 320 and RTL at 390 measured on all 9 screens (no overflow); RTL segmented thumb fixed; Playwright prices-grid, rates, suggestions, yield, pricing, promo, sales-channels, sources, navigation pass.
Second full pass: one fresh pass done on rates, plans, long-stay, yield panel, sources, suggestions, promo panel; a final pass finding nothing was NOT reached (see report).
# Progress
- meals-today: done (commit above). Pass 1.
- meals-dishes: done
- meals-buy: done
- meals-orders: server fix written, go test running
- extras: fixes written; need full unit runs and commit
- Pass 1 complete for all 5 screens (meals-today, meals-dishes, meals-buy, meals-orders, extras).
- Pass 2 (partial): Room offers and Seller packages tabs seen at 390 (empty states, no overflow, 0 small controls). Not done: RTL, vi/long language, 320, Close meal and Meal times panels with data, History, Print, row menus.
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
# Progress (w7-s4)

- Payments: pass 1 done, committed.
- Statements: pass 1 done, committed.
- End of day: pass 1 done, committed.
- Invoices (+ print page, issue panel): pass 1 done, committed.
- Payouts: pass 1 done, committed.
- Reports: pass 1 done, committed. Bug 2 (month ADR) not reproduced locally.
- profit (pass 1): tiles one column, 'Needs staff hours', edit-costs panel no sideways scroll at 390. Second pass pending.
Pass 2 (partial). Fixed: demo throttle, phone header, bottom nav, demo starting status, refused wait message, code step redirect, admin phone header and labelled cards, error page home, offline dot at 320.
Open: owner More sheet order (recommend groups first, needs a test change), /dev/components and invite read as text only.
# Progress, branch w7-s6 (section 6, house and people)
Pass 1 done for: issues, lost-and-found, shift, team, team/schedule, team/time-off, reviews, risk (critique.md in each folder).
Pass 2 (not done, see final report): Stop selling tonight confirm, decline reason for leave, RTL and vi checks, 320 px, empty and error states not seen live.
# Progress, branch w7-s2 (section 2)
- Pass 1 and pass 2 done for guests, guests/groups, group, rooms, reconfirm. Pass 2 found two more 20 px links (fixed). Nothing else worth fixing.

# Progress, branch w8-s6 (section 6, round 2: house and people)
- Pass 3 (round 2 pass 1) done for issues, lost-and-found, shift, team, team/schedule, team/time-off, reviews, risk at 320/390/744/1280 as owner and mai, vi and RTL at 390 and 1280 as owner; panels at 390 in the `panels` folder. Data was seeded through the API; reviews and risk used mocked lists (see critique.md in each folder, "Round 2").
- Pass 4 (second look over the fixed screens): panels and screens re-shot after the fixes, nothing new worth fixing except what is listed as SKIP in the critiques.
- Fixed: alert rows carry guest and room; phone rows in every DataTable with a button give the name a full line; room search in Report a problem; leave decline needs a reason (migration 0975) and the person sees it; leave panel no longer contradicts itself on a day with no shift; staff phone week was always "not published" (nothing set duty.PublishedWeek), now shows the published shifts and is called Next 7 days; Someone else panel; Log an item panel; risk stay panel spacing; schedule days and spans follow the staff language; tab bar fits at 320; 44 px leave chips on a tablet; Money at stake column only where there is money.
- Not done: 7 day tabs on /team/schedule are 37 px wide at 320 (seven in 288 px), alert sentence is English only on the server, Clean next panel (no rooms at risk in demo data), Booking.com import with a real file, auto-closed shift state, risk cancel dialog.
