# Time off (/team/time-off). Roles: owner, manager. No access: front desk, housekeeping, kitchen, revenue (page names the owner as who to ask).
Looked with Playwright PNGs here (list for manager and owner at 390/744/1280, no-access for front desk and housekeeping at 390). Demo: one leave request. No swap requests existed, so the swaps list and its Accept/Decline buttons were not seen.

## Overall / first impression
Simple and quiet: one heading, one line saying 1 waiting, one list. The request is opened by the person's name, which at 744 and 1280 looked like plain bold text with a 20 px high target.

## Findings (FIX/SKIP)
1. The name that opens a request was 20 px high at 744 (audit bug "44 px targets"). FIX: DataTable's row-opening name is 44 px below 1024, 36 px at desktop (shared, all tables benefit). Measured 0 small controls at 744.
2. Same-title mismatch: Schedule and Time off say "You cannot open Team" while /team says owner, manager and front desk (audit). Checked: the no-access text for front desk on /team/time-off reads "Team is open to the owner and manager", correct per page. KEEP.
3. Effect block on a day with no shift contradicts itself ("No shifts are planned, so nothing changes" and "Approving removes the shift") (audit bug 7). NOT reproduced here (only a day with a shift was available); open in pass 2 with a leave on a day with no shift.
4. Decline has no reason (see schedule critique, finding 5). Not fixed.
5. The row does not show the request note or the date it was asked. SKIP: the panel shows both; a second line per row would repeat it.

## Element log
Tabs | ok. Title and count line | ok. Leave requests card, table Person, Days, State | ok. Person name as button | fixed. State badge Leave asked | ok. Phone card rows (name, badge, date) | ok. Swap requests section | not seen. Empty state (no requests) | not seen. Request panel | same as schedule leave panel, read there. Toasts | not read live.

## After
744 and 1280 re-measured: name target 44 px at 744.

## Round 2 (w8-s6)
First impression: a plain list; the whole row opens a panel. Fine.
Weaknesses: (1) declining had no reason, so the person asking never learns why. FIXED: Decline asks for a reason (up to 300 characters), the API refuses without one, the person sees it on /shift. Migration 0975. (2) A day with no shift said "Approving removes the shift. The day then shows as short." under "No shifts are planned on these days". FIXED: it now says approving records the days off and no shift changes.
ELEMENT LOG (round 2)
Leave requests table (name, days, state) | list | ok | - | -
Row click panel: Effect, Request, Why <cover>, reason field, Decline, Approve | decide | reason field last; error text in red under the field | FIX | LeavePanel test
Swaps table: Decline, Approve, "Waits on <name>" | decide | seen at 390 | - | -
Empty state | no requests | nested card in card (design pattern) | SKIP | -
