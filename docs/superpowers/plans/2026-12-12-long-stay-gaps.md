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

## Next three slices, by value

1. Change the rent from a month not sent yet. The owner asks for it whenever a tenant stays on. Built on this branch (see below).
2. Playwright journey "front desk takes a month's payment in 3 clicks" plus the guest bills page at 390. It is the only proof of the whole flow, and the budget is already written in the codebase-fit doc.
3. Meter read journey at 390 for housekeeping, then confirm the written agreement and bank-hold edge cases against R19, R27 and R39.

## Slice 1 as built

- `POST /api/reservations/{id}/long-stay/renew` with `from`, `monthlyRent` and `preview`, for owner, manager and revenue (rates permission).
- It starts on the first night of a month not sent yet, reprices the nights from there with the same night split as a new booking, and rebuilds those months. Sent months keep their rent. Refusals are 409 `not_a_period_start` and `period_sent`. Preview returns the cost and rolls back.
- No migration: rent lives in `reservation_night.price`, so the numbers 1000 to 1019 are untouched.
- Stay panel: "Change the rent" next to the notice block, month picker and new rent, "See the cost", then a confirm dialog.

## Done in round 4

- Slice 2: `e2e/long-stay-payment.spec.ts` (390 and 744) takes a sent month in 2 clicks and checks the guest "Your bills" page shows it paid. It found a bug: the Take payment amount added the open months on top of `otherOwed`, which already holds them. Fixed in `ReservationPanel.svelte`.
- Slice 3: `e2e/long-stay-meter.spec.ts` (390 and 744) reads both meters as a housekeeper.
- R19 and R39 (3-day bank hold, never past the day before move in, today waits for the front desk) were already covered by Go tests. R27 (written agreement) is covered in Go and vitest.
- Real gap closed: the guest "hold ended" state had no test. `TestALongStayHoldsTheRoomForABankTransfer` now checks `holdEnded`.
- The statement email (amount, due day, bank reference, stay link) is now tested in `TestTheStatementEmailStatesWhatToPayAndHow`. Nothing in the long stay list is left unverified.
