# Money > Payments (/money/payments), pass 1

Looked at with Neo (390 emulated, 375 content width because of the 15 px scrollbar; Neo shots are not saved to disk) and Playwright measurements at 320, 390, 744, 1280 for owner, manager, front desk; revenue and housekeeping get the no-access page. Seeded demo day: 4 payments, 1 refund waiting, 1 partly refunded.

## Overall and first impression
Clear: title, two actions, then Still to collect and Taken today. Eye goes to the two big figures, which is right for the desk. Weak spots: phone rows were 3 lines with no way to see how much a partly refunded payment gave back; the stay picker broke at 390; name links were 20 px tall.

## Usability, hierarchy, consistency, access, words
- Desk can take a payment or expect a transfer in 2 taps. Default amount is the balance. Refund decisions come first for manager and owner (right order, List rule: decisions first).
- Tiles: fine. "yesterday d0" wrapped between word and figure on phone.
- Take payment is a modal dialog holding a form (Avoid 4). SKIP here: w7-staff is rewriting the same dialog (overpay text, double press). Lead should convert it to a side panel after merging.
- No-access pages (revenue, housekeeping) name the roles and give a way out: ok.

## Element log
| Element | What for | Finding | Decision |
| --- | --- | --- | --- |
| Money tab strip | switch Money screens | cut off at 390 for owner | w7-staff |
| Title and note | say what the screen is | ok | ok |
| Expect a transfer | record a promised bank transfer | opens side panel, ok | ok |
| Take payment | take money | dialog with form | SKIP, w7-staff |
| From, To date fields | pick range | ok, short fields | ok |
| Refunds waiting card | manager decides refunds | desk sees Withdraw only; phone shows bare "Cash" with no label | SKIP, low |
| Approve, Reject buttons | decide | 36 px high at 744 | FIXED: compact size only from 1024 |
| Still to collect tile | what guests owe | ok | ok |
| Taken today tile | total | "yesterday d0" wrapped | FIXED (no-break space) |
| Method tiles | split by cash, card, bank | ok | ok |
| See who owes link | go to Today | 19 px tall | FIXED |
| Payments list | each payment | 3 lines on phone, refunded amount missing | FIXED: 2 lines, "refunded 3,000" on the row |
| Row click | open the stay | only the name link was a target, 20 px | FIXED: whole row opens (shared DataTable) |
| Status badge | paid, partly refunded | hidden on phone | SKIP: all rows are paid, amount shows the rest; audit bug 8 is wording on a payment that was fully received, not a bug |
| Stay picker (Take, Expect) | choose the stay | segmented control, names overflowed at 390, Avoid 12 | FIXED: select |
| Method buttons | cash, card, bank, other | ok | ok |
| Amount, Note, Reference, Due | form fields | amount full width (Avoid 2) | SKIP, taste |
| Save bar hint under Expect | why disabled | ok | ok |
| Empty state | no payments | says what and one button | ok |
| Offline line | no connection | ok, tested | ok |
| Tooltips and popups | none on this screen | n/a | ok |

## Fixed (tests)
- DataTable row click: ui.test.ts "a click anywhere on a row opens it".
- API payments rows carry `refunded`: TestPaymentListSaysHowMuchWasRefunded.
- Page: partly refunded text and stay select: page.test.ts.

## After (390, Neo)
Rows are 2 lines (name and amount, then method, code, refunded), no sideways scroll, stay select shows names in full. Still weak: long page on phone because 5 tiles stack; Refund rows show a bare method.
