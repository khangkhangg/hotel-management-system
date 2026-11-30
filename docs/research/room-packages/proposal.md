# Room packages, meal orders and kitchen forecast: design proposal

Version 2, written 2026-11-30 after the critique. Answers are in `response.md`. Nothing was built or run.

Release 1 counts, cooks and records. Release 2 adds guest ordering and a buy list from bookings. Release 3 adds expected counts. The build starts after long stay Task 4 (billing periods), because both change the folio.

Words used here:

- A dish is something the kitchen cooks.
- A package is something the hotel sells or includes, made of one or more parts. A part is a fixed dish, a "pick 1 of" group, or a non-food item such as flowers.
- An order is one dish, for one stay, on one date and meal time.
- The existing "packages" on `/extras` (room plus extras for a seller) are renamed "Seller packages" on screen.

## 1. Who uses it and the one decision each makes

| Role | Device | The one decision | Sees | Never sees |
| --- | --- | --- | --- | --- |
| Owner | Desktop, phone | What we offer and at what price | Everything | |
| Manager | Desktop, tablet | Whether today is covered, and which requests and refunds pass | Orders, kitchen, buy list, history, prices | |
| Front desk | Desktop, iPad | What to add or fix for this guest | Orders, kitchen counts, dietary needs, prices | Cost, margin |
| Kitchen (new 6th role) | Shared phone or tablet, standing | How much of what to cook, by when | Dish counts, room numbers, dietary needs, buy list, past counts | Money, guest names, phone, email |
| Housekeeping | Phone | When to set up a room for an occasion | Room, time, setup note | Money, guest contact, meal orders |
| Guest | Phone | What I want, for which day | Own stay, prices, allergens | Other rooms |
| Revenue | | None | Nothing new | All of it |

The kitchen role is 1 account for the shared device. Hotels that do not set it up print the sheet.

## 2. Journeys and click budgets

A tap is one click or tap. Typing is not counted. Staff journeys assume a signed-in device.

| Journey | Steps | Budget |
| --- | --- | --- |
| Set up breakfast with 3 dish choices | Extras, Dishes, add 3 dishes, New package, meal time, pick dishes, default dish, Save | 18 taps |
| Set up an anniversary package | New package, category, 2 fixed parts, notice, staff owner, setup note, Save | 11 taps |
| Link breakfast to the meal plan | Meal times, Included meals, pick package, Save | 4 taps |
| Staff order for a guest | Search room, open stay, Add meal, package, date (tomorrow preset), Save | 6 taps |
| Guest orders when booking (R2) | Details step, tick package, pick day and dish | 3 taps per item |
| Guest orders during stay (R2) | Manage link, Meals, item, Order, Confirm | 5 taps |
| Occasion request (R2) | Manager opens the request in Orders, Accept | 2 taps |
| Kitchen morning | Open the app at the next meal | 0 taps, or sign-in first if signed out |
| Mark a room served (optional) | Serve view, "Served 2" | 1 tap per room |
| Close a normal meal | Close meal, Confirm | 2 taps |
| Close with differences | Close meal, correct each differing dish, walk-ins, Confirm | 2 taps and 1 tap per portion changed |
| Buy for the week (R2) | Buy, "Until next market day", enter shelf stock, Print or Share | 3 taps |

## 3. Features in 3 releases

Cost is my estimate of build size (S, M, L).

### Release 1: count, cook, record

| Feature | Value | Cost |
| --- | --- | --- |
| Dishes with allergens and diet tags, "not recorded" until filled | Safety information reaches the plate | M |
| Packages on `extra`: breakfast, in-room, dining, lunch, birthday, anniversary, other. Rooms or types | One catalog | M |
| Price: included, per person per night, per order, per stay, with price share and tax rate per part | Correct bills across tax rates | L |
| Meal plan linked to 1 package per meal time with a default dish | Included meals have dish counts | M |
| Staff order from the stay panel, posted per billing period | Orders leave paper | M |
| Dietary needs per person: not asked, none, listed | Unasked guests are visible | M |
| Occasions: notice time, staff owner, Today reminder, setup note | No missed anniversary | M |
| Orders list | Who ordered what, when, entered by whom | M |
| Kitchen role, cook view, A4 print | The cook knows the amount | M |
| Close meal per dish, optional room ticks | Record of what was eaten | M |
| History list and booked portions by date range | Cook and owner see past and coming counts | M |
| Date change, cancel, no-show, reversing lines | Counts and money stay true | L |
| Order cut-off per meal time, staff can add late | The cook can trust the sheet | S |

Release 1 is large. Build it in the order of the table, except that change handling ships with staff orders.

