# Cross-check: numbers, names, dates (2026-11-30)

Scope: 271 boards in `build/project/{staff,money,setup,duty,guest}`. Method: text extracted from every board by script, compared with `RULINGS.md` (R1 to R46) and the facts files. Weekdays for every date pair were computed. Browser run at each board's width.

## Changes made

| Board | Was | Now | Reason |
|---|---|---|---|
| `money/ls-MoneyStatements-end-of-day-1280.html`, `money/ls-MoneyStatements-manager-1280.html` | Mai Tran | Mai Pham | The manager is Mai Pham in the seed (`api/cmd/e2e/main.go`) and in the brief |
| `duty/ls-manager-today-noaccess.html` | "Daniel approves Marco Lindt's deposit refund" | "Mai approves ..." | The refund is above the desk limit, so the manager approves. The other Friday boards say Mai. Daniel is a front desk user |
| `guest/ls-paynow-confirmed-transfer-{1280,390}.html`, `ls-paynow-{german,rtl,russian}-390.html` | Marta's bank reference was LS-7K2M4 | LS-6D4Q9 | LS-7K2M4 is Ana's December bill (R23: one code per bill, never reused). LS-6D4Q9 is a new example code, not in the facts |
| `guest/ls-search-error.html`, `guest/ls-search-offline.html` | Desktop frame: "Show rooms" not filled, phone frame: filled | Both frames: filled | R45 says Show rooms stays the one filled button. Each frame now has exactly one |

## Checked and correct (no change)

- Ana (101): 1,632.90 = 1,500 + 15 + 30 + 25 + 20 + 32.10 + 10.80; 214 kWh at 0.15, 9 m3 at 1.20; readings 3,996.0 to 4,210.0 and 109.4 to 118.4; LS-7K2M4; Oct 1,598.40 and Nov 1,610.20 paid; Draft until issued on 25 Nov, then Open, due 1 Dec; notice gives last night 25 Dec.
- Priya (102): 300.00 first bill (6 of 30 nights), deposit 1,500.00, 1,800.00 to take, readings 1,042.0 kWh and 63.5 m3.
- Marco (204): 82.80 = 28.20 + 9.60 + 45.00; refund 1,417.20; moves out Friday 27 Nov.
- Hugo (210): 1,605.40 = 1,580.40 + 25.00; 24 days late on 25 Nov, 26 days on the Friday 27 Nov boards; late fee posted 6 Nov; LS-3H8R5; missing reading is Room 210 water. No board gives Room 305 a meter.
- Tom and Grace (305): 1,460.00 first bill, 1,400.00 due 15 Dec, 93.33 for the last 2 nights, not listed on 25 Nov.
- Selin (308): 1,400.00 paid 14 Nov, deposit 500.00. Marta: 1,960.00 now, 2,800.00 later, 4,260.00, cancel keeps 1,400.00 and returns 560.00. Daniel: 3,040.00, 1,540.00 a month, 9,240.00 for 6 months, keeps 1,500.00 and gets 1,540.00 back.
- Statements tiles: 7,290.00 = 1,605.40 + 1,610.20 + 1,400.00 + 1,460.00 + 1,214.40, "5 bills", Late 1,605.40 = 22%, Deposits held 5,500.00 (manager).
- Rules: owner waives, housekeeping/manager/owner read meters, grace 5 days, late fee 25.00 flat, hold 3 days (never "2 days"), notice 30, 28 to 365 nights, deposit back within 7 days.
- Tax seeded rows: Texas 30, Washington 30, New York 90, Florida 6 months; refund flags as in the facts.
- Dates: every "weekday + date" pair on every board is right (Wed 25 Nov, Fri 27 Nov, Sat 28 Nov, Tue 5 Jan 2027, Mon 28 Dec). Part-period price is rent / 30 x nights (45 nights, 365 nights, 5 nights, 28 nights worked).
- Banned words ("tenant", "lease", "folio", "apartment", "Itemised", "Move-in" as a label, "Pack default" on guest boards): none found. "Invoices" is only the real nav item.
- Staff names match the seed: Mai Pham, Lan Vo, Tuan Le. "Sample Hotel by Miu Hotel Management" is the same on all 53 setup boards (real owner shell).
- Panel width: 544px on 85 boards at 744 and 1280, and full width (390px) at 390.

## Re-measure after the other reviewers

