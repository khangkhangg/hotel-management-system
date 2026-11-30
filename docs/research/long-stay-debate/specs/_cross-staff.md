# Cross patterns, front desk long stay

Checked 2026-11-30 on 127.0.0.1:5401 (front desk, Playwright with Edge). The real app has no long-stay code. Every board is a proposal on the real shell.

## Shared patterns

1. Panel. Real SidePanel, 544px at 640 to 1280 (measured at 640, 744, 1023, 1024, 1133, 1280), full width at 390. Header: name, X, badge, code, source, balance. Tabs: Booking, Money, Documents, Notes. Footer: icon-only "More actions" at the start, one primary at the end. Nested forms open a second SidePanel whose header names the parent.
2. Dialog only for a decision naming its effect, two buttons.
3. Badges. Stay status keeps the real words (Checked in, Checked out). "Long stay" is a neutral tag. Bill badges: Late (danger), Open (info), Paid (success), Draft (warning). Buttons say Move in and Move out. A full rename would change the Arrivals row, Today, the Calendar legend and Overview (owner decision 5).
4. Money. Real `formatMoney`, symbol first. Deposit is always "held, not rent". Tariffs: up to 3 decimals when the currency has 2 digits, none for VND. Proof board `long-stay-money-itemized-vnd.html` uses 3,500 per kWh and 25,000 per m3 (format proof, not facts).
5. Fold repeats into ranges.
6. Rules shown with their source ("5 days grace, set in Prices, Plans"). Where set and defaults:
   - Prices, Plans: min and max nights 28 and 365, deposit, cleaning fee and cadence, due timing (first day of the period), grace 5 days, late fee 25.00, notice 30 days, part-period price ("Not priced").
   - Setup, Long stay rules: who records readings (default housekeeping, manager, owner; all-in plans have none), who waives a late fee (default owner), bill build window (default 7 days before due).
   - Setup, Meter prices: tariffs with effective dates.
   - Setup, Tax by nights: country pack, "unverified". Shown on Move in and the bill panel where it changes a total.
7. Late fee waiver. Desk or manager requests with a reason. It appears for the owner in Decisions. The row shows "Waiting for Linh" with Withdraw (R10, R15).
8. Missing reading. Anyone who needs it sees "Ask housekeeping to read" (R9). Manager and owner can enter it or proceed without.
9. Revenue sees no Money and no bills.
10. Housekeeping sees reading tasks and room checks, no money.
11. Formats. Real en formats ("Dec 1", "$1,632.90"). Year shown when a stay crosses a year.
12. At 744 and 390 the calendar is the real day list.
13. Every board at 1280, 744, 390, RTL and German length.

## Words
Monthly bill, Monthly rent, Deposit, Move in, Move out, Meter reading, Damage charge, Long stay. The real block for the tax document is "VAT invoice". Never tenant, lease, folio. Real section "Folio" stays for short stays. Real "Late fee" (late check-out) becomes "Late check-out fee" if the owner agrees.
