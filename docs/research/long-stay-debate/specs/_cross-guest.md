# _cross-guest: patterns shared by the six guest screens

1. **One page, no long-stay site.** A plan on the same Book and Manage pages. Translations, hold, hotel text and footer already work there.
2. **The ledger.** Always: Today (with its parts), Later, Stay cost. The deposit is its own row with a status word (Held, Returned, Kept) and is never inside Stay cost (R25). Itemized shows known fixed costs and no percent.
3. **R4 on every rule.** The rule is set by the hotel and unset rules are not shown. Where each is set:

| Rule | Level | Place |
| --- | --- | --- |
| Min and max nights, notice days, grace days, late fee, deposit return days, who waives | Hotel | Setup, Long stay rules |
| Deposit, cleaning fee, rent due, part-period price, hotel payment | Plan | Prices, Plans |
| Hold for bank transfer (proposed 3 days, never later than the day before move in) | Hotel | Setup, Long stay rules |

   Each shows "Pack default" or "Changed" (R14).
4. **Labels.** Search keeps Arrival and Departure. After a plan is chosen: Move in, Move out, Monthly bill, Monthly rent, Deposit, Late fee, Long stay. Never tenant, lease, invoice, folio, apartment.
5. **Dates and money.** Hotel's day and time zone, guest's locale, hotel currency. Boards use USD; the seed hotel is VND without decimals, so Price and PayBill have a 390 board with an 8 digit placeholder rent. Rows hold amounts, so Arabic and Urdu keep the order.
6. **Panels and Dialogs.** Pay a bill and Give notice are 480 px side panels (full screen under 640 px); the row stays visible. A decision with a cost opens a Dialog (cancel, send notice). No popovers.
7. **Folding.** Repeats fold to a range with a count; paid months fold after 6 rows; each paid row keeps "Receipt".
8. **Copy.** Every bank field and the reference have Copy. The reference is a system code per bill (R23), not built from room or date.
9. **Languages.** Boards at 390, 744, 1280, German, Russian (long words, plurals), Arabic and Urdu (right to left). Manage gets the language menu; links carry `?lang=`. Text uses the real translation keys.
10. **Offline and error.** Page and entered data are kept, "Try again". References and amounts are static text.
11. **Money timing.** Rent is due on the first day of each period, then grace days, then the late fee once (R11). The bank hold is a setting (R19).
12. **Real gaps this area depends on.** The 60 night cap in 7 places (booking.go:140, calendar.go:222, reschedule.go:40, handlers.go:82, guestbooking/inbox.go:59, guestcare.go:407, promo/board.go:140). Book has 3 steps and no phone bottom bar. Manage shows a room type, has no language menu, and its link lasts 1 hour. The seed hotel has bank transfer and pay at the hotel only. Quote needs the CSRF cookie. Spec 05 asks for a bar and a night list.
13. **Performance.** The quote answers in under 2 seconds for 365 nights.
