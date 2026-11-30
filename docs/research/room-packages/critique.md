# Critique of the room packages proposal

Written 2026-11-30 against `proposal.md`. I ran no app and no tests. Line numbers are lines of `proposal.md`.

The proposal is not ready to build. The kitchen cannot get dish counts for included meals, and the served record cannot feed a per-dish forecast.

## Where each thing you asked for lands

| Asked for | Release | Gap |
| --- | --- | --- |
| Packages per room | 1 | Single-room packages are hidden from website guests |
| Breakfast, food, dining, lunch, anniversary, birthday, other | 1 | Occasion rules wait for release 2 (O6) |
| Set up by manager and owner | 1 | None |
| Listed for guests to book or order | 2 | Release 1 also removes food from today's guest lists (O5) |
| Who ordered what | 1 | Included meals have no order row (O1) |
| Kitchen knows how much and what to cook | 1 | "What" is missing for included meals (O1) |
| No waste | 3 | Leftover entry is stored in 1, shown in 3 |
| History | 3 | Release 1 collects data that nobody can read (O8) |
| Forecast of what to buy | 3 | Pushed too late, and its inputs are missing (O2, O3) |

## Blockers

### O1. Included meals have no dishes
- Line 56 says "Meal plan on the rate plan, copied to the booking, counted from stays".
- Nothing links "breakfast" or "half board" to a package or dish. `package_part` belongs to `extra`, and `reservation` stores only the plan name (line 350).
- The cook sees "14 breakfasts" and no eggs or pho count. In release 1 guests cannot choose, so choice packages show "Not chosen" (line 356).
- Alternative: each meal plan points to one package per meal time, with a default dish. Staff change only the exceptions.
- Verdict: CHANGE.

### O2. The served record has no dish
- Line 83 says "Expected count per dish from served history".
- `meal_served` stores "Stay or walk-in, date, meal time, quantity, who, when" (line 348), with no dish. Line 171 also says "the typed total is the record".
- One total mixes included, ordered and walk-in diners. The included show-up rate on line 370 cannot be worked out from it, and past dish choices (line 372) do not exist.
- Alternative: close a meal with one served number per dish, prefilled from the plan, plus one walk-in number.
- Verdict: CHANGE.

### O3. The shopping list can be wrong without telling the cook
- Line 258 warns only that "3 dishes have no ingredients".
- Unchosen portions have no dish (line 372), so they add no ingredients. Walk-ins have no dish either. A cook who trusts the list buys too little for Saturday.
- Wrong amounts, trim loss and unit mistakes are not detected. Nobody has tested whether a small hotel will type recipes, and `market.md` section 6 calls the evidence thin.
- Alternative: ship a booked-portions list per dish first, which needs no ingredients. Add the shopping list with "covers 11 of 14 portions" on top, and split unchosen portions by the default dish.
- Verdict: CHANGE.

### O4. History forgets what was booked
- Line 356 says "Included meals are counted from stays when the screen loads".
- `meal_day` stores "closed, served total, left over" (line 349), with no booked or entitled number.
- A later date change, cancel or early check-out rewrites last month's "served against booked". The owner changes the menu on figures that moved.
- Alternative: closing a meal saves booked, entitled and served per dish.
- Verdict: CHANGE.

### O5. Release 1 takes food sales away from guests
- Line 66 says "Release 1 also hides food packages from today's guest extras lists".
- Guests can add extras today (`manage/+page.svelte:109`). After release 1 they cannot add dinner until release 2.
- Existing extras have no category yet, so the system cannot tell which ones are food.
- Alternative: keep today's lists until dated ordering replaces them, or ship dated guest ordering in release 1.
- Verdict: CUT line 66.

### O6. A missed tick can charge a guest
- Line 387 says "Marked at close. Charge stays by default, and the setting can change it". Line 171 allows "Closing without ticking rooms".
- Lan closes breakfast on a phone with a typed total. Every unticked order can then read as no-show, and the guest who ate is charged as one.
- Line 414 puts the default charge at 100%.
- Alternative: untouched orders become "not recorded". No-show needs a tap on that room, and a charge needs front desk or manager review.
- Verdict: CHANGE.

### O7. An unasked guest looks like a guest with no allergy
- Line 146 shows an "Allergy and diet block, listing room, need and dish".
- Dishes have "not recorded" (line 53), but bookings do not. Channel bookings and walk-ins arrive with an empty field, so they are absent from the block.
- Line 391 compares allergens with tags. A free-text diet note cannot be compared, and included meals have no order to confirm or replace (line 390).
- The Luton case failed at passing information on: https://www.luton.gov.uk/news/2025/luton-hotel-fined-after-guest-suffers-allergic-reaction
- Alternative: each booking has "not asked", "none" or listed allergens, per guest. The sheet shows "5 guests not asked". Confirmations store who and when, and a dish swap runs the check again.
- Verdict: CHANGE.

