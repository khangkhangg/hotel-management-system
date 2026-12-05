# Schedule (/team/schedule). Roles: owner, manager (edit, publish, approve leave). Front desk sees Team Now only; housekeeping, kitchen, revenue no access.
Looked with Playwright PNGs here (initial empty, week, day, add-shift, leave-panel, edit-shift, publish, wed-phone at 390/744/1280). Demo: 5 people, 36 shifts, one leave request, 9 gaps.

## Overall / first impression
Dense but organised: gaps first, then the week grid. At 744 the eye went to a wall of 14 red "short" chips that pushed the grid below the fold, and the grid's day headings were unreadable ("061014 18 22" tick labels overprinted).

## Findings (FIX/SKIP)
1. 14 gap chips filled 350 px. FIX: first 4 chips plus "Show all N" / Show less. Test added.
2. Day heading tick labels overlapped in every column. FIX: removed (the bars already show the hours; the Day view keeps its own scale).
3. "Leave asked" badge was wider than its day cell and printed over Thursday's shift. FIX: badge wraps inside the cell.
4. Shift bars 30 px high and Leave asked 24 px (controls under 44 at 744 and 390). FIX: 44 px below 1024, 36 px at desktop.
5. Leave panel: Decline in one click, no reason, staff only see "Declined" (audit bug 8). NOT FIXED: needs a reason column (migration), API change with Go tests, and display on the staff side and time off. Left for pass 2 / lead decision.
6. Add shift time pickers show 12-hour AM/PM while the grid says 07 to 15. SKIP: the browser time input follows the person's browser locale; replacing it needs a 24 h picker component.
7. Week grid clips the Sunday and Hours columns at 744. SKIP: the grid scrolls inside its own box (design system), no page scroll.
8. Week mismatch: My shift shows today plus 6 days (Dec 5 to 11) while Schedule is Mon to Sun (Dec 7 to 13). Not touched: depends on what My shift is meant to show; reported to lead.

## Element log
Tabs Now / Schedule / Time off | ok. Title, draft note with hours | ok. Prev / next week (icon buttons with names) | ok. Add shift | ok. Publish week + dialog listing still-short days, Go back, Publish anyway | ok. To fix chips (open a popover with Fill gap) | fixed list. Week / Day segmented | ok. Legend (Planned, More than needed, Waits on leave, Short) | ok. Week grid: team cover rows with bars and Short / Covered, person rows with shift bars, On call text, Leave asked, Open shifts, Total row, Hours column | fixed overlap. Phone: day strip, cover card with Fill gap, person bars, total | ok. Add shift panel: Person, Role, Day, Start, End, preview bar, Effect before you save, footer note, Cancel, Save shift | ok except finding 6. Edit shift panel (Remove?) | opened, same layout. Leave panel: effect bars, request facts, Cover select, Decline, Approve with X as cover | ok except finding 5. Empty state (no draft yet): Draft from usual hours, Copy last week | seen. Toasts (drafted, copied, shift removed, half done) | not read live.

## After
744 re-read: chips collapsed, headings clean, Leave asked inside its cell, bars 44 px high.

## Round 2 (w8-s6)
First impression at 1280: a real planner, the "To fix (10)" pills are big and red but they are the point of the page.
Weaknesses: at 320 the seven day tabs each said "Short" and the words touched. FIXED: under 360 px only the dot shows and the word is kept for screen readers. Tabs fit at 320.
ELEMENT LOG (round 2)
Tabs | switch | fit at 320 | FIX | -
Week arrows, Add shift, Publish changes (disabled when nothing to publish; the reason is the status line right under) | actions | ok | SKIP | -
Status chip + text | state | ok | - | -
To fix pills + Show all | problems | ok | - | -
Week/Day, legend | view | ok | - | -
Grid, totals | week | ok at 1280; no sideways scroll at 320/390/744 | - | -
Day strip + day card | phone | FIX at 320 | -
Add shift panel | form | ok | - | -
Publish dialog, gap popover | opened in tests of round 1 | SKIP | -