| Check | Result |
|---|---|
| Guest search boards, filled buttons per frame | Before: `search-error` and `search-offline` had 0 in the desktop frame. After: 1 in every frame on all 17 search boards |
| Sideways scroll at 390 | None on any of the 98 guest boards and the other boards drawn at 390 (all 271 measured at their own width, 0 overflow; `500-rows-1280` re-measured at 1280, no overflow) |
| `npx --no-install @enmera/ai-design-check` from `web`, one run per board | 271 boards run, 271 "No findings", 0 findings in total |
| `build/project/assets/tokens.css` vs `web/src/lib/tokens.css` | Identical |

## Questions for you (could not settle)

1. `staff/ls-MoveOutSettle-no-damage`, `-damage-after-check`, `-unpaid-bills`: Marco's final bill here is 37.80 (refund 1,462.20) or 1,620.00 (120.00 still owed), not 82.80 and 1,417.20. Each board says "invented, not from the facts". Keep Marco's name on these state variants, or give them another guest?
2. `guest/ls-pay-two-bills` and `ls-pay-late` say Hugo has "1 more bill open" (December). The facts list only Hugo's November bill on 25 Nov, and the Statements tile counts 5 bills. Remove the second bill, or add a Hugo December Draft to the facts?
3. `staff/ls-BuildMonthlyBill-reading-missing` and `-reading-missing-manager` show Ana's December bill (1,622.10 without water). R12 says the missing reading is Room 210 water (Hugo). Switch these boards to Hugo, or accept Ana as an example state?
4. Facts (FACTS-staff, Owner Today) say the waive request is "asked by Daniel". The manager and owner boards say "asked by Mai", because Mai sends it from Manager Today. Which is right? (Daniel Tran is a front desk user in the seed.)
5. `guest/ls-pay-*` boards show two filled buttons in one frame ("Pay this bill" and "Copy reference"). Your brief limits the one-filled-button check to search boards, so I did not change them. Should "Copy reference" become secondary?

## Round 2: rulings R47 to R49 applied

| Where | Change | Reason |
|---|---|---|
| `staff/ls-MoveOutSettle-{no-damage,damage-after-check,unpaid-bills}.html` | Marco Lindt, Room 204 became "Example guest", Room 400; BK-4950 became BK-9400 | R47: state boards with numbers that differ from the facts use an Example guest. File names did not carry the guest, so no renames |
| `staff/ls-BuildMonthlyBill-reading-missing{,-manager}.html` | Ana Reyes became "Example guest" in the list row, panel, step text and board note; LS-7K2M4 became LS-8E2T5 | R47 and R12: the missing reading is shown only on Hugo's real boards. Ana's reference must not be reused |
| `guest/ls-pay-late.html` | Removed "1 more bill open" (both frames) | R47: Hugo has no December bill |
| `guest/ls-pay-two-bills.html` | Hugo became "Example guest", room 400; amounts 1,565.00 (1,540.00 + 25.00 late fee); reference LS-5M7V2; caption says "An example guest" | R47 |
| `guest/ls-pay-*.html` (15 files) | Panel footer button (Copy reference, Try again, Check again, Send me a new link and the German, Russian and Urdu labels) is now `btn`, not `btn primary` | R49: "Pay this bill" is the one filled button |
| `specs/FACTS-setup.md` line 40 | "asked by Daniel" became "asked by Mai Pham" | R48. No board said Daniel; `long-stay-facts.md` has no such line |

Re-measure: all 98 guest boards, 146 frames. Every `ls-pay-*` and `ls-search-*` frame has exactly 1 filled button. Frames not at 1: `bills-*` boards (0 filled, no action to take) and `bills-change-dates` and `notice-dialog` (2 each: "Pay this bill" plus the dialog action). These are not `ls-pay-*`, so I left them. `ai-design-check` on the 23 changed boards: 23 "No findings".

## Round 3: filled-button rule on the rest of the guest boards

- `guest/ls-bills-change-dates.html` and `guest/ls-notice-dialog.html`: "Pay this bill" behind the open dialog is now secondary, so each frame has only the dialog's action filled (R49 pattern).
- Re-measure, 146 frames on 98 guest boards: every frame has exactly 1 filled button except the 7 boards below at 0. `ai-design-check` on both changed boards: "No findings".
- Left at 0 filled, and why:

| Board | Reason |
|---|---|
| `ls-bills-all-paid` | All bills paid, nothing due |
| `ls-bills-allin` | Bills paid, next bill not yet issued, nothing due |
| `ls-bills-before-move-in` | All bills paid, next not issued, only secondary actions (cancel, change dates) |
| `ls-bills-deposit-returned` | Read-only: stay ended, final bill paid from the deposit |
| `ls-bills-link-sent` | "Send me a new link" is disabled because the link was just sent |
| `ls-bills-loading` | Loading skeleton, no actions yet |
| `ls-notice-ota` | Read-only: the booking came from a booking site, so the notice goes to that site |
