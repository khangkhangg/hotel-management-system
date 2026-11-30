# Critique: Book-Search

Evidence tags: DS = design-system.md section.item, DR = design-rules.md item, RUL = RULINGS.md, F = long-stay-facts.md, M3 = long-stay-market-3.md.

1. Spec line: "Marta (phone, many languages) or Daniel (desktop)" and the 90 night search that "fails with HTTP 400".
   Objection: the diagnosis is right but the fix list is short. Evidence: I ran 61 nights at 1280 and got 400 and "Sold out for these dates?". The cap sits in 7 places, not 5: booking.go:140, calendar.go:222, reschedule.go:40, handlers.go:82, guestbooking/inbox.go:59, guestcare.go:407 (waitlist), promo/board.go:140.
   Alternative: list all 7 and name the waitlist and Change dates as long-stay breakers. A 90 night guest who hits "Tell me if a room frees up" gets a 400 on the waitlist.
   Severity: major. Verdict: CHANGE.

2. Line: "Settings come from the plan... a max-nights setting" and "Backend needed: Quote for 28 to 365 nights".
   Objection: 365 is written as a limit in F and in the sidebar of the board. R4 says no number is hard-coded.
   Evidence: RUL R4 (min and max nights are rules); F table "28 to 365 nights" is a Revenue value.
   Alternative: the board says "up to {max} nights" from the plan, and the "too long" state reads the plan, not "over 365".
   Severity: minor. Verdict: CHANGE.

3. Line: Select the monthly card "instead of the nightly card" for a type with a plan.
   Objection: the spec only shows round stays (90 nights, 1 Jan to 1 Jul). Most guests pick odd dates. A 45 night all-in stay is 30 nights plus a 15 night part period, and the last part period is "Not priced" (F open item 6). The card then has no honest big number. An itemized stay from 10 Jan has a part month on both ends.
   Evidence: F item 6, RUL "Last part period price: rent divided by 30 times nights, Not priced until Revenue decides". Concrete failure: a guest (Marta, phone) searches 10 Jan to 24 Feb, 45 nights, and sees a card with no total.
   Alternative: add a state board "odd length": big figure is "Known so far" with the priced months, and the unpriced tail as "to be confirmed", with a marked "proposed" tag. Or put the proposal (rent / 30 x nights) on the board as the default, marked proposed.
   Severity: blocker for the first release because it is the common case. Verdict: CHANGE.

4. Line: "33% less than 90 nights at 70.00 (rent 4,200.00 against 6,300.00)" next to the big figure "4,260.00 for 90 nights".
   Objection: the card compares rent (4,200) but the big number includes the 60.00 cleaning fee (4,260). A guest who subtracts 6,300 minus 4,260 gets 2,040, which is 32 percent, not 33. 33 vs 32 is a small gap, but it is a guest-visible mismatch on the first screen, and the saving claim is the sales argument.
   Evidence: 4,260 / 6,300 = 67.6 percent, saving 32.4 percent. M3 section 4: guest complaints are about flat cleaning fees; Airbnb prices the fee into the breakdown (airbnb.com/help/article/245).
   Alternative: compute the saving on the same basis as the big number: "32% less than 90 nights at 70.00 (4,260.00 against 6,300.00, cleaning fee included)".
   Severity: major. Verdict: CHANGE.

5. Line: Itemized "38% less than nights at 80.00" under a big "1,500.00 per month".
   Objection: Daniel pays 1,540.00 every month (Internet 15 and Service fee 25 are fixed, FACTS-guest item 15), so the headline understates his real monthly cost by 2.7 percent, and the real saving is 36 percent (9,240 against 14,480 over 181 nights at 80.00). A headline that omits fixed charges is the "fee found later" complaint.
   Evidence: FACTS-guest 15, F "Monthly extras". M3 section 4 "Guests dislike flat fees and post-trip utility charges. Show them before booking."
   Alternative: big figure "From 1,540.00 per month" with "rent 1,500.00 plus Internet and Service fee", or keep 1,500.00 and make the saving 36 percent on rent plus fixed fees. Parking and meters stay in the quiet lines.
   Severity: major. Verdict: CHANGE.

