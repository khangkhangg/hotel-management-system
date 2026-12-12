# Long stay: what is built and what is left

Sources: `docs/research/long-stay-codebase-fit.md` (10 build slices), `long-stay-proposal.md`, `long-stay-debate/RULINGS.md`. The memory note that says "not built" is stale. Checked 2026-12-12 by reading code and test names, not by a live run.

## Built

- Limits lifted: 365 nights, 800 inventory days, calendar "continues" bar (slice 1).
- Long stay plans with nightly prices that add up to the monthly rent (`longstay/plan.go`, `prices/plans/long-stay`) (slice 2).
- Billing periods of 30 nights with their own folio lines and tax by night (`billing_period`, `folio/longstay.go`) (slice 3).
- Deposit ledger, take, apply, refund (`longstay/deposit.go`, `DepositBlock.svelte`) (slice 4).
- Monthly statements job and the Money > Statements page, per-period invoice (slices 5 and 6).
- Recurring charges, meters and the housekeeping meter read (`recurring.go`, `meter.go`, `MeterReads.svelte`) (slices 7 and 8).
- Late fee, waiver, notice to move out, early end (`latefee.go`, `booking/notice.go`, `NoticeBlock.svelte`) (slice 9).
- Stay-over cleaning cadence and the guest "Your bills" page (`stayover.go`, `guest/Bills.svelte`) (slice 10).
- Country and region tax rules, region set under Setup > Rules (`tax.go`, `setup/long-stay`, `setup/rules`).

## Not built

| Gap | Source | Size |
|---|---|---|
| Change the rent from a later month (renewal at a new rent) | open question 8 in the codebase-fit doc, "a later feature" in the proposal | small to medium |
| Playwright journeys: only `long-stay-rules.spec.ts` exists. No calendar bar, front desk monthly payment in 3 clicks, guest bills, or meter read at 390 | slices 1, 8, 10 test plans | medium |
| Written agreement date, bank-hold "Hold ended" state and statement email were not confirmed in code | R19, R27, R39 | small, to verify |

## Next three slices, by value

1. Change the rent from a month not sent yet. The owner asks for it whenever a tenant stays on. Built on this branch (see below).
2. Playwright journey "front desk takes a month's payment in 3 clicks" plus the guest bills page at 390. It is the only proof of the whole flow, and the budget is already written in the codebase-fit doc.
3. Meter read journey at 390 for housekeeping, then confirm the written agreement and bank-hold edge cases against R19, R27 and R39.

## Slice 1 as built

- `POST /api/reservations/{id}/long-stay/renew` with `from`, `monthlyRent` and `preview`, for owner, manager and revenue (rates permission).
- It starts on the first night of a month not sent yet, reprices the nights from there with the same night split as a new booking, and rebuilds those months. Sent months keep their rent. Refusals are 409 `not_a_period_start` and `period_sent`. Preview returns the cost and rolls back.
- No migration: rent lives in `reservation_night.price`, so the numbers 1000 to 1019 are untouched.
- Stay panel: "Change the rent" next to the notice block, month picker and new rent, "See the cost", then a confirm dialog.