## Major

### O8. History and the buy list arrive too late
- Line 5 says forecasts wait because "they need at least 4 weeks of served records".
- Only the show-up rate needs history. Portions already booked, multiplied by ingredients, work on day 1.
- Served history is plain reporting, and release 1 already stores the data.
- Alternative: release 1 gets a simple history list. Release 2 gets the booked-only buy list. Release 3 adds expected counts.
- Verdict: CHANGE.

### O9. Occasion packages sell before their rules exist
- Line 35 sets up an anniversary with "notice 48 hours, needs approval" in the release 1 editor.
- Notice, accept or decline, owner and setup note are release 2 (line 73). Front desk can sell a 19:00 cake at 18:00, and housekeeping hears nothing.
- Alternative: move notice, a staff owner and a Today reminder into release 1.
- Verdict: CHANGE.

### O10. Release 1 is too big and the upkeep too heavy
- Release 1 (lines 49 to 66) has 12 features, 1 of them L and most M.
- An owner-run hotel must tick rooms and close up to 3 meals a day. Line 370 ignores meals that were not closed, so a busy week gives no history.
- Alternative: release 1 is packages, orders, kitchen sheet, allergies and one close screen. Room ticks are optional. The sheet asks for yesterday's total if it is missing.
- Verdict: CHANGE.

### O11. Offline is costed as if it exists
- Line 154 says "Today and tomorrow stay readable", and line 176 says ticks queue like housekeeping.
- `web/static/sw.js:7` caches only account and housekeeping lists, and offline pages fall back to `/rooms`. The queue kinds are `task`, `hold` and `inspection` (`lib/housekeeping/queue.ts:6`).
- The cook's tablet with no signal would open the wrong screen. An allergy added after the last sync is also absent.
- Alternative: list the service worker and queue work as its own item. Print "allergies as of 06:10" large, and clear cached health data at sign-out.
- Verdict: CHANGE.

### O12. The cook account is assumed
- Line 26 rejects a shared device because front desk sign-in "would show money and contacts".
- A new role changes database checks in 5 migrations (`codebase-fit.md`, Roles). Invites need email (line 407), which I doubt every cook uses.
- The app already has PIN checks for a shared desk kiosk (`api/internal/duty/kiosk.go`). I did not check whether it can open a kitchen view.
- Alternative: release 1 uses print plus a `kitchen.view` permission. Add the role or a PIN-protected kitchen view after the 5 interviews.
- Verdict: CHANGE.

### O13. Eight new screens split one job
- Lines 207 and 334 add Orders, Kitchen, Serve, Shopping, History and Meal rules, beside the package editor and Dishes tab.
- Line 318 puts Meals under More, so Lan on a phone needs an extra tap for a task done all day. `target-model.md` section 3 keeps menus to 4 or 5 items.
- Kitchen and Serve show the same meal, rooms and dishes.
- Alternative: Meals has 2 tabs, Today (cook and serve) and Orders. History joins Reports, and Meal rules is a side panel.
- Verdict: CHANGE.

### O14. Money and tax assume one country's pattern
- Line 64 gives "VAT rate per package". Line 411 says the included breakfast split is "Not in this build".
- A package with food, flowers and wine can need several rates. Invoices treat amounts as tax-inclusive, and extra-only tax rules do nothing today (`codebase-fit.md`, Folio, tax and invoices). Added sales tax and service charge are not covered.
- Mews splits room and food with an adjustment line: https://help.mews.com/s/article/create-a-rate-with-a-product-included
- Alternative: put the tax rate on each package part and use the existing country pack pattern. Say on screen that included meals are not split.
- Verdict: CHANGE.

### O15. Removing a charged line hides money
- Line 393 says "An uninvoiced line is removed".
- No route deletes a folio line, and a removed or adjusted line can leave `extra_sale` overstated (`codebase-fit.md`, Risks). No role is named for it.
- Front desk could take cash for a dinner and remove the line.
- Alternative: add a reversing line with a reason and the person's name, with the same limits as refunds.
- Verdict: CHANGE.

### O16. The long stay clash is named, not solved
- Line 397 says "Orders need a billing period" and that 1,000 units is exceeded, with no rule for either.
- Line 399 agrees only folio columns first. Long stay also changes `booking.Create`, the plan editor, `folio.sync` and recurring charges (`docs/superpowers/plans/2026-11-30-long-stay.md`, tasks 3, 4 and 9). Migrations 0331 to 0338 are reserved.
- A 90-night guest's meals could miss every monthly bill.
- Alternative: build after long stay Task 4. Included meals stay counts, and charged meals post one line per billing period.
- Verdict: CHANGE.

