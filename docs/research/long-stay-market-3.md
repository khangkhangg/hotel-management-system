# Long-stay market research, pass 3

Read on 2026-11-30. Short quotes come only from pages I fetched, and each has its URL. A line marked "search only" came from a search summary and I did not open the page. Nothing here is legal or tax advice. Some tools (WebFetch) return a model summary of the page, so quotes are as returned, not checked against the raw HTML.

## Summary (10 lines)

1. Mews has the clearest model: one invoice per month, a "Proportional charging of partial months" setting, and Billing automations with Timing, Service and Target bill.
2. Mews Recurring Payments (payment plan set once, collected on schedule) is a separate module, launched in 2026.
3. Buildium and Rentec Direct treat utilities as a manual or recurring ledger charge. Rentec posts a flat recurring amount. I found no meter-reading feature in either.
4. Real meter workflow lives in submetering vendors: QR code on each meter, photo upload, a "normal range" alert, and one monthly invoice run (Genea).
5. Landlord practice: read on the same day each cycle, log move-in and move-out reads, prorate partial months, keep records 3 years, share the calculation when a tenant disputes.
6. Airbnb stays of 28 nights or more: first month up front, then each instalment charged 10 days ahead, 30-day notice rule, long-term cancellation policy.
7. Guest complaints about long-stay fees are about flat cleaning fees, utility caps with overage, and utilities billed after the trip.
8. Vietnam: a 2026 decree reportedly bans landlords from charging above the state electricity price, which changes the common 3,500 VND per kWh practice. One news source only. Verify.
9. Vietnam invoices: from 1 July 2026 individuals who lease property need no e-invoice, but a business doing lodging is treated differently. Sources conflict.
10. Revenue management sources give the displacement formula but no rule for capping long-stay rooms. That stays unconfirmed.

## 1. Billing and statements by product

### Mews (read: help.mews.com pages)

