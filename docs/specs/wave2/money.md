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
| Payments | `expected_transfer` (reservation, amount, reference, due), matched when a bank transfer payment note holds the reference; Waiting for money list with Expired | Done, Go (`TestBankTransferMatchesByReference`) and Playwright |
| Payments | Refund keeps the payment method (`refund.method`), shown as Way back on waiting refunds | Done, Go (`TestRefundCarriesThePaymentMethod`) and Playwright |
| End of day | One cash float per property (`property.cash_float`), added to expected cash | Done, Go (`TestExpectedCashIncludesTheFloat`). Setup field for the float is open |
| End of day | Blind shift count, handover from the last count, 14-day history (`shift_count`) | Done, Go (`TestShiftCountsHandOverFromTheLastCount`) and Playwright |
| Invoices | Refused attempt kept as a `refused` row without a number, listed until the folio is invoiced | Done, Go (`TestARefusedInvoiceIsListedUntilItIsIssued`) and Playwright |
| Payouts | Rows page at 25 with "Showing n of total" and Show more; Taken, Refunded and Net cover every row; phone rows stack | Done, Playwright (`money-payouts.spec.ts`) |
| Payments | Expect a transfer side panel (stay, amount from the balance, reference, due) with its effect line and the reason the button is off | Done, Playwright (`money-transfers.spec.ts`) |
| Invoices | Refused row opens a panel: the provider's answer, buyer fields from the refused attempt, an effect line and Fix and send again; a repeat refusal keeps the panel open | Done, Go (`TestARefusedInvoiceShowsTheProvidersAnswerAndTheFolioToSendAgain`, `TestSendingARefusedInvoiceAgainAndBeingRefusedAgainKeepsOneRow`) and Playwright |
| End of day | Shift history as a handover chain: one card per shift (who, opening, expected, counted, difference) and a line between two shifts of a day saying who handed over what; reflows at 390 and 744 | Done, Playwright (`money-shift.spec.ts`) |

## Rulings

- Ruling: expected bank transfer is its own record, matched by reference in the payment note - recommended option A, and a reference check is enough because staff type it from the bank statement.
- Ruling: a refund stores the original payment method - recommended option A, so cash goes back to cash.
- Ruling: one float per property, added to expected cash - recommended option A, it needs no shift definition.
- Ruling: a shift is the start time of a duty shift ("06:00"), and each shift opens with the last count of the day (or the float) - the roster already names front desk shifts by start time, so Setup needs no new definition.
- Ruling: the count is blind because the API returns the expected figure only with the saved row - the form never asks for it first.
- Ruling: a refused invoice attempt is stored as a `refused` row with no number, hidden once the folio has a later issued invoice - recommended option A, and the number sequence keeps no gap.
- Ruling: Payouts show only what the API stores (taken, refunds and net per provider and day) - the board's Fees, Still to come and Commission bills need provider settlement data that nothing stores, and a guessed figure would break the exact-money rule, so those parts stay open.
- Ruling: the transfer form offers the same stays as Take payment and the due day starts as tomorrow - a transfer is for a guest who still owes, so one list keeps the two actions the same and a bank usually posts the next day.
- Ruling: a folio refused twice is listed once, as its newest attempt - each try is stored as its own row for the audit trail, and two rows for one problem would look like two invoices to fix.
- Ruling: the shift history is a list of cards with named figures, not a table - four questions: value (a short count shows beside the shift that caused it), friendly (every figure carries its name, so a phone needs no column heads), space (one auto-fit grid, no sideways scroll at 390, 744 or 1280), intuitive (the handover line sits between the two shifts it joins).

## Open (needs the owner's call or more work)

| Board state | Gap | Options and recommendation |
| --- | --- | --- |
| End of day | Setup field for the float, read back with `GET /api/cash-float` | Done (fcf3f73, bbba56c), Go (`TestTheCashFloatCanBeReadBack`), vitest and Playwright (`setup-cash-float.spec.ts`) |
| Payouts | Fees, Still to come and Late columns, commission bills list and Export, from the `payout` table (migration `0306`, FORCE RLS, import at `POST /api/payouts/import`) | Done (bbba56c, fcf3f73), Go (`TestImportedPayoutsFillFeesStillToComeAndLate`, `TestImportRefusesBadReports`, `TestCommissionBillsListUnpaidAlwaysAndPaidInRange`, `TestPayoutRowsStayInTheirOwnHotel`), vitest and Playwright (`money-settlement.spec.ts`) |
- Ruling: the settlement report is imported as JSON lines at `POST /api/payouts/import` (reference, kind, forDate, expectedOn, paidOn, amount, fee), one table `payout` for card payouts and commission bills - recommended option A, and the shape is the same for every provider so a connector or a file reader can feed it later - cost if wrong: no screen reads a provider file yet, so someone must call the endpoint until a file upload is built.
- Ruling: a line with a reference already saved replaces it, so importing a report again, or again once paid, never counts twice - the provider's own reference is the only stable key - cost if wrong: two real payouts that share a reference from one provider would overwrite each other.
- Ruling: Still to come is the sum of unpaid imported payouts for the day and Late is the part whose expected date is before today in the hotel's time zone - nothing is estimated, so a day with no imported line shows a dash and a note, not a zero - cost if wrong: owners may expect a guess from the payments alone.
- Ruling: commission bills list every unpaid bill whatever its date plus bills due in the chosen dates - an old unpaid bill must not hide when the range moves - cost if wrong: the list can grow long if bills are never marked paid in a later import.
- Ruling: Export is a CSV of all rows made in the browser, amounts typed the way a person types them, with empty settlement cells for days with no report - the rows are already loaded and the figures never touch a float - cost if wrong: a very large range exports what the 400-day cap allows, no more.
- Ruling: the float field is its own Setup tab, Cash float, for owner and manager - Setup pages for hotel rules belong to the Setup task, and the float is set by the same roles that approve refunds - cost if wrong: it moves into Hotel rules later with one line in `nav.ts`.
- Ruling: Payouts has an Import report panel for owner and manager that reads a CSV in the browser and sends it to the same endpoint, in the property's currency - no provider file format is known yet - cost if wrong: someone renames the columns of the provider's file by hand.

## Invoicing boards against `setup/invoicing` (compared 2026-11-30, nothing built)

| Boards show | App today |
| --- | --- |
| Settings table of 5 rows (provider, seller details, series, VAT, when made) with who changed each and Edit | One page with provider cards and the connection form |
| Month counts (issued, fixed, refused) and a refused banner that links to Invoices | Last test line only, and refused invoices are on Money, Invoices |
| Provider change in a side panel with a password check and an email to the owner | Saved from the page with no second check |
| Own system secret shown by its last 4 characters, with Replace while both work | A password field that keeps the saved secret |
| New year series warning (register C27TSR) | Not built |
| "Not needed" state from the country rules | Not built, only Vietnam is verified |
| Test failed with Technical details | The failure reason as one line |
| No access page | Done by the shared no-access page |