### O17. Channel and allergy language gaps are left open
- Line 358 says channel meal plans are "not verified". A guest who paid breakfast on a booking site can be left off the sheet: https://www.sikayetvar.com/en/bookingcom-us/i-booked-breakfast-for-3-at-m-hotel-makkah-on-bookingcom-but-only-1-got-it
- Release 2 translates dish names, but a guest's typed allergy note reaches the cook in the guest's language.
- Alternative: new channel bookings with no mapped plan appear in "Needs you". Guests pick allergens from a fixed translated list, and any free text needs desk confirmation.
- Verdict: CHANGE.

## Minor

### O18. Fixed meal defaults
- Line 211 sets breakfast "06:30 to 10:00 closing 21:00 the day before".
- Late dinners and fasting months differ by country, and a guest arriving at 22:00 cannot order breakfast. Paper cards close at midnight or 2am (`market.md` section 3).
- Alternative: defaults come from the country pack, with a generic fallback.
- Verdict: CHANGE.

### O19. The tap budgets are optimistic
- Line 40 says "Kitchen morning, 0 taps".
- This holds only if the shared tablet stays signed in. Line 42 closes a meal in 3 taps without the per-dish numbers that O2 needs.
- Alternative: count sign-in and the dish numbers.
- Verdict: CHANGE.

## What the designer got right

All of these are KEEP.

1. Packages build on `extra`, so there is one catalog and one price path.
2. Kitchen screens show no money, names or contacts.
3. "Not recorded" is separate from "none" on dishes.
4. The allergy block sits above the counts, and A4 print is a first-class output.
5. Date changes never move orders silently, and the server enforces daily limits.
6. No stock system, point of sale, room QR codes or accuracy claims.
7. The 5 hotel interviews before release 1.

## Where I expect pushback

1. "History needs records first." Booked portions need none, so only the expected count has to wait.
2. "Typing per-dish totals is more work." Prefilled numbers take 1 confirm on a normal day, and without them release 3 has no input.
3. "Included counts need no sync." Live counts are fine for future days, but closed days need a saved copy.
4. "Hiding old food extras avoids undated sales." It also stops sales that work today.
5. "A cook role protects privacy." A restricted view does too, with less database change.

## Round 2

Written 2026-11-30 against version 3 of `proposal.md`, `facts.md` and `board-list.md`. I ran no app and no tests. Line numbers are lines of `proposal.md` unless another file is named.

The approval rules do not control spending, and an unanswered request can leave breakfast without ingredients. I found no wrong total in `facts.md`.

### Blockers

#### O20. Cooking can stop while a request waits
- Line 238 says "Buy now" lines may be bought and the rest wait. "Buy now" covers 1 day, and the next market is Thursday.
- In `facts.md` the shelf has 10 eggs, and 1 December uses all 10. The eggs for 2 December and the chicken for Wednesday lunch are "Wait" lines.
- If Linh does not answer, no rule says the 1 day window moves forward tomorrow. Line 271 does not say when a list covering many meals expires.
- A large order approved after Thursday has no market day before Friday dinner. The kitchen does not see it while it waits.
- Alternative: "Buy now" covers everything needed before the next market day after today, recalculated daily. Requests show a "decide by" time, and the cook sees waiting orders.
- Verdict: CHANGE.

#### O21. The budget and thresholds are easy to get around
- Over budget, "Buy now" lines are still allowed every day (line 238), so the month can overrun with no approval.
- The cook picks the range (line 126), so 1 large list can become 2 small ones under the amount limit. An order of 24 sets can become 12 and 12, under the 20 portion limit.
- On 30 November, "Wait" lines worth 45.00 can be bought on 1 December from a new budget of 1,000.00.
- Kitchen and manager edit unit costs and recipe amounts (line 116), so a price under the 40% floor can be made to pass.
- No check is stated for a purchase never sent for approval. The 10% flag compares with an "approved total" only.
- Line 234 leaves money thresholds empty, without saying whether empty means no approval or always.
- Alternative: add up purchases per day and orders per date and room. Check every recorded purchase against the rules. Count the budget in the month the meals are served. Recheck margins when a cost changes, and tell the owner. State that empty means off, and show it.
- Verdict: CHANGE.

#### O22. Nobody covers an absent approver
- Line 150 says nobody approves their own request, and line 245 lets the owner move rules between owner and manager.
- No rule names a stand-in, a time limit or a message outside the app. A large order entered by Daniel has no stated approver.
- A hotel where one person is owner and manager is not described.
- Alternative: the owner names 1 stand-in, unanswered requests pass to that person after a set time, and approvers get an email. The owner approves the manager's own requests.
- Verdict: CHANGE.

