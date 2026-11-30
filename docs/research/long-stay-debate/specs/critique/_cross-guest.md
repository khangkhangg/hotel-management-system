# Critique: _cross-guest

1. Cross rule 1 "One page, no long-stay site" and rule 12 "Real gaps in today's app".
   Objection: the gap list is incomplete. Verified in code: the 60 night cap sits in 7 places (booking.go:140, calendar.go:222, reschedule.go:40, handlers.go:82, guestbooking/inbox.go:59, guestcare.go:407, promo/board.go:140), not 5. Manage shows a room TYPE, not a number (manage.go:237). The seed hotel takes no card. Manage links last 1 hour (manage.go:29).
   Alternative: add these four lines to rule 12.
   Severity: major. Verdict: CHANGE.

2. Cross rule 2 "Three money words, always in this order: Pay now, Then, Deposit. The deposit is never inside a total that is called cost."
   Objection: the deposit is inside Pay now (1,960.00). The rule holds only for "cost". A guest who adds the three figures gets 5,260 (1,960 + 2,800 + 500), which counts the deposit twice; the stay cost is 4,260. See Book-Price 1.
   Alternative: the rule says: Today (with its parts), Later, Stay cost, and the deposit as its own row with its own status word ("returned after move out").
   Severity: major. Verdict: CHANGE.

3. Cross rule 3 "R4 on every rule".
   Objection: right, but the specs break it themselves: "28 nights" and "365" (Book-Search), "42.90" example (Book-Price), "2 days" hold, "7 days" deposit return as plain text, a hidden "Pay at the hotel" with no setting named (Book-PayNow). Each needs a settings location. A rule that "is not set is not shown" also hides the cancel fee text from a guest.
   Severity: major. Verdict: CHANGE.

4. Cross rule 5 "Hotel's day, guest's locale, hotel currency via formatMoney. The seed hotel is VND, no decimals; boards use USD".
   Objection: agreed in principle, but the board numbers (1,400.00, 1,960.00) are decimal USD. The seed Deluxe is 12,000 VND a night (FACTS-guest 8), so on the real hotel a monthly rent is a figure in the hundreds of thousands or more, with no decimals. No board tests a ledger of 7 or 8 digit amounts at 390.
   Evidence: seen on the real page: "₫720,000 with taxes" for 60 nights and "₫36,000" for 3 nights (verified at 1280 and 390).
   Alternative: add one VND board at 390 (monthly rent of 7 or 8 digits) to Price and PayBill.
   Severity: major. Verdict: CHANGE.

5. Cross rule 6 "Panels: Pay a bill and Give notice are 480px side panels (full screen under 640px) on SidePanel. Decisions with a fee or refund stay in Dialog."
   Objection: Give notice is a decision with a fee or refund AND a form. By the rule it needs both. See Manage-Notice 4.
   Severity: major. Verdict: CHANGE.

6. Cross rule 7 "Folding: repeats fold into a range with a count. Paid months fold after 6 rows."
   Objection: right. But a paid row needs a receipt (Manage-Bills 6).
   Severity: minor. Verdict: CHANGE.

7. Cross rule 8 "Copy: every bank field and the reference have a Copy button. Reference format LS-<room>-<mmdd>".
   Objection: the reference format fails for Marta (no room before move in) and for Ana's 1212. See Book-PayNow 4.
   Severity: major. Verdict: CHANGE.

8. Cross rule 10 "Widths and languages: German about 40 percent longer, Arabic."
   Objection: Hindi, Bengali, Chinese, Urdu and Russian are not tested. Urdu uses a Nastaliq style where lines need more height. Spec 05 offers 10 languages; today the real page offers all 10 in the header select (verified), so Manage and Book have the same list. German is the only long-word board. Also "Monatsmiete" (Book-Price) is not the string the app will produce: the guest label is "Monthly rent" in a translation key, so the test must use the real German string.
   Alternative: add Russian (long words, 3 plural forms) and Urdu to the board list for the monthly card.
   Severity: minor. Verdict: CHANGE.

9. Cross rule 11 "Offline and error: Page is kept, details kept, Try again".
   Objection: a bank transfer reference that the guest copied before the network dropped is fine, but the Pay panel offline state should still show the reference and amount (they are static). Say it.
   Severity: minor. Verdict: CHANGE.

10. Spec 05 line "The first step loads in under 2 seconds on a mid-range phone over 4G".
    Objection: the long stay card needs a quote with bills, rules, deposit and inclusions (Book-Price backend). No board or spec says the quote stays within 2 seconds for 365 nights (12 bills).
    Severity: minor. Verdict: CHANGE.

## Strings the designer will want to keep and I could not verify

- Airbnb pages: cited from M3, not re-fetched.
- "Bank apps drop hyphens in the transfer note": I could not verify, so I did not use it.
- The VND decree and tax rule (M3 "Still unconfirmed"): not checked.

## What the designer got right

- The diagnosis of the 60 night limit is exactly right, and the false "Sold out for these dates?" message is real (verified at 1280, 61 nights).
- One page, no separate long-stay site, reusing translations, hold and footer.
- Pay now, Then, Deposit as three separate money words, with the deposit kept apart from "cost" on the stay total.
- Putting the fee and deposit on the first card and the three bills fold, so nothing is found after booking (M3 section 4).
- Arithmetic checked and correct: Marta 1,400 + 60 + 500 = 1,960; 3 x 1,400 + 60 = 4,260; Daniel 1,500 + 15 + 25 = 1,540 and 3,040 with the deposit; 6 x 1,540 = 9,240; Ana's December bill 1,632.90 from 7 lines; Marco 82.80 and 1,417.20.
- Dates: 10 Jan, 9 Feb, 11 Mar and 10 Apr are exactly 30 nights apart.
- Every line of the bill shows its basis (kWh, rate, readings period), matching what disputes need (Milwaukee guide).
- "Give notice" instead of "Cancel booking" after move in, with the effect shown before sending.
- Side panels, full screen under 640px, copy buttons on every bank field, reference in larger type, left to right bank fields in RTL.
- Rejected: urgency badges, a Monthly toggle, a statement PDF as the main view, tabs on Manage.
- Every board labelled with what is proposed and what exists today.

## Points I expect the designer to resist

1. Pay at the hotel hidden by default (Book-PayNow 1): they will say the deposit risk is obvious. The answer needs evidence or a setting.
2. "I have paid" (Manage-PayBill 3): they will say staff get false claims. My version changes no status.
3. Undo for notice (Manage-Notice 5): they will say a guest should be able to undo for an hour. My point is the freed nights.
4. Bottom bar on phone (Book-Price 6): they will say the bar hides the deposit. My answer puts the number in the bar.
5. Hold time as calendar days (Book-PayNow 2): they will say it is a setting. The default and the late-money case still need a screen.
