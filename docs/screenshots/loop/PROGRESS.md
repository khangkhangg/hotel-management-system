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

# Round 2, branch w8-s2 (section 2: guests, groups, group, rooms, reconfirm)
Pass 1 of round 2 only (short). Screenshots are docs/screenshots/loop/<screen>/r2-*.png.
Fixed: rooms manager row (one line, rest behind More, menu opens below), Segmented no longer stretches on wide screens, SearchBox skips autofocus on touch, guests table labelled on a phone, tab name "Next 30 days", inspection panel "Fixed it myself" indented under its point, room-type row buttons aligned on a phone.
Not done: groups panels, reconfirm, ar/vi/de, 320 and 744 of every state, sick panel, Add room found-in-search, Today's plan empty card (w7-staff), file input styling.
Round 2 continued (w8-s2): pass 1 for rooms, guests, groups, group, reconfirm in Neo; second pass partial (guests, rooms at 390 re-looked after fixes). Third pass not done.
Round 2 part 2 (w8-s2): Neo looks for housekeeping 744, kitchen no-access, guest note 1000 chars, rooming CSV, release dialog 320, reconfirm ar, forced rtl at 1440. Element logs written. Second pass over rooms and groups after the fixes was partial; third pass not done.
# Progress, branch w8-s7 (section 7, setup)
Pass 3 done (round 3 of the owner's loop). All 21 setup screens: owner at 320, 390, 744, 1280 measured in Neo; manager on all 21 (11 are no-access or read-only pages, seen); Vietnamese at 320; dir=rtl forced at 390 on all 21 (no overflow; a thumb that looked off was a transition caused by switching dir after load). By-eye element logs and a group critique (design:design-critique framework) are in docs/screenshots/loop/setup-*/critique.md and setup-group-critique.md.
Fixed in round 3: calendar link replace asks first, invoicing manual card title, self check-in empty state, long-stay pack default only when changed, site-content language rows and room size.
Not done: branding logo and site photo upload (Neo cannot open the file chooser; site.spec.ts covers them), a real calendar feed import (server refuses local addresses), invoicing provider test (no keys), contrast ratios by number, services list with data.
## Section 8, guest pages (w8-s8)
Pass 1 (Playwright shots) and pass 2 (Neo, partial) done. Pass 3 not done. See docs/screenshots/loop/guest/critique.md for the log and for what was not covered.
# Progress, branch w8-s5 (round 2, section 5, kitchen and extras)
- Pass 1 done for meals, meals/dishes, meals/buy, meals/orders, extras at 390, 744, 1280, 320, vi, RTL. Fixed: Buy tab cut off, 25 px row buttons, extras duplicate tiles and raw channel key, wrapped numbers, empty boxes, "None of these". Pass 2: re-shot all five at four widths, nothing new.
- Neo pass (the owner wants Neo only): all five screens swept in Neo at 320, 390, 744, 1280 for every role with access, plus vi, RTL, long text, offline, Serve anyway, Part served, Close meal, History, Print. Fixes: money boxes group thousands, Extras tab one line, Close meal help. Pass 2 and 3: sweeps repeated after the edits, clean.
