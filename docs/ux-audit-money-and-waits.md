# UX audit: money and waits

Audited 2026-11-25 on a demo copy of this checkout (`HOTEL_DEMO=1`), in the Neo browser, as the front desk (Lan), the manager (Daniel) and the owner. Rules are from `docs/design-system.md` (money and dates: one formatter for each, the hotel's currency, the person's locale) and `docs/design-rules.md`.

## Findings and changes

| # | What was wrong | Rule | Change |
| --- | --- | --- | --- |
| 1 | Alert texts wrote money as `240.00 USD` while every screen wrote `$240.00`. | One money format | `money` in `api/internal/alerts/checks.go` now writes what `formatMoney` writes: `$240.00`, `-$15.00`, `₫10,000`, thousands separated, codes with a no-break space when there is no sign. The text is stored and also sent as a notification and audit text, so the API formats it instead of the web. |
| 2 | The message list showed a clock time for every thread, so the desk could not tell how long a guest had waited. | Plain words, one date format | Threads whose last message is the guest's show `Waiting 40 min` (existing `formatWait`, imported). Answered threads keep the clock time. Order is unchanged. New key `messages.waiting`. |
| 3 | Eli Tran showed `Owes $360.00` on one start and `$720.00` on another. | Money must be true | Race in `folio.sync`: the automatic lines are deleted and rebuilt on every look, and two screens asking at once each deleted nothing and each added the nights. The sync now locks the folio row first. See the finding below. |
| 4 | The demo recorded every payment, refund, check-in, check-out and booking as the owner, so `Taken by` read `Linh Nguyen`. | Demo must look like real use | `populateDemo` takes the front desk user (`lan@hotel.com`) and does the desk's work as that user. Rooms, tickets, notes and lost items stay with the owner. |

## Finding for item 3 (the balance)

The price rules are not at fault: the sample hotel has one flat rate of $120 a night, Eli booked 3 nights with 2 adults (the room's base), so $360 is right. The seed is not at fault either: Eli has no folio lines until someone looks.

The bug is in the product. `folio.sync` rebuilds the automatic room and tax lines each time a balance is read. When several screens or the alert run read the same balance at the same moment, each one adds the nights, so they are added 2 or 3 times. I reproduced it with a test, and I did not find which screens collided on the real start. A test with 6 readers at once gave 108000, 72000 and 36000 before the fix, and 36000 for all 6 after it. The same race could have shown a real guest a doubled bill on first look, and it could have left doubled lines in the folio for good.

## Seen in the browser

| Screen | Seen | Result |
| --- | --- | --- |
| Messages, 1280 and 390 wide | `Waiting 2 days`, `Waiting 2 h`, `Waiting 40 min`, then the answered thread with its clock time | Good. At 390 the label stays on the first line with the name. |
| Overview, alert text | `A refund of $90.00 waits for approval` | Good. |
| Arrivals | Eli Tran `$360.00 due` | Good after the fix. |
| Payments, `Taken by` | `Lan Vo` on all demo payments | Good. |

Screenshots are in `docs/audit-shots/money-and-waits/`.

## Not changed, and why

- The arrivals page lists waiting guests with a clock time (`Nov 25, 2026, 9:58 PM`). It is not one of the files this round owns, and it has the same problem as the message list.
- `api/internal/pricing/pricing.go` has its own `money` that still writes `240.00 USD` in its reason texts. It is outside the files this round owns.
- Guest message replies in the demo have no author column, so they cannot be shown as Lan's.
