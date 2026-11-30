# Room Packages, Meals and Kitchen Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans, task by task. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Release 1 lets the hotel sell meals and occasions, tells the kitchen what and how much to cook and buy, and controls food spending. Release 2 sells meals to guests online and shows the owner the margin.

**Architecture:** Packages are `extra` rows with parts, so pricing, folio (the guest's bill) posting and `extra_sale` stay shared. A new package `api/internal/meals` owns dishes, orders, counts, closing, buying and approvals. Included meals are counted from booked stays when a page loads, and only chosen or ordered meals are stored as `meal_order` rows.

**Tech Stack:** Go API with PostgreSQL FORCE row-level security, goose migrations, SvelteKit with Svelte 5, Vitest, Playwright.

**Spec:** `docs/research/room-packages/proposal.md`, with `rulings.md` winning over it. Code map in `codebase-fit.md`. Screens in `board-list.md` and `build/project/{setup,daily,buying,owner-guest}/rp-<ID>-*.html`. Test numbers in `facts.md`.

## Global Constraints

- Strict TDD. Watch each test fail for the right reason before writing code, and report the results.
- Every new table follows `0014_reservations.sql` with `organization_id`, composite foreign keys, FORCE row-level security and a `<table>_isolation` policy. Its slice adds a `Test<Table>OtherOrganizationSeesNothing` test.
- The kitchen role never receives selling price, margin, budget, guest money, guest names or contacts, in any response, print, email or notification. Kitchen responses are their own Go structs, not trimmed desk structs.
- Kitchen responses carry no free text typed about a guest (order note, setup note, reasons), because it can contain a name. People show as "205, guest 2".
- Front desk never receives ingredient cost, margin or budget. Housekeeping receives room, time and setup note only.
- Every kitchen route has a test that seeds a named guest with a phone, an email and a priced order, then searches the whole response body for them.
- Every rule is a setting with a default from a country pack (`api/internal/meals/packs.json`). Unknown countries use `Generic`, and Save is never blocked.
- Money is `bigint` in the smallest unit. Rows that carry money are never deleted, so corrections are reversing lines. Dates are property-local (`booking.HotelToday`).
- Booking copies the room offer and meal plan, so later edits change nothing sold. Sales and purchases keep the cost of their day.
- Do not change the `extra.unit` check, because long stay Task 9 changes it.
- Screens use `PageHeader`, `Section`, `DataTable`, `FilterChips`, `Segmented`, `SidePanel`, `Dialog`, `EmptyState` and `StatusBadge`, Lucide icons and dates like "Dec 1".
- Every screen has loading, error with Retry, empty and no-access states. It is checked at 390, 744 and 1280 with no sideways scroll, 44px touch targets and `npx --no-install @enmera/ai-design-check` on changed files.
- Look at merged screens in Neo and send screenshots.
- Never touch ports 5300 and 8200 or database `hotel_pms_local`. No push or deploy without the owner's yes.
- Allergy screens claim no safety. Unchecked tax or allergen rules say "check with a local professional".

## Review Focus

- A repeat tap or two staff acting together must not create 2 orders, 2 folio lines or 2 purchases.
- Cancelled, no-show and moved stays must leave the kitchen counts and the buy list.
- Splitting a purchase or an order must not get under an approval limit.
- Unanswered or rejected large orders must not be cooked, bought or charged.
- Folio, invoice and `extra_sale` totals must still agree after a reversal.
- Allergy data must be erased with the guest (`guestprofile.go`).

## Migrations

Long stay is being built at the same time and owns 0335 to 0339. This plan starts at 0400.

| Migration | Task | Migration | Task |
| --- | --- | --- | --- |
| 0400 kitchen role | 1 | 0407 reservation meals | 9 |
| 0401 meal settings | 2 | 0408 occasions | 10 |
| 0402 dishes | 3 | 0409 served and closed | 12 |
| 0403 packages | 4 | 0410 order changes | 13 |
| 0404 room offers | 5 | 0411 purchases | 15 |
| 0405 meal orders | 6 | 0412 budget and rules | 16 |
| 0406 dietary needs | 7 | 0413 approvals | 17 |

Risks of allowing missing versions (Task 0):

- Existing databases can run 0336 after 0400, while fresh ones run it before. Migrations from the 2 builds must work in both orders, so neither may rewrite a constraint or column the other changes.
- Goose no longer stops a late migration with a low number. Reviewers check that new files do not depend on a higher number.
- Rolling back follows the applied order, which can differ between databases.
- Task 0 must be merged before any 04xx file reaches a database that is kept.

## Hot files

These files are touched by many tasks. Add lines only, do not reorder, and rebase before merging.

| File | Tasks |
| --- | --- |
| `api/internal/meals/handlers.go` (one `h.mountX(mux)` line per task) | 2, 3, 6 to 12, 14 to 18, 20 to 22 |
| `api/internal/app/matrix_test.go` (route rows) | every task with a new route |
| `web/messages/en.json` | every task with a screen |
| `api/cmd/e2e/demo.go` (sample data from `facts.md`) | 3, 4, 5, 6, 9, 12, 15, 16 |
| `api/internal/folio/folio.go`, `longstay.go`, `api/internal/invoices/invoices.go` | 6, 13 |
| `api/internal/extras/handlers.go`, `price.go` | 4, 6, 19 |
| `web/src/routes/(app)/extras/+page.svelte` | 4, 5 |
| `web/src/lib/booking/ReservationPanel.svelte` (mounts `MealsBlock` once) | 6 |
| `web/src/routes/(app)/today/+page.svelte`, `web/src/lib/today/OwnerToday.svelte` | 10, 17 |
| `api/cmd/server/main.go` (sweeper) | 10, 17 |
| `web/messages/guest.*.json` (11 languages), `web/src/routes/book/[slug]` | 19, 20 |

`api/internal/access/roles.go` changes only in Task 1, and `web/src/lib/nav.ts` only in Tasks 1 and 16.

## Order and parallel work

Tasks in one wave can run at once, each in its own worktree. When 2 of them add a migration, the lower number merges first.

| Wave | Tasks | Needs | Release |
| --- | --- | --- | --- |
| A | 0, 1 (merge 0 first) | nothing | 1 step 1 |
| B | 2, 3 | A | 1 step 1 |
| C | 4 | 2, 3 | 1 step 1 |
| D | 5, 6 | 4 | 1 step 1 |
| E | 7, 9 | 5, 6 | 1 step 1 |
| F | 8, 10, 11 | 7, 9 | 8 in step 1, 10 and 11 in step 2 |
| G | 12 | 11 | 1 step 2 |
| H | 13, 14 | 12 (13), 9 (14) | 13 in step 2, 14 in step 3 |
| I | 15 | 14 | 1 step 3 |
| J | 16 | 15 | 1 step 3 |
| K | 17 | 13, 16 | 1 step 3 |
| L | 18 | 12, 17 | 1 step 3 |
| M | 19, 21, 22 | Release 1 | 2 |
| N | 20 | 19 | 2 |

Step 1 is dishes, packages, offers and orders. Step 2 is kitchen screens, closing and changes. Step 3 is buying, budget and approvals.

## Release 1, step 1

### Task 0: Accept lower-numbered migrations

**Files:** modify `api/internal/db/migrate.go`, `api/internal/db/testdb/testdb.go`; create `api/internal/db/migrate_test.go`.
**Produces:** `db.MigrateFS(ctx, url string, fsys fs.FS) error`; `Migrate` calls it with `migrations.FS`; it runs `goose.UpContext(ctx, sqlDB, ".", goose.WithAllowMissing())`. `testdb.MigratorURL(pool) string`.
- [ ] Go `TestMigrateAppliesALowerVersionAfterAHigherOne`: on a `testdb.New` database, run an `fstest.MapFS` with version 9003, then one with 9002 and 9003. The 9002 table must exist. It fails first with the goose missing-migration error.

### Task 1: Kitchen role, permissions and Meals shell (0400)

**Files:** `api/migrations/0400_kitchen_role.sql` (role checks from 0001, 0002 and 0008), `access/roles.go`, `access/middleware.go` (view-as message), `app/matrix_test.go`, `access/access_test.go`, `web/src/lib/nav.ts` and test, the invite and staff screens, `today/roles.ts`, `shell/counts.ts`; stub pages `web/src/routes/(app)/meals/{+page,orders/+page,dishes/+page,buy/+page}.svelte`; `meals/handlers.go` with an empty `Mount`, added in `app/app.go`.
**Produces:** `access.Kitchen = "kitchen"` and these permissions.

| Permission | Roles |
| --- | --- |
| `kitchen.view` | owner, manager, front desk, kitchen |
| `kitchen.close`, `dishes.edit`, `buying.use` | owner, manager, kitchen |
| `dishes.view` | owner, manager, front desk, kitchen |
| `orders.view`, `orders.edit` | owner, manager, front desk |
| `meals.setup`, `budget.view`, `food.approve` | owner, manager |
| `budget.edit` | owner |

The kitchen also gets `duty.clock` and nothing else. Its menu is Meals Today, Dishes, Buy, with My shift under More. Other roles get "Meals" under More.
- [ ] Go `TestKitchenCanOpenOnlyItsOwnRoutes`, `TestOwnerCanInviteACook`, `TestKitchenNotificationsAndMeCarryNoGuestData`.
- [ ] Vitest `kitchen lands on Meals Today and sees no Orders tab`. Update the expected menu lists in `nav.test.ts`.

### Task 2: Meal settings and meal times (0401)

**Files:** create `meals/settings.go`, `meals/packs.json`, `0401_meal_settings.sql`, `web/src/lib/meals/MealTimesPanel.svelte` (A9), opened from the Meals stub page and kept there by Task 11.
**Produces:** tables `meal_slot`, `meal_settings`; `meals.Settings(ctx, tx, property) (Rules, error)`; `GET`, `PUT /api/meals/settings`.
Defaults: breakfast 06:30 to 10:00 closing 00:00, lunch 11:30 to 14:00 and dinner 18:00 to 21:30 closing 3 hours before, late-cancel and no-show charge 100%, market days none, children count for breakfast on, front desk accepts requests off, kitchen sees cost on, allergen list from the pack.
- [ ] Go `TestUnknownCountryGetsGenericMealTimes`, `TestAChangedMealTimeSurvivesThePackDefault`, `TestOnlyOwnerOrManagerSavesMealSettings`.
- [ ] Vitest `unsaved meal times say Not saved yet`.

### Task 3: Ingredients and dishes (0402)

**Files:** `meals/dishes.go`, `0402_dishes.sql`, `meals/dishes/+page.svelte`, `web/src/lib/meals/DishEditor.svelte` (A1 to A3).
**Produces:** `ingredient` (food or other item, unit, pack size, unit cost, grade, quality note), `dish` (allergens, allergens recorded, tags, photo, in use), `recipe_line` (quantity per portion in thousandths); `meals.DishCost(ctx, tx, property, dish) (int64, error)`; `GET`, `POST`, `PATCH /api/meals/dishes` and `/api/meals/ingredients`.
- [ ] Go `TestDishCostOfPhoBoIs210`, `TestFrontDeskDishResponseHasNoCost`, `TestKitchenSeesNoCostWhenSwitchedOff`, `TestNoneOfTheseDiffersFromNotRecorded`, `TestAnotherHotelsIngredientIsRefused`.
- [ ] Playwright `web/e2e/meals-dishes.spec.ts`: a cook creates a dish with 4 ingredients in 14 taps at 744.

### Task 4: Packages on extras (0403)

**Files:** `meals/packages.go`, `0403_packages.sql`, `extras/price.go`, `extras/handlers.go`, the extras page, `web/src/lib/meals/PackageEditor.svelte` (A6, A5 tab).
**Produces:** `extra` columns `category`, `price_model` (included, person_night, order, stay), `meal_slot`, `cutoff_hours`, `notice_hours`, `description`, `photo`; tables `extra_scope` (no rows means all rooms), `package_part` (dish, pick-1 group or item with cost, quantity, day, default, price share, `vat_percent`, null meaning the hotel rate). The price check becomes `price >= 0`, and the API requires more than 0 unless included. `ListFor` leaves out extras with parts. Tabs "Packages and extras", "Room offers", "Seller packages".
- [ ] Go `TestAnniversaryDinnerCosts2592`, `TestScopeFiltersByRoomTypeAndRoom`, `TestPackagesWithDishesStayOffTheOldBookingList`, `TestFrontDeskCannotEditAPackage`, `TestPartPriceSharesMustAddUp`.
- [ ] Vitest for the editor. Playwright: owner adds a breakfast package in 10 taps.

### Task 5: Room offers (0404)

**Files:** `meals/offers.go`, `0404_room_offers.sql`, `web/src/lib/meals/OfferEditor.svelte` (A5, A7), the extras page.
**Produces:** `room_offer` (base rate plan, room types, added price per person night or per stay, sale dates, minimum nights, on sale), `room_offer_item` (package, every night or arrival, time); `meals.OfferQuote(ctx, tx, offer, stay) (Quote, error)`. Daily prices and cancellation come from the base plan.
- [ ] Go `TestAnniversaryNightTotals14500For1Night`, `TestOfferMarginIs60Percent`, `TestOfferOutsideSaleDatesOrMinimumNightsIsNotOffered`.
- [ ] Playwright: manager creates an offer in 10 taps.

### Task 6: Staff meal orders and tax per line (0405)

**Files:** `meals/orders.go`, `0405_meal_orders.sql`, `folio/folio.go`, `invoices/invoices.go`, `extras/handlers.go`, `web/src/lib/meals/MealsBlock.svelte` (B3), `ReservationPanel.svelte`.
**Produces:** `meal_order` (reservation, package, dish, date, slot, portions, source, status ordered, served, cancelled or waiting, folio line, entered by, late reason, idempotency key), `folio_line.vat_percent` copied at sale; `meals.Order(ctx, tx, OrderInput) ([]uuid.UUID, error)` posting through the `extras` sale path; `POST /api/reservations/{id}/meals`, `GET` the same.
- [ ] Go `TestOneOrderPerServiceDate`, `TestADateOutsideTheStayIsRefused`, `TestALateOrderNeedsAReason`, `TestTheSameKeyTwiceMakesOneOrder`, `TestInvoiceSplitsTwoVatRates`, `TestFrontDeskOrderResponseHasNoCostOrMargin`.
- [ ] Playwright: front desk adds a meal in 6 taps.

### Task 7: Dietary needs and allergy check (0406)

**Files:** `meals/diet.go`, `0406_diet.sql`, `meals/orders.go`, `guestbooking/guestprofile.go`, `MealsBlock.svelte` (B17).
**Produces:** `reservation_diet` (person number, not asked, none or allergens, confirmed by and at); `meals.Conflicts(ctx, tx, reservation) ([]Conflict, error)`; `PUT /api/reservations/{id}/diet`; a notification to the desk for a late allergy.
- [ ] Go `TestGlutenGuestConflictsWithEggsAndBread`, `TestAnUnrecordedDishNeedsConfirmation`, `TestARecipeChangeRunsTheCheckAgain`, `TestForgettingAGuestErasesDietaryNeeds`, `TestHousekeepingCannotReadDietaryNeeds`.

### Task 8: Orders screen

**Files:** `meals/list.go`, `meals/orders/+page.svelte` (B1, B2).
**Produces:** `GET /api/meals/orders?from=&to=` with `needsYou` (allergy conflicts, 3 not asked, occasions due, late, outside stay dates, no meal plan) and paged rows by meal time. Actions are cancel, replace dish and open stay. Task 12 adds served and no-show.
- [ ] Go `TestNeedsYouListsAChannelBookingWithNoMealPlan`, `TestKitchenGets403OnOrders`.
- [ ] Playwright `meals-orders.spec.ts` at 390 and 1280.

### Task 9: Included meals and selling an offer at the desk (0407)

**Files:** `meals/counts.go`, `0407_reservation_meals.sql`, `booking/booking.go`, `booking/handlers.go`, `web/src/lib/booking/BookingDialog.svelte` (B16), `prices/plans` and `setup/chain-plans` pages.
**Produces:** `meal_plan_package` (rate plan meal plan, package, default dish), `reservation_meal` (copy taken at booking); `meals.Counts(ctx, tx, property, from, to) ([]Count, error)` with date, slot, dish, room, included and ordered. Breakfast falls on the morning after each night. Included lunch and dinner fall on each night's date. A chosen dish replaces 1 included default.
- [ ] Go `TestBreakfastForTheNightOfDec3IsServedDec4`, `TestTuesdayBreakfastCounts14As752`, `TestCancelledStaysAreNotCounted`, `TestEditingAPlanLeavesSoldMealsUnchanged`, `TestSellingAnOfferCreatesItsOccasionOrder`, `TestChildrenFollowTheSetting`.

## Release 1, step 2

### Task 10: Occasions (0408)

**Files:** `meals/occasions.go`, `0408_occasions.sql`, `cmd/server/main.go`, the today page (B20), the rooms page and My rooms (B21).
**Produces:** staff owner, setup note, reminder and done mark per occasion order; `meals.RunSweeper(ctx, pool, every)`; "Meals today" line.
- [ ] Go `TestAReminderIsSentOnceAfterARestart`, `TestAnOrderInsideNoticeNeedsAReason`, `TestHousekeepingOccasionHasNoMoneyOrContact`.

### Task 11: Kitchen Today, cook view and print

**Files:** `meals/kitchen.go`, `meals/+page.svelte`, `web/src/lib/meals/{CookView,PrintSheet}.svelte` (B4, B5, B8).
**Produces:** `GET /api/meals/kitchen?date=&slot=` with next meal preselected, allergy block, dish totals as "6 included, 1 ordered", rooms, waiting portions apart ("Waiting, do not cook yet"), booked portions by date range, changes since a time.
- [ ] Go `TestKitchenResponseHasNoNamesContactsOrPrices` (cook view and range), `TestWaitingPortionsAreNotInTheCookTotal`, `TestTheNextMealIsPreselectedInHotelTime`.
- [ ] Playwright `meals-kitchen.spec.ts` with print view at 744, and a date change moves the counts.

### Task 12: Serve, close meal and history (0409)

**Files:** `meals/serve.go`, `0409_meal_close.sql`, `web/src/lib/meals/{ServeView,CloseMealPanel}.svelte` (B6, B7), `web/src/lib/meals/History.svelte` (C3).
**Produces:** `meal_served`, `meal_close`, `meal_close_dish` (counted or as booked, included, ordered, served, walk-ins, left over); `POST /api/meals/serve`, `/undo`, `/no-show`, `/close`; `GET /api/meals/history`. Closing changes no bill.
- [ ] Go `TestSaveCountedKeepsPho6Eggs3Fruit2`, `TestCloseAsBookedIsMarkedAnEstimate`, `TestUntickedRoomsStayNotRecorded`, `TestASecondCloseShowsWhoClosed`, `TestClosingChangesNoFolio`.
- [ ] Playwright: tick a room in 1 tap and close a meal at 390.

### Task 13: Date change, cancel, no-show and reversals (0410)

**Files:** `meals/changes.go`, `0410_order_changes.sql`, `booking/{booking,stay,reschedule}.go`, `folio/{folio,longstay}.go`, `invoices/invoices.go`, the refund review screen (B18).
**Produces:** `meals.OnStayChanged(ctx, tx, reservation, now) error` called from every stay change path; reversing folio line and negative `extra_sale` row under the existing refund limits; long stay charges post 1 line per billing period.
- [ ] Go `TestCancelledStayDropsUnservedOrdersAndCharges`, `TestLateCancelKeepsTheSetCharge`, `TestMovedDatesPutOrdersInNeedsYou`, `TestCancelAfterTheCutoffNeedsStaff`, `TestARoomMoveKeepsOrdersAndFlagsARoomOnlyPackage`, `TestAnIssuedBillIsCorrectedOnALaterLine`, `TestAReversalLowersExtraRevenue`.
- [ ] Playwright: manager keeps or reverses a no-show charge with a reason.

## Release 1, step 3

### Task 14: Buy list

**Files:** `meals/buylist.go`, `meals/buy/+page.svelte` (B10, B11).
**Produces:** `meals.BuyList(ctx, tx, property, from, to, onShelf) ([]Line, error)`: booked portions times quantity, minus shelf stock, rounded up to packs, flowers and other items included. `GET /api/meals/buy`. Print and Share.
- [ ] Go `TestBuyListForNov30MatchesFacts` (16 lines, 114.00), `TestShelfStockLowersThePacks`, `TestUnchosenPortionsUseTheDefaultDish`, `TestKitchenBuyListHasNoBudgetOrPrice`, `TestBuyListAsksForRecipesOnDishesWithNone`.

### Task 15: Record a purchase (0411)

**Files:** `meals/purchase.go`, `0411_purchases.sql`, `web/src/lib/meals/RecordPurchase.svelte` (B12).
**Produces:** `purchase`, `purchase_line` (item, expected and actual quantity and price), kitchen names list in settings, receipt photo, "Use this price", reason; `POST /api/meals/purchases`. The buyer's name is picked and not verified by a PIN.
- [ ] Go `TestRecordingBrisketAt1400Totals7200`, `TestUseThisPriceMovesPhoFrom210To240`, `TestAPastPurchaseKeepsItsCost`, `TestTheSameKeyTwiceRecordsOnePurchase`, `TestANameOutsideTheListIsRefused`.
- [ ] Playwright: record 13 lines with 1 changed price at 390.

### Task 16: Budget and approval rules (0412)

**Files:** `meals/budget.go`, `meals/rules.go`, `0412_food_budget.sql`, `setup/food/+page.svelte` (A10) and its Setup tab (this task adds that one `nav.ts` line).
**Produces:** `food_budget`, `approval_rule` (week and month limit, approver, stand-in); `meals.Check(ctx, tx, property, Spend) (Need, error)` using running totals.

| Setting | Default |
| --- | --- |
| Budget period | month, no amount, screen says it is not checked |
| Money limits | Off |
| Large order | 20 portions a week, 40 a month, by manager |
| Dish cost change | 10%, by owner |
| Margin floor | 40%, by owner |
| Answer time | 24 hours |
| Large order lapse | 12:00 on the last market day before the meal |

- [ ] Go `TestSplitPurchasesStillPassTheWeekLimit`, `TestPurchasesCountInTheMonthTheyArePaid`, `TestNoBudgetMeansNoBudgetCheck`, `TestManagerReadsButCannotEditTheBudget`, `TestKitchenGets403OnBudget`.

### Task 17: Approval requests (0413)

**Files:** `meals/approvals.go`, `0413_approvals.sql`, calls from `orders.go`, `purchase.go`, `dishes.go`, `offers.go`; `web/src/lib/meals/ApprovalPanel.svelte`, `OwnerToday.svelte`, the today page, the buy page, the offer editor (B13 to B15, B19, A8).
**Produces:** `approval_request` (kind, figures, approver, stand-in, deadline, decision, reason); `POST /api/meals/approvals/{id}/approve|reject`; email and Today entry; the sweeper from Task 10 passes unanswered requests on; "Buy now" and "Wait" groups.
Rules: nobody approves their own request, the owner's own actions need none, rejection needs a reason, and held lines stay held at a month change.
- [ ] Go `TestBuyNowIs6900WhileTheOwnerDecides`, `TestUnansweredPassesToTheStandInAndBuyNowGrows`, `TestARequesterCannotBeTheStandIn`, `TestLargeOrderWaitingIsNotCookedBoughtOrCharged`, `TestLapsedLargeOrderGoesToNeedsYou`, `TestBuyingAHeldLineNeedsAReasonAndFlagsTheOwner`, `TestOldOfferPriceStaysOnSaleBelowTheFloor`, `TestAWaitingDiscountKeepsTheFullPrice`, `TestKitchenSeesDecideByButNoBudgetFigure`.
- [ ] Playwright `meals-approvals.spec.ts`: owner approves in 3 taps at 390.

### Task 18: Closed meals and logs in Reports

**Files:** `meals/reports.go`, `money/reports/+page.svelte`, `web/src/lib/meals/FoodLog.svelte` (C4), with the C3 history from Task 12.
**Produces:** closed meals ("72 of 87 closed, 58 counted"), booked portions, purchases, approvals log, CSV export; revenue role gets none of it.
- [ ] Go `TestCountedAndAsBookedAreReportedApart`, `TestRevenueRoleGets403OnFoodLogs`.

**Release 1 gate:** run all Go, Vitest and Playwright tests, walk the `facts.md` day in Neo for each role, and get the owner's yes.

## Release 2

### Task 19: Guests book room offers

**Files:** `guestbooking/guestbooking.go`, `meals/guest.go`, `book/[slug]` pages, guest messages (C5, C7, C10).
**Produces:** offers beside the plain price, dish choice per day, allergens with a consent line, total with taxes and cancellation rule before Confirm.
- [ ] Go `TestGuestOfferResponseHasNoCostOrMargin`, `TestBookingAnOfferCopiesIt`, `TestASoldOutDishIsRefusedOnSave`.
- [ ] Playwright at 390, plus right to left: 3 taps and 1 per dish.

### Task 20: Guests order, staff accept or decline

**Files:** `guestbooking/manage.go`, `meals/guest.go`, manage page, guest emails, Orders screen, inbox (C8, C9, B22).
**Produces:** own orders, Add by date, cancel until cut-off, "needs approval" and daily limit per package, accept and decline, dish names per language.
- [ ] Go `TestAGuestLinkShowsOnlyItsOwnStay`, `TestOrderingAfterCutoffIsRefused`, `TestARepeatTapMakesOneOrder`, `TestSoldOutOverrideNeedsAReason`.

### Task 21: Food report

**Files:** `meals/foodreport.go`, `web/src/lib/meals/FoodReport.svelte`, reports page (C1, C2).
**Produces:** spend against budget, sales, ingredient cost and estimated margin by package and offer; included meals cost only; unclosed meals use booked portions.
- [ ] Go `TestNovemberReportMatchesFacts` (sales 2,630.00, cost 804.78, spend 930.00), `TestNoEarlierMonthSaysFirstMonth`.

### Task 22: Offline cook view

**Files:** `web/src/lib/meals/offline.ts`, the cook and serve views (B9), the queue pattern in `lib/housekeeping`.
**Produces:** cached counts with "as of" time, queued served ticks, health data cleared at sign-out.
- [ ] Vitest `queued ticks are sent once`, `sign-out clears cached allergy data`. Playwright offline at 390.

## Left out

Release 3 expected counts, stock levels, supplier accounts, nutrition, point of sale, online payment for in-stay orders and added sales tax are not in this plan.
