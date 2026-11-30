# Room packages, meal orders and kitchen: design proposal

Version 4, written 2026-11-30. It follows `rulings.md`, including R4 to R14. Sample numbers are in `facts.md` and boards in `board-list.md`. Nothing was built or run.

Release 1 runs the kitchen and controls its money. Release 2 sells meals to guests online and shows the owner the margin. Release 3 adds expected counts. The build starts after long stay Task 4 (billing periods).

Words used here:

- A dish is something the kitchen cooks, with its ingredients.
- A package is a meal or occasion the hotel sells, made of dishes and other items such as flowers.
- A room offer is a room sold together with packages, such as "Anniversary night".
- An order is one dish, for one stay, on one date and meal time.
- The existing "packages" on `/extras` (room plus extras for a seller) are renamed "Seller packages".

## 1. Who uses it and the one decision each makes

| Role | Device | The one decision | Sees | Never sees |
| --- | --- | --- | --- | --- |
| Owner | Phone, desktop | Whether to approve, and what we offer | Everything | |
| Manager | Desktop, tablet | Whether today is covered and what passes within the manager's limit | Orders, kitchen, cost, margin, budget | |
| Front desk | Desktop, iPad | What to add or fix for this guest | Orders, counts, dietary needs, selling prices | Cost, margin, budget |
| Kitchen (new 6th role) | Shared phone or tablet, standing | How much to cook and buy | Dishes, counts, rooms, dietary needs, ingredient cost | Selling price, margin, budget, guest money, names, contacts |
| Housekeeping | Phone | When to set up an occasion | Room, time, setup note | Money, guest contact |
| Guest | Phone | What to book or order | Own stay, selling prices, allergens | Other rooms, costs |
| Revenue | | None | Nothing new | All of it |

The kitchen sees ingredient cost because the cook chooses the grade, builds the buy list and records the price paid at the market. Cost shows nothing about a guest. The hotel can switch it off, and then the manager enters prices.

The kitchen sees room numbers and never guest names. People with dietary needs show as "205, guest 2" on screens and print, while front desk screens keep names.

## 2. Journeys and click budgets

Taps do not count typing. Staff journeys assume a signed-in device.

| Journey | Steps | Budget |
| --- | --- | --- |
| Design a dish with 4 ingredients | Dishes, New, name, allergens, add 4 ingredients with amounts, Save | 14 taps |
| Set up a room offer | Extras, New room offer, base plan, add packages, price, Save | 10 taps |
| Set up a package | New package, category, add dishes, price, meal time, Save | 10 taps |
| Staff order for a guest | Search room, open stay, Add meal, package, date preset, Save | 6 taps |
| Guest books a room offer (R2) | Choose offer, pick dishes, details, Confirm | 3 taps and 1 per dish |
| Guest orders during stay (R2) | Manage link, Meals, item, Order, Confirm | 5 taps |
| Kitchen morning | Open the app at the next meal | 0 taps, or sign-in first |
| Mark a room served (optional) | Serve view, "Served 2" | 1 tap per room |
| Close a meal, counted | Close meal, enter served per dish, Save counted | 2 taps and 1 entry per dish |
| Close a meal, as booked | Close meal, Close as booked | 2 taps, saved as an estimate |
| Buy for the week | Buy, check each line, enter shelf stock, Send | 2 taps, 1 entry per line with stock, and reading every line |
| Record what was paid | Record, pick name, check each line, correct prices, receipt photo, Save | 4 taps and 1 entry per changed line |
| Owner approves | Today, open request, Approve | 3 taps |

Daily work for the sample day in `facts.md`, with every meal counted:

| Task | Who | Work |
| --- | --- | --- |
| Close 3 meals (3, 1 and 1 dishes) | Cook | 6 taps and 5 entries |
| Check a 16-line buy list and send it | Cook | 16 lines read, 2 shelf entries, 2 taps |
| Record 13 "Buy now" lines | Cook | 13 lines checked, 4 taps, changed prices typed |
| Ask 3 guests about allergies | Front desk | About 4 taps each, which is my estimate |
| Answer 3 requests | Owner, manager | 3 taps each |

