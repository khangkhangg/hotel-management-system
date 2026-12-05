# Money > End of day (/money/end-of-day), pass 1

Neo at 390 (open, count typed, closed, reopen panel) and 744; front desk closed the day, manager reopened it. Roles that open it: owner, manager, front desk (reopen: owner and manager). Revenue and housekeeping get no access.

## Overall and first impression
Sensible order: figures, who took what, cash count, shift counts. Eye lands on "Taken after refunds", correct. The decision (count the cash, close) sits below the fold on phone, behind four stacked tiles.

## Usability, hierarchy, consistency, words
- Close day needed no confirmation and said nothing about its effect (audit 7). Now says "Closing locks 4 payments dated Dec 5." above the button. The button is still disabled until the count is typed, with the reason beside it.
- After closing, the page named the numbers in a sentence that repeated the Expected tile. The Counted tile now says "Short by 3,000." (or Over, or "The count matches").
- Reopen opens a side panel with one field ("Why reopen?") and an effect line. Good.
- Shift counts is an inline form on the page (Form rule 1). SKIP: small, one row of fields, a blind count by design; moving it to a panel adds a click for the one job a cashier repeats every shift.
- "Shift counts" says why the expected cash is hidden (count the tin first). The audit item is answered by the text already there.

## Element log
| Element | What for | Finding | Decision |
| --- | --- | --- | --- |
| Day field | choose the day | short field, ok | ok |
| 4 method tiles | taken after refunds, cash, card, bank | forced 2 by 2 at 390, large figures overflow | FIXED: one per row below 640 |
| Who took what table | per person | ok, scrolls in its box | ok |
| Note under table | explains Taken vs Expected cash | ok | ok |
| Expected cash tile | what the tin should hold | ok | ok |
| Waiting refund link | go to Payments | 19 px high | FIXED |
| Counted cash | the count | short field | ok |
| Short, over, matches line | live difference | ok | ok |
| Note about the difference | required when off | ok, why shown | ok |
| Effect line | what closing does | missing | FIXED |
| Close day button | closes | disabled with reason | ok |
| Closed badge and text | state | ok; difference missing | FIXED |
| Reopen day button and panel | manager reopens | ok | ok |
| Shift counts form and list | blind count per shift | inline form | SKIP |
| Toasts | closed, reopened | not triggered visibly in Neo | ok |
| Tooltips, popups | none besides the panel | n/a | ok |

## Tests
page.test.ts "closing says what it locks, and a closed day still says how far the count was off" (red, then green).

## After
390 re-read: tiles single column, effect line and short-by visible, closed state shows Short by 3,000. 744: two by two, no overflow, no control under 44 px.

## Round 2 (w8-s4)
First impression: tiles then a form that looked broken: fields 160 px wide, hint wrapped in 160 px ("Closing locks 14 / payments dated Dec 6."), the manager link in default blue.
| Element | What for | Finding | FIX/SKIP | Fixed in |
|---|---|---|---|---|
| Day field | pick the day | ok | ok | |
| Tiles | taken by method | 3 methods + total: 4 in a row at 1280, 2 + 2 at tablet | ok | |
| Who took what | by person | phone had unlabelled "Payments" | FIX labelled | end-of-day page |
| Refund waiting link | go to refunds | default blue link, 48 px gap | FIX ink colour, 44 px | |
| Counted cash form | count | max width 160 px made every hint wrap | FIX 24 rem | |
| Close day button | lock the day | disabled with reason text beside it (ok); short count needs a note (seen) | ok | |
| Closed state | after close | "Day closed", who and when, counted matches (seen at 390) | ok | |
| Reopen panel | manager | Reopen disabled with no reason text until typing | SKIP, label above says Why reopen | |
| Shift counts form | count the tin | same narrow width | FIX | |
| Toast "Day closed." | feedback | ok | ok | |
Not done: shift list with data.

## Neo pass (owner checklist, 2026-12-06)
- Counted cash and Cash in the tin: grouped thousands with the sign, regroup while typing (123,456 then 1,234,567). Shift total parser accepts the commas.
- Reopen day panel: the disabled button now has the reason line next to it.
- Tiles stack one per row on a phone, long but readable; left as is.
