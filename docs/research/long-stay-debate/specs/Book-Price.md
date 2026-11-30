# Book-Price: the price step for a long stay

Journey G6 step 1 to 2. Rules: R4, R11, R18, R24, R25.

## Real app today
- Details step at 1280: form on the left, "Your stay" card on the right: type, dates as 2027-01-10 to 2027-01-13, one line per night, Total, "Includes VAT 8%". On 390 the card sits under the button. No bottom bar (spec 05 has one).
- No schedule, deposit, rule or inclusion exists.

## Who, decision
Marta or Daniel after Select room. Can I afford today's payment and accept the rules?

## First screenful
On a phone, the ledger above the form (today it is under the button), and the bottom bar from spec 05 with the long-stay left text "Today 1,960.00, deposit 500.00 returned later"; tap opens the ledger, the right side is the main button.

## Sections
1. "Your stay": "Studio, 10 Jan to 10 Apr 2027, 90 nights".
2. Ledger, one table, three groups plus the deposit row:
   - Today 1,960.00: rent 1,400.00, cleaning fee 60.00, deposit 500.00 (returned later).
   - Later 2,800.00: columns Period starts and Due. 9 Feb 1,400.00, 11 Mar 1,400.00. Rent is due on the first day of each period (R11), grace days come after.
   - Stay cost 4,260.00, "Includes VAT 8%: amount". Deposit not included.
   - Deposit 500.00, status Held later, "returned within 7 days after move out once the room is checked".
3. Itemized, Daniel: Today 3,040.00 (rent 1,500.00, Internet 15.00, Service fee 25.00, deposit 1,500.00). Later: "1 Feb to 1 Jun, 5 bills". "Fixed costs: 1,540.00 a month, 9,240.00 for 6 months. Not included: meters, laundry, parking." "Example: 200 kWh at 0.15 = 30.00" from the hotel's tariff (R24), only if the hotel sets typical use.
4. Odd length (R18): 365 nights = 12 bills and a last bill for 5 nights, 233.33 (1,400.00 / 30 x 5). 45 nights: 1,400.00 and 700.00.
5. Rules, one line each, only those set: cancellation (what is kept and returned), notice 30 days, late fee 25.00 after 5 days.
6. Left out: per-night lines (dropped on purpose, spec 05 asks for them), percent, a total that holds the deposit.

## Controls
Parking: a checkbox row in the existing extras fieldset (itemized, default off); Today updates. Back to rooms (quiet). Rest read-only.

## Interactions
Rules and Included open inline. No popover.

## STATE BOARDS
- ls-price-{allin,itemized,365n}-390.html, ls-price-{allin,itemized}-1280.html
- ls-price-itemized-parking-on-390.html, ls-price-vnd-390.html (8 digit rent, placeholder)
- ls-price-changed.html, -error.html, -offline.html
- ls-price-german-390.html (key "Monthly rent"), ls-price-rtl-390.html, ls-price-1-bill.html

## Edge cases
28 nights: 1 bill. 12 bills fold to a range. A rent with 8 digits fits at 390.

## Data
Everything from the quote. Check: Today + Later = Stay cost + deposit (builder test, not on screen).

## Change versus today
Ledger replaces the nightly list; bottom bar built. Today hides the numbers that decide.

## Rejected
1. A bar with the total only: hides the deposit. 2. A total that holds the deposit.

## Backend needed (proposed)
Quote object with lines (date, amount, kind), rules, deposit return days, part-period bill; answers in under 2 seconds for 365 nights; the quote call needs the CSRF cookie like today.
