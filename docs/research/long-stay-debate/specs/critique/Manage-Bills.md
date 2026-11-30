# Critique: Manage-Bills

1. Spec line: "Guest opens the emailed one-time link (valid 1 hour)" and "Ana ... on a phone, once a month".
   Objection: the screen is designed for a monthly visit, but the door to it lasts 1 hour. A bill email sent on 25 Nov and opened on 28 Nov lands on "expired link", then a 60 second wait for a new email (the spec's own states Is-bills-expired-link, Is-bills-link-sent). For a guest who pays by transfer, the bill and its reference are behind this door every month.
   Evidence: api/internal/guestbooking/manage.go:29 (LinkLife is one hour). Concrete failure: Ana opens the 25 Nov email on Saturday 28 Nov, sees "link expired", must type booking code and email again, wait for the new email, and she is at the bank app with a due date on 1 Dec.
   Alternative: for a long stay, the bill email itself carries the bank reference and amount in text (no link needed to pay), and the link for a long stay lasts until the bill is due or for 7 days. Mark "proposed", owner to rule on link life.
   Severity: blocker. Verdict: CHANGE.

2. Line: "Next bill card (the one decision): December, due 1 Dec, 1,632.90, status Open, button Pay this bill."
   Objection: for Hugo (two open bills, one 24 days late) the "Next bill" is ambiguous. The spec's edge list says "Two open bills (Hugo)" in PayBill, but this spec never says the card shows the oldest unpaid bill first. A guest in debt reads "Next bill: December" and ignores November.
   Evidence: F "Hugo Tran November bill 1,605.40 24 days late"; DR 1 "lead with the one thing this role came to do".
   Alternative: the card is the oldest unpaid bill, labelled "Late" when late, and a line under it "1 more bill open".
   Severity: major. Verdict: CHANGE.

3. Line: "Check in online moves below, and folds to one row 'Registration: sent' once done (R2)."
   Objection: before move in, registration is the one thing the guest must do, and it is buried under a bill list. Marta, 3 days before 10 Jan, with no bills open, sees the bills table first. Also "R2" is the wrong number: RULINGS R2 is who waives a late fee; the fold rule is design-rules 2. The same for "(R7)" in item 1 of Sections: RULINGS R7 is meter reading, design-rules 7 is "numbers say what they are compared with".
   Evidence: the real page puts Check in online as a 14 field form of about 1,300px on a phone (spec). DR 1 and DR 7 apply; the citation mismatch makes the spec hard to check.
   Alternative: order by state: if not registered and move in is within 14 days, the registration card leads; otherwise the next bill leads. Cite rules as "DR 2" and "RUL R2" always.
   Severity: major (order), minor (citations). Verdict: CHANGE.

4. Line: "Lines open as a table: Rent December 1,500.00; Internet 15.00; Parking 30.00; Service fee 25.00; Laundry November 4 loads at 5.00 = 20.00; Electricity 25 Oct to 24 Nov 214 kWh at 0.15 = 32.10 ('12% more than October'); Water 9 m3 at 1.20 = 10.80; Total 1,632.90."
   Objection: the arithmetic is right (1,500 + 15 + 30 + 25 + 20 + 32.10 + 10.80 = 1,632.90, checked). But the line omits the readings (3,996.0 to 4,210.0, 109.4 to 118.4) and the photo, which the facts have. The only dispute defence in the market sources is "pull the meter history, check for leaks, and share the calculation" (Milwaukee guide), and Genea stores a photo with each reading.
   Evidence: F Ana table; milwaukeepm.com/blog/landlord-utility-billing; getgenea.com/products/submeter-billing.
   Alternative: under each meter line, quiet text "Read 3,996.0 to 4,210.0, photo". "12% more than October" stays.
   Severity: major. Verdict: CHANGE.

5. Line: "Electricity ... 12% more than October".
   Objection: a comparison is good (DR 7), but the reader needs "than October" to be the same length of period. October's period had 25 Sep to 24 Oct (30 days), November 31 days. A 12 percent rise can come from one extra day.
   Alternative: compare per day: "7.0 kWh a day, up from 6.3". The facts do not give October's reading, so mark the figure "proposed".
   Severity: minor. Verdict: CHANGE.

6. Line: "All bills: table Bill, Due, Amount, Status... More than 6 rows fold paid months to 'Oct to Nov, 2 paid'".
   Objection: the fold is fine for the guest. But a paid month hides the receipt. Guests need proof of rent for a visa or a company (M3: Vietnam company tenants need a transfer note; e-invoice paths). A folded "2 paid" has no download.
   Evidence: M3 section 6 (invoices and receipts, company paths); the spec also lists "a download all button" as left out.
   Alternative: keep the fold; each paid row (when unfolded) has "Receipt", which opens the same line table. State that e-invoice and VAT are an open decision.
   Severity: major. Verdict: CHANGE.

7. Line: "Deposit card: 'Deposit 1,500.00, held.' ... Marco: 'Applied 82.80 to your final bill, including a damage charge of 45.00 for a broken lamp, photo. Returned 1,417.20.'"
   Objection: Marco's deposit story is staff-side data. The guest can see the photo and the damage line. Privacy fine for his own booking. But "once the room is checked" has no date. Without a promise date the 7 days is a setting that starts at an unknown moment.
   Alternative: show "Room checked 27 Nov, refund by 4 Dec" once the check is done.
   Severity: minor. Verdict: CHANGE.

8. Line: "Your stay: existing buttons (confirmation, change dates, messages) as a quiet row; Cancel is replaced by 'Give notice' after move in."
   Objection: "Change dates" for a long stay is capped at 60 nights by the guest change request code (guestbooking/inbox.go:59). Ana, with a 181 night stay, taps Change dates and gets a 400. The spec lists the 60 night limit as a Book problem only.
   Evidence: inbox.go:59 `to.Sub(from) > 60*24*time.Hour`.
   Alternative: add inbox.go to the backend change list (the FACTS says it, but this spec does not), and add a board for Change dates on a long stay: what does the move do to bills?
   Severity: major. Verdict: CHANGE.

9. Line: "No language menu on Manage. Language menu added to the header."
   Objection: verified true (the manage page has no language control, only reads the saved choice or the browser). Good. But the saved choice is `localStorage`; a guest opening the email link on another device sees English again. For long stays, the bill email must go out in the guest's language and the link carry `?lang=`.
   Evidence: manage/+page.svelte reads `localStorage.getItem('guest-locale')` and `?lang=`.
   Alternative: link includes lang; add to the email board.
   Severity: minor. Verdict: CHANGE.

10. Line: Heading "Ana Reyes, Room 101, 1 Oct 2026 to 31 Mar 2027".
    Objection: the real page shows the room TYPE ("Room: Deluxe"), not a number (manage.go:237). A room number is new data. FACTS-guest 22 says shown only after move in; but the heading is also on the board for a not-yet-in guest unless the board says otherwise. Also the name: the real page shows a masked email and no name; showing the name is new, but it is the guest's own.
    Evidence: manage.go:237 `string_agg(distinct t.name...)` gives type names.
    Alternative: mark "Room 101" and the name as proposed; before move in show "Deluxe".
    Severity: minor. Verdict: CHANGE.

11. Line: "Edge cases: 1 bill; 12 bills; a missing reading reads 'reading not taken yet, billed on the next bill'."
    Objection: a missing reading is the hotel's failure, and the guest sees it as "yet". Meter reading at Room 305 is overdue (F: due 24 Nov, missing). The guest then gets 2 months of meters in one bill, a surprise that the spec words as comfort. Also the 24 day late Hugo case: "fee visible".
    Alternative: "Not read yet. Meters from 15 Nov will be added to the 15 Dec bill." with dates.
    Severity: minor. Verdict: CHANGE.

12. Line: "Rejected: Tabs Bills / Stay / Messages; a statement PDF as the main view."
    Objection: none. Agreed with both.
    Verdict: KEEP (minor).
