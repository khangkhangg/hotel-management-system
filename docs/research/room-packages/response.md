# Designer's answers to the critique

Written 2026-11-30. `proposal.md` is rewritten to match. I ran no app and no tests.

17 objections are accepted. 2 are countered (O12 and O13), and none is rejected.

| No. | Answer | What changes, or the evidence |
| --- | --- | --- |
| O1 | ACCEPT | Each meal plan points to 1 package per meal time, with a default dish. Staff change only the exceptions |
| O2 | ACCEPT | Closing saves 1 served number per dish, prefilled from the plan, and 1 walk-in number |
| O3 | ACCEPT | The buy list shows "covers 11 of 14 portions". Unchosen and walk-in portions use the default dish. Booked portions by date range come first, in release 1 |
| O4 | ACCEPT | Closing saves included, ordered and served per dish, so later date changes do not rewrite history |
| O5 | ACCEPT | Today's guest lists stay. Only items with dishes stay off them until dated ordering, and the editor warns before a listed item gets dishes |
| O6 | ACCEPT | Untouched rooms are "not recorded". No-show needs a tap on the room, a charge needs desk or manager review, and closing changes no bill |
| O7 | ACCEPT | Each person on a booking is "not asked", "none" or has listed allergens, with who confirmed and when. A dish swap runs the check again |
| O8 | ACCEPT | History list in release 1, booked-only buy list in release 2, expected counts in release 3 |
| O9 | ACCEPT | Notice time, staff owner and Today reminder move to release 1. I also moved the room setup note, so housekeeping hears of it. Accept and decline stay with guest requests in release 2 |
| O10 | ACCEPT | Room ticks are optional, the Serve screen is gone and the sheet asks for missing totals. Release 1 is still large, because O8 and O9 add to it |
| O11 | ACCEPT | Offline is its own item in release 2. `web/static/sw.js` caches only account and housekeeping lists and falls back to `/rooms`. Release 1 relies on print |
| O12 | COUNTER | Keep the kitchen role in release 1. See below |
| O13 | COUNTER | Cooking and serving merge, and meal rules become a side panel. History moves to Reports. Meals keeps a third tab, Buy. See below |
| O14 | ACCEPT | Each package part has its share of the price and its tax rate, from the country pack. Screens say included meals are not split. Added sales tax and service charge are not covered |
| O15 | ACCEPT | Charges are reversed by a new line with reason and name, under the refund limits. `extra_sale` is reversed too |
| O16 | ACCEPT | Build after long stay Task 4. Included meals stay counts, and charged meals post 1 line per billing period |
| O17 | ACCEPT | Channel bookings with no mapped meal plan appear in "Needs you". Guests pick allergens from a fixed translated list, and typed notes need desk confirmation |
| O18 | ACCEPT | Meal times and cut-offs come from the country pack, with a generic fallback |
| O19 | ACCEPT | Budgets now count sign-in and dish corrections |

## O12: the cook account

The critic's cost point is correct, because role checks sit in 5 migrations. The two alternatives do not give a cook a safe screen.

- The desk kiosk runs on a signed-in staff account. Its routes need `duty.clock` (`api/internal/duty/duty.go:136-151`), and the PIN only says who is clocking.
- A PIN kitchen view on that session would still carry the desk's rights. `roles.go` states that hiding a menu item is never the only protection.
- A `kitchen.view` permission for owner, manager and front desk gives the cook no sign-in. Release 1 would then be paper only, while kitchen users are meant to work on a phone or tablet.

The proposal uses 1 kitchen account on a shared device, so cooks need no email each. Print works for hotels that skip it. The cost is that served numbers then carry the account's name, not the cook's.

## O13: screens

I accept 1 Today tab for cooking and serving. A third tab, Buy, stays because the owner asked for a buying forecast for the kitchen, and the kitchen role cannot open Reports. The cook sees past days by moving the date back on Today.

Meals stays under More. The design system allows 4 items and More on a phone, and front desk already has 4. The "Meals today" line on Today opens it in 1 tap.

## Questions for the lead

1. Should release 1 have the kitchen role (my choice), or print only until the 5 interviews (critic)?
2. Is a third Meals tab for buying acceptable (my choice), against 2 tabs (critic)?
3. Should Meals replace Guests in the front desk's main menu? My default is no, because the Today line covers it and Guests is used daily by assumption, not by measurement.