#### O23. The margin can look better than it is
- Line 158 uses "recipe cost of served portions". Meals that were never closed have sales and no cost, so margin rises when staff skip the close.
- Walk-ins have a cost, no sale and no dish. Leftovers and trim are outside the margin.
- Board B12 records brisket at 14.00 against 11.00. No rule updates the ingredient cost, so later margins can stay at 11.00.
- Alternative: show "12 of 90 meals not closed" above the margin and count booked portions for them. Add walk-in and leftover cost as lines. Offer "use this price" when a purchase is recorded.
- Verdict: CHANGE.

#### O24. Prefilled closing records plans as facts
- Line 43 gives a normal close as 2 taps, "Close meal, Confirm", with served numbers prefilled. My round 1 advice to prefill caused this.
- A busy cook confirms booked numbers, and release 3 learns a 100% show-up rate.
- Line 251 divides "included portions served" by included booked. If 1 served number per dish mixes included and ordered portions, that figure does not exist.
- Alternative: leave served blank with a "same as booked" button, mark closes that used it, and keep those out of the rate. Compute the rate on included and ordered together.
- Verdict: CHANGE.

### Major

#### O25. Items such as flowers are never bought
- `facts.md` costs 8.00 of flowers in the anniversary dinner, and the buy list has no flowers line. The package editor allows "other item with its cost", but the buy list totals ingredients only.
- Tonight's 19:00 dinner in room 202 can arrive with no flowers.
- Alternative: other items appear on the buy list by date, or go to the staff owner as a task.
- Verdict: CHANGE.

#### O26. The shared kitchen account hides who spent money
- Line 283 gives the kitchen 1 account on a shared device, so purchases, closes and price changes cannot name Hoa.
- The cook types shelf stock, quantity and price, and the receipt photo is not stated as required.
- Line 274 says the second person "sees who already did it", which shows the same account for both.
- Alternative: record purchases and closes with a name and the existing PIN check. Require a receipt photo or a reason.
- Verdict: CHANGE.

#### O27. Dietary labels can show names to the kitchen
- The role table keeps names from the kitchen. `facts.md` labels needs as "Ines: gluten" in the breakfast table.
- Boards built from that table would copy names onto a shared tablet and paper. With no label at all, staff cannot tell which of 2 guests has the allergy.
- Alternative: label people "205, guest 2" on kitchen screens and print. Keep names on front desk screens.
- Verdict: CHANGE.

#### O28. Daily work is undercounted
- Line 44 gives the weekly buy as 3 taps. The sample list has 15 ingredients, each with shelf stock to check and a price to record.
- Someone must also ask each guest about allergies, close 3 meals and answer requests. After the budget is spent, purchases keep going to the owner.
- Alternative: shelf stock is optional with 0 as default, recording takes 1 receipt total, and the owner can approve a top-up for the rest of the month.
- Verdict: CHANGE.

#### O29. Other waiting states have no outcome
- Line 241 keeps the full price on the bill while a discount waits, so a guest can check out and pay it before the answer.
- Line 240 leaves a large order "requested". Nothing says what the guest or desk is told on rejection or expiry.
- Alternative: check-out lists waiting meal discounts, and rejected or expired orders go to "Needs you".
- Verdict: CHANGE.

#### O30. Boards are missing or in the wrong release
Release 1 has no board for these:

1. Selling a room offer at the desk (line 56).
2. Resolving an allergy conflict, with confirm and replace dish.
3. No-show review and the reversing line.
4. The cook's view of a rejected or expired request.
5. Booked portions by date range.

- Release 1 also has no board for the Today meals line and occasion reminder, or the housekeeping setup note.
- Release 2 has no staff board to accept or decline guest requests, or to override a sold-out limit.
- B9 shows offline in release 1, but line 68 puts the offline cook view in release 2. Move B9 to release 2.
- C4, the approvals log, is release 2 while approvals are release 1. Move C4 to release 1.
- C6 repeats C5 at desktop width, so it is the 1 surplus board.
- Verdict: CHANGE.

### Facts arithmetic

I recalculated these and found no wrong total.

| Checked | Result |
| --- | --- |
| 5 dish costs and offer margins | Correct |
| Breakfast 7, 5 and 2 portions, 14 total, 22.64 | Correct |
| 50 portions, buy list 106.00, 61.00, 45.00 and packs | Correct |
| Over budget by 36.00, large order 432.00 and 107.04 | Correct |
| Report 2,630.00, 565.58, 2,064.42, 804.78, 125.22 | Correct |
| 35 boards (10, 15, 10) | Correct |

2 statements need fixing, although no sum is wrong. `facts.md` says the report shows "First month", while line 156 compares with last month. "Served 11" on 30 November does not say whether the 1 walk-in is inside it.

### What version 3 got right

KEEP dishes per meal plan, "not asked" per person, "not recorded" closes, reversing lines, and selling price and budget off kitchen screens. KEEP saved cost for past sales and the refusal to call the spend gap waste.
