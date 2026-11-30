# Review: guest Manage boards (bills, notice, pay)
| Board | Fault | Rule or fact | Fix |
|---|---|---|---|
| all 48 | Phone frame 390 plus 24px gutter gave 414px sideways scroll | no sideways scroll | frame fills width under 768px (already in ls-guest.css), re-measured 0 overflow |
| all | Header link 24px tall on phone | 44px controls | .phone .top .nav min 44px |
| all | Language menu shown as if real | spec: new on Manage | "Proposed" tag beside it |
| german, russian, rtl | Not labelled as sample | spec _cross-guest 9 | caption "Sample translation, needs native review" |
| bills-allin | Tom and Grace month 2 listed and payable on 25 Nov | R41, facts | "All bills are paid", month 2 to 4 not yet issued |
| bills-before-move-in | Daniel badge Checked in, Give notice | R31 | badge Confirmed, Cancel booking |
| bills-deposit-returned | Marco badge Checked in, Change dates offered | R31 | badge Checked out, buttons removed |
| bills-change-dates | Ana asked for new arrival 26 Dec | stay already started | arrival fixed text, departure only, 60 nights note |
| bills-late | no late fee date in header | R21, R34 | "Late fee since 6 Nov" |
| bills-expired-link, pay-expired-link, bills-link-sent | no booking code and email fields | real app form | fields added |
| pay-late, pay-two-bills | Hugo used Ana's reference | R23 | LS-3H8R5; two-bills board rebuilt for Hugo |
| pay-vnd-390 | header $1,632.90 beside VND pay amount | R24 sample | header and late fee in VND, Example |
| pay-paid | badge still Open | statuses | badge Paid |
| pay-card-failed | "Book again" | wrong flow | "Pay again" |
| notice-dialog | did not say hotel can reverse | R22 | sentence added |
| notice-cancel-before-move-in | board day 25 Nov is outside 7 days | R35, R16 | board days 5 Jan and 28 Dec 2026 stated |
| new | 14 day registration lead missing | Manage-Bills | ls-bills-registration-missing.html (Priya) |
| new | no Arabic RTL board | _cross-guest 9 | ls-bills-arabic-rtl-390.html (bills only) |