### Release 2: guests order, kitchen buys

| Feature | Value | Cost |
| --- | --- | --- |
| Order on booking page and manage page, by date and dish | Sales without staff time | L |
| Accept or decline for requests | Staff control occasions | S |
| Daily limit per package across all channels | No overselling | M |
| Guest cancels before cut-off | Fewer calls to the desk | S |
| Included meals hidden from sale | Guests do not pay twice | S |
| Dish names in the guest's language, typed by the hotel | Guests understand the choice | M |
| Ingredients per dish and a buy list from booked portions | One list for the market | L |
| Offline cook view and queued ticks | Works with poor signal | M |

### Release 3: forecast

| Feature | Value | Cost |
| --- | --- | --- |
| Expected count per dish from closed meals | Less guessing | M |
| Buy list from expected counts | Forecast of what to buy | S |
| History compared by weekday, with left-overs | Shows over-cooking | S |

### Left out

| Left out | Reason |
| --- | --- |
| Stock levels, supplier orders and invoices | Needs bookkeeping a small hotel will not keep |
| Recipe cost and calories | Not asked for. Check calorie rules before selling to India chains |
| Point of sale, tables, walk-in tills | Out of scope in the design spec |
| Room QR codes | A printed code works for the next guest too |
| Online payment for in-stay orders | Charge to room covers it |
| Kitchen printers and display hardware | A browser and A4 are enough |
| Added sales tax, service charge, split of included meals from room price | Invoices treat amounts as tax-inclusive today. Needs its own design |
| Birthday prompts, channel manager meal products, machine learning | Not needed to count meals |
| Claims of legal allergen compliance | The hotel owns the content |

## 4. New screens

Meals is 1 screen with 3 tabs: Today, Orders and Buy (R2). Front desk, manager and owner land on Orders. Kitchen lands on Today.

Common states for staff screens:

| State | Drawn as |
| --- | --- |
| Loading | `SkeletonRows` in the shape of the content |
| Error | What failed and Retry, with typed data kept |
| No access | Which role can open it and who to ask |
| Offline | Warning bar and the "as of" time. Saving is off until the R2 offline item |
| Long text | Names wrap to 2 lines. Counts and buttons stay on screen |
| Right to left | Logical CSS, mirrored order, numbers left to right |

Screens use `PageHeader`, `Section`, `DataTable`, `FilterChips`, `Segmented`, `SidePanel`, `EmptyState` and `StatusBadge`.

### 4.1 Meals Today, `/meals`

Role: kitchen, also front desk, manager, owner. Phone or tablet. Decision: how much of each dish to cook.

First screenful:

1. Date and meal time, next meal preselected, and a Cook or Serve switch.
2. Allergy block: room, need, dish, and the line "5 guests not asked".
3. In Cook, one large row per dish with the total, and under it "10 included, 3 ordered".
4. In Serve, "9 of 14 served" and rooms still waiting. Served rooms fold into 1 line.

Controls: date (back for past days, forward for coming days), meal time, Cook or Serve, tap a dish for rooms and notes, Print, Refresh, date range for booked portions, "Served 2" per room, part-served stepper, No-show on a room, Undo, Close meal.

Close meal opens a side panel with served per dish (prefilled from booked), walk-ins, optional left-over per dish and Confirm. Untouched rooms stay "not recorded". Closing changes no bill. If yesterday was not closed, the top of the screen asks for its totals.

"2 changes since 21:00" marks changed rows. Print shows the allergy block first and "Allergies as of 06:10" in large type. The kitchen role gets no money, names or contacts.

| State | Drawn as |
| --- | --- |
| Empty | "Nothing to cook for Lunch. Breakfast tomorrow: 12" |
| Phone | 1 column, 44-pixel controls, counts at the largest type size |
| Tablet | Allergy block beside the counts |
| Long text | Dietary notes show in full |
| Print | A4, 1 meal time per block |

Rejected:

- Order tickets in new, preparing and ready columns, because breakfast is cooked by total.
- Required ticks for every room, because a busy morning would leave no record.

### 4.2 Meals Orders, `/meals/orders`

Role: front desk, manager, owner. Desktop and iPad first. Decision: which order needs me.

First screenful:

1. Date chips Today, Tomorrow, 7 days, and Add order.
2. "Needs you": allergy conflicts and unconfirmed notes, occasions due, late orders, orders outside new stay dates, channel bookings with no meal plan, requests (R2), refunds to review.
3. Orders by meal time: room, guest, dish, quantity, status, entered by.

