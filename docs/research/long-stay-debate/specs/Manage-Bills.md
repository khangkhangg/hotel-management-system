# Manage-Bills: your bills and deposit

Journey G7 step 1. Rules: R8, R12, R20, R21, R25.

## Real app today (real component, mocked API; a live token needs the email)
- "Manage a booking": one card with hotel, address, code, dates, "Room: Deluxe" (a type, not a number), masked email, status, one sentence "Total, Paid, Still to pay"; buttons Send again, Cancel, Change dates; then a 14 field Check in online form (about 1,300 px on a phone); Messages.
- No language menu. The link lasts 1 hour. No bills, deposit or notice.

## Who, decision
Ana (itemized, phone), monthly. What do I owe and how do I pay?

## First screenful
The oldest unpaid bill: "December, due 1 Dec, 1,632.90, Open", button "Pay this bill". If late: badge Late, "Due 1 Nov, 24 days late", "1 more bill open" (Hugo 1,605.40 includes the 25.00 late fee, R21). If registration is missing and move in is within 14 days, it leads instead (DR 1).

## Sections
1. Bill lines, one table, each with its basis: Rent December 1,500.00; Internet 15.00; Parking 30.00; Service fee 25.00; Laundry November 4 loads at 5.00 = 20.00; Electricity 25 Oct to 24 Nov, 214 kWh at 0.15, "read 3,996.0 to 4,210.0, photo", 32.10, "12% more than October (31 days, October had 30)"; Water 9 m3 at 1.20, "read 109.4 to 118.4, photo", 10.80; Total 1,632.90. Missing reading (Room 210 water, R12): "Water: not read yet. It will be added to your next bill, with the dates."
2. All bills: Bill, Due, Amount, Status, and "Receipt" on paid rows (opens the lines). Oct 1,598.40 paid 28 Oct; Nov 1,610.20 paid 24 Nov. "Jan to Mar, 3 bills, not yet issued."
3. Deposit card: "Deposit 1,500.00, Held", kept apart from bills (R25). Move out: "Room checked 27 Nov. Refund by 4 Dec." Marco: "82.80 applied to your final bill, including a damage charge of 45.00, broken lamp, photo. Returned 1,417.20."
4. Your stay: Send confirmation again, Change dates (a request the hotel decides; on a long stay the 60 night check in guestbooking/inbox.go:59 must go), Messages, Give notice.
5. Check in online: folds to "Registration: sent" when done.
6. Header: language menu, which Manage lacks today. The email link carries `?lang=`.
7. Evidence: disputes need "the calculation" (Milwaukee guide, market-3). Left out: chart.

## Controls
Pay this bill (primary). Row (opens Manage-PayBill). Show lines (default open for the first bill).

## Interactions
Bill emails state reference and amount in text (R20). The signed link lasts the whole stay.

## STATE BOARDS
- ls-bills-open-{390,744,1280}.html
- ls-bills-late.html (Hugo), ls-bills-allin.html (Tom and Grace, no meters), ls-bills-all-paid.html, ls-bills-before-move-in.html ("Deluxe")
- ls-bills-expired-link.html ("Send me a new link", 60 second wait), ls-bills-link-sent.html
- ls-bills-change-dates.html, ls-bills-deposit-returned.html
- ls-bills-offline.html, -error.html, -loading.html
- ls-bills-{german,russian}-390.html, ls-bills-rtl-390.html

## Edge cases
12 bills: paid fold after 6 rows. Other site: "Change this on the site you booked with".

## Data
Bill rows, lines and deposit from the manage view. Email stays masked. Room number only after move in.

## Change versus today
New first card, bills, deposit, folded registration, language menu. Today money is one sentence.

## Rejected
1. Tabs Bills, Stay, Messages. 2. A PDF statement as the main view.

## Backend needed (proposed)
`GET /api/manage/{token}/bills`, `deposit` object, room number, languages, a long-lived signed link, a bill email with text reference.
