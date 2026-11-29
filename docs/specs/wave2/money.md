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
| Payments | Take payment dialog from the tab, amount starts as the balance | Done, Playwright |
| Payments | Withdraw on a refund request the person made (`mine` on the list) | Done, Go and Playwright |
| Invoices | Side panel on the list with facts and Fix invoice | Done, Playwright |

## Open (needs the owner's call or more work)

| Board state | Gap | Options and recommendation |
| --- | --- | --- |
| Payments: Waiting for money, transfer matching | No record of an expected bank transfer, so nothing to match | A: add `expected_transfer` (reservation, amount, reference, due) and match by reference. B: match on payment note only. Recommend A. Open |
| Payments: refund rows with way back | Refund has no method | A: store the original payment method on the refund. B: let the approver choose. Recommend A, cash back to cash. Open |
| End of day: blind count, handover, shift table, 14-day history | One count per day today | Minimal: table `shift_count(day, shift, counted_by, counted, expected_hidden_until_saved)`. Needs the shift definition from Setup first. Open |
| End of day: float in expected cash | Expected cash has no float | A: one float per property in Setup. B: per shift count. Recommend A. Open |
| Invoices: Refused by the provider list, fix and send again | A refused attempt leaves no record by design | A: store a `refused` invoice row without a number, numbered only on success. B: log only. Recommend A. Open |
| Payouts: all states | Not touched, existing page and tests pass | Open |
