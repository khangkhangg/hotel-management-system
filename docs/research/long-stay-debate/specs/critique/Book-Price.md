# Critique: Book-Price

1. Spec line: "Pay now (bold figure): Marta 1,960.00 = first bill 1,400.00 + cleaning fee 60.00 + deposit 500.00".
   Objection: the three numbers Pay now, Then, Deposit do not read in 5 seconds because the deposit is counted twice on the page: inside 1,960.00 and again as section 5, while "Total stay cost" (4,260.00) leaves it out. A guest who adds 1,960 + 1,400 + 1,400 gets 4,760, not 4,260, and sees no reason. The sum check in the spec (Pay now + Then = Total + deposit) is for the designer, not the guest.
   Evidence: scenario, Marta on a phone at 390, one screenful of about 700px. Cross rule 2 "deposit never inside a total called cost" is kept, but the reader still needs the gap explained.
   Alternative: one small ledger table in this order: "Today 1,960.00 (rent 1,400.00, cleaning fee 60.00, deposit 500.00 returned later)"; "Later 2,800.00 (9 Feb, 11 Mar)"; "Stay cost 4,260.00, deposit not included". The deposit row has its own status word "Returned after move out", so it never looks like cost. Delete section 5 as a separate block, fold its rule text into Rules.
   Severity: major. Verdict: CHANGE.

2. Line: "Total stay cost: Daniel 'Known costs over 6 months 9,240.00' ... 'Electricity and water are extra, for example 214 kWh and 9 m3 cost 42.90.'"
   Objection: the example is Ana Reyes's real readings (FACTS-guest item 15: "an example from Ana's readings"). In production the page would show another guest's consumption, or a number that no setting holds. R4 says every number is a hotel setting, and DS 6.8 says no private data to more people.
   Evidence: F "Ana Reyes" table; DS 6.8; RUL R4. Also 42.90 is in USD while the seed hotel is VND, and electricity at 214 kWh for a Deluxe room is a made-up usage unless the hotel sets it.
   Alternative: a hotel setting "typical monthly use" (kWh and m3) that feeds the example, shown only when set, labelled "Example from the hotel, not a forecast". If unset, show the rates only.
   Severity: major. Verdict: CHANGE.

3. Same line: is "Known costs over 6 months 9,240.00" honest or confusing?
   Objection: it is arithmetic-honest (6 x 1,540) but confusing, for three reasons. It sits where Marta's "Total stay cost" sits, so a guest reads it as the total. "Known" is a word that needs a definition. It leaves out parking, laundry, meters and the deposit, which M3 names as the hidden-fee complaints.
   Evidence: M3 section 4 ("utilities billed after the trip"); Milwaukee guide quote "Vague language is the single biggest driver of tenant disputes" (milwaukeepm.com/blog/landlord-utility-billing).
   Alternative: "Fixed costs: 1,540.00 a month, 9,240.00 for 6 months. Not included: meters, laundry, parking." Name the missing things on the same line, not in the next one.
   Severity: major. Verdict: CHANGE.

4. Line: "Then (table, 3 rows, fold repeats): Marta '9 Feb, 11 Mar: 1,400.00 each'".
   Objection: the column does not say whether 9 Feb is the day the new 30 nights start or the day the money is due. F says all-in rent is "due 5 days after the period starts" so the money is due 14 Feb and 16 Mar. The 9 Feb row hides the due date, and the guest cannot plan the transfer. FACTS-guest and F disagree too: F's plan row says 5 days after the period, F's list for Tom and Grace says due 15 Dec, the day the period starts.
   Evidence: F plan table "Rent due: 5 days after the period starts"; F Statements table "Tom and Grace Month 2, due 15 Dec".
   Alternative: column headings "Period starts" and "Due". Owner to settle the fact before boards are built (note it in the log).
   Severity: major. Verdict: CHANGE.

5. Line: "Parking (switch, default off, itemized only, changes Pay now)".
   Objection: the real page puts optional extras as checkboxes in the form (fieldset "extras", web/src/routes/book/[slug]/+page.svelte). The spec puts a switch into the summary card, which is read-only today. Two ways to pick an extra on one page. DS says reuse the project's own component.
   Evidence: DR 8 (use shared components); DS 3 "Other components" is silent on switches, so a new control is a new variant.
   Alternative: parking as a checkbox in the form's extras fieldset, price card updates. If the card must keep the switch, the board must say it is a new variant and why.
   Severity: minor. Verdict: CHANGE.

