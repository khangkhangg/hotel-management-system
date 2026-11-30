# Critique: Book-PayNow

1. Spec line: "Pay at the hotel is hidden for long stays because a first bill and a deposit cannot wait for a desk (an unpaid deposit at move in is the hotel's main risk). If the hotel allows it, it stays."
   Objection: the reason is asserted with no source. Market-3 says Vietnam rent is often by transfer or cash, and the seed hotel offers exactly `bank_transfer` and `hotel` (verified in the API answer). Hiding "hotel" by default removes the cash route of the main market. The hotel that wants cash has to find a setting the spec does not name.
   Evidence: M3 section 6 ("Vietnam: rent often paid by transfer or cash"); RUL R4 (every rule configurable, boards show where it is set and its default); the spec names no setting.
   Alternative: a setting "Take payment at the hotel for long stays" with a default and its place on the setup board. Default may stay off, but then the board must show that setting. A hidden choice is also a roles case: DS 7 "a hidden action and a disabled action look different. Say which."
   Severity: major. Verdict: CHANGE.

2. Line: "Words under Bank transfer: 'Send 1,960.00 within the hold time. We keep the room until then.' The hold time is the hotel's setting... boards show '2 days' as a placeholder".
   Objection: 2 days is too short for a foreign guest. Marta Silva (the spec says she uses many languages, so assume a foreign bank) books on Friday evening Vietnam time. The hold ends Sunday evening. Her international transfer starts Monday and takes days. The room is released, the money arrives later, and the spec says nothing about money that arrives after the hold ends.
   Evidence: scenario above. M3 section 6 notes weekday transfer times and the PayBill spec itself says transfers take "1 to 2 working days" if the hotel sets it. A 2 day hold in calendar days does not cover 2 working days.
   Alternative: hold counted in working days, or show the date and time of the end of the hold in the guest's own time zone with the hotel's day alongside; and a state "Hold ended, money received" with the desk deciding. A "Book again" is a poor answer for a paid guest.
   Severity: blocker. Verdict: CHANGE.

3. Line: Confirmation block "Pay now 1,960.00 by 12 Jan".
   Objection: this date contradicts the hold. Marta books around 25 Nov, arrives 10 Jan, and the transfer must arrive within 2 days (the "hold time"). "By 12 Jan" is 2 days AFTER move in, so the deposit would be unpaid at move in, which the spec calls the main risk. One of the two lines is wrong.
   Evidence: F "Marta Silva arrives 10 Jan 2027"; this spec items 3 and 6.
   Alternative: "Pay by 27 Nov (hold ends 27 Nov 18:00)", from the setting.
   Severity: major. Verdict: CHANGE.

4. Line: reference "LS-MS-0110" on the confirmation and "LS-<room>-<mmdd>" in FACTS-guest.
   Objection: the reference format does not hold. The format needs a room number, but the guest gets a room number only after move in (FACTS-guest 22), so Marta gets initials ("MS"). Ana's December bill is LS-101-1212, but the bill is due 1 Dec, which the format would write as 1201. One of the facts is wrong, and matching by hand depends on this string.
   Evidence: F "Bank reference LS-101-1212" for the bill due 1 Dec; FACTS-guest 18 (Hugo LS-210-1101 is consistent, Ana's is not).
   Alternative: the reference is the booking code plus the bill number: "LS-4F7K-B1". Short, unique, no room and no date to get wrong. Owner to rule.
   Severity: major. Verdict: CHANGE.

5. Line: "Button 'Confirm booking' (unchanged, one primary)".
   Objection: for a 90 night stay the button commits the guest to a 1,960.00 transfer and a cancellation rule. "Confirm booking" says nothing about the effect. DS Form 6 says the bar "names the action". The real app already switches to "Pay now" when card is chosen (`kind === 'card' ? payNow : confirm`).
   Alternative: "Confirm and get bank details", which says what happens next.
   Severity: minor. Verdict: CHANGE.

6. Line: "Terms line before the button: 'By confirming you accept the rules above' linking Terms".
   Objection: "the rules above" are the cancellation, notice and late fee lines from Book-Price. On a phone the guest has scrolled past them, as there are 7 blocks between. The link goes to Terms (exists) which has no long-stay content, so the guest accepts rules that live in a different place.
   Evidence: Book-Price sections 6 and 7; the real Terms page route exists; I did not check whether it has any long-stay text.
   Alternative: repeat the three rule values in the line ("30 days notice, 25.00 late fee after 5 days, cancel free until 7 days before"), in the same sentence key, from settings (R4).
   Severity: minor. Verdict: CHANGE.

7. Line: "Your details: as today. Add nothing. Passport and registration stay in Manage 'Check in online'".
   Objection: partly right. For a stay of 90 days to 6 months, the hotel needs registration data before move in, and Manage is behind a 1 hour emailed link. Marta would sign in again with code and email, then find a 14 field form. Better to offer "Fill in later" with a date.
   Evidence: manage.go:29 (LinkLife is 1 hour); web manage page has a 14 field "Check in online" form.
   Alternative: keep the booking form unchanged, and put a line on the confirmation: "Registration is needed before 10 Jan. Open it from the email link".
   Severity: minor. Verdict: KEEP (with the confirmation line).

8. Line: "Card goes to the provider ... polled up to 10 times (today's behaviour)" and the state board "paynow-card-failed".
   Objection: the seed hotel has no card (payments: bank_transfer and hotel). The card boards show something no real hotel has yet. Card for 1,960.00 may also carry a card fee, and a deposit paid by card is a refund through the provider after 7 days or more, which differs from a deposit in a bank transfer.
   Evidence: API answer for /api/public/main-hotel: payments ["bank_transfer","hotel"].
   Alternative: mark card boards "when the hotel takes cards" and say how the deposit returns to a card (refund via provider, by spec 05 "Cancelling...card refund goes back through the payment provider").
   Severity: minor. Verdict: CHANGE.

9. Line: "Rejected 2: a hold with no end: a transfer that never arrives would block the room for 90 nights."
   Objection: agreed on the risk. But the boards show "Is-paynow-hold-ended" with "Book again, dates kept", so a guest who did pay is told to book again. Keep the rejection, and add the missing state (item 2).
   Verdict: KEEP (minor).

10. Line: "Long names wrap. Email typo: 'Send it to another email' exists."
    Objection: at 390 a name like "Alexandra Konstantinopoulou-Papadimitriou" has no break point and may overflow the field. Not tested in the spec's list.
    Alternative: add a 40 character name to the board.
    Severity: minor. Verdict: CHANGE.
