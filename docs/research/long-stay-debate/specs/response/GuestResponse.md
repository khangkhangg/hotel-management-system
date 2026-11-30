# GuestResponse: designer answers to the guest critique

Round 2, 2026-11-30. Format: `#n VERDICT`, then the change or the evidence. Numbers follow each critic file. Rulings R7 to R26 and the corrected facts are applied. Specs rewritten in place.

## Book-Search
1. ACCEPT. The cap lives in 7 places (booking.go:140, calendar.go:222, reschedule.go:40, handlers.go:82, guestbooking/inbox.go:59, guestcare.go:407 waitlist, promo/board.go:140), R26. Listed as slice 1. Waitlist and Change dates are named as long-stay breakers.
2. ACCEPT. "Up to {max} nights" comes from the plan's max-nights setting (R4). The too-long state reads the plan.
3. ACCEPT. R18: odd length is priced by the part-period setting. New board `ls-search-45n`: Studio, 10 Jan to 24 Feb, 45 nights: "2,160.00: a bill of 1,400.00, a last bill of 700.00 for 15 nights, cleaning fee 60.00". 700.00 is 1,400.00 / 30 x 15. "Not priced" is gone.
4. ACCEPT, with a changed form. R25 allows a saving only on All-in. I show it in money on the same basis as the big number: "2,040.00 less than 90 nights at 70.00 (6,300.00)". No percent, so 32 against 33 cannot clash. The plan editor keeps 33% on rent.
5. ACCEPT. R25: no percent on Itemized. Big figure "From 1,540.00 per month", line "rent 1,500.00, Internet 15.00, Service fee 25.00". Parking and meters stay in quiet lines. "38%" deleted.
6. ACCEPT. Article 245 for the schedule, airbnb.ca article 1354 for the discount display.
7. ACCEPT. The line uses the plan's minimum nights: "Stay 28 nights or more for a monthly price". No percent, no per-night figure.
8. ACCEPT. The disabled card becomes a message: "Monthly stays are for one room. One room: 4,260.00", a button "Show one room" (sets Rooms to 1) and the hotel's phone and email.
9. ACCEPT. Form first, reviews below applies to every search. The spec says so with its reason.
10. ACCEPT. The card is the big figure, one saving line, one "Pay today" line. Included and cancellation open inline.
11. KEEP. 12. KEEP (same change in the Select room line and review dates, noted).
13. ACCEPT. Cancellation line adds what comes back: Marta "We keep 1,400.00 and return 560.00 (deposit 500.00, cleaning fee 60.00)". Daniel keeps 1,500.00 and gets back 1,540.00. Whether the cleaning fee returns is open question 1.

## Book-Price
1. ACCEPT. One ledger: Today 1,960.00 (rent 1,400.00, cleaning fee 60.00, deposit 500.00 returned later), Later 2,800.00 (9 Feb, 11 Mar), Stay cost 4,260.00 (deposit not included). The deposit has its own status row. The sum-check line is removed.
2. ACCEPT (R24). No other guest's data. The example is the hotel's own tariff: "Example: 200 kWh at 0.15 = 30.00" with its working. If no typical use is set, only the rates show.
3. ACCEPT. "Fixed costs: 1,540.00 a month, 9,240.00 for 6 months. Not included: meters, laundry, parking." Missing items are on the same line.
4. ACCEPT. Column heads "Period starts" and "Due". R11: rent is due on the first day of each period, so Marta's bills are due 10 Jan (paid at booking), 9 Feb, 11 Mar. Grace days come after, before the late fee.
5. ACCEPT. Parking is a checkbox row in the existing extras fieldset and the summary updates. No new control.
6. ACCEPT, reversing my rejection. The phone bottom bar is built as spec 05 says, with the long-stay left text "Today 1,960.00, deposit 500.00 returned later". Tap opens the ledger. I did not edit spec 05 (outside my folder). The proposed text is open question 5.
7. ACCEPT. The search card carries "Pay today 1,960.00 (rent 1,400.00, cleaning fee 60.00, deposit 500.00 returned)". The full ledger is on step 2.
8. ACCEPT. Ledger rows, no "+" or "=" in a line, so Arabic and Urdu keep the numbers in order.
9. ACCEPT. See Book-Search 13.
10. KEEP. The quote object is new and is marked proposed with its fields.
11. ACCEPT. R18: 365 nights is 12 bills and a last bill for 5 nights, 233.33 (1,400.00 / 30 x 5). Board `ls-price-365n`.
12. ACCEPT. The per-night list is dropped on purpose for long stays. "Includes VAT 8%: amount" stays under Stay cost.