Room ticks add 1 tap per room if used. I have not timed any of this.

## 3. Features in 3 releases

Cost is my estimate of build size (S, M, L).

| Release | Feature | Value | Cost |
| --- | --- | --- | --- |
| 1 | Dish design: ingredients, amount per portion, quality note and grade, unit cost, cost per portion, allergens | The kitchen's knowledge is written down | L |
| 1 | Packages on `extra` (breakfast, in-room, dining, lunch, birthday, anniversary, other), by room or type, tax rate per part | One catalog, correct bills | L |
| 1 | Room offers: base rate plan, included packages, added price, sold at the desk | Room with a meal or occasion | L |
| 1 | Meal plan linked to a package and default dish | Included meals have dish counts | M |
| 1 | Staff orders, orders list, dietary needs per person | Who ordered what | L |
| 1 | Occasions: notice, staff owner, reminder, setup note | No missed anniversary | M |
| 1 | Kitchen role, cook and serve view, print, close meal | The kitchen knows what and how much | L |
| 1 | History list and booked portions by date range | Past and coming counts | M |
| 1 | Buy list from bookings with amounts and expected cost, record the purchase | What to buy and what it costs | L |
| 1 | Budget, approval rules and requests | The owner controls big spending | L |
| 1 | Date change, cancel, no-show, reversing lines, cut-offs | Counts and money stay true | L |
| 2 | Guests book room offers on the booking page | Offers sell without staff | L |
| 2 | Guests order on booking and manage pages, accept or decline, daily limit, cancel before cut-off, dish names per language | Sales without staff time | L |
| 2 | Food report: sales, cost, margin, spend against budget | Clear view for owner and manager | M |
| 2 | Offline cook view and queued ticks | Works with poor signal | M |
| 3 | Expected counts, buy list from them, weekday comparison | Less guessing and over-cooking | M |

Release 1 is built in 3 steps:

1. Dishes, packages, room offers and staff orders.
2. The kitchen screens, closing meals and handling of changes.
3. Buying, budget and approvals.

Guest booking of room offers stays in release 2 unless the owner says otherwise.

Left out:

| Left out | Reason |
| --- | --- |
| Stock levels, supplier accounts and supplier invoices | Needs bookkeeping a small hotel will not keep. Shelf stock is typed on the buy list |
| Calories, nutrition, trim loss in recipes | Not asked for |
| Point of sale, room QR codes, kitchen printers | Not needed for this chain |
| Online payment for in-stay orders | Charge to room covers it |
| Added sales tax, service charge, splitting included meals from room price | Invoices treat amounts as tax-inclusive today |
| Birthday prompts, channel meal products, machine learning, allergen compliance claims | Outside the request |

## 4. New screens

Meals has 4 tabs: Today, Orders, Dishes and Buy. Dishes sit here because the kitchen cannot open `/extras`, which shows selling prices.

All staff screens show skeleton rows while loading, a Retry with typed data kept on error, who to ask without access, and "as of" time offline (saving off until R2). Long names wrap to 2 lines. Right to left uses logical CSS. Components are the shared `PageHeader`, `Section`, `DataTable`, `FilterChips`, `Segmented`, `SidePanel`, `Dialog`, `EmptyState` and `StatusBadge`.

### 4.1 Meals Today

Kitchen, front desk, manager, owner. Phone or tablet. Decision: how much of each dish to cook.

First screenful: date and meal time with the next preselected, Cook or Serve switch, allergy block with "3 guests not asked", then dish rows with totals and "6 included, 1 ordered". Serve shows "9 of 14 served" and rooms still waiting.

Controls: date back and forward, meal time, switch, tap a dish for rooms, date range of booked portions, Print, Refresh, "Served 2", part-served stepper, No-show, Undo and Close meal. Orders waiting for approval show apart as "Waiting, do not cook yet: 24 portions".

Close meal is a side panel with served per dish, walk-ins and optional left-over. Served fields are blank unless every room is ticked. "Save counted" marks the close as counted. "Close as booked" fills in booked numbers, marks the close as an estimate and keeps it out of the forecast. Untouched rooms stay "not recorded", and closing changes no bill.

