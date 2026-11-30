# Room packages: how they fit the code

Checked on 2026-11-30 against branch `milestone-2-core-pms` at `27a6266`. No code was run or changed.

## Short answer

The money side mostly exists, because extras already price an item, post it to the folio (the guest's bill) and record the sale. The food side does not exist. The code has no order with a serving date, no kitchen screen or role, no ingredient data and no meal forecast.

Build packages on top of the `extra` table, and add one new `meal_order` table that the kitchen counts. A second catalog would duplicate pricing, folio posting and reports.

## What the docs already say

| Source | What it says |
| --- | --- |
| `docs/specs/07-extras.md:11` | Breakfast is a "service" extra, priced per night or per person |
| `docs/specs/07-extras.md:17-28` | Items have a description, photo, tax rule, where sold and a daily limit. The `extra` table has none of these |
| `docs/specs/07-extras.md:51` | Staff can change or remove an extra line. No such route exists |
| `docs/superpowers/specs/2026-11-23-hotel-pms-design.md:58` | Restaurant point of sale is out of scope, and extras post to the folio only |
| `docs/target-model.md:110` | Packages are listed as a later phase |
| `docs/personas.md:41` | Extras screen is for owner, manager and front desk |

I found no spec for kitchens, food orders, recipes or ingredients in `docs/specs`, `docs/target-model.md` or `docs/personas.md`. `docs/personas.md` has no cook.

## What exists

### Catalog and selling

- `extra` has kind `service`, `tour` or `product`, and 4 price units (`api/migrations/0023_extras.sql:3-9`). It has no room type, room, category or serving time.
- `extra_channel_price` and `extra.cost` give prices per seller and the hotel's cost (`api/migrations/0220_extras_channel.sql:6`).
- `extra_package` is a room stay plus extras at one price for a seller (`0220_extras_channel.sql:19`). It is tied to a rate plan and a night count, so it is not the "room package" you describe. Pick another name in code, such as `offer`.
- `extra_sale` records cost, commission and source per folio line, with no serving date (`0220_extras_channel.sql:46`).
- `extras.Add` (`api/internal/extras/handlers.go:290`) and package selling both end in `post` (`handlers.go:321`). Order creation belongs there, so all sales paths are covered.
- Quantity is scaled over the whole stay (`handlers.go:275`). Guests cannot pick "breakfast on Tuesday only".
- Routes are at `handlers.go:34-46`. Owner and manager edit the catalog, and people with `reservations.edit` or `payments.take` sell.

### Rate plan meals

`rate_plan.meal_plan` is free text with default `none` (`api/migrations/0013_rooms.sql:45`, `0024_rate_plan_templates.sql:11`). The API and chain plans set it (`api/internal/rooms/handlers.go:299-316`, `api/internal/chain/chain.go:54-56`, `web/src/routes/(app)/setup/chain-plans/+page.svelte:167`).

I found no meal control in `prices/plans/+page.svelte` and no meal text on the guest booking page. No code turns an included breakfast into a count.

### Guest side

- Booking shows extras as checkboxes at quantity 1 (`web/src/routes/book/[slug]/+page.svelte:169`, `:535-541`). The server lists them with `ListFor` and adds them with `Add` (`api/internal/guestbooking/guestbooking.go:339`, `:420`). The limit is 10 extras, 10 of each (`:942`).
- The manage page already adds extras during a stay (`web/src/routes/book/[slug]/manage/+page.svelte:109-112`, `:202-208`). The server allows pending, confirmed and checked-in stays, 1 to 10 each (`api/internal/guestbooking/manage.go:421-445`).
- That order has no date, time, note or cancel, and I saw no repeat-tap protection in it.
- Guest chat exists (`api/internal/guestbooking/chat.go:89`). Keep orders out of it, because chat text cannot be counted.

### Folio, tax and invoices

- Extra lines are added by `folio.AddLine` with `auto = false` and no `night` (`api/internal/folio/folio.go:160`), so rebuilds keep them (`:73`).
- `tax_rule` accepts `applies_to = 'extra'` (`api/internal/folio/handlers.go:426`), but the folio only reads `all` and `room` rules and taxes room totals (`folio.go:79`). Extra-only tax rules do nothing today.
- Invoices treat line amounts as VAT-inclusive. Lines without a night get the single hotel VAT rate (`api/internal/invoices/invoices.go:241-249`). Food cannot have its own rate. I did not check which rate the law requires for food.
- `folio.sync` removes only automatic lines (`folio.go:73`), so a cancelled stay keeps its food lines. I found no route that deletes a line.

### Other parts

- Housekeeping tasks allow 4 kinds (`api/migrations/0016_housekeeping.sql:8`), with one open task per room, day and kind (`:17`). They cannot store several food orders, so do not reuse them. Housekeeping must never see prices (`api/internal/housekeeping/housekeeping.go:1-2`).
- `notify.Send` can tell staff about a new in-stay order (`api/internal/notify/notify.go:44`).
- The forecast is monthly revenue (`api/internal/forecast/forecast.go:30`). It does not count meals or goods.
- The forecast's extras figure filters on `folio_line.night` (`api/internal/forecast/handlers.go:103`). Extra lines have no night, so it likely leaves them out. I read this in code and did not test it.
- The pricing engine sets room prices. Food packages need no change there.
- Profit sums `extra` folio lines and applies one cost percent (`api/internal/profit/profit.go:421-431`).

## Roles and menus

No kitchen or food role exists. The 5 roles are at `api/internal/access/roles.go:17`, and `extras.manage` is already owner and manager only (`:69`).

| Need | Permission |
| --- | --- |
| Set up packages | Existing `extras.manage` |
| Order for a guest | Existing sell permissions |
| See who ordered what | New `orders.view` for owner, manager, front desk. `reservations.view` also includes revenue |
| Kitchen and shopping views | New `kitchen.view` for the same 3 roles |

If cooks must sign in, you need a sixth role. That changes role checks in the database (`0001_tenancy.sql:42`, `0002_sessions.sql:10`, `0008_invites_and_resets.sql:12`, `0017_alerts.sql:14`, `0018_notes.sql:31`), plus `roles.go`, `nav.ts` and spec 01. Start with the permission unless cooks need their own sign-in.

Add one "Meals" item at `/meals` to the "More" lists in `web/src/lib/nav.ts`, because phone menus have at most 5 items. It also has to go in `areas` (or `moreGrouped` hides it), `tabs` and `built`. Update the expected lists in `web/src/lib/nav.test.ts:37-42`.

## Data model additions

All new tables need `organization_id`, composite foreign keys, forced row-level security and an isolation test.

| Change | Contents |
| --- | --- |
| `extra`, new columns | `category` (breakfast, in_room, dining, lunch, anniversary, birthday, other), `description`, `meal_slot`, `order_cutoff_hours`, `vat_percent` (null means hotel rate) |
| `extra_scope` | `extra_id` with `room_type_id` or `room_id`. No rows means all rooms |
| `meal_order` | reservation, extra, folio line (null when included in the rate), service date, slot, portions, note for allergies, status, who ordered (null means guest) |
| `ingredient` | name, unit, pack size, cost |
| `recipe_line` | extra, ingredient, quantity per portion as a whole number of thousandths |
| `folio_line.vat_percent` | Rate copied at sale time, read by invoices |

Order status needs only `ordered`, `served` and `cancelled`. Add "preparing" if the kitchen asks for it.

Three rules to settle before the migration:

1. Breakfast for the night of 3 December is served on 4 December. Lunch and dinner dates need a choice from the guest.
2. Included breakfasts should be counted from booked stays when the kitchen page loads, so date changes need no sync.
3. Copy the meal plan onto the booking, because a later rate plan edit would otherwise change meals already sold.

Room scope applies to `room_id` only after a room is assigned. Website guests book a room type, so the booking page can show type packages only.

## Screens

| Screen | Change |
| --- | --- |
| `/extras` (444 lines) | Category, rooms it applies to, cutoff, recipe |
| Prices, Plans | Meal plan control |
| Booking page | Packages for the chosen room type, with date and note |
| Manage page | Order by date and time, list of own orders, cancel before cutoff |
| `ReservationPanel.svelte` (605 lines) | Orders list and date picker. Put it in a new component beside `:404-409` |
| Today | Count of today's orders, if you want it |
| New `/meals`, Orders tab | Who ordered what, by day and room |
| New `/meals`, Kitchen tab | Portions per day, slot and dish, with room numbers and allergy notes, no prices, printable |
| New `/meals`, Shopping tab | Ingredients to buy for a date range |

Guest text exists in 11 languages under `web/messages/guest.*.json`, so new guest strings go in all of them.

## Forecast of ingredients

Buy quantity is expected portions times recipe quantity, rounded up to pack size. Expected portions are the sum of:

1. Orders already placed.
2. Included meals for booked guests.
3. Late orders, estimated from the average per guest-night on the same weekday over the last 8 weeks.

Show the 3 parts separately. With under 4 weeks of history, show only parts 1 and 2. The design spec excludes machine learning, and this needs none. Stock on hand and waste are left out because you did not ask for them.

## Long stay build

The plan is `docs/superpowers/plans/2026-11-30-long-stay.md`. Slices 1 and 2 are merged.

- Task 9 (`:98`) adds `recurring_charge` and a `per_month` unit. Monthly breakfast should use these for money, with `meal_order` or the computed count for the kitchen.
- Task 4 (`:71`) puts folio lines into billing periods. Food orders on a long stay need a period too, or monthly bills miss them.
- Task 6 (`:81`) issues monthly statements, so cancelling a billed meal needs a correction on a later line.
- `extras.Add` refuses quantities above 1,000 (`handlers.go:303`). A per-person-night breakfast for 3 guests over 365 nights is 1,095 and fails.
- Migrations 0331 to 0338 are reserved for long stay, and the database tool refuses a lower number after a higher one. Number these at merge time. If this feature merges first with 0340, renumber the long stay migrations.
- Both builds change `folio_line`, `extras`, the stay panel, the manage page and `nav.ts`. Build slices 1 and 2 below after long stay Task 4, or agree the folio columns first.

## Build slices

Write each test first and watch it fail.

| Slice | Scope | Go tests | Web tests |
| --- | --- | --- | --- |
| 1. Catalog | New `extra` columns, `extra_scope`, `/extras` form | Scope filters by type and room. Other hotel's room is refused. Front desk cannot edit | Vitest form. Playwright owner adds a breakfast |
| 2. Orders at the desk | `meal_order`, created in `post`, stay panel | One order per service date. Date outside stay refused. Package sale creates orders | Playwright front desk orders dinner |
| 3. Cancel and tax | Remove line, cancel with stay, VAT rate per line | Cancelled stay drops unserved orders and charges. Invoiced line cannot be removed. Invoice splits 2 rates | Playwright cancel from panel |
| 4. Guest booking and manage | Dates, cutoff, own orders | Cutoff in hotel time. Repeat tap makes one order. Link shows only own stay | Playwright at 390 pixels |
| 5. Orders and kitchen views | Permissions, `/meals`, included meals | Breakfast on the morning after. Counts skip cancelled stays. Kitchen response has no prices. Revenue gets 403 | `nav.test.ts`, Playwright print view |
| 6. Recipes and shopping | `ingredient`, `recipe_line`, forecast | Pack rounding. Weekday average. Short history gives no estimate | Playwright shopping list |

Slice 5 also needs slice 3, or the kitchen counts meals for cancelled stays.

## Risks

- Allergy notes are health data about a guest. Show them to the kitchen and desk only, and include them in guest erasure.
- Charges for food that was never served stay on the bill until slice 3 exists.
- Stay date changes do not rescale extra lines or move orders. Slice 2 has to flag or move orders outside the new dates.
- Existing `per_person_night` breakfast sales have no orders, so they are missing from kitchen counts unless you backfill.
- Cancellations made with a negative adjustment line leave `extra_sale` unchanged, so reports would overstate sales.
- Extras are priced per seller, and a source with no matching seller pays the base price (`api/internal/extras/price.go`).

## Questions for the owner

1. Do cooks sign in themselves, or does a manager print the kitchen list?
2. Is an anniversary or birthday package a fixed item, or does the guest choose things inside it?
3. Are in-stay orders paid at checkout through the folio, or when ordered?
4. Does food need its own VAT rate in your market?
