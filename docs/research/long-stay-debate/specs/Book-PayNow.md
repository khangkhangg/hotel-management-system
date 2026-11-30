# Book-PayNow: details, pay now, confirmation

Journey G6 step 2 to 3. Rules: R14, R19, R23, R25.

## Real app today
- Details: Full name, Email, Phone, extras, "How would you like to pay?": Bank transfer ("We hold the room while you send the transfer") and Pay at the hotel. The seed hotel has no card. Button "Confirm booking". "Nothing is held until you confirm."
- Confirmation: code with Copy, "We sent this to", Send to another email, an unlabelled total, stay card, check-in block, bank fields with Copy and a reference.
- No deposit, later bills or hold date.

## Who, decision
Marta on a phone. How do I pay, and by when?

## First screenful
Phone: the Today line (from Book-Price), then Full name, Email, Phone. The bottom bar stays.

## Sections
1. Details as today. Registration stays in Manage.
2. Pay. Bank transfer is the default: "Send 1,960.00 by 28 Nov 18:00 (hotel time, Vietnam)". The date is the hold end from the setting "Hold for bank transfer", proposed default 3 days, never later than the day before move in (R19). Pay at the hotel shows only when the plan setting "Take payment at the hotel" is On (default Off, Prices, Plans, R14), with the amount and desk date. Card shows only "when the hotel takes cards"; a deposit paid by card returns through the provider in 7 or more days.
3. Terms line repeats the values: "30 days notice, late fee 25.00 after 5 days, free cancel until 7 days before".
4. Button: "Confirm and get bank details" (transfer), "Pay now" (card), "Confirm booking" (hotel). One primary.
5. Confirmation, three blocks: "Pay by 28 Nov 18:00" with bank fields and the reference code, a system code per bill like LS-7K2M4 (R23, none exists before booking), each with Copy. "Later bills" (the ledger). "Deposit 500.00, returned after move out", never inside a total (R25). Then stay card, check-in block, and "Registration is needed before 10 Jan. Open it from the emailed link."
6. Left out: QR code (wave 2 ruling), upsells.

## Controls
Name, Email, Phone (required). Method (radio, bank default; one method means no control). Confirm. Copy buttons. Send to another email.

## Interactions
Transfer shows the bank block at once. Card returns with `?done=CODE`, polled every 2 seconds up to 10 times, then "Check again". Failed card: alert, "Try again".

## STATE BOARDS
- ls-paynow-details-{390,1280,744}.html
- ls-paynow-confirmed-transfer-{390,1280}.html
- ls-paynow-hold-ended.html: "The hold ended 28 Nov 18:00. Paid already? Ask the hotel for more time" (opens Messages), "Book again"
- ls-paynow-hotel-payment.html (setting On), ls-paynow-card-{pending,failed}.html ("when the hotel takes cards")
- ls-paynow-last-room-taken.html, -error.html, -offline.html
- ls-paynow-{german,russian}-390.html, ls-paynow-rtl-390.html, ls-paynow-longname-390.html (40 characters, no break)

## Edge cases
Bank text and reference stay readable offline.

## Data
Amounts from the booking; bank text from the hotel; hold from `holdUntil`.

## Change versus today
Pay-by date, ledger, deposit and registration line. A deposit and a schedule are new facts the guest must find again.

## Rejected
1. Charging the whole stay at once.
2. A hold with no end: an unpaid transfer would block 90 nights. Money that arrives after the hold goes to the desk (see Hold ended).

## Backend needed
Bill rows at booking, deposit ledger, per-bill system code, hold setting, plan setting for hotel payment, a "more time" message.