Rejected: order ticket columns, because breakfast is cooked by total. Required ticks per room, because a busy morning would leave no record.

### 4.2 Meals Orders

Front desk, manager, owner. Desktop, iPad. Decision: which order needs me.

First screenful: Today, Tomorrow, 7 days, Add order, then "Needs you" (allergy conflicts, occasions due, late orders, orders outside stay dates, channel bookings with no meal plan, requests), then orders by meal time with room, guest, dish, status and who entered it.

Controls: date chips and range, search, filters (meal time, status, source), Add order, open stay, Mark served, No-show, Cancel, Replace dish, Accept and Decline (R2), paging.

Rejected: a room by day calendar, because it hides quantities. Orders only on Today, because it cannot show next week.

### 4.3 Meals Dishes and dish design

Kitchen, manager, owner. Tablet first, then phone. Decision: what goes into this dish and what it costs.

First screenful of a dish: name, photo, cost per portion, then ingredient lines with amount per portion, unit, grade, quality note, unit cost and line cost. Allergens and diet tags follow.

Controls: search, New dish, add ingredient (pick or create with unit, pack size, unit cost, grade, note), amount, remove with Undo, allergens, "None of these" (separate from "not recorded"), photo, in use switch, Save. Changing a unit cost shows the dishes it affects before saving. Front desk sees dishes and allergens without cost. Selling price and margin never appear here.

Rejected: a spreadsheet grid, because it fails on a phone. Cost typed per dish, because the buy list needs ingredients.

### 4.4 Meals Buy

Kitchen, manager, owner. Phone first. Decision: what to buy now.

First screenful: range "Until next market day", "Covers 50 of 50 portions", expected total, approval status, then ingredients with grade, amount rounded up to packs, and expected cost.

