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

## Round 2 (w8-s4), pass 1 and 2, owner / front desk / manager / kitchen, 320 390 744 1280, vi, rtl
First impression (2 s): the two big tiles lead; the phone page was a long stack of five tiles, a refund card where name, amount and two buttons fought for one row, and two links far apart. Fixed: tiles split into 2 + 3 (never 4 + 1), row actions go under the row on a phone, links share one row.
| Element | What for | Finding | FIX/SKIP | Fixed in |
|---|---|---|---|---|
| Money tab strip | switch screens | 7 tabs wrap to two rows on a phone; Profit link was 30 px wide | FIX width (44 px min); SKIP wrap (shared TabBar, owner ruled links in round 1) | TabBar |
| Refund row (phone) | decide a refund | name wrapped in 60 px, amount floated, Approve/Reject stacked beside | FIX actions under the row | DataTable |
| Refund row (744) | same | Approve/Reject stacked | FIX one row | payments page |
| Still to collect / Taken today tiles | headline | ok | ok | |
| Method tiles | split by method | 4 + 1 orphan at 1280, 2 + 1 at 744 | FIX own grid, odd last tile takes the row at tablet | payments, statements, end of day, profit |
| See who owes / monthly bills links | next step | 12 px padding made a 48 px gap, two paragraphs | FIX one row, 44 px target | payments page |
| Payment rows | list | 2 lines on phone, ok; desktop ok | ok | |
| Method names | words | English in vi (Cash, Card terminal) on end of day and the list | FIX from statements.method keys | payments, end of day |
| Take payment dialog | take money | overpay showed "{amount}" raw and could not be confirmed (bug 1) | FIX notice names the extra and offers Credit to return; test added | OverPaid.svelte |
| Expect a transfer panel | promise a transfer | ok; Add disabled with reason text | ok | |
| From / To | date range | ok, two columns at 320 | ok | |
| Empty / loading / error / offline | states | seen earlier, ok | ok | |
| No access (housekeeping, kitchen, revenue) | role | names the role list and a way out | ok | |
| Tooltips / hover cards | | none on this screen | n/a | |
Not done: refund Approve end-to-end (needs a second manager session; panel and buttons seen), long-language 1000 char note.

## Neo pass (owner checklist, 2026-12-06)
- Scroll to bottom at 390: list ends cleanly above the bottom bar. Fixed: 15-row list now shows 12 and a Show more button.
- Refund Approve, Reject, Withdraw (front desk request, owner decision) all worked end to end; the empty Refunds card keeps its sentence.
- Take payment moved from a dialog to the side panel. Amount shows grouped thousands with the currency sign, decimal keypad, live regrouping (checked key by key in Neo).
- Front desk 4-tab strip scrolled with a scrollbar at 390 and 320: tab width lowered, and four tabs now wrap as links under 360 px.
