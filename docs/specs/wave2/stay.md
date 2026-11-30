# Wave 2 task 2: Stay panel and New booking, gap table

Boards: `Stay-*` (24 files) and `New-booking*` (7 files). Facts win over boards (`docs/specs/wave2-facts.md`).
Today means the app on `milestone-2-core-pms` before this unit. "Done here" means built in task 2.

| State | App today | Gap | Decision |
| --- | --- | --- | --- |
| Booking tab | Dates, room type, guests, room, change dates, guest | Needs a steps line (room, money, check-in) | Done here: `GET /api/reservations/{id}/stay-state` and a steps line |
| Loading | Title "Booking", empty body | Fine | Keep |
| Error | A failed load shows nothing but a red line | Board says "This booking did not load", Try again, Close | Done here |
| Offline | No offline store | Offline chip and queued actions belong to task 1 and 5 | Not done: waits for task 1 |
| No room | Select a room, "Assign" button | Footer button must say "Assign 105 and check in" | Exists (`panel.chainAssign`) |
| Pay at check-in (cash, card, transfer, other) | Client sends assign, payment, check-in as 3 requests | A failure in step 2 leaves a half state that is only a red line | Done here: one server call `POST /api/reservations/{id}/take-payment-and-check-in`, the state names the step left |
| Payment fails | Room stays assigned, message only | Stay must read "room assigned, money not taken", next step Take payment, no hidden retry | Done here (`TestChainStopsAtFailedPayment`) |
| Check in, pay later | "Pay later" choice in the footer | None | Exists |
| Money tab, paid, in house owes | Lines, payments, balance | None | Exists |
| Add extra | Extras form | None | Exists |
| Invoice, invoice error, issued | `InvoiceBlock` | Board error keeps fields and says nothing was issued | Exists, checked in invoice spec |
| Refund | Refund per payment with reason | None | Exists |
| Refund above limit | Waits for approval above the role limit | Panel must say who approves; desk cannot approve | Done here: `TestRefundAboveLimitNeedsManager` through the stay |
| Cancel with fee | `cancel-preview` dialog | None | Exists |
| Cancel, channel booking | Same dialog | Board: the channel cancels the booking, no fee charged by us | Not done: needs the channel rule from task 8 |
| Change dates or room | Form, price difference toast, Undo | None | Exists |
| Move offer | No offer | Board offers a clean room that opens sooner | Not done: needs the suggestion engine |
| Group stay | No group view | Rooms and names of a group | Not done: task 6 owns groups |
| Registration | `RegistrationForm` in Documents | Country rules belong to task 6 | Exists |
| Check out | Late fee dialog | None | Exists |
| Phone width | One column side panel | None | Exists, checked at 390 |
| New booking (clean, full, seller, returning, error, phone) | Side panel `BookingDialog` on Calendar and Today | No address of its own | Done here: route `/bookings/new` opens the same form full height |
| New booking, returning guest, seller note | Name, email, phone only | Returning guest and seller price need guest search and seller rules | Not done: tasks 6 and 8 |

Click budgets (F3 2, F4 2, F5 4, F6 2) are kept by the existing journeys and repeated for the chain in `web/e2e/stay-panel.spec.ts`.
