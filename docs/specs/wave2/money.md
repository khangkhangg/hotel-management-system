# Wave 2 Money gap table (Task 7)

Boards: Payments 14, Payouts 9, End of day 15, Invoices 19, Invoicing 14, Invoice print 2. Facts win over a board.

## Decisions

| Question | Decision | Reason |
| --- | --- | --- |
| Tab order | Payments, End of day, Invoices, then Payouts, Reports, Profit | The boards and `nav.ts` agree. Already true, no change. |
| Activity | Stays under Setup, not a Money tab | Money is for the front desk shift; Activity is an owner audit view. |
| "Taken" total | Money kept: taken less refunds decided in the same days. Pending refunds are not subtracted | One rule on both tabs, so the totals are equal. Matches the older "after refunds" rule for End of day. |
| Reopen a day | Needs a reason, owner or manager only. The close stays in the audit log | Board End of day reopen. |
| Fixing an invoice | New invoice, old one marked Fixed and kept | Board Invoices, "A fixed invoice stays in the list". |

## Built in this task

| Area | State | Status |
| --- | --- | --- |
| End of day | Reopen with reason panel | Done, Go and Playwright |
| End of day | Cash count needs a note when it differs | Already built, now a named test |
| End of day and Payments | Same total for one range | Fixed, Go test |
| Invoices | Fixed status, filter, "Replaced by" on print, Fix invoice panel | Done, Go and Playwright |
| All four tabs | Error state with Try again | Playwright |

## Not built (needs the owner's call or more work)

| Board state | Gap |
| --- | --- |
| Payments: take payment dialog, Waiting for money, transfer matching, Still to collect | The page has the day list, tiles and refunds only. Needs bank transfer matching and held-booking data. |
| Payments: refund rows with way back and Withdraw | Refund choice of method is not shown. |
| End of day: blind count and handover per shift, shift table, 14-day history, "Before you close" list | Needs per-shift counts (new tables). One count per day today. |
| End of day: float in expected cash | Expected cash is cash taken less cash refunds, with no float. |
| Invoices: Refused by the provider list, Needs an invoice list, fix-and-send-again for refused | A refused attempt leaves no record by design (no number gap). Needs a stored refused state. |
| Invoices: side panel on the list | The detail is the print page. |
| Payouts: all states | Not touched, existing page and tests pass. |
