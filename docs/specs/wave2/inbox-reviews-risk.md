# Wave 2 task 5: Inbox, Messages, Reviews, Risk, Reconfirm

Boards: Inbox 30, Messages 14, Reviews 12, Risk 10, Reconfirm 9 (75 files). The facts file wins on facts.
Status: built (spec passes), partly, or not built. Only the rows marked built were checked in a browser, at 390, 744 and 1280.

| Family | What the boards need | What the app has | Status |
| --- | --- | --- | --- |
| Inbox | A queue of work items ("Answer next", Mine / All, Waiting table, Taken by, Take, Give, Snooze, Close), claim by one person only, "taken by other" lock | A mixed list of chats, reviews, change requests and alerts. The work-item API exists (`/api/team/items`, claim is exclusive, `TestOnlyOneTakerWinsAClaim`) but the page does not use it | Partly built. Done: Mine, All and Not taken views, Taken by, Take, Give back, and a lock on items someone else holds (an owner or manager can take over). Open: Snooze and Close (the work item API has no such action, and how a snoozed item ranks is a product decision), Give to a named person |
| Inbox, offline | "Offline. Last updated 10:58. Take and Send need a connection." and sending is off | Added: the note, and every sending button is off while the phone is offline | Built |
| Inbox, sending, error, empty, loading, no access | Per-state boards | Old page has empty, error and loading, not matched to the boards | Not compared |
| Messages | Tab inside Inbox for owner, manager, front desk. Templates, automatic messages, WhatsApp pending, edit, switch, locked, Brazil | Separate route `/messages`, not compared | Not compared |
| Reviews | Queue, reply panel, report, blocked private, many (sample), per role | Route `/reviews`, not compared | Not compared |
| Risk | Check panel, ask to confirm panel, cancel dialog, empty, error, tablet, phone | Route `/risk`, passes its accessibility spec, not compared | Not compared |
| Reconfirm | Ask (390 and 1280), done, invalid, already, cancelled booking, night arrival, offline, right to left | Page was one button. Now shows the stay, an arrival time, done, already, cancelled, invalid, offline kept on the phone with Try again, right to left | Built. Open: night arrival (the board shows the hotel phone, and no property has a phone field or late-arrival policy yet) and the 1280 layout comparison |
| Offline queue (Review Focus 1) | A queued action (clean room, clock in, note) replays twice and applies once | Every change in the offline queues now carries an `Idempotency-Key`. The API stores the first answer per person and key (`idempotency_key`, migration 0280) and answers a repeat with the same status and body | Built |

Done in 1ca5249 (was: not covered by the key): the shell's own `connection.send` (sign-out flush) in `web/src/lib/shell/connection.svelte.ts` still sends without a key. It needs `sendChange` from `housekeeping/queue.ts` in place of its inline sender (one line, shell owner).