6. Line: "A bottom bar with only the total (spec 05): it hides whether the total includes the deposit" (Rejected 1), and "On a phone it moves above the form".
   Objection: spec 05 line 18 and line 25 say the phone has a fixed bottom bar with the breakdown and the main button. This spec rejects it and puts a card over the form, so the main button is below the form, off screen. The reasoning is good (the bar says what the price covers) but it changes a binding spec without writing the change into spec 05.
   Evidence: spec 05 "Stay summary on a phone"; DR 12; RUL R5 allows a deliberate change only if the board says so. This board says "Change versus today", not "versus spec 05".
   Alternative: keep the bar and make its left side read "Today 1,960.00 · incl. deposit 500.00", tap opens the ledger from item 1. Then the bar carries the number the guest decides on and the button stays reachable.
   Severity: major. Verdict: CHANGE.

7. Line: "Pay now figure is under 'Select room', on the details step; the card moves above the form".
   Objection: a guest chooses a room on step 1 and meets Pay now for the first time on step 2, after choosing. Search shows the big total (4,260.00) but not the 1,960.00 due today. Marta could be surprised at the second screen and leave, because the question "can I afford the first payment" is decided at room choice.
   Evidence: Book-Search card shows deposit and rent but never Pay now; cross rule 2 says the three numbers are "always in this order".
   Alternative: add "Pay today 1,960.00 (incl. deposit)" as one line on the search card, with the full ledger on step 2.
   Severity: major. Verdict: CHANGE.

8. Line: "Pay now: Marta 1,960.00 = first bill 1,400.00 + cleaning fee 60.00 + deposit 500.00" in Arabic and Urdu.
   Objection: an inline equation with "+" and "=" in a right to left paragraph reorders in the bidi algorithm. Numbers keep their order (spec 05), but the operators sit on the wrong side.
   Evidence: spec 05 "Arrows and other direction icons mirror. Numbers, prices keep their order." The spec's own RTL board (Is-price-rtl-390) is where it shows. I did not render the new board, because it is not built.
   Alternative: write the parts as lines in the ledger (item 1), not as an equation.
   Severity: minor. Verdict: CHANGE.

9. Line: "Rules (one line each, only the set ones): Cancellation 'free until 7 days before move in, then first month kept (1,400.00)'. Notice '30 days to end early'. Late fee '25.00 after 5 days'".
   Objection: the cancellation line says 1,400.00 as the kept amount, but the guest paid 1,960.00. After keeping 1,400.00, what is refunded: 560.00? The rule does not say, and Manage-Notice (item 6) repeats the gap.
   Evidence: spec 05 "The page states the refund or the penalty amount before the guest confirms".
   Alternative: "Cancel inside 7 days: we keep 1,400.00 and return 560.00".
   Severity: major. Verdict: CHANGE.

10. Line: "Quote lines with date, amount, kind; a `rules` object; deposit return days".
    Objection: every number on this page comes from a quote that does not exist, and "Quote for 28 to 365 nights" is the same quote endpoint with a 60 night cap. The real quote endpoint answers 403 without the CSRF cookie (verified), so the plan, deposit and bill list need the same path.
    Evidence: curl to /api/public/main-hotel/quote returned 403 csrf; the page itself posts quotes with a CSRF token.
    Alternative: say in the spec that the quote object is new, with a list of its fields, and mark it "proposed". It already says "Backend needed", so this is KEEP with a note.
    Severity: minor. Verdict: KEEP.

11. Line: "28 nights: 1 bill. 365 nights: 12 bills, folded to a range."
    Objection: 365 nights all-in gives 12 bills of 30 nights and 5 left over nights (360 + 5), which is a part period of 5 nights, not 12 clean bills. Same unpriced tail as Book-Search item 3.
    Evidence: arithmetic, 365 / 30 = 12 remainder 5. F billing "Every 30 nights from arrival".
    Alternative: board for a stay with a tail.
    Severity: major. Verdict: CHANGE.

12. Line: "Left out: the per-night list (folded into '90 nights')".
    Objection: spec 05 requires "a line for each night, then taxes and fees, then the total". For long stays a per-night list is useless, so dropping it is right, but the VAT line in the real summary ("Includes VAT 8%") is also dropped. Tax lines are a legal part of the quote.
    Evidence: spec 05 "price shown includes a line for each night, then taxes and fees, then the total"; the real card prints "Includes VAT 8%" (seen in the details step code, vatForStay).
    Alternative: keep "Includes VAT 8%" under Stay cost, and say the per-night list is dropped on purpose.
    Severity: major. Verdict: CHANGE.
