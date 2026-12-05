# Section 9 round 2 progress

Pass 1, partly done. Looked at with Neo: sign-in, unknown URL, /dev/components, invite with a bad token, Today shell as owner at 320, 390, 744, 1280 in en, and rail labels in vi, es, pt, zh-Hans.
Fixed: More sheet shows nav groups first, account rows once after them.
Open: signed-out visitors who never had a session see the "signed out after a long time" note on any URL. Not looked at yet: admin screens, install, ar RTL, other roles, tooltips, element log.

## Round 2 update
Pass 1 done for shell (6 roles), admin (4 screens at 390), sign-in, invite bad token, unknown URL. Pass 2 and pass 3 not run: Neo was slow while Playwright ran. Not looked at: install, sign-up, reset good token, code step, organization picker, tooltips beyond the avatar and bell menus.

Round 2, later: pass 1 now also covers sign-up, reset, install, invite good token, admin at 744 and 1440, Today refund card, owner removal confirm. Pass 2 and 3 notes at the end of this file.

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
## Round 2 final
Pass 1 done for the listed screens. Pass 2 (fresh looks) was done only for the shell after the fixes: header, bar, More sheet at 320 and 390, Today bottom edge, schedule header; nothing new found beyond the items below. Pass 3 not run.
Fixed late: end of every phone page clears the bottom bar by 24 px plus safe area (layout padding, spec at 320 and 390 on 6 pages); PageHeader actions fill the row on a phone; owner removal asks first.
Left for other sections: Today "Leaves Wed Jan 27" wraps mid date next to Take payment (section 1); Staff row actions stack beside the name (section 7); schedule arrows still sit with the buttons, not the title (section 6); number format in inputs not checked on admin, auth, install (no money or quantity inputs there).
# Round 2 (w8-s4, section 4 Money)
- Pass 1 done on payments, statements, end-of-day, invoices, payouts, profit, reports as owner at 320 390 744 1280; desk, manager, revenue, housekeeping, kitchen no-access or action views; vi at 320 and 390; rtl (dir flipped by script) at 390 and 744.
- Pass 2 done: fresh screenshots after the fixes at all four widths; no horizontal overflow; no control under 44 px at 320 or 390 except the keyboard-only chart dots.
- Pass 3 not needed beyond the checks above; second pass found the tab link width and the tablet orphan tiles, third look found nothing more worth fixing.
- Neo pass: looked in BrowserOS Neo only. Refund Approve/Reject/Withdraw, invoice issue/void/fix, payouts import, CSV exports, Reports Day/Year/Compare, panels instead of dialogs, grouped amount fields, folded long lists, four-tab strip under 360 px.
- Not done in Neo: statements waive-fee and meters (need the daily job), session-expiry and offline states, vi/es/zh and forced rtl re-look, manager role, widths 744 and 1024 on every screen.
# Progress, branch w8-s6 (section 6, round 2: house and people)
- Pass 3 (round 2 pass 1) done for issues, lost-and-found, shift, team, team/schedule, team/time-off, reviews, risk at 320/390/744/1280 as owner and mai, vi and RTL at 390 and 1280 as owner; panels at 390 in the `panels` folder. Data was seeded through the API; reviews and risk used mocked lists (see critique.md in each folder, "Round 2").
- Pass 4 (second look over the fixed screens): panels and screens re-shot after the fixes, nothing new worth fixing except what is listed as SKIP in the critiques.
- Fixed: alert rows carry guest and room; phone rows in every DataTable with a button give the name a full line; room search in Report a problem; leave decline needs a reason (migration 0975) and the person sees it; leave panel no longer contradicts itself on a day with no shift; staff phone week was always "not published" (nothing set duty.PublishedWeek), now shows the published shifts and is called Next 7 days; Someone else panel; Log an item panel; risk stay panel spacing; schedule days and spans follow the staff language; tab bar fits at 320; 44 px leave chips on a tablet; Money at stake column only where there is money.
- Not done: 7 day tabs on /team/schedule are 37 px wide at 320 (seven in 288 px), alert sentence is English only on the server, Clean next panel (no rooms at risk in demo data), Booking.com import with a real file, auto-closed shift state, risk cancel dialog.
