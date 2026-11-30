# Manage-PayBill: pay one bill

Journey G7 step 2. Rules: R11, R20, R21, R23.

## Real app today
Manage has no payment action, only "Still to pay" and, for a booking waiting for payment, "Pay X by time". Side panels exist (Change dates, Add to your stay, Messages). Card on Book goes to the provider and returns with `?done=CODE`, polled every 2 seconds up to 10 times. The seed hotel offers bank transfer and pay at the hotel, no card.

## Who, decision
Ana, a few days before 1 Dec. How do I pay, and when?

## First screenful
A side panel (480 px; full screen under 640 px with a back arrow), "Pay December bill", "Pay 1,632.90". One line: "Pay by 1 Dec. A late fee of 25.00 applies from 6 Dec." (values from settings, grace days after the first day of the period).

## Sections
1. Amount. Late bill (Hugo): "Pay 1,605.40", under it "Bill 1,580.40, late fee 25.00", "Due 1 Nov, 24 days late" (R21). One counter everywhere.
2. Bank block: the hotel's bank fields each with Copy, and the reference, a system code per bill (R23), for example LS-7K2M4, in larger type with its own Copy. "Write this reference in your transfer. We match it to your bill."
3. With only one method there is no segmented control. A second method (card, only "when the hotel takes cards") adds a segmented control, default Bank transfer. Card: "You pay 1,632.90 on the payment page." Result: "Payment received. The bill will show Paid shortly." Polled every 2 seconds up to 10 times, then "Check again".
4. Different amount: "If you send a different amount, the hotel shows the difference as a balance on this bill."
5. Two open bills: "Send one transfer for each bill, each with its own code." No combined payment in the first release.
6. After sending: quiet button "Tell the hotel you sent it". It records the date and shows "You said you sent it on 27 Nov. We will show Paid when the hotel sees the money." No status or fee change. Evidence: Mews subtracts payments still being verified (market-3), so Open for a while is normal.
7. Left out: partial payment, saved cards. Auto-pay is not offered: you pay by hand every month (Airbnb charges 10 days ahead by itself, article 245).

## Controls
Copy reference (primary). Copy on each field. Tell the hotel you sent it (quiet). Close icon. No Done button.

## Interactions
Esc closes; focus returns to "Pay this bill".

## STATE BOARDS
- ls-pay-transfer-{390,1280,744}.html
- ls-pay-late.html (Hugo), ls-pay-two-bills.html, ls-pay-sent-note.html, ls-pay-paid.html
- ls-pay-card-{pending,failed}.html ("when the hotel takes cards")
- ls-pay-expired-link.html, -error.html, -offline.html (reference and amount stay readable)
- ls-pay-vnd-390.html (8 digit amount, placeholder), ls-pay-{german,russian}-390.html, ls-pay-rtl-390.html

## Edge cases
Hugo with 2 open bills.

## Data
Amount and due from the bill, reference from the system, bank text from the hotel, card from the payments list.

## Change versus today
New. The promise is "pay each month"; without it the guest phones the desk.

## Rejected
1. A full payment page. 2. An "I have paid" button that sets Paid.

## Backend needed (proposed)
`POST /api/manage/{token}/bills/{id}/card` (checkout URL, retry like `retry-card`), per-bill system code, "sent" note endpoint, webhook marks Paid and issues the e-invoice.
