# Flake and money text

## A. The full-night booking test

I could not make "a booking cannot be made on a full night" fail in a normal run. It passed in 1 full run and in 5 runs of `a-journeys` plus `booking`, 4 of them with 8 busy processes taking the CPU. So I cannot name the one run that failed for you. What I can show:

1. The test depends on shared state. It books both Suites for tonight, the default night. Any earlier booking of a Suite tonight, or any second run on the same server, leaves fewer than 2 free and the test fails on its first "Available." check. Running it twice on one server (`--repeat-each=2`) failed the second time, every time.
2. Inventory tonight is nearly used up, so one leak in an earlier spec spreads. The Deluxe type has 6 rooms and the seed, the journeys and the booking specs book most of them. In my first full run the F7 journey failed halfway and left "Stretch Guest" booked. The next walk-in test (`today.spec.ts`) then found no Deluxe room tonight and failed on "Available.". The Suite test has the same weakness with only 2 rooms.
3. Fixed date in F7. `a-journeys.spec.ts` typed `2026-11-27` as the new departure. It meant 2 nights only on 2026-11-25, so from 2026-11-26 it failed every run. That failure caused the leak in point 2.

### Changes

- `booking.spec.ts`: the test now books a night of its own, 30 to 149 days ahead in hotel time (UTC+7), picked at random. Nothing else uses it, and two runs on one server both pass. With the night fixed, the second run fails again, so the test checks what it should.
- `a-journeys.spec.ts` F7: the new departure is now 2 days from today in hotel time.

Not changed: the booking form picks the first rate plan by name. After `chain.spec.ts` adds "Chain flexible" (no prices) to Deluxe it becomes the default, and a later walk-in has to pick "Flexible" by hand. That is a product question, not a flake.

## B. Money text

Go had 4 copies of the currency list and 2 text writers that put the code after the number (`240.00 USD`), while the screens write `$240.00`.

- New `api/internal/money`: `Format` writes `$240.00`, `-$15.00`, `€12,345.67`, `₫240,000` (no minor unit), `SGD 15.00` for codes without a symbol. It matches `formatMoney` in `web/src/lib/booking/money.ts`. `NoMinorUnit` is the one list of currencies without minor units.
- Text a person reads now uses it: price reasons in `pricing` (competitor, ceiling, floor) and alerts in `alerts` (arrival unpaid, check-out unpaid, refund waiting, late payment held).
- Checks run: `go test ./...` (42 packages ok, none failed), `go vet ./...` clean, `npx vitest run` 33 files and 234 tests passed, `svelte-check` 0 errors and 0 warnings, and the full Playwright run on ports 8105 and 5205: 124 passed, 0 failed.
- Left as plain numbers on purpose, because a machine or a spreadsheet reads them: the OTA and channel feeds (`channels`, renamed `feedAmount`) and the CSV export (`reports`, which has its own currency column). They now share `NoMinorUnit` instead of their own lists.
- Web: no other place writes the code after a number. The only match is the fallback inside `formatMoney` when `Intl` throws.
- Tests first: `money_test.go`, a new pricing test (it failed with `108.00 USD`), and the two alerts tests changed to `$100.00` and `₫10,000`.
