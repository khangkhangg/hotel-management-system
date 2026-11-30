# Room packages, meal orders and kitchen forecast: market research

Written 2026-11-30. Nothing here is legal or tax advice.

Product claims carry a mark that shows how well they were checked.

- `[R]` means the page was opened and read.
- `[S]` means only a web search summary of that page was seen, so open it before relying on it.

## What matters most

1. I found no product that clearly covers the whole chain for a small hotel, from package to order to cook list to shopping list. This is a limit of my search, not proof that none exists.
2. The base need is a dated count of what to serve. OPERA, Cloudbeds and ZUZU already report this from bookings (sources below).
3. Daily capacity and lead time are weak spots. Sirvoy has a daily cap and Duve a lead time, while Mews users have asked for per-day product caps.
4. I found no measured breakfast no-show rate. The system has to learn it from each hotel's own counts.
5. Allergen information is a legal matter in the EU, the UK, some US places and India's larger chains.

## 1. How products handle it

### PMS and booking engines

| Product | What it does | Gap or complaint |
| --- | --- | --- |
| Mews | Bundles a product into a rate and adds it to bookings by itself, for example per person per night [R](https://help.mews.com/s/article/create-a-rate-with-a-product-included). Offers upsells in the guest journey and can hide breakfast from guests who already have it [S](https://help.mews.com/s/article/How-to-create-upsells-to-increase-revenue-in-Mews-Operations) | Users report no per-day product cap [S](https://feedback.mews.com/forums/918232-property-operations-pms/suggestions/39845083-product-availability), [S](https://community.mews.com/t/how-to-set-up-restrictions-on-products/988). Some charge types cannot map to channel rates [S](https://help.mews.com/s/article/products-and-channel-manager) |
| Cloudbeds | Add-ons priced per guest per night and other ways, with an "applied during stay" date for breakfast [S](https://myfrontdesk.cloudbeds.com/hc/en-us/articles/360004338693). Breakfast reports by add-on or meal plan [S](https://myfrontdesk.cloudbeds.com/hc/en-us/articles/41695559811611) | Reports need the add-on named or typed correctly [S](https://myfrontdesk.cloudbeds.com/hc/en-us/articles/41695559811611). Channel stay extensions may not reapply add-ons [S](https://myfrontdesk.cloudbeds.com/hc/en-us/articles/8860304844955-Add-Ons-FAQ). The FAQ shows no lead time setting [R](https://myfrontdesk.cloudbeds.com/hc/en-us/articles/8860304844955-Add-Ons-FAQ) |
| Oracle OPERA | Packages can be included in the rate with no separate folio line, and post on a set rhythm [S](https://docs.oracle.com/en/industries/hospitality/opera-cloud/23.4/ocsuh/t_configuring_package_code_post_attributes.htm). The Package Forecast report counts packages per day, 7 days ahead by default [R](https://docs.oracle.com/en/industries/hospitality/opera-cloud/25.5/ocsuh/c_reports_package_forecast_pkgforecast.htm) | Setup uses codes, rhythms and forecast groups [S](https://docs.oracle.com/en/industries/hospitality/opera-cloud/23.1/ocsuh/t_creating_new_packg_forecast_groups.htm), which is heavy for 20 rooms (my view) |
| Little Hotelier | Extras sold in its booking engine [S](https://helpcentre.littlehotelier.com/en/articles/8929198-create-and-manage-extras), with an extras report that names the reservation [S](https://help-platform.littlehotelier.com/en/articles/10756517-how-to-run-an-extras-report) | In the revenue report, some extras all land on the first night [S](https://helpcentre.littlehotelier.com/en/articles/8884904-run-and-export-an-extras-revenue-report). I found no kitchen view |
| Sirvoy | Daily quantity cap, maximum per booking and "always included" extras. Included extras are not added to channel bookings [R](https://help.sirvoy.com/en_US/create-and-manage-extras) | That page shows no lead time |
| Clock, Hotelfriend, ZUZU | Meal report for the restaurant [S](https://www.clock-software.com/test-learn/receptionist/housekeeping/how-to-generate-the-meal-report-for-the-restaurant). Kitchen plan joining rate meals and service orders [S](https://hotelfriend.com/b/kitchen-plan-meal-statistics). Breakfast count for coming days from bookings [R](https://zuzuhmshelp.freshdesk.com/en/support/solutions/articles/47000733382-overview-breakfast-report) | ZUZU relies on channels passing the guest count, and staff type it for manual bookings [R](https://zuzuhmshelp.freshdesk.com/en/support/solutions/articles/47000733382-overview-breakfast-report) |

### Upsell and guest messaging tools

| Product | What it does |
| --- | --- |
| Oaky | Pre-arrival and in-stay offers by email and QR [S](https://oaky.com/en/how-it-works). Suggests birthday, anniversary, honeymoon and holiday packages [S](https://oaky.com/en/blog/hotel-upselling). I found no lead time or cap documentation |
| Canary | Staff approve or deny a request based on availability, and the guest is told the result [S](https://resources.canarytechnologies.com/get-hotel-guest-upsell-software-demo.html) |
| Duve | Minimum time before order (48 hours is its example), per-order limits, time windows and an approval type [S](https://helpcenter.duve.com/hc/en-us/articles/14390385161245-Upsells-FAQ). The page refused a direct read |

### In-room dining and QR ordering

- eZee Optimus makes one QR code per room, staff accept the order, and the amount can go to the room [S](https://cmezee.freshdesk.com/support/solutions/articles/9000235524-how-to-place-accept-the-order-in-qr).
- eZee Frontdesk meal plans post per night or once per stay [S](https://ezeesupport.freshdesk.com/support/solutions/articles/9000107232-how-to-configure-meal-plan-in-ezee-frontdesk-configuration-).
- KiotViet (Vietnam) shows the kitchen status of dishes per room or table [S](https://www.kiotviet.vn/menu-dien-tu-la-gi-loi-ich-khi-su-dung-menu-dien-tu-trong-nha-hang-quan-cafe). I did not confirm a link to a hotel PMS.
- ezCloud [S](https://ezcloud.vn/en) and Skyhotel [S](https://apps.apple.com/au/app/skyhotel/id1592074828) are Vietnamese hotel systems. I found no description of their meal or kitchen features.

### Kitchen production and waste tools

| Product | What it does | Fit for a small hotel |
| --- | --- | --- |
| Apicbase | Recipes with allergens, production plans, purchase orders from expected guests, par levels or forecast [S](https://get.apicbase.com/hotels/) | Demand forecasting sits in a higher price tier [S](https://get.apicbase.com/pricing-plans/) |
| MarketMan | Stock par levels (minimum stock to keep), suggested purchase orders, recipe costing [S](https://marketman.com/platform/restaurant-inventory-management-software) | Reviewers cite price and setup fee [S](https://fitsmallbusiness.com/marketman-review), and invoice scan errors [S](https://www.g2.com/products/marketman/reviews) |
| Winnow | Scale and camera identify food thrown away [S](https://retailwire.com/hotels-are-adopting-an-ai-tool-that-scans-discarded-items-to-minimize-food-waste/) | Listed as aimed at large businesses [S](https://www.capterra.com/p/143157/The-Winnow-System/) |
| Leanpath | Waste tracking. The vendor reports a 50% cut at one airport hotel [S](https://www.leanpath.com/demo-request) | Needs weighing hardware and staff habit (my view) |

One university study reports about 30.7% under-recording of waste at hotel breakfast buffets with tracking systems [S](https://pub.epsilon.slu.se/id/document/20456250). Treat recorded waste as a low figure.

## 2. Package pricing models

| Model | Price basis | Entitlement and kitchen count | Seen in |
| --- | --- | --- | --- |
| Included in rate | Inside the room price | Guests x nights, with breakfast the morning after each night | OPERA, Mews |
| Per person per night | Added per head per night | Same, and children may need their own price | Mews, Cloudbeds, SiteMinder |
| Per room or per night | Flat per night | One item per night | SiteMinder [S](https://help-platform.siteminder.com/en/articles/8674058-create-extras-for-your-booking-engine) |
| Per order | Per item and quantity | Counted for the chosen date and time slot | eZee Optimus |
| Per occasion or per stay | One fee | One dated event, which needs a date field | eZee "Per Stay", Oaky |

Design notes, which are my inference:

- Keep "what the guest is owed" apart from "what was served", because waste and no-show reports need both.
- Store the service date on each line, because breakfast follows the night and the arrival day often has none. OPERA has a next-day option [S](https://docs.oracle.com/en/industries/hospitality/opera-cloud/23.4/ocsuh/t_configuring_package_code_post_attributes.htm).
- Included meals need a price split between room and food for tax and revenue reports. Mews does this with an adjustment line [R](https://help.mews.com/s/article/create-a-rate-with-a-product-included).
- Guest count changes must update meal counts. One Mews thread reports manual breakfasts that did not follow [S](https://community.mews.com/mews-pms-property-operations-83/splitting-products-and-adjusting-guest-numbers-in-mews-2531).

## 3. Cut-offs, lead times and capacity

- Paper door-hanger breakfast orders close at midnight [S](https://legacyresortandspa.com/wp-content/uploads/2024/12/ExpressBreakfast1224.pdf) or 2am [S](https://thehotelemma.com/wp-content/uploads/2025/04/Bfast-Door-Hanger-April-2025.pdf).
- SuperControl removes an extra a set number of days before arrival [S](https://help.supercontrol.co.uk/a/631631-how-do-i-add-my-booking-extras).
- Duve sets a minimum time before order (source above).

Suggested rules per item, to be confirmed with real hotels:

1. Order-by rule, either hours before service or a clock time the day before.
2. Serving window and time slots.
3. Daily cap, counted across all rooms and channels.
4. Instant confirm, or a request that staff accept. Use requests for occasions.
5. After the cut-off, staff can still add by hand, and the entry is marked late.

## 4. Allergens, dietary needs and food information law

| Region | What was found | What was not checked |
| --- | --- | --- |
| EU | Distance sales of non-prepacked food (such as online meal orders) need allergen information [S](https://food.ec.europa.eu/food-safety/labelling-and-nutrition/food-information-consumers-legislation/distance-selling_en). National rules set the form | Each member state's rule |
| Ireland | 14 allergens in writing, available before the sale ends for phone and online orders [R](https://www.fsai.ie/business-advice/running-a-food-business/allergens/allergen-information-for-non-prepacked-food) | |
| UK | Distance sellers give allergen information at ordering and at delivery [S](https://www.food.gov.uk/business-guidance/allergen-information-for-non-prepacked-foods-best-practice-distance-selling-and-pre-ordering). A general best-practice page also exists [R](https://www.gov.uk/government/publications/allergen-information-for-non-prepacked-foods-best-practice) | The first link now redirects to the second, which does not cover distance selling |
| US | The 2022 model Food Code asks for written notice of 9 major allergens, and applies only where adopted [S](https://fda.gov/media/176623/download). California SB 68 covers chains with 20 or more sites from 2026-07-01 [S](https://www.sheppard.com/insights/blogs/sb68-californias-restaurant-allergen-disclosure-mandates) | State by state adoption |
| India | Central-licence food businesses or those with 10 or more outlets show allergens, calories and a veg or non-veg mark on menus [S](https://mail.fssai.gov.in/upload/uploadfiles/files/Guidance_Note_Labelling_23_02_2022.pdf) | Current regulation text |
| Vietnam | Decree 46/2026 on food safety is suspended [S](https://www.nutraingredients.com/Article/2026/04/07/vietnams-food-safety-overhaul-moves-forward-after-months-of-delay), and a search summary says Decree 15 still applies. I found no allergen rule for served meals | Whether any rule touches menus |
| Thailand, Indonesia, Middle East, Africa, Latin America | I confirmed no rule for served meals | All of it |

In 2025 a Luton hotel company paid 39,834.50 GBP in fine, surcharge and costs after a guest who had reported a sesame allergy was served sesame. The kitchen had the allergen details, but staff did not check or pass them on [R](https://www.luton.gov.uk/news/2025/luton-hotel-fined-after-guest-suffers-allergic-reaction).

What this means for the design:

- Keep allergen tags on menu items, with the list set per country pack.
- Show them before the guest orders, and again on the kitchen sheet and delivery slip.
- Keep guest dietary needs on the booking and print them beside every meal for that room.
- Show "not recorded" when nobody has filled in a dish, because a blank must never read as "none".
- Offer plain tags for vegetarian, vegan, halal and no pork. I did not research halal certification rules.
- Limit health details to staff who serve or cook. From general knowledge, not checked here, the EU treats health data as sensitive.

## 5. Breakfast headcount, no-shows and forecasting

- I found no study of the no-show rate for guests with breakfast included. One blog's 88% take-up is labelled as an illustration, so do not use it [S](https://sagnikbhattacharya.com/blog/hotels-food-waste-breakfast-covers-forecast-occupancy).
- A Cornell study of 4 hotels found occupancy data improved cover (diner count) forecasts in most cases, by more than 11% on average [S](https://ecommons.cornell.edu/entities/publication/0ca59ff6-c754-4a89-b897-5c3090669887).
- Averaging the same weekday over recent weeks is a common baseline [S](https://pos.toasttab.com/blog/on-the-line/forecasting-for-restaurants).
- Overproduction is reported as 55% of hospitality food waste, from a vendor interview [S](https://hotelbusiness.com/leanpath-strives-to-stem-the-tide-of-food-waste/).

Proposed method for little history (my design, not tested):

1. Count the firm part first, which is pre-ordered items for the date.
2. For included breakfast, multiply entitled guests in house by a show-up rate.
3. Start the rate from the owner's own estimate, or 100% if they give none.
4. Once there are 4 records for a weekday, use the average of the last 4 to 8.
5. Add the average number of walk-in or paid-on-the-day diners.
6. Show "booked", "expected" and "suggested to cook", with a spare margin the cook sets.
7. Label days further out as early, because more bookings will arrive.

The one new daily input is the number of guests served. Portions left over are an optional second input.

For the shopping list, multiply portions by a short ingredient list per dish. Total it over the days until the next market trip. Let the cook subtract what is on the shelf, so no stock system is needed.

## 6. Small hotels with no point of sale

Evidence here is thin. I found no forum thread or study on WhatsApp, Zalo or spreadsheet kitchen lists.

- Staff collect door-knob order cards, write down the room number and make bills from them [S](https://setupmyhotel.com/hotel-sop-standard-operating-procedures/food-and-beverage-service-sop/sop-room-service-ird-door-knob-menu-order-and-delivery-time/).
- In small B&Bs the owner or manager often sets up breakfast, from a vendor-style guide [S](https://hotel-ops-guide.pages.dev/blog/breakfast-service-setup).

My assumption is that many use reception's printed list, a paper tick sheet, chat messages and memory. Interview 5 hotels before designing around this. The product should work with a printed A4 sheet and one shared phone, with no ticket printer or kitchen screen.

## 7. Complaints

Guests:

- Breakfast paid on a booking site is refused at the hotel [S](https://www.sikayetvar.com/en/hotelscom-us/i-paid-for-breakfast-on-hotelscom-but-hotel-said-it-wasnt-included).
- Breakfast booked for 3 was given to 1 [S](https://www.sikayetvar.com/en/bookingcom-us/i-booked-breakfast-for-3-at-m-hotel-makkah-on-bookingcom-but-only-1-got-it).
- Loyalty-programme breakfast is refused or disputed [S](https://onemileatatime.com/insights/marriott-hotels-not-honoring-elite-breakfast/).
- Long waits for hotel food, from vendor-written material [S](https://www.iris.net/articles/article/10-signs-your-hotel-needs-f-b-mobile-ordering-now-and-the-solutions-to-fix-every-one-of-them).
- Allergy warnings do not reach the plate (Luton case above).

Staff:

- Capped items are tracked by hand in spreadsheets to avoid overselling [S](https://feedback.mews.com/forums/918232-property-operations-pms/suggestions/39845083-product-availability).
- Breakfast is offered for sale to guests whose rate includes it [S](https://feedback.mews.com/forums/918733-mews-guest-journey/suggestions/47115094-upselling-same-products-during-guest-journey).
- Meal counts miss guest changes (Mews thread above).

I found no direct complaints from hotel cooks, and none about missed anniversary or birthday requests.

## 8. Candidate features, ranked by value to a small hotel

The ranking is my judgment from the evidence above.

1. Tomorrow's kitchen sheet with counts per item and time, room list and dietary notes, printable and on a phone.
2. Package setup with included, per person per night, per order and per occasion pricing.
3. Entitlements that follow date, room and guest count changes, including channel bookings.
4. Staff add an order to a room in a few taps, and it goes on the bill.
5. Allergens on items and dietary needs on bookings, shown at order, cooking and delivery.
6. One order list for owner, manager and front desk with who, room, when, status and who entered it.
7. Cut-off time and lead time per item.
8. Served tick per room, which stops double serving and records no-shows.
9. Occasion requests with date, accept or decline, a staff owner and a reminder.
10. Guest ordering by room link or QR code, checked against a current stay so strangers cannot order.
11. Booking and pre-arrival offers that hide what the rate already includes.
12. Daily cap per item.
13. Expected count from the weekday show-up rate.
14. Shopping list from simple dish ingredients.
15. Order and serving history with leftover entry and a weekly waste view.
16. Menu in the guest's language and kitchen sheet in the staff's language.
17. Birthday or anniversary prompt from guest records, with consent.

## 9. Leave out of the first release

- Stock control, supplier orders, invoice scanning and goods receiving.
- Full recipe costing and nutrition or calorie figures. Check the India calorie rule before selling to chains there.
- Waste scales, cameras and machine learning forecasts.
- Restaurant point of sale functions such as table plans, split bills and walk-in tills.
- Kitchen display screens and ticket printer drivers.
- Delivery app links and sending meal products to channel managers.
- Online payment for in-stay orders, if charging to the room is enough.
- Automatic offer pricing or testing.
- Legal compliance claims. Provide the fields, and let the hotel own the content.

## 10. Not verified

- Breakfast no-show and take-up rates.
- Oaky lead time and capacity settings, and how Duve or Canary pass orders to a kitchen.
- Meal and kitchen features of ezCloud, Skyhotel, Newway and Hotelogix.
- What small hotels without a point of sale do, beyond two thin sources.
- Allergen law for served meals in Vietnam, Thailand, Indonesia, the Middle East, Africa and Latin America.
- Tax split between room and food in any country.
- Product prices, apart from the tier and fee notes above.
