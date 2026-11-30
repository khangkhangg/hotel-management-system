# Book-Search: dates and results for a long stay

Journey G6 step 1. Rules: R4 (every number is a hotel setting, hidden if unset), R5, R18, R25, R26.

## Real app today (127.0.0.1:5401/book/main-hotel)
- 3 steps (Room, Your details, Confirmation). Spec 05's 4 steps and bottom bar are not built.
- Order: header, hotel text and reviews, then the form (Arrival, Departure, Adults, Children, Rooms, Promo, "Show rooms"). At 1280 the form starts 457 px down.
- Card: name, guests, free rooms, size, cancellation text, price "with taxes", "Select room".
- 61 nights or more fails with HTTP 400 and the page says "Sold out for these dates?" with the waitlist. False. The cap is in 7 places: booking.go:140, calendar.go:222, reschedule.go:40, handlers.go:82, guestbooking/inbox.go:59, guestcare.go:407 (waitlist), promo/board.go:140.

## Who, decision
Marta (phone) or Daniel (desktop). Is this monthly price right?

## First screenful
Form, then results. Reviews and hotel text move below the results for every search (DR 1; the form is under the fold on a phone).

## Sections
1. Form unchanged. Labels stay Arrival and Departure (no plan chosen yet). A quiet count "90 nights".
2. Results: a room type with a plan gets one **monthly card** instead of the nightly card. Others stay nightly.
   - All-in, Studio, 90 nights: big "4,260.00 for 90 nights"; "2,040.00 less than 90 nights at 70.00 (6,300.00)"; "Pay today 1,960.00 (rent 1,400.00, cleaning fee 60.00, deposit 500.00 returned)".
   - Itemized, Deluxe: big "From 1,540.00 per month"; "rent 1,500.00, Internet 15.00, Service fee 25.00"; quiet "Parking, electricity and water extra". No percent (R25).
   - Odd length (R18), Studio 10 Jan to 24 Feb, 45 nights: "2,160.00 for 45 nights: a bill of 1,400.00 and a last bill of 700.00 for 15 nights" (1,400.00 / 30 x 15).
   - Open inline: Included, and "Free until 7 days before move in. After that we keep the first month, 1,400.00, and return 560.00 (deposit, cleaning fee)". Daniel: keeps 1,500.00, returns 1,540.00.
   Evidence: Airbnb help article 245 (schedule) and airbnb.ca article 1354 (discount in search).
3. Under the plan's minimum: nightly cards and the line "Stay 28 nights or more for a monthly price" (minimum from the plan).
4. Over the plan's maximum: "Online stays go up to {max} nights. Write or call", with the hotel's phone and email.
5. Rooms above 1: message "Monthly stays are for one room. One room: 4,260.00", button "Show one room", contact line.
6. Left out: toggle, calculator, urgency.

## Controls
Show rooms (primary, as today). Select room (one per card). Show one room (secondary).

## STATE BOARDS (`docs/mockups/guest/`)
- ls-search-{allin,itemized,45n}-390.html, ls-search-{allin,itemized}-1280.html, ls-search-allin-744.html
- ls-search-short-stay.html, ls-search-too-long.html, ls-search-multiroom.html
- ls-search-empty.html, -error.html, -offline.html, -loading.html
- ls-search-{german,russian,urdu}-390.html (card with the real translation keys), ls-search-rtl-390.html

## Edge cases
6 types: stacked. Dates read "10 Jan 2027" (today 2027-01-10).

## Change versus today
Form first, monthly card, no 60 night cap. A 90 night search now ends in a false sold-out message.

## Rejected
1. A "Monthly stays" page. 2. Two cards for one room.

## Backend needed
Lift the cap in the 7 places. Quote for the plan's min to max nights returns plan model, bills (with the part-period bill), fees, deposit, inclusions, rules, nightly comparison. Max-nights and part-period settings.