Controls: date chips, custom range, search (guest, room, code), filters (meal time, status, source), Add order, row opens the stay panel, row menu (Mark served, Mark no-show, Cancel order, Replace dish), Accept and Decline (R2), paging at 25.

| State | Drawn as |
| --- | --- |
| Empty | "Set up your first package" if none exist (owner, manager). Otherwise "No orders for Tomorrow. Included breakfast: 14 guests" |
| Phone | 2-line rows with status badge, filters in a bottom sheet |
| Tablet | Room, dish, time, status |

Rejected:

- A room by day calendar with meal icons, because it hides quantities and notes.
- Orders only inside Today, because it cannot show next week.

### 4.3 Meals Buy, `/meals/buy` (R2)

Role: kitchen, manager, owner. Phone. Decision: what to buy.

First screenful: "Until next market day", then "Covers 11 of 14 portions", then ingredients with amounts rounded up to pack size.

Controls: range, "on shelf" number per line, tap a line to see dishes, amount per portion and portions, Booked or Expected switch (R3), Print, Share as text. Unchosen and walk-in portions count as the default dish. The page does not detect wrong units or amounts, so the dish view shows both for checking.

| State | Drawn as |
| --- | --- |
| Empty | "Add ingredients to dishes", with the missing dishes listed |
| Partial | Missing dishes stay named at the top |
| Phone | Name, amount, shelf field |

Rejected:

- A stock system, for the reason in section 3.
- A spreadsheet export only, because cooks use a phone.

### 4.4 Package editor, `/extras/packages/[id]`

Role: owner, manager. Desktop. Decision: what is offered, to which rooms, at what price. It is a full page because it has more than 6 fields.

First screenful: name, category, price model, price. Then What is served, When, Rooms.

Controls: name, category, description, photo, price model, price, cost, seller prices, add part (dish, pick 1, other item), quantity, day, default dish, price share and tax rate per part, meal time, cut-off override, notice hours, staff owner, setup note, approval and daily limit (R2), rooms (all, types, single rooms), on sale, Save, Preview as guest (R2).

Price shares must add up to the price. Single-room packages say "Offered after a room is assigned", because website guests book a type. Adding a dish to an item that guests can buy today warns that it leaves their list until R2.

| State | Drawn as |
| --- | --- |
| Empty | 1 part, all rooms, next meal time, tax from the country pack |
| No access | Front desk gets a read-only view without cost |
| Phone | 1 column with sticky Save bar |
| Long text | Name limit shown while typing |

Rejected:

- A side panel, because nested choices do not fit.
- A step wizard, because changing 1 price would take several steps.

Dishes are a tab on `/extras` (list with search, side panel with name, allergens, diet tags). "None of these" is a deliberate choice, separate from "not recorded".

### 4.5 Meal times panel, opened from Meals and `/extras`

Role: owner, manager. Desktop. Decision: when each meal runs and when ordering closes.

First screenful: meal times with serving window, cut-off and on or off, from the country pack. The generic fallback is breakfast 06:30 to 10:00 closing at midnight, with lunch and dinner closing 3 hours before. They are marked "Suggested, change to fit".

Controls: edit 1 meal time (6 fields or fewer), Included meals (package per meal plan and meal time), charge after cut-off, no-show charge, market days (R2), spare margin (R3), Save.

| State | Drawn as |
| --- | --- |
| Empty | Suggested times, marked "Not saved yet" |
| No access | The button is not shown |
| Phone | Full screen, 1 card per meal time |

Rejected:

- Times on each package only, because the same time would be typed many times.
- A Setup tab of its own, because the people changing times are already on Meals.

### 4.6 Meal history, a tab in Reports

Role: owner, manager. Desktop. Decision: whether to change what we cook or offer.

First screenful: closed meals for the last 4 weeks with booked, served, walk-ins and left over.

Controls: range, meal time, dish, row opens the day, export CSV, weekday comparison with the 4 weeks before (R3).

| State | Drawn as |
| --- | --- |
| Empty | "History starts when a meal is closed" |
| Little data | Counts only, with "6 closed meals" |
| Phone | Day rows with 3 numbers |

Rejected:

- A separate Meals tab, because Reports is where the owner looks back.
- A waste score, because left-over entry is optional.

### 4.7 Guest meals, in manage and booking pages (R2)

Role: guest. Phone. Decision: what to add, for which day.

First screenful: "Included: breakfast, 2 guests", own orders by day, then "Add for" with the first open date preset.

Controls: date, package, dish choice, quantity (up to the guests in the stay), time, allergens from a fixed translated list, optional note with a consent line, price total, Order, Cancel until cut-off, language. Allergens show before Order. Typed notes show "Reception will confirm". Closed items say "Ordering closed. Ask reception".