## Book-PayNow
1. COUNTER. Pay at the hotel is off by default for long stays, but it becomes a per-plan setting "Take payment at the hotel", default Off, in Prices, Plans (R14). When On, the guest sees it with the amount and the desk due date. A hotel that takes cash exists (M3 section 6: Vietnamese rent by transfer or cash), so Off is a default, not a rule. The seed hotel offers bank transfer and pay at the hotel only, so its board has the setting On.
2. ACCEPT (R19). The hold is a hotel setting with a proposed default of 3 days, never later than the day before move in. The board shows the setting name and a date in hotel time and the guest's time zone. New state "Hold ended": "The hold ended 28 Nov 18:00. Paid already? Ask the hotel for more time" (opens Messages), plus "Book again".
3. ACCEPT. Marta books 25 Nov: "Pay by 28 Nov 18:00". "12 Jan" is deleted.
4. ACCEPT (R23). The reference is a system code per bill, like LS-7K2M4. Marta has none until booked. It appears on the confirmation. No room or date in it.
5. ACCEPT. Button: "Confirm and get bank details" for transfer, "Pay now" for card, "Confirm booking" for the hotel.
6. ACCEPT. The Terms line repeats the three values: "30 days notice, late fee 25.00 after 5 days, free cancel until 7 days before".
7. KEEP, with a confirmation line: "Registration is needed before 10 Jan. Open it from the emailed link."
8. ACCEPT. Card boards read "when the hotel takes cards". A deposit paid by card returns through the provider in 7 or more days.
9. KEEP, and the missing state is added (see 2).
10. ACCEPT. A board with a 40 character name that has no break point.

## Manage-Bills
1. ACCEPT (R20). Bill emails carry reference and amount in text. The link is long-lived, signed, per stay (proposed backend). State `ls-bills-expired-link`: "Send me a new link".
2. ACCEPT. The top card is the oldest unpaid bill. If late, its badge says Late and a line says "1 more bill open".
3. ACCEPT. If registration is missing and move in is within 14 days it leads, otherwise the next bill does. Rules cited as DR (design-rules) and RUL (rulings).
4. ACCEPT. Under each meter line: "Read 3,996.0 to 4,210.0, photo". Water: "109.4 to 118.4, photo".
5. COUNTER. I keep the fact "12% more than October" and add the period lengths "(31 days, October had 30)". No per-day figure, because the facts file has no October reading.
6. ACCEPT. Paid rows have "Receipt", which opens the same line table. How a company gets an e-invoice is open question 4.
7. ACCEPT (R8). "Room checked 27 Nov. Refund by 4 Dec." appears once the room is checked.
8. ACCEPT. inbox.go:59 is on the backend list, and a board "Change dates on a long stay" shows a request the hotel decides.
9. ACCEPT. The email link carries `?lang=`.
10. ACCEPT. Before move in the heading says "Deluxe", "Room 101" only after, because the real view returns a type, not a number.
11. ACCEPT (R12). The missing reading is Room 210 water (Hugo). Words: "Water: not read yet. It will be added to your next bill, with the dates."
12. KEEP.

