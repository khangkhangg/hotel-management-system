# Manage-Notice: give notice to move out

Journey G7 step 3. Rules: R14, R22.

## Real app today
"Cancel booking" shows while the booking is cancellable. Its Dialog states the fee or refund in one sentence, with "Yes, cancel my booking" and "Keep my booking". "Change dates" opens a side panel. No notice, last night or rent owed. Its text is a night rule; 90 nights needs "the first month".

## Who, decision
Ana, any time. Which date do I leave, and what do I pay?

## First screenful
Not a screen. "Give notice" is a quiet button in the stay row of Manage-Bills. It opens a 480 px side panel (full screen on a phone).

## Sections
1. "Give notice to move out".
2. Field "Move out date" (date, default 26 Dec). The server computes the first allowed date in the hotel's day, 30 days from notice (Ana on 25 Nov: last night 25 Dec). Earlier dates are disabled, reason "30 days notice".
3. Effect, updating with the date: "Your last night is 25 Dec 2026. You owe rent until 25 Dec. You will pay at most 1,632.90 for December. The hotel will confirm it if it is less. Your deposit of 1,500.00 comes back within 7 days after move out, once the room is checked." The part-period price is a hotel setting (R18); no number is invented.
4. Button "Send notice" is secondary, and opens a Dialog (R22, DS 6.10): "End the stay on 26 Dec? You cannot change the date without calling the hotel." Buttons "Send notice" and "Keep my stay". No Undo (freed nights can be sold again).
5. After sending: the stay row reads "Notice given, last night 25 Dec".
6. Before move in, the old Cancel Dialog stays, now with what comes back: Marta "We keep 1,400.00 and return 560.00 to the account you paid from." Daniel: keeps 1,500.00, returns 1,540.00. Open question: whether the cleaning fee returns.
7. Near the end: Ana asks on 20 Mar. The panel opens and says "Your stay ends on 31 Mar. A move out before then needs 30 days notice, so you owe rent to 31 Mar."
8. Booked on another site: "Change this on the site you booked with". No panel.

## Controls
Move out date (date). Send notice (secondary, opens Dialog). Keep my stay (quiet).

## Interactions
The effect line is a status message for screen readers. Esc closes. Unsaved date asks first.

## STATE BOARDS
- ls-notice-panel-{390,1280,744}.html
- ls-notice-dialog.html, ls-notice-sent.html
- ls-notice-late-date.html, ls-notice-too-early.html, ls-notice-near-end.html, ls-notice-ota.html
- ls-notice-cancel-before-move-in.html (Marta refund 560.00)
- ls-notice-error.html ("Not sent, your date is kept"), -offline.html
- ls-notice-{german,russian}-390.html, ls-notice-rtl-390.html

## Edge cases
Deposit partly kept: effect says "minus unpaid bills and damage".

## Data
Notice days (Setup, Long stay rules, pack default shown, R14), deposit return days, rent and part-period setting; unpaid bills from the list.

## Change versus today
New. Serviced residences require notice (Airbnb 30 days, article 245; Far East terms, market-3), and guests need the worst cost first.

## Rejected
1. Reusing "Cancel booking": it implies a refund. 2. Undo: freed nights can double-book.

## Backend needed (proposed)
`POST /api/manage/{token}/notice` returning the upper bound; a "first month" cancellation rule; the cancel fee reads it and returns deposit and cleaning fee per setting.