- Source: https://help.mews.com/s/article/Managing-long-stay-services. Quote: "Mews raises a single invoice per month." The whole long-stay service shows as one item on the bill.
- Proration: by default Mews "charges the full month". To charge only the days stayed, turn on "Proportional charging of partial months" on the monthly bookable service and its products. A negatively priced product can also adjust the price.
- Limits it states: city tax is not supported as a product (use a nightly product). Mews does not support the VAT cut after about 28 nights in some regions.
- Screen: Operations > Billing automations (https://help.mews.com/s/article/View-and-manage-billing-automations). Columns are Name, Timing (Continuous or Monthly), Conditions, Service, Target bill. You can filter by Name, Timing, Company, Travel agency.
- Recurring payments traps (https://help.mews.com/s/article/How-to-avoid-payment-interruptions-when-managing-recurring-payments-with-billing-automation). Removing a service the plan uses can stop the plan. If charges are routed to a profile with no payment plan, Mews stops charging the old profile. Moving the billing date to a past day skips that month. Moving it later can trigger a new charge if the bill has new items. Mews subtracts existing payments, including ones still being verified.
- Recurring Payments module (https://www.mews.com/en/press/mews-recurring-payments-multicurrency-accounts-receivable): hotels "create a payment plan one time" and Mews collects on schedule. Pilot: more than 100 properties, over 16,000 plans. A guest quote says 98 percent were collected on time (vendor claim). The page gives no pricing, reminders, or card versus SEPA detail. A search summary (not opened) says SEPA Direct Debit and card.
- Utilities and deposits: the extended-stay page (https://www.mews.com/en/solutions/extended-stay-hotel-software) does not mention either.
- Cost to set up: not found.

### Cloudbeds (read: help centre page)

- https://myfrontdesk.cloudbeds.com/hc/en-us/articles/22503892593051-Reservation-Folio-Everything-you-need-to-know. No recurring charge feature on this page. Closest is "Batch Item Posting", where an item can have several posting dates, including non-consecutive future dates.
- Folio words: Split Folio, "Move Transactions", "Transfer to Accounts Receivable" (when a folio has a balance after checkout), "Record previous payment (Do not charge)", Pre-authorizations. Scheduled payments run around 2:00 AM property time.
- Search only: the "Allow Allocation to Pending Transactions" setting lets deposits attach to future nightly charges.
- Utilities, reminders, setup cost: not found.

### Opera Cloud (search only, Oracle docs titles seen)

- Routing instructions send charges to billing folio windows 2 to 8, per day or for the entire stay, with routing limits. This is about who pays what, not a monthly rent cycle. I found no long-stay or standing-charge page. Not confirmed.

### Guesty, Hostaway, Beds24, Smoobu, Little Hotelier, RMS Cloud, Stayntouch

- Guesty help page returned 403. Smoobu help page returned 403. The first research file already had their channel discount point, unchecked here.
- Search found only price comparison blogs for monthly rent schedules and utilities. Nothing from Hostaway, Beds24, Little Hotelier, Stayntouch or RMS Cloud docs on recurring rent or utilities.
- A consultant blog says RMS Cloud has extended-stay setups. Second-hand. Not confirmed.

### Rental tools

- Buildium (https://www.buildium.com/blog/property-management-billing-software-automation/): "Automated recurring invoices for rent, fees, and owner contributions." Grace periods configurable. Scheduled reminders. Payments by ACH or card in resident portals. The page does not mention utility billing or autopay by name. Search only: late fees are set at Settings, Application Settings, Late Fees, flat or percent.
- Rentec Direct (https://help.rentecdirect.com/article/619-customize-and-add-other-tenant-charges): right-click the tenant, Post Charge, enter amount and memo, tick "Recurring", pick frequency, set Begin Date, leave End Date blank to continue until cancelled. Example is a flat 95 dollar monthly utility charge that posts with rent. No meter reading.
- AppFolio, Yardi Breeze, TenantCloud: no vendor page found. Blog reviews only, so unconfirmed. One blog says AppFolio starts at 280 dollars a month plus 1.49 per home, with a 50 home minimum (search only).
- Setup cost: not found for most. Mews, Cloudbeds, Buildium pricing was not on the pages I read.

### How the guest or tenant sees the statement

- Airbnb: guest opens Trips, the reservation, "Your stay", then "Payment info" to see upcoming dates and amounts (https://www.airbnb.com/help/article/245).
- Buildium and Rentec: tenant ledger of charges and payments. Details of the screen were not shown on the pages I read.
- Mews: the guest side was not described.

## 2. Utility meter reading workflow

### What vendors say (read)

- Genea (https://www.getgenea.com/products/submeter-billing/): networked meters send readings automatically. Non-networked meters are read by staff. "Each meter has a QR code, and the reader uses a smartphone camera to upload a photo of the meter." Feature "Meter Reading Ranges" alerts when a reading "falls outside the normal range". The page says "No Setup Fees". It does not say how often to read. It does not say photos are kept for disputes. It does not mention tiered tariffs.
- Search only: another summary says Genea stores the meter value with a photo as audit trail, and that billing software applies tiered rates, base charges and local fees. Access Electric lists flat, tiered and time-of-use rates. I did not open those pages.

### What landlords are told to do (read: https://milwaukeepm.com/blog/landlord-utility-billing/)

- Four methods: tenant-held account, included in rent or flat allowance, submetering, and RUBS (split a master bill by area, occupancy or bedrooms).
- "Read meters on the same day each cycle so consumption periods line up."
- "Log move-in and move-out reads and vacancy periods." Prorate partial months by days occupied. Do not spread vacant-unit use across occupied units.
- Reconcile the master bill with the sum of unit charges every cycle. Investigate missing reads, spikes and zero-use units.
- Keep master bills, read logs and worksheets, suggested 3 years.
- Disputes: "pull the meter history, check for leaks, and share the calculation".
- Quote: "Vague language is the single biggest driver of tenant disputes over utility charges."
- Check the lease and state law before taking utility charges from a deposit.

### Thailand tenant view (read: https://baanlyy.com/learn/utility-bills-thailand)

- Photograph both meters at move-in. Each month, units = this reading minus last reading, times rate, plus fixed charges and VAT, then compare with the invoice.
- Sub-meter electricity is often 6 to 8 baht per unit against about 4 to 5 baht at the government rate. The page says markup is widespread and enforcement inconsistent.
- Disputes go first to the juristic or management office. Final electricity reconciliation is a common reason a deposit is not fully returned.

### Vietnam (read: https://baohatinh.vn/quy-dinh-moi-ve-gia-dien-nha-tro-cham-dut-tinh-trang-thu-tuy-tien-post310772.html, dated 18 May 2026)

- Reports Decree 133/2026/ND-CP from 25 May 2026: landlords must not charge electricity above the state price. The fine is given as 20 to 30 million VND.
- Leases of 12 months or more with registered residence get residential tiers by household quota. Under 12 months with occupants not declared, all metered power is billed at tier 3, given as 2,380 VND per kWh. Every 4 people count as one household.
- It cites landlord prices of 3,500 to 5,500 VND per kWh. Tenants can report overcharging to the commune People's Committee or the power utility.
- This is one news article. Check the decree text. It directly affects any serviced apartment that bills over the state rate.
- Another page (https://chihome.vn/cac-chi-phi-khi-thue-can-ho-dich-vu) says electricity follows the utility tariff, about 2,500 to 3,000 VND per kWh, and water about 5,000 to 15,000 VND per cubic meter. It says the owner sets water. This conflicts with the 3,500 to 4,500 range from a search summary, so treat prices as unsettled.

### Gaps

- Who reads in a serviced apartment (housekeeper, front desk, tenant self-read): not found in a primary source. Tiered tariff handling in submeter software: not confirmed on a page I read.

## 3. Move-in, move-out, stays

### Inspection and deposit (read: https://dropcurb.com/blog/landlord-move-out-checklist)

- Seven phases. Written reminder of move-out rules 30 to 60 days before. Walk the unit room by room against the move-in report.
- It recommends "50-75 timestamped photographs".
- US deposit return deadlines it lists: California 21 days, Texas 30, Florida 15 to 30, New York and Arizona 14, Washington 21, Illinois 30 to 45. Missing the deadline can forfeit the right to deduct.
- It says nothing about proration of the final month or forwarding address.

### Contracts from operators (read)

- Far East Hospitality Singapore terms (https://www.fareasthospitality.com/en/servicedresidences-termsofstay): deposit held as security and refunded without interest one month after the stay ends, less deductions. Invoices due on presentation. Late sums accrue 18 percent a year. Rates "not be refunded, pro-rated, or used as credits" if the stay ends early.
- Same terms: guest may end early after 1 month with 14 days' notice or rates in lieu at some properties, or after 3 months with 1 month's notice at others. Proof of an event such as job loss or transfer is required. The property can end the stay at once for unpaid sums or breach.
- Same terms: an extension needs a written request, is at the property's discretion at revised rates, and "the guest may be moved to a different unit". The property may require a relocation on notice with no compensation. Utilities are billed by the property's tariff and its calculation is binding except manifest error. Extra cleaning and damage are charged at move-out.
- Pan Pacific Serviced Suites (the page I read is the Nairobi property, not Southeast Asia): one month's written notice, termination fee of 2 months' deposit in the first 3 months and 1 month's deposit in months 6 to 9, nothing after month 9, deposit refunded within one month, electricity billed for the previous month on the rent due date, housekeeping 3 times a week. Restore damage within 48 hours of notice.

### Housekeeping

- IHG Staybridge pages came back 403 on fetch. A search summary says properties give light daily service Monday to Friday plus a weekly full clean with full linen change, and that 7+ night stays get a deep clean. Search only, varies by hotel.
- Oakwood Singapore (https://www.discoverasr.com/en/oakwood/singapore/oakwood-studios-singapore): FAQ says housekeeping "3 times a week (9AM to 5PM) excluding Sundays and Public Holidays", but another field says weekly. The first research file said weekly. The page itself disagrees, so confirm. The page says the property is cashless, takes card, mobile payment and bank transfer, and shows GST at 9 percent. Deposit and contract terms are not on the page. That also means the first file's "deposit of 1 month" claim is not confirmed on this page.

### Room moves

- Only the Far East clause above (operator may move you). No guest-requested mid-stay room move procedure found.

## 4. Guest-facing booking of long stays

### Airbnb (read)

- https://www.airbnb.com/help/article/245: the long-term policy applies automatically at 28 nights or more and "generally requires a 30-day notice of changes". The first month is charged up front and the host is not paid until 24 hours after check-in. "we will charge you 10 days in advance for each payment period after the first payment." Price is fixed at booking. A guest can pay an instalment early only within 7 days before it is due.
- https://www.airbnb.ca/help/article/1354/: a monthly discount shows in search and in the price breakdown. The page says nothing on deposits or cancellation.
- Hospitable (https://www.hospitable.com/airbnb-cancellation-policy): Firm Long-Term gives a full refund if cancelled at least 30 days before check-in. Later, the host gets nights stayed plus 30 more nights. Strict Long-Term needs cancellation within 48 hours of booking and at least 28 days before check-in. The 24-hour free cancellation does not apply. This is a host-side guide, not Airbnb's own page.

### Booking.com

- The partner help page returned 403. A search summary says weekly needs 7 nights, monthly needs 28, hosts set cancellation and discount per rate, and the page is old. I found no source on how Booking.com itemizes a monthly total. Unconfirmed.

### Vietnamese platforms

- Not found. Listing sites show deposit 1 to 2 months and rent due before the 5th by transfer or cash (search only, batdongsan.com.vn summary). I did not open a booking platform price breakdown for Vietnam.

### Complaints about hidden fees

- Searched summaries (not opened pages) report: cleaning fee flat per stay so a 120 dollar fee is still 120 dollars on 28 nights; "utilities included" meaning electricity up to a cap with overage after; a forum user finding an "electricity and water use fee" charged after the trip; and drip pricing lawsuits against Airbnb.
- I tried to open the Airbnb community thread and found no utility or monthly stay complaint in it. The 1minutenomad.com page did not load. So the complaints above have no first-hand quote from me. Treat as unconfirmed evidence.
- Vietnam side (read: https://chihome.vn/cac-chi-phi-khi-thue-can-ho-dich-vu): advises asking what the rent includes and whether you get itemized monthly invoices.

## 5. Revenue management

- Displacement (read: https://www.hospitalitynet.org/explainer/4131455/how-to-conduct-an-effective-hotel-displacement-analysis): compare value of the long stay (rooms times rate, plus ancillary, minus costs) against forecast value of the short stays it blocks, for the same dates. "If the calculation yields a positive number, take the group booking." Its example: group 5,875 against transient 6,450, so hold for transient. The page says it does not give a method for multi-night stays or for capping rooms. Apply the formula night by night.
- Minimum stay, maximum stay, closed to arrival: only from a search summary. The UWF page returned 403. One summary says maximum-stay limits "must be used cautiously".
- Rule or typical percentage cap on long-stay rooms: not found anywhere.

## 6. Vietnam and Southeast Asia

### Payment

- Vietnam: rent often paid by transfer or cash, due early in the month (before the 5th in one listing summary). Deposit 1 to 2 months, sometimes none. Management fee about 8,000 VND per m2 (chihome, search summary says 8,000 to 15,000).
- Thailand (search summary only): bank transfer or PromptPay QR, or cash at the management office. Get a receipt for every payment and the electricity rate in writing. Serviced apartments often ask one month up front instead of two months deposit.
- Singapore: Oakwood shows cashless payment, card, mobile and bank transfer. Far East shows invoices due on presentation.
- Vietnam company tenants: payments of 5 million VND or more per payment should be non-cash. Put the rent period and contract number in the transfer note (https://resident.vn/xuat-hoa-don-cho-thue-nha/).

### Contracts

- What a Vietnam lease should list (same page): address, purpose, rent, payment schedule, who pays taxes, deposit stated separately from rent. That page says long-term room rental may count as property leasing, while homestay by the day may count as accommodation business. A household doing both should track revenue separately.

### Invoices and receipts

- resident.vn: under Decree 254/2026/ND-CP, from 1 July 2026, individuals and household businesses leasing real estate "do not have to use" e-invoices for that rent. Enterprises must issue e-invoices. Households up to 1 billion VND revenue are exempt from VAT and personal income tax from 1 January 2026 (Decree 141/2026/ND-CP, per that page).
- A search summary says another source states the opposite for revenue of 1 billion VND and above. Sources conflict. Check the decree.
- A hotel or serviced apartment run as a company that sells lodging is not covered by the household rule, and the earlier file says the invoice must name the real guest. Keep both paths.

## Features worth copying

1. One monthly invoice line for the stay, with the extras on separate lines (Mews).
2. A switch for "charge only the days stayed" in a partial month, on by room or rate (Mews "Proportional charging").
3. A billing-rules list with name, timing, service and target bill (Mews Billing automations).
4. Safety checks before editing a billing rule: warn when a date change or removed item will skip or double a charge (Mews article).
5. Flat recurring charge with start date, no end date, and a memo, posted on the same day as rent (Rentec).
6. Meter reading screen: one QR code per meter, a photo with each reading, an alert for readings outside the normal range, reads on one fixed day each cycle (Genea, Milwaukee guide).
7. Move-in and move-out reads and photos stored on the contract, with proration by days (landlord guide).
8. Reconcile the building master bill against the sum of unit charges every cycle.
9. Payment schedule screen that shows next dates and amounts (Airbnb Payment info). Charge 10 days ahead is Airbnb's pattern.
10. Itemized deposit return with dates. Operator terms use one month after the stay.
11. A contract template with notice, early-exit and extension clauses, and a clause that lets staff move the guest to another unit (Far East).
12. Transfer note that carries contract number and rent period, for Vietnam company tenants.

## Traps

1. Changing the billing date or removing a billed item can skip or double a charge (Mews).
2. Mews and Cloudbeds do not post city tax or cut VAT after 28 nights on their own. Do not assume your tax engine does.
3. Local law may cap what you charge for electricity. Vietnam reportedly does from 25 May 2026. Do not copy a 3,500 VND per kWh default without checking.
4. Short leases may default to the highest tier. The Vietnam article says under 12 months with undeclared occupants means tier 3 for all use.
5. Final electricity reconciliation is a common reason deposits are not fully returned (Thailand page). Do the last read at checkout and show it.
6. Vague wording on utilities drives disputes. State the method, the rate, due date and proration in the contract.
7. Guests dislike flat fees and post-trip utility charges. Show them before booking.
8. A deposit deadline missed can forfeit deductions in some US states. Store a due date and warn staff.
9. Do not hold utility charges against the deposit without checking local law (Milwaukee guide).
10. Operators' own pages disagree with themselves (Oakwood housekeeping). Keep housekeeping frequency as a field per rate, not a fixed rule.
11. A household renting rooms and a company selling lodging follow different invoice rules in Vietnam.

## Still unconfirmed

| Item | Status | Next step |
| --- | --- | --- |
| Cloudbeds, Opera Cloud recurring or standing charges | Not on pages read | Read Cloudbeds recurring charge article, Oracle standing charge docs |
| Guesty, Smoobu, Booking.com help pages | 403 on fetch | Open in a browser |
| Hostaway, Beds24, Little Hotelier, RMS Cloud, Stayntouch long-stay billing | No vendor page found | Vendor demo or support question |
| AppFolio, Yardi Breeze, TenantCloud utilities and statements | Blog reviews only | Vendor help centres |
| Setup cost for any PMS above | Not found | Vendor quotes |
| Reminder wording and schedule in hotel PMS | Only Buildium says reminders exist | Test accounts |
| Who reads meters in serviced apartments, how often | Only generic guidance | Ask 2 local operators |
| Tiered tariff in submeter software | Search summary only | Open Access Electric and NES product pages |
| Vietnam Decree 133/2026 electricity cap and how it hits serviced apartments | One news article | Read the decree text, ask an accountant |
| Vietnam electricity and water landlord prices | Sources disagree (2,500 to 3,000 vs 3,500 to 4,500 per kWh) | Check live listings and the decree |
| Vietnam invoice rule for serviced apartments | Sources conflict | Tax office or accountant |
| Booking.com monthly price breakdown and payment schedule | Not found | Make a test search |
| Vietnamese booking platform long-stay price breakdown | Not found | Open Agoda, Traveloka, local apps |
| Guest complaint evidence on long stays | Search summaries only | Read Reddit and Tripadvisor threads directly |
| Cap on long-stay rooms, typical discount curve | Not found | Ask an RM consultant |
| Mid-stay room move procedure | Not found | Ask operators |
| Thailand and Singapore invoice or tax rules for monthly stays | Not found | Local adviser |
| Oakwood deposit and housekeeping frequency | Page disagrees with itself and omits deposit | Call the property |

## Sources read

- https://help.mews.com/s/article/Managing-long-stay-services
- https://help.mews.com/s/article/View-and-manage-billing-automations?language=en_US
- https://help.mews.com/s/article/How-to-avoid-payment-interruptions-when-managing-recurring-payments-with-billing-automation
- https://www.mews.com/en/solutions/extended-stay-hotel-software
- https://www.mews.com/en/press/mews-recurring-payments-multicurrency-accounts-receivable
- https://myfrontdesk.cloudbeds.com/hc/en-us/articles/22503892593051-Reservation-Folio-Everything-you-need-to-know
- https://www.buildium.com/blog/property-management-billing-software-automation/
- https://help.rentecdirect.com/article/619-customize-and-add-other-tenant-charges
- https://www.getgenea.com/products/submeter-billing/
- https://milwaukeepm.com/blog/landlord-utility-billing/
- https://baanlyy.com/learn/utility-bills-thailand
- https://baohatinh.vn/quy-dinh-moi-ve-gia-dien-nha-tro-cham-dut-tinh-trang-thu-tuy-tien-post310772.html
- https://chihome.vn/cac-chi-phi-khi-thue-can-ho-dich-vu
- https://resident.vn/xuat-hoa-don-cho-thue-nha/
- https://dropcurb.com/blog/landlord-move-out-checklist
- https://www.fareasthospitality.com/en/servicedresidences-termsofstay
- http://www.panpacific.com/en/serviced-suites/pp-ss-nairobi/location/serviced-suites-policy/terms-and-conditions-for-long-stay.html
- https://www.discoverasr.com/en/oakwood/singapore/oakwood-studios-singapore
- https://www.airbnb.com/help/article/245
- https://www.airbnb.ca/help/article/1354/
- https://www.hospitable.com/airbnb-cancellation-policy
- https://www.hospitalitynet.org/explainer/4131455/how-to-conduct-an-effective-hotel-displacement-analysis
- https://communitycenter.airbnb.com/forum/074005e0-0626-4b7e-92f9-8bd3b1daab97 (opened, no relevant complaint)

Search only, not opened or failed: Guesty and Smoobu help pages, Booking.com partner help, IHG Staybridge pages, UWF revenue management chapter, 1minutenomad.com, Oracle Opera docs, Access Electric, NES, other blogs named above.
