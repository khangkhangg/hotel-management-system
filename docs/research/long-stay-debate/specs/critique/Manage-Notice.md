# Critique: Manage-Notice

1. Spec line: "Last night (date, default the first allowed date = today plus the notice days). Facts: notice 30 days, so Ana on 25 Nov gets 25 Dec."
   Objection: "today" is the guest's device date, not the hotel's day. DS 4.5 says show the hotel's own day. Ana's phone at 23:30 on 25 Nov in a time zone behind Vietnam is already 26 Nov at the hotel, so "today plus 30" is a day off, and a day is 50.00 of rent (1,500 / 30).
   Evidence: DS 4.5 and `session.today` mentioned in DS 7 ("the hotel's day, not the browser's").
   Alternative: the minimum date is computed by the server in the hotel's day, and the panel says "Notice counts from 26 Nov at the hotel".
   Severity: major. Verdict: CHANGE.

2. Same line: the field says "Last night" but the rest of the app says "Move out" (F labels). Ana's last night 25 Dec means she leaves on 26 Dec; Marco "moves out Fri 27 Nov".
   Objection: two words for one date. A guest who types 25 Dec as a move out date leaves a day early and owes the 25 Dec night anyway.
   Evidence: F "Labels on screen: Move in, Move out"; RUL "Notice 30 days"; DS 7 content style (one word each).
   Alternative: field "Move out date" with the line "Your last night is 25 Dec". The date of move out is the one the guest knows.
   Severity: major. Verdict: CHANGE.

3. Line: "Effect, shown before sending: 'You owe rent until 25 Dec. Your December bill of 1,632.90 stays open. Your deposit of 1,500.00 comes back within 7 days after move out.' Whether the December bill is cut to 25 nights is the part-period price the hotel has not set (fact 6), so the board shows 'The hotel will confirm the final amount', with no invented number."
   Objection: the spec's value is "the guest sees the cost before committing" (Rejected 1: "the date and cost are the whole content"). In the headline example the cost is exactly the number the spec cannot show. Ana commits to a notice without knowing if December is 1,632.90 or about 1,400.
   Evidence: F decision 6, RUL "Last part period price ... 'Not priced' until Revenue decides".
   Alternative: show an upper bound the hotel has already issued: "You will pay at most 1,632.90 for December. The hotel will confirm if it is less." This invents no number.
   Severity: blocker for the stated purpose. Verdict: CHANGE.

4. Line: "Button 'Send notice for 25 Dec' names the effect. Not red, not next to a primary: it is the only button, with 'Keep my stay' quiet beside it."
   Objection: DS 6.10 says do not give a destructive action the primary style. Ending a stay is destructive for the hotel's revenue and for the guest's lodging, and here it is the filled main button. The Dialog rule (DS 3) says confirm a refund or "cancel a stay" belongs in a Dialog, and the spec itself keeps the Dialog for pre-move-in cancel ("because it is a decision, not a form"). A notice panel with a date field is a form AND a decision.
   Evidence: DS 6.10, DS 3 "Other components: Dialog".
   Alternative: the panel keeps the date field and the effect lines. The "Send notice for 25 Dec" button is secondary style, and sending opens a small Dialog "End the stay on 25 Dec? You cannot change the date without calling the hotel", with "Send notice" and "Keep my stay". Two taps, because it ends 6 months.
   Severity: major. Verdict: CHANGE.

5. Line: "After sending: ... 'Notice given, last night 25 Dec' with 'Undo notice' until the hotel confirms (reason: a 30 day commitment must be undoable by one tap for the first hour; hotel setting, unverified whether the hotel wants it)". The owner ruling is missing.
   Objection: is it safe for a guest to undo a notice? For the guest, yes. For the hotel no: the nights from 26 Dec are released into inventory at once, and a nightly guest on another channel can book them within the hour. Undo then restores a stay that collides with a new booking, which is a double booking. It also lets a guest play with the date.
   Evidence: spec 05 "booking is created in one transaction with the inventory change"; a notice must change inventory the same way. I found no ruling on Undo in RULINGS.md.
   Alternative: do not release the nights until the notice is confirmed (so Undo is safe), or have no Undo and show the dialog from item 4 instead (DS "Toast ... offers Undo where the action can be undone" is for undoable actions). Ask the owner; put it in RULINGS as open.
   Severity: blocker until ruled. Verdict: CHANGE.

6. Line: "Booking not yet moved in: the old Cancel dialog stays, and the fee line reads 'The first month of rent, 1,400.00, is kept'."
   Objection: the guest has paid 1,960.00 (rent 1,400 + cleaning 60 + deposit 500). The line says what is kept but not what is returned. Spec 05: "The page states the refund or the penalty amount before the guest confirms."
   Alternative: "We keep 1,400.00 and return 560.00 to the account you paid from." Bank transfer refunds also need to name where it goes. A guest who paid by transfer has no card to refund to.
   Severity: major. Verdict: CHANGE.

7. Line: "Rejected 1: 'Cancel booking': it implies a refund and keeps a nightly rule."
   Objection: none. After move in, "Cancel booking" would open the real Dialog that states the fee (as the spec reports it), which follows the first night rule. Agreed with the rejection.
   Verdict: KEEP (minor).

8. Line: "Edge: Notice longer than the stay end: 'Your stay already ends on 31 Mar' and no panel."
   Objection: a guest at 20 Mar asks to end on 25 Mar; 30 days notice means a last night of 19 Apr, after her end date 31 Mar. The panel hides, so she has no way to end early. Does she owe rent to 31 Mar anyway? The line does not say. Correct text: "Your stay ends on 31 Mar. Notice cannot make it shorter than 30 days."
   Alternative: show the panel's reason line instead of hiding it (DR 6 "a disabled control says why").
   Severity: minor. Verdict: CHANGE.

9. Line: none. The spec is silent on bookings made on an OTA, which spec 05 says are managed on the OTA.
   Objection: the spec ignores it. A long stay booked on an OTA cannot open Manage, so Give notice does not apply. The Manage page shows "otherSite" text for these. State it in the edge list.
   Severity: minor. Verdict: CHANGE.

10. Line: "Notice days, deposit return days, rent and part-period rule from hotel settings."
    Objection: correct per R4. But the 30 days default comes from the facts file (F open decision 4), not from a country pack. R3/R4 say a hotel starts from a country pack. The board should show where it is set.
    Evidence: RUL R3, R4.
    Severity: minor. Verdict: KEEP, add the setting location.
