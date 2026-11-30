# FACTS-guest: facts for the guest long-stay boards

Adds to `docs/research/long-stay-facts.md` (corrected 2026-11-30) and contradicts nothing in it. Facts win.

## Checked in the real app (127.0.0.1:5401, `main-hotel`)
- 3 guest steps, no phone bottom bar. Button "Show rooms". Pay options: bank transfer, pay at the hotel (no card).
- 61 nights or more returns 400 and the page says "Sold out for these dates?". The cap is in 7 places (see _cross-guest 12).
- Seed hotel: VND, Deluxe 12,000 and Suite 30,000 a night, VAT 8%.
- Manage: room type shown, masked email, no language menu, link valid 1 hour, quote needs the CSRF cookie.

## Derived from the facts file (arithmetic only)
- Marta: 10 Jan, 9 Feb, 11 Mar, 10 Apr are 30 nights apart. 3 x 1,400.00 + 60.00 = 4,260.00. Today 1,960.00. Later 2,800.00. Nightly 90 x 70.00 = 6,300.00, so 2,040.00 less. Rent is due on the first day of each period.
- 45 nights, Studio, 10 Jan to 24 Feb: 1,400.00 + 700.00 (15 nights, 1,400.00 / 30 x 15) + 60.00 cleaning = 2,160.00, deposit 500.00 on top, Today 1,960.00. 365 nights: 12 bills plus 5 nights at 233.33.
- Daniel: 181 nights, 6 bills. Fixed 1,540.00 a month, 9,240.00 for 6 months, plus deposit 1,500.00, Today 3,040.00. Hotel example: 200 kWh at 0.15 = 30.00.
- Ana December: 1,500.00 + 15.00 + 30.00 + 25.00 + 20.00 + 32.10 + 10.80 = 1,632.90. Reference LS-7K2M4 (system code). The 12% rise: November period 31 days, October 30.
- Hugo: 1,580.40 + late fee 25.00 = 1,605.40, 24 days late, fee posted 6 Nov. Missing reading: Room 210 water due 24 Nov.
- Marco: refund 1,417.20 after the final bill of 82.80, room checked 27 Nov, refund by 4 Dec.
- Late cancel inside 7 days (proposed, open): Marta keeps 1,400.00 and gets 560.00 back; Daniel keeps 1,500.00 and gets 1,540.00 back.
- Notice: Ana on 25 Nov, last night 25 Dec, move out date 26 Dec; December bill at most 1,632.90.

## New, for the boards only
- Bank hold: proposed default 3 days, never later than the day before move in. Marta books 25 Nov and pays by 28 Nov 18:00, hotel time.
- Room number shows only after move in. Language menu on Manage lists the same 10 languages.
- Deposit statuses: Held, Returned, Kept.