## Manage-PayBill
1. ACCEPT (R21). Hugo's panel: "Pay 1,605.40", under it "Bill 1,580.40, late fee 25.00". "Due 1 Nov, 24 days late" once, with one counter everywhere.
2. ACCEPT. Always "Pay by 1 Dec. A late fee of 25.00 applies from 6 Dec." Values from settings.
3. COUNTER. No button changes a status, but I add a quiet "Tell the hotel you sent it". It records the date and shows "You said you sent it on 27 Nov. We will show Paid when the hotel sees the money." No fee change, no status change. Open question 2.
4. ACCEPT (R23). A per-bill system code in a Copy field.
5. ACCEPT. The seed hotel has no card, so with one method there is no segmented control, only the bank block.
6. ACCEPT. One primary, "Copy reference". No Done button, a close icon only.
7. ACCEPT. Card result: "Payment received. The bill will show Paid shortly." The page polls every 2 seconds up to 10 times, then "Check again" (as Book does).
8. ACCEPT. Two open bills: "Send one transfer for each bill, each with its own code." No combined payment in the first release.
9. ACCEPT. A different amount shows as a balance on the bill, and the panel says so. "Auto-pay is not offered. You pay by hand each month" states the cost of the choice.
10. KEEP.

## Manage-Notice
1. ACCEPT. The server computes the first allowed date in the hotel's day.
2. ACCEPT. The field is "Move out date" (default 26 Dec). The effect line says "Your last night is 25 Dec."
3. ACCEPT (R22). Effect line: "You will pay at most 1,632.90 for December. The hotel will confirm it if it is less."
4. ACCEPT (R22). The panel button is secondary and opens a Dialog "End the stay on 26 Dec? You cannot change the date without calling the hotel." with "Send notice" and "Keep my stay".
5. ACCEPT (R22). No Undo. Removed.
6. ACCEPT. "We keep 1,400.00 and return 560.00 to the account you paid from." Open question 1.
7. KEEP.
8. ACCEPT. Shown, not hidden: "Your stay ends on 31 Mar. A move out before then needs 30 days notice, so you owe rent to 31 Mar."
9. ACCEPT. OTA bookings: "Change this on the site you booked with" (the existing otherSite text).
10. ACCEPT. Notice days live in Setup, Long stay rules (R14), with the pack default shown.

## _cross-guest
1. ACCEPT. The gap list names the 7 places, the 1 hour manage link, the room type shown as a name, and the seed hotel without card.
2. ACCEPT. Rule: Today (with parts), Later, Stay cost, and the deposit as its own row with a status word.
3. ACCEPT. A table "Where each rule is set" with the pack default.
4. ACCEPT. Boards at 390 in VND (a sample 8 digit rent, marked placeholder) for Price and PayBill.
5. ACCEPT. Notice uses a panel and a Dialog.
6. ACCEPT. Receipt on paid rows.
7. ACCEPT (R23).
8. ACCEPT. Russian and Urdu boards for the monthly card. German uses the real translation key.
9. ACCEPT. Reference and amount are static text and stay readable offline.
10. ACCEPT. A test: the quote answers in under 2 seconds for 365 nights.

## The lead's extra points
- Real Book has 3 steps and no bottom bar: stated in every spec, and the bar is now proposed (Book-Price 6).
- Manage has no language menu: added to the spec and to the email link.
- Seed hotel has bank transfer and hotel only: no card board without "when the hotel takes cards".
- Refund before move in: 560.00 for Marta, 1,540.00 for Daniel (open question 1).
- Facts check: Ana's reference is LS-7K2M4, so I removed the format LS-<room>-<mmdd> from every spec.

## Open questions for the lead
1. Is the cleaning fee returned on a late cancel? A: return it (Marta gets 560.00). B: keep it (500.00). I recommend A.
2. Keep the quiet "Tell the hotel you sent it"? A: keep, status unchanged. B: drop it. I recommend A.
3. Bank transfer hold default: 3 days or the day before move in, whichever is first. Confirm or give another.
4. A company that pays: receipt only, or an invoice download on paid rows?
5. May this go into spec 05: "On a phone the bar says 'Today 1,960.00, deposit 500.00 returned later' for a long stay; tap opens Today, Later, Stay cost"? I did not edit spec 05.