| State | Drawn as |
| --- | --- |
| Empty | "Nothing on offer for your dates. Message reception" |
| Offline | Order says no connection and keeps the choices |
| Error | "Not ordered" and Retry. A repeat tap creates 1 order |
| No access | Expired or cancelled stay shows the existing link message |
| Tablet | 2 columns of package cards |
| Right to left | Needed for the Arabic and Urdu guest files |

Rejected:

- A cart with checkout, because I assume most orders are 1 item.
- Ordering by chat, because text cannot be counted.

### Four design questions

| Screen | Value | Friendly | Space | Intuitive |
| --- | --- | --- | --- | --- |
| Today | Cook the right amount | Opens at the next meal | No tiles or charts | Big dish and number |
| Orders | Fix problems before service | Opens on today | Needs-you hides when empty | Row opens the stay |
| Buy | Buy once | Subtract shelf stock | 1 list | Amount first |
| Package editor | Sell correctly | Defaults filled | Later fields hidden | Preview |
| Meal times | Reliable cut-off | Suggested values | 1 list | Plain times |
| History | Adjust the offer | 4 weeks preset | 1 table | Booked beside served |
| Guest meals | Order alone | Date preset | 1 list | Total before Order |

## 5. Updated screen list

### Existing screens that change

| Screen | Change | Release |
| --- | --- | --- |
| `/extras` | Tabs Packages and extras, Dishes, Seller packages | 1 |
| Stay panel | Meals block: included meals, dietary needs per person, orders, Add meal | 1 |
| `/today` | "Meals today" line that opens Meals, and occasion reminders for the staff owner | 1 |
| `/prices/plans`, `/setup/chain-plans` | Meal plan: none, breakfast, half board, full board | 1 |
| Team and invite | Kitchen role | 1 |
| `/rooms`, My rooms | Occasion setup note and time | 1 |
| `/money/reports` | Meals history tab | 1 |
| `/money/invoices` and print | Tax rate per line | 1 |
| Refund review | Meal charge reversals | 1 |
| Booking page and manage page | Items with dishes stay off the old list (R1), dated ordering (R2) | 1, 2 |
| `/inbox`, notification bell | Late allergy and, in R2, new request alerts | 1, 2 |
| Guest email templates | Meals on the confirmation | 2 |

Main menus do not change. Meals goes in More for owner, manager and front desk, because the phone bar is full.

### Screen list per role after the change

New entries are in capitals.

| Role | Main menu | More |
| --- | --- | --- |
| Owner | Today, Calendar, Prices, Reports | Overview, All properties, Inbox, Rooms, Guests, Issues, Extras, MEALS, Lost and found, Team, Reviews, Review queue, Money, Channels, Setup, My shift, Desk kiosk |
| Manager | Today, Inbox, Rooms, Team | Overview, Calendar, Guests, Issues, Extras, MEALS, Lost and found, Reviews, Review queue, Prices, Reports, Money, Channels, Setup, My shift, Desk kiosk |
| Front desk | Today, Inbox, Calendar, Guests | Money, Rooms, Issues, MEALS, Lost and found, Extras, Team, My shift, Desk kiosk |
| Kitchen (new) | MEALS TODAY, BUY (R2) | My shift |
| Housekeeping | Today (rooms), Issues, Lost and found | Your rooms, My shift |
| Revenue | Prices, Channels, Reports (no meals tab) | Today, Setup, My shift |
| Guest | Booking page, Manage link | Meals inside Manage (R2) |

## 6. Data model and forecast

### Data model in plain words

| Thing | What it records |
| --- | --- |
| `extra` (new columns) | Category, description, meal time, cut-off, notice, staff owner, setup note, approval, daily limit |
| `extra_scope` | Room types or rooms offered. No rows means all |
| `dish` | Name, allergens, diet tags, whether they were recorded |
| `package_part` | Dish, choice group or other item, default dish, quantity, day, price share, tax rate |
| `meal_plan_package` | Package for each meal plan and meal time |
| `meal_slot` | The hotel's meal times and cut-offs |
| `meal_order` | Reservation, extra, folio line (empty if included), dish, date, time, quantity, status, note, who entered it |
| `meal_served` | Optional room ticks and no-shows, who and when |
| `meal_close`, `meal_close_dish` | Walk-ins, who closed, and per dish the included, ordered, served and left-over numbers |
| `reservation_diet` | Per person: not asked, none or allergens, note, who confirmed and when |
| `reservation` | Copied meal plan |
| `folio_line.vat_percent` | Rate copied at sale |
| `ingredient`, `recipe_line` (R2) | Unit, pack size, amount per portion |

