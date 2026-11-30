# Long-term stay: proposal

Written 2026-11-30. Based on four research files in this folder: `long-stay-market.md`, `long-stay-market-2.md`, `long-stay-market-3.md` (market), `long-stay-codebase-fit.md` (code), `long-stay-design-brief.md` (design rules), and `long-stay-facts.md` (the numbers the mockup boards share). Nothing here is legal or tax advice. Nothing is built yet.

## 1. The proposal in 10 lines

1. A long stay is a normal stay of 28 nights or more, on a long-stay rate plan. It is not a new product with its own screens.
2. The hotel picks one of two fee models per rate plan. All-in rate: one monthly price, a cleaning fee and a deposit, services included. Itemized bills: monthly rent plus every extra on its own line.
3. Both models run on one engine. All-in is the same plan with no extras and no meters.
4. Each stay gets a monthly bill. The bill is what the guest pays and what the front desk collects. The e-invoice stays the tax document and is issued once a bill is paid.
5. A deposit is money held, kept apart from rent. It is applied to unpaid bills or damage, or refunded, and every step shows its effect first.
6. Meters (electricity, water) are read on the same day each month, with a photo, and priced from a tariff with effective dates.
7. The guest sees the whole price, what is included, the payment schedule, the deposit and the notice rule before paying. No hidden fees.
8. Tax rules for stays past about 30 days differ by country, so they are a per-country setting, off by default.
9. The first build slice, lifting the 60 night limit, ships alone and lets staff take a manual long stay on day one.
10. Twelve mockup boards show the screens for owner, revenue, manager, front desk, housekeeping and guest.

## 2. The two fee models, side by side

| | All-in rate (like a hotel or Airbnb) | Itemized bills (like a mini apartment) |
| --- | --- | --- |
| Guest sees | One monthly price, one cleaning fee, one deposit | Monthly rent, then each extra with its basis |
| Included | Weekly cleaning, wifi, water, electricity (fair use) | Only the room |
| Extras billed | None. Damage and late fees only | Internet, parking, service fee, laundry, cleaning visits, metered electricity and water |
| Meters | Not used | Read every month. Billed on the next bill |
| Bill is | Same amount every month | Rent plus extras, changes each month |
| Rent due | After the period starts, with a grace period | First day of the month, in advance |
| Good for | Guests who want a known total (travelers, relocation) | Guests who stay many months and want to control usage (workers, students, families) |
| Hotel effort | Low. No readings, one bill | Higher. Readings, extras, a bill to build each month |
| Risk to the hotel | Heavy use by one guest costs the hotel | Disputes over readings and small charges |
| Typical gap vs nightly | About 33% less (Studio, 1,400 for 30 nights against 2,100) | About 38% less on rent (Deluxe, 1,500 against 2,400), extras on top |

Why it fits the market. Operators sell long stays both ways. Extended Stay America advertises up to 40 to 45% off for 30 nights or more. Vietnamese serviced apartments quote base rent and bill utilities on top. Airbnb quotes one price and bills it in monthly instalments. Source files: `long-stay-market.md`, `-2.md`, `-3.md`.

## 3. How the hotel manages the fees

### 3.1 Setup, once, in Prices and Setup

1. Revenue creates a long-stay plan in Prices, Plans: picks the fee model, room type, monthly rent, deposit, cleaning fee, notice days, grace days, late fee and cleaning cadence. The editor shows the effect before saving: "Guest pays 1,400.00 for 30 nights instead of 2,100.00, 33% less".
2. For itemized bills, Revenue adds the monthly extras to the plan (internet, parking, service fee, laundry per load). An owner sets the meter prices in Setup, Meter prices, with an effective date, so a price change never rewrites old bills.
3. The owner approves the plan. Plans are never sent to booking sites in the first release.

### 3.2 Month by month, the cycle

| Step | All-in rate | Itemized bills |
| --- | --- | --- |
| 3 days before the period | Bill is built: rent, plus the cleaning fee in the first bill | Bill is built: rent, monthly extras, laundry, and last period's meters |
| 2 days before the period ends | Nothing | A meter reading task goes to housekeeping |
| Bill is ready | Front desk sees it in Money, Statements. Guest gets the message with the amount and bank reference | Same, with the lines open |
| Guest pays | Bank transfer, cash or card. Payment is pointed at the month | Same |
| Late | After the grace days, one late fee is posted once. The manager can waive it | Same |
| Paid | The e-invoice is issued for that month | Same |

Every step is safe to run twice, so a restart never double-bills.

### 3.3 Where the rules land

- Deposit. Taken at move in. Held in its own ledger, never counted as rent paid. At move out it is applied to unpaid bills or damage, then the rest is refunded through the existing refund flow with its role limits.
- Damage charge. Always has a reason and a photo. Applied from the deposit or billed.
- Late fee. Flat amount after the grace days, one per bill.
- Notice. The guest gives notice with a date. The screen shows the cost first: last night and rent still owed through the notice period.
- Rent changes. Rent is fixed at booking. A "renew at new rent" action is a later feature.
- Cancellation. A late cancel costs the first month, not the whole stay. The current rule "full" would mean a year of rent.

