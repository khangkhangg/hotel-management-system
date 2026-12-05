# My shift (/shift). Roles: all six (own shift only). Kitchen and revenue see it from More / the shift chip.
Looked with Neo (390, housekeeping in Vietnamese) and Playwright PNGs here (kitchen: today, clocked-in, clockout-dialog, clocked-out, week, leave-panel at 390/744/1280; manager, revenue today). Language problem is owned by branch w7-staff and was not touched.

## Overall / first impression
Calm single card. At 390 the Clock in / Clock out button is what the eye hits first, correct. The status line sat directly on the button with no gap, so the card looked cramped.

## Findings (FIX/SKIP)
1. Header chip stayed "Not clocked in" until reload after Clock in/out/Undo (audit bug 2). FIX: the page and StartShift send a duty:changed event, the chip reloads. Test added in ShiftChip.test.ts. Seen live: "On shift since 22:36" right after clock in, "Not clocked in" after clock out.
2. Card content had no spacing (title, status, button touching). FIX: card stacks with the related gap.
3. Leave panel repeated "Date" twice (section title plus field label), no space between date, Whole/Half and Reason. FIX: one stack, no section title.
4. Whole/Half day control has no label. SKIP: the two words say what they do; the segmented control is shared.
5. Clock out dialog names the cost ("8 h early") and offers Keep working: KEEP.
6. 36 px week tabs at 1280: desktop segmented control, allowed. SKIP.
7. Page text mixed language (English chrome, Vietnamese page, "Dec 5"): w7-staff. SKIP.

## Element log
Title | ok. Segmented Today / This week | ok. Card heading Today, date | ok. No shift text | ok. Clock in button (large, primary) | ok. Status badge Clocked in / On break | ok. Shift ends text | ok. Undo line with 2 min | ok. Note field | ok (optional). Start break, End break | ok. Clock out + dialog | ok. Auto-closed line and Wrong button | not seen live (needs an auto-closed shift). Offline banner | not seen live. Open my rooms (housekeeping) | ok. Week card (published list, nothing published text) | seen nothing-published only. Ask for leave button, panel, Send request | fixed spacing; no error state seen for a bad day (bad_request message exists). Leave list with state badges | not seen with data.

## After
Chip, spacing and leave panel re-read at 390. Pass 2: week with a published schedule, RTL, 320.

## Round 2 (w8-s6)
First impression: one card, one clear green Clock out. Good for a phone.
Real bug found: the "This week" tab said "Your manager has not published a week yet" even after a manager published. duty.PublishedWeek was declared but nothing ever set it. FIXED: the schedule package now sets it and reads the published copy (test added). The tab is now called "Next 7 days" because it starts today; the Schedule screen runs Monday to Sunday.
Declined leave now shows the reason the manager gave under the request.
ELEMENT LOG (round 2)
Title My shift | page | ok | - | -
Tabs Today / Next 7 days | switch view | renamed; 5 languages | FIX | -
Clocked in chip, Shift ends | state | ok | - | -
Add a note | optional note | ok | - | -
Start break, Clock out | actions | ok 44 px | - | -
Next 7 days card: heading with dates, day rows, Ask for leave | week | now shows real shifts | FIX | phone.go
Your requests list | leave state | declined rows show Reason: ... | FIX | -
Ask for leave panel | date, whole/half day, reason | ok | - | -
Auto-closed shift note, confirm early dialog | not seen live | SKIP (needs state) | -
