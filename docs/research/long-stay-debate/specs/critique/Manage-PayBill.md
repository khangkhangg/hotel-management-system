# Critique: Manage-PayBill

1. Spec line: "If late: 'Late since 6 Nov. The late fee of 25.00 is included'" and F "Hugo ... November bill 1,605.40, 24 days late, late fee 25.00 posted".
   Objection: three numbers disagree. F says Hugo's bill is 1,605.40, due 1 Nov, 24 days late. This line says "late since 6 Nov" (1 Nov plus the 5 day grace) and "the late fee is included". FACTS-guest 19 says the facts do not say whether the 25.00 is inside 1,605.40, so the boards show it as a separate line and keep the bill at 1,605.40. So what does Hugo transfer: 1,605.40 or 1,630.40? Either choice leaves him wrong by 25.00 and a staff member who matches by hand.
   Evidence: F "Late and missing"; FACTS-guest 19; Manage-Bills "Late, 24 days" against this "late since 6 Nov" (19 days).
   Alternative: the panel shows "Amount to pay 1,605.40" as one figure with two lines under it ("Bill 1,580.40, late fee 25.00") or the owner rules the fact. Use one late counter (days after the due date) everywhere, with the grace end date shown once.
   Severity: blocker for the money figure. Verdict: CHANGE.

2. Line: "Amount and due date... Transfer time 'usually 1 to 2 working days' is not stated, because the hotel did not set it."
   Objection: the guest does not know the date that avoids the fee. Ana opens the panel on 28 Nov, transfers on 1 Dec, the bank posts on 3 Dec. Nothing tells her the grace period (5 days) protects her, because grace shows only when late.
   Evidence: F "Late fee 25.00 flat after 5 days grace"; RUL R4 (grace days are a setting, shown). M3 section 1: Airbnb charges 10 days ahead, so its guests know the date.
   Alternative: always show one line: "Pay by 1 Dec. A late fee of 25.00 applies after 6 Dec." Values from the setting.
   Severity: major. Verdict: CHANGE.

3. Line: "After paying by transfer the guest cannot mark it paid (staff match it). Words: 'We will show Paid when the hotel sees the money.'" and Rejected 2, "'I have paid' button: staff would get false claims".
   Objection: the guest has no feedback between the transfer and the match. On a weekend, "Open" stays for 2 days while the bank app says "sent". The guest pays again or phones the desk, which the spec says the panel exists to avoid ("without this panel the guest phones the desk").
   Evidence: scenario, Ana pays Friday 27 Nov evening, the desk matches Monday. M3 notes that Mews subtracts payments "still being verified" from the bill, so a pending payment is a known state in a real PMS.
   Alternative: not a "Paid" claim but a note: "I sent it" records date and time, the status stays Open, text reads "You said you sent it on 27 Nov. We will show Paid when the hotel sees the money." It changes no fee and no status, so false claims cost nothing.
   Severity: major. Verdict: CHANGE.

4. Line: reference "LS-101-1212" in larger type with Copy.
   Objection: the format "LS-<room>-<mmdd>" does not give 1212 for a bill due 1 Dec (FACTS-guest 18, F). See Book-PayNow item 4. Also some Vietnamese banks strip or reformat characters in the transfer note; I could not verify this, so treat it as unverified.
   Alternative: see Book-PayNow item 4.
   Severity: major. Verdict: CHANGE.

5. Line: "Method: segmented control (5 or fewer choices): 'Bank transfer' (default) and 'Card'. Card appears only when the hotel takes cards."
   Objection: at the seed hotel only bank transfer exists, so the segmented control would hold one option, which is not a control. The board "Is-pay-no-card" exists, so the designer saw it; the first screenful, though, still describes two choices.
   Evidence: API for main-hotel: payments ["bank_transfer","hotel"]. DS 5.12 prefers segmented control to a dropdown for 5 or fewer, but one choice needs no control.
   Alternative: with one method, no control, only the bank block. Say so in "First screenful".
   Severity: minor. Verdict: CHANGE.

6. Line: "Controls: Pay by card (primary, card only). Transfer shows no primary button because nothing is submitted. 'Done' (quiet)" and "Close (quiet)".
   Objection: two buttons for one effect (Done and Close both close the panel). Spec 05 says each screen has one filled main button, the panel here has none for transfer. DS Detail 1 says the main action is pinned in the footer.
   Evidence: spec 05 Rules "Each screen has one filled main button"; DS 3 Detail 1.
   Alternative: one button, "Copy reference" as the primary (it is the action that matters), and the close icon. Drop "Done".
   Severity: minor. Verdict: CHANGE.

7. Line: "A card fee, if any, is shown. Button 'Pay by card' goes to checkout, returns to Manage with the bill marked, polled up to 10 times as the Book page does."
   Objection: 10 polls on a bill that webhook marks later: if the webhook is slow, the guest sees "Open" after paying by card and pays again by transfer. The Book page retries 10 times then offers "Check again", which exists ("card-pending"). The spec states the state but gives no wait time. A 2 minute wait is not stated.
   Evidence: spec Manage-PayBill backend line "webhook marks the bill paid and issues the e-invoice".
   Alternative: say the card result page names the bill and says "Payment received, bill will show Paid shortly"; the poll time is a setting-free constant, but state it.
   Severity: minor. Verdict: CHANGE.

8. Line: "Two open bills (Hugo): each has its own reference."
   Objection: right, and a guest who pays both in one transfer with one reference breaks matching. The board must say what happens: "Pay both: 3,213.30" with one reference, or tell the guest to send two transfers.
   Alternative: an explicit "Pay both bills in one transfer" option that shows one reference for the sum, with the matching rule stated.
   Severity: major. Verdict: CHANGE.

9. Line: "Left out: partial payment, saved cards, auto-pay."
   Objection: partial payment is rejected, but a transfer is a human act and amounts go wrong (a missing 25.00). The spec says nothing about what the guest sees when the hotel receives 1,605.40 against 1,630.40. Auto-pay is rejected for now, but Airbnb charges each instalment 10 days ahead automatically (airbnb.com/help/article/245), so the "pay each month" promise is manual here by choice. State that choice with its cost: a manual transfer every month for 6 months.
   Severity: minor. Verdict: CHANGE.

10. Line: "Entirely new. Reason: the proposal's guest promise is 'pay each month'; without this panel the guest phones the desk."
    Objection: none, the reason is real, and it follows DS 6.9 (no hidden cost). The panel is a side panel on the shared SidePanel at 480px, full screen under 640px. Agreed.
    Verdict: KEEP (minor).