The list includes non-food items such as flowers. Controls: range, shelf stock per line, line detail (dishes, portions, quality note), Send for approval, Record purchase, Print, Share. Record purchase asks who bought (picked from the hotel's list of kitchen names), actual quantity and price per line, a receipt photo and "Use this price". The picked name is not verified by a PIN.

When approval is needed, "Buy now" marks what is needed for meals before the approval deadline, however many days that covers. The rest is held. Buying "Now" lines is allowed, saved with a reason and flagged to the owner. The kitchen sees "Waiting for owner, decide by 07:10 Tuesday" and not the budget. Unchosen and walk-in portions use the default dish.

Rejected: a stock system, as in section 3. Approving by chat message, because nothing records who approved.

### 4.5 Package editor and room offer editor

Owner, manager. Desktop. Decision: what is sold, to which rooms, at what price. Both are full pages because they have more than 6 fields.

Package first screenful: name, category, price model (included, per person per night, per order, per stay), price, cost, margin. Controls: description, photo, parts (dish, "pick 1 of", other item with its cost), quantity, day, default dish, price share and tax rate per part, meal time, cut-off, notice, staff owner, setup note, approval and daily limit (R2), rooms, on sale, Save.

Room offer first screenful: name, base rate plan and room type, included packages with how often, added price per person per night or per stay, then guest total, cost and margin. Controls: photo, description, sale dates, minimum nights, on sale, Preview as guest (R2), Save. Daily room prices and the cancellation rule come from the base plan, so they are typed once.

Rejected: a new rate plan per offer, because every daily price would be entered twice. Reusing `extra_package`, because it has a fixed number of nights and one room price.

### 4.6 Meal times panel

Owner, manager, from Meals. Decision: when each meal runs and ordering closes. Suggested values come from the country pack (generic: breakfast 06:30 to 10:00 closing midnight, lunch and dinner closing 3 hours before). Controls: edit meal time, included meal packages, late-cancel and no-show charge, market days, spare margin (R3), Save. Rejected: times per package, and a Setup tab of its own.

### 4.7 Food budget and approvals, a Setup tab

Owner edits, manager reads. Desktop. Decision: what may be spent without asking. First screenful: budget per week or month, this period's spend, then the rule table in section 6. With no budget it says "No budget set, so purchases are not checked against a budget". Controls: amount, period, week and month limits, who approves, 1 stand-in per approver, time limit, kitchen names, kitchen sees cost, Save with the effect on waiting requests. Rejected: limits on each person, because turnover would need re-entry. A single limit, because purchases and prices differ.

### 4.8 Approval requests, in Today

Owner, manager. Phone first. Decision: approve or reject. Requests join the existing Decisions section. The side panel shows the reason, amount, budget before and after, what happens now, and who asked. Controls: Approve, Reject with reason, open the list or order. Nobody approves their own request. Rejected: a separate approvals screen, because Today already holds decisions. One-tap approval from the list, because money needs its effect shown.

### 4.9 Food report, a tab in Reports

Owner, manager. Desktop, phone. Decision: what to change in price, menu or budget.

First screenful: spend against budget, "72 of 87 meals closed, 58 counted", then sales, ingredient cost and estimated margin by package and room offer. It compares with last month, or says "First month" when there is none. Meals not closed use booked portions. Included meals show cost only, labelled "inside the room price".

Controls: period, filter by meal time or package, closed meals (booked, served, walk-ins, left over), purchases, approvals log, export CSV. R1 ships the closed meals, booked portions, purchases and approvals log. R2 adds sales and margin. Margin is an estimate from recipe cost of served portions, or booked portions where a meal was not closed. Spend is what was paid. The gap is not called waste, because it includes shelf stock.

Rejected: a Meals tab, because Reports is where owners look back. A waste score, because left-over entry is optional.

### 4.10 Guest offers and meals (R2)

Guest. Phone first. Decision: what to book or order for which day.

Booking page: room offers sit beside the plain room price with what is included, the total with taxes and the cancellation rule. Details step: dish choices per day and allergens. Manage page: included meals, own orders, then Add by date.

Controls: choose offer, dish, date, time, quantity, fixed translated allergen list, note with consent line, Order, Cancel until cut-off, language. Allergens show before ordering. Closed items say "Ordering closed. Ask reception".

Rejected: a cart with checkout, because I assume most orders are 1 item. Ordering by chat, because text cannot be counted.

### States to draw and the four design questions

| Screen | Empty | Phone and tablet | Value, friendly, space, intuitive |
| --- | --- | --- | --- |
| Today | "Nothing to cook for Lunch. Breakfast tomorrow: 14" | 1 column, large counts, tablet puts allergies beside | Right amount, opens at next meal, no tiles, dish and number |
| Orders | "No orders. Included breakfast: 11 guests" | 2-line rows, 4 columns on tablet | Fix before service, opens today, Needs you hides, row opens stay |
| Dishes | "Add your first dish" | 1 card per ingredient on phone | Written recipe, defaults, 1 list, cost on top |
| Buy | "Add ingredients to these dishes" with names | Name, amount, shelf field | Buy once, subtract shelf, 1 list, Buy now marks |
| Editors | 1 part, all rooms, tax from country pack | 1 column, sticky Save | Sell correctly, defaults, later fields hidden, margin shown |
| Meal times | Suggested, "Not saved yet" | Full screen | Reliable cut-off, suggested, 1 list, plain times |
| Budget | "No budget set, so purchases are not checked against a budget" | Read on phone | Control, defaults, 1 table, plain sentences |
| Approvals | Section hidden | Full screen panel | Decide fast, effect shown, no new screen, 2 buttons |
| Report | "Starts when a meal is closed" | Stacked rows | Adjust offer, month preset, 1 table, compared figures |
| Guest | "Nothing on offer for your dates" | 1 column, 2 on tablet, right to left | Book alone, date preset, 1 list, total before Order |

## 5. Updated screen list

| Existing screen | Change | Release |
| --- | --- | --- |
| `/extras` | Tabs Packages and extras, Room offers, Seller packages | 1 |
| Stay panel | Meals block, room offer, dietary needs per person | 1 |
| `/today` | "Meals today" line, occasion reminders, approval requests | 1 |
| `/prices/plans`, `/setup/chain-plans` | Meal plan choice | 1 |
| `/setup` | Food budget and approvals tab | 1 |
| Team and invite | Kitchen role | 1 |
| `/rooms`, My rooms | Occasion setup note | 1 |
| `/money/reports` | Closed meals (R1), Food report (R2) | 1, 2 |
| Invoices and print, refund review | Tax per line, meal reversals | 1 |
| Notification bell, `/inbox` | Late allergy, approvals, guest requests | 1, 2 |
| Booking page, manage page, guest emails | Items with dishes stay off old lists (R1), offers and ordering (R2) | 1, 2 |

New entries are in capitals. Main menus do not change for existing roles.

| Role | Main menu | More |
| --- | --- | --- |
| Owner | Today, Calendar, Prices, Reports | Overview, All properties, Inbox, Rooms, Guests, Issues, Extras, MEALS, Lost and found, Team, Reviews, Review queue, Money, Channels, Setup, My shift, Desk kiosk |
| Manager | Today, Inbox, Rooms, Team | Overview, Calendar, Guests, Issues, Extras, MEALS, Lost and found, Reviews, Review queue, Prices, Reports, Money, Channels, Setup, My shift, Desk kiosk |
| Front desk | Today, Inbox, Calendar, Guests | Money, Rooms, Issues, MEALS, Lost and found, Extras, Team, My shift, Desk kiosk |
| Kitchen (new) | MEALS TODAY, DISHES, BUY | My shift |
| Housekeeping | Today (rooms), Issues, Lost and found | Your rooms, My shift |
| Revenue | Prices, Channels, Reports (no food tabs) | Today, Setup, My shift |
| Guest | Booking page, Manage link | OFFERS in booking, MEALS in Manage (R2) |

## 6. Data model, money control and forecast

| Thing | What it records |
| --- | --- |
| `dish`, `ingredient`, `recipe_line` | Allergens, tags, unit, pack size, unit cost, grade, quality note, amount per portion |
| `extra` (new columns), `extra_scope`, `package_part` | Category, times, notice, rooms, parts, price share, tax rate |
| `room_offer`, `room_offer_item` | Base rate plan, added price, included packages and how often |
| `meal_plan_package`, `meal_slot` | Included meals and meal times |
| `meal_order`, `meal_served` | Who ordered what, status, who entered and served |
| `meal_close`, `meal_close_dish` | Counted or as booked, included, ordered, served, walk-ins, left over |
| `reservation_diet` | Per person: not asked, none or allergens, who confirmed |
| `purchase`, `purchase_line` | Food or other item, expected and actual cost, buyer's name, reason, receipt |
| `food_budget`, `approval_rule`, `approval_request` | Amounts, limits, approver, stand-in, deadline, decision, reason |
| `folio_line.vat_percent` | Rate copied at sale |

Cost per portion is amount times unit cost, summed over ingredients. The buy amount is booked portions times amount, minus shelf stock, rounded up to packs. Sales and past purchases keep the cost of their day. Included meals are counted from booked stays until the meal is closed. Booking copies the room offer, so later edits change nothing sold.

### Approval rules

Cooking never waits. Limits count the running total for the week and for the month, so splitting a list or an order does not help. Money limits are empty and shown as "Off" until the hotel sets them, because currencies differ. `refund_limit` is the existing pattern to copy.

| Needs approval | What is added up, and default | Who | While waiting |
| --- | --- | --- | --- |
| Purchase over the remaining budget | All purchases in the budget period | Owner | "Buy now" allowed, the rest held |
| Purchases over a limit, within budget | All purchases, week and month, empty | Manager | Same |
| Large order | 1 stay's orders, week and month, 20 portions a week or an amount | Manager | Not cooked, bought or charged. Shown to the cook as waiting |
| Free or discounted meal | All discounts, week and month, empty | Manager, owner above 2nd amount | Full price stays on the bill |
| Recipe or ingredient price change | Dish cost moves more than 10% | Owner | Recipe and buying use the new values. Margin checks use the higher cost |
| Package or offer price below margin floor | 40% | Owner | Old version stays on sale |
| Meal refund | Existing refund limits, unchanged | Existing approvers | Charge stays |

Every recorded purchase is checked against these totals, whether or not it was sent first. Held lines stay held when the month changes.

Approvers and waiting:

1. Something that waits sends the approver an email and shows on Today.
2. The approval deadline is 24 hours after the request, which the hotel can change.
3. Unanswered requests then pass to the named stand-in, with an email and a new deadline, and "Buy now" is worked out again.
4. Nobody approves their own request. If the stand-in is the requester, it stays with the approver.
5. The owner's own actions need no approval, so a hotel run by 1 person is never stuck.

The owner may move any rule to manager or owner. Rejection needs a reason, and the cook can change a list and send it again.

Large orders that are rejected, or unanswered at 12:00 on the last market day before the meal, end as "rejected" or "lapsed". Nothing is cooked, bought or charged. The order moves to "Needs you", and front desk tells the guest, records that, then cancels or changes the order and sends it again.

### Forecast

Releases 1 and 2 count booked portions only. Release 3 adds included portions times the show-up rate, plus average walk-ins and late orders, plus a spare margin (default 0). Ordered portions count in full.

The rate is included portions served divided by included booked, from counted closes only. It starts at the owner's estimate or 100%, and after 4 counted meals on a weekday uses the last 4 to 8. The screen says when it rests on little data, and days more than 2 ahead are labelled early.

It must not claim accuracy, less waste, what is in stock, future bookings or allergy safety.

## 7. Edge cases

| Case | Behaviour |
| --- | --- |
| Stay cancelled or early check-out | Unserved orders cancel, charges reverse under the late-cancel rule, the buy list updates |
| Dates moved | Orders outside the new dates go to "Needs you". Offer items outside the minimum nights are shown before saving |
| Guest count change | Included counts and offer price change, shown before saving |
| Room move | Orders follow. A room-only package or offer that no longer fits is flagged |
| Cancel after buying | Purchase stays, and the report shows spend above served cost |
| Late order or inside notice | Guest refused. Staff add with a reason, marked Late |
| No-show | Tap on the room. Desk or manager reviews any charge change |
| Meal not closed | The sheet asks next time. It never means no-show |
| Sold out (R2) | Server checks the limit on save. Staff override with a reason |
| Allergy | Needs compared with dish allergens. Matches and unrecorded dishes need confirmation. Dish or recipe change runs it again |
| Allergy added late | Sheet marks it, desk gets an alert, print shows its time |
| Refund or removal | Reversing line with reason and name, under refund limits |
| Approval not answered | Passes to the stand-in at the deadline. "Buy now" is always allowed and flagged |
| Large order rejected or lapsed | "Needs you" for front desk. Nothing cooked, bought or charged |
| Price at market differs | Cook records it. "Use this price" updates the ingredient, and the 10% dish cost rule applies |
| Offline kitchen | R1 uses print or the open page. R2 caches and queues, and clears health data at sign-out |
| 2 staff act together | The second sees who already did it |
| Long stay | Charged meals post 1 line per billing period |
| Channel booking, no meal plan | "Needs you" until staff set it |
| Privacy | Allergy data goes to kitchen, desk, manager and owner, and is erased with the guest |

## 8. Questions for the owner

| Question | Recommended default |
| --- | --- |
| Do cooks sign in, or get a printed list? | 1 kitchen account on a shared device, and print always works |
| Are occasion packages fixed, or does the guest pick items? | Fixed parts with "pick 1 of" groups |
| Are in-stay orders paid at once or at check-out? | At check-out |
| Does food need its own VAT rate? | A field per part from the country pack. I checked no rates |
| Do guests book offers online in release 1? | No, release 2. The desk sells them in release 1 |
| Should the cook see ingredient cost? | Yes, with a switch |
| Budget per week or month? | Month, changeable |
| How long may a request wait before the stand-in is asked, and who is the stand-in? | 24 hours. The owner names 1 person |
| Added sales tax or service charge for first markets? | Not in this build |
| Can front desk accept occasion requests? Do children count for breakfast? | No unless turned on. Yes |
| Charge for late cancel or missed meal? | 100%, editable, shown before ordering |
| Can we interview 5 hotels first? | Yes |