6. Line: citation "(airbnb.com/help/article/245)" for "Airbnb shows the monthly discount on the search card and fixes the price at booking".
   Objection: article 245 supports the fixed price and the payment schedule. The discount in search and breakdown is article 1354 (airbnb.ca/help/article/1354), per M3 section 4.
   Alternative: cite both, with the right claim on each.
   Severity: minor. Verdict: CHANGE.

7. Line: "Under the hotel's minimum: nightly cards, plus one quiet line '28 nights or more cost less per month', only when a plan exists."
   Objection: "28" must come from the plan min nights (R4). Also the line leads a guest at 20 nights to try 28, but the nightly cards then rise or fall with no price shown for 28. That is a hint with no number.
   Evidence: RUL R4; DR 7 "numbers say what they are compared with".
   Alternative: "28 nights or more: from 46.67 per night" (1,400 / 30) using the plan, or no line.
   Severity: minor. Verdict: CHANGE.

8. Line: "If Rooms is above 1 on a long stay the monthly card is disabled with 'Monthly stays are for one room'".
   Objection: a family of 5 needs 2 rooms for 3 months and now sees no price at all, and the nightly card is hidden (item 3), so the guest has no way forward but to leave. The real form has a Rooms field today.
   Evidence: spec 05 allows several rooms in one booking; RUL "one room per stay in the first release" is an owner ruling, so the rule is fine, but the dead end is not. DS 5.11 "Disabled buttons with no reason" is satisfied by the reason, yet there is no next step.
   Alternative: keep the ruling, show the one-room price ("per room") and the hotel phone/email under the message, as spec 05 does for Change dates.
   Severity: major. Verdict: CHANGE.

9. Line: "First screenful: the form, then results. Reviews and hotel text move below the results (design-rules R1)".
   Objection: moving reviews and hotel text is a change to the whole Book page for ALL bookings, not only long stays. Nightly guests lose the hotel's text above the form.
   Evidence: spec 05 header lines; DR 12 "write the change with its reason". The spec gives a reason only for long stay.
   Alternative: say the reorder applies to every search (my reading) or only when dates give a monthly card, and state it.
   Severity: minor. Verdict: CHANGE.

10. Line: Edge case "1 type: one card. 6 types: stacked."
    Objection: stacked at 390 means the monthly cards each have a big figure, saving line, 3 lines of included, and a button: about 300px each. 6 types is 1,800px. Included lines should fold after the first card.
    Evidence: DS 3 Cards 3 "title, one main fact, at most 2 supporting lines". Each card in the spec has about 5 lines (big, "3 bills", saving, "Deposit", "Included", cancellation).
    Alternative: card holds big figure, saving, one deposit line; "Included" and cancellation open inline (like Price does).
    Severity: major. Verdict: CHANGE.

11. Line: "Left out: a Nightly/Monthly toggle, a calculator, urgency badges."
    Objection: none. Keep.
    Verdict: KEEP (minor).

12. Line: "Date shows as '10 Jan 2027' (today's summary prints 2027-01-10)".
    Objection: correct, and I confirmed today's page prints `2027-01-10` in the summary. Keep, but note that the same change is needed in the Select room line and in the reviews date.
    Verdict: KEEP (minor).

13. Line: "Cancellation: Free cancellation until 7 days before move in" on the card.
    Objection: the seed hotel today says "No charge if you cancel 2 or more days before arrival. After that, the first night is charged." The long-stay line says free until 7 days and then first month kept. A guest with a 90 night booking needs one more fact: what is refunded when they cancel inside the 7 days (the deposit and the cleaning fee). The card says only the free part.
    Alternative: "Free until 7 days before move in. After that the first month's rent is kept; the deposit comes back." in one sentence from the setting.
    Severity: minor. Verdict: CHANGE.