## 4. What each role does

| Role | New job | Where |
| --- | --- | --- |
| Owner | Approves plans, sets meter prices, decides refunds above the manager limit | Setup, Meter prices. Today decisions |
| Revenue | Creates plans and sets monthly rent. Sees bills without guest names | Prices, Plans |
| Manager | Waives late fees, approves deposit refunds, settles damage disputes | Today, Stuck today |
| Front desk | Moves guests in with deposit and first readings, takes monthly payments, moves guests out | Stay panel, Money, Statements |
| Housekeeping | Stay-over cleans and meter readings. Never sees money | My rooms |
| Guest | Books with the full price up front, pays each month, gives notice | Booking page, Manage |

## 5. Facts from the research that shape the design

- Tiers. Airbnb and Booking.com start the weekly tier at 7 nights and the monthly tier at 28 nights. We use 28 as the default minimum and keep it editable.
- Housekeeping. US brands clean every 7 to 14 days, Asian serviced apartments 2 to 3 times a week. Default: every 7 days for all-in, on request for itemized.
- Deposits. A card hold, or 1 to 2 months rent. Default: 500.00 for all-in, one month rent for itemized.
- Billing. Mews raises one invoice per month and offers proportional charging of partial months. Airbnb charges each instalment ahead of time. We bill each month in advance and meters in arrears.
- Utilities in Vietnam. Landlords charge 3,500 to 4,500 VND per kWh and 18,000 to 25,000 VND per m3, above the official household tariff. The research found one report of a 2026 decree banning prices above the state price. It is unverified. The tariff is a setting, so the hotel sets the price its local rule allows.
- Tax. Many US places stop lodging tax after 30 days (Texas, Washington 30, New York 90, Florida over 6 months). UK VAT on accommodation drops from day 29. Dubai counts the tourism fee for 30 nights. Vietnam requires foreign guests to be declared (Circular 87 reported). Each is a per-country switch, off by default.
- Complaints. Guests complain about flat cleaning fees, utility caps and bills that arrive after the trip. The booking screen shows what is known and what depends on use.

## 6. Decisions the owner must make

| # | Decision | Our default on the boards |
| --- | --- | --- |
| 1 | Tax rule for a stay over 30 nights, per country. Decided 2026-11-30: seeded per country, owner or manager manages it | Seeded rows, each unverified until an accountant confirms |
| 2 | Who reads the meters. Decided: housekeeping, manager or owner | A setting: which roles may record a reading |
| 3 | Who may waive a late fee. Decided: owner | A setting: which role may waive |
| 4 | Whether Revenue sees guest names on bills | No |
| 5 | Notice period and what a deposit covers | 30 days. Unpaid bills and damage |
| 6 | "Move in" and "Move out" against "Check in" and "Check out" | Move in and Move out for long stays |
| 7 | Rent in advance or in arrears | Rent in advance, meters in arrears |
| 8 | Billing from the arrival day or by calendar month | All-in: from arrival. Itemized: calendar month |
| 9 | Whether stepped electricity prices are needed | Flat price now, steps later |
| 10 | One room per stay, or a company renting several | One room in the first release |
| 11 | Whether long stays appear on booking sites | Off in the first release |
| 12 | Whether to start with a card hold for the deposit | Bank transfer or cash first |
| 13 | Price of a last part period (for example 2 nights after 3 full months) | Rent divided by 30 times the nights. Shown as "Not priced" until decided |

Rule decided by the owner for all of these: every long-stay rule is a setting with a country-pack default, because the product serves many countries and regions.

## 7. Build order, ten small slices, each test first

1. Lift the limits: 60 nights, the 62 day calendar window, the 400 day inventory window. Ships alone.
2. Long-stay plan and the monthly price rule.
3. Monthly bills and per-period folio lines.
4. Deposit ledger.
5. Monthly bill job and Money, Statements.
6. One e-invoice per paid month.
7. Recurring charges for itemized plans.
8. Meters, readings, tariffs and the meter task.
9. Late fee, reminders, notice and the first-month cancel rule.
10. Stay-over cleaning, guest bills page and guest notice.

The full table with tests is in `long-stay-codebase-fit.md`, section 7. Migrations start at `0330`.

## 8. What the research could not confirm

About 22 items stay open, listed in `long-stay-market-2.md` and `-3.md`. The ones that matter: California and France lodging tax rules, whether Vietnamese serviced apartments need the 8% VAT and a real-guest e-invoice, the 2026 electricity decree, long-stay room caps, and Booking.com's long-stay price display. None of them blocks the first three build slices.

## 9. Mockup boards

See the index in `docs/mockups/index.html`, section "Long stay". Numbers come from `long-stay-facts.md`.