Order status is requested, ordered, served, cancelled, no-show or not recorded. UI text says "package", while code avoids the existing `extra_package` name.

Included meals for open days are counted from booked stays, so date and guest changes need no sync. Closing saves a copy. Breakfast for the night of 3 December is served on 4 December. Staff exceptions are order rows without a folio line.

Free-text `meal_plan` values need mapping, and the migration lists those it cannot map. How channel bookings carry a meal plan is not verified.

### Forecast method

Release 2 counts booked portions only: included entitlements and orders.

Release 3 shows 3 parts:

1. Ordered portions, counted in full.
2. Included portions times the show-up rate.
3. Average walk-ins and late orders for that weekday.

The suggestion adds the parts, rounds part 2 up and adds the cook's spare margin (default 0).

The show-up rate is included portions served divided by included portions booked, in closed meals. Included served is served minus ordered portions that were not marked no-show, and never below 0. The rate starts at the owner's estimate, or 100%. After 4 closed meals on the same weekday, it uses the last 4 to 8.

Unchosen portions count as the default dish until 4 records exist, then split by past served numbers. Children count as guests until the hotel sets another share. Walk-ins count as the default dish.

The screen says "Based on 3 closed Saturdays, using your estimate" when history is short. Days more than 2 ahead say "Early, bookings can still arrive".

It must not claim accuracy, less waste, what is in stock, bookings that do not exist yet or allergy safety. Holidays and events are not modelled. If staff confirm prefilled numbers without looking, the rate drifts toward booked.

## 7. Edge cases

| Case | Behaviour |
| --- | --- |
| Stay cancelled | Unserved orders cancel and charges reverse. After cut-off the hotel's percent stays (default 100) and the sheet marks the change |
| Dates moved | Orders inside the new dates stay. Others appear in "Needs you". Nothing moves silently |
| Guest count changes | Included counts follow, new people are "not asked", and per-person charges show the difference before saving |
| Room move | The order follows the stay. A single-room package that no longer applies is flagged |
| Order after cut-off or inside notice | Guest is refused. Staff can add it with a reason, marked Late, and the staff owner is told |
| No-show for a meal | Needs a tap on the room. Desk or manager reviews any charge change |
| Meal not closed | The sheet asks next time. It never counts as no-show |
| Sold out (R2) | "Sold out for 4 Dec". The server checks the limit on save. Staff override needs a reason |
| Dish unavailable | The desk replaces the dish, and the allergy check runs again |
| Allergy | Needs are compared with dish tags. Matches and unrecorded dishes need staff confirmation, stored with name and time |
| Allergy added late | Sheet marks the change and the desk gets an alert. Printed sheets show their time |
| Refund or removal | A reversing line with reason and name. Front desk requests and manager or owner approves, as for refunds. Guest cancel before cut-off reverses by itself |
| Early check-out | Later orders follow the cancel rule, shown in the check-out effect |
| Offline kitchen | R1 uses the printed or already open sheet. R2 caches the sheet, queues ticks and clears health data at sign-out |
| 2 staff mark 1 room | The second sees who already marked it and nothing is added |
| 2 staff close 1 meal | The second sees the saved numbers and can correct them |
| Long stay | Included meals are counts. Charged meals post 1 line per billing period |
| Channel booking, no meal plan | Appears in "Needs you" until staff set it |
| Old undated food sales | They have no orders and stay off the sheet. Staff add dates for future stays |
| Privacy | Allergy data goes to kitchen, desk, manager and owner, and is erased with the guest |

## 8. Questions for the owner

| Question | Recommended default |
| --- | --- |
| Do cooks sign in, or get a printed list? | 1 kitchen account on a shared device, and print always works |
| Are occasion packages fixed, or does the guest pick items? | Fixed parts with optional "pick 1 of" groups. No free basket |
| Are in-stay orders paid at once or at check-out? | At check-out, on the room bill |
| Does food need its own VAT rate? | Yes as a field per part, prefilled from the country pack. Ask each country's accountant. I checked no rates |
| Do you need added sales tax or a service charge for your first markets? | Not in this build |
| Can front desk accept occasion requests? | No, unless the hotel turns it on |
| Do children count for breakfast? | Yes, until the hotel sets otherwise |
| Charge for a late cancel or missed meal? | 100%, editable, shown to the guest before ordering |
| Should housekeeping deliver in-room orders? | No. Add it if a hotel asks |
| Can we interview 5 hotels before release 1? | Yes, because evidence on paper and chat habits is thin (`market.md` section 6) |
