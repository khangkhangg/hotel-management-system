# Meal forecast, the first slice of Release 3

Release 1 and 2 of room packages are built (migrations 0400 to 0422, `api/internal/meals`, guest offers). Release 3 is the forecast in `docs/research/room-packages/proposal.md` section 6. This slice does the part the kitchen needs most.

## Slice

The kitchen "Booked portions" list shows what to cook for each dish and date. Each row gets `expected`: ordered portions in full, plus included portions times the show-up rate.

- Show-up rate: eaten of included, from counted closes only (`meal_close.kind = 'counted'`), the last 8 closes of the same dish, slot and weekday.
- Fewer than 4 counted closes: rate is 100%, so expected equals booked.
- Rounded up, so the kitchen never cooks short.
- Staff screen shows "Expect N eaten" next to a row only when N differs from booked.

No migration: `meal_close_dish` already stores included, ordered and served.

## Not in this slice

Owner's own estimate and a spare margin setting, average walk-ins and late orders, and the "rests on little data" label. Each needs a settings field and the owner's answer on defaults.

## Tests, written first

- Go `TestExpectedPortionsFollowTheShowUpRateOfCountedMeals`, `TestExpectedEqualsBookedWhileFewerThan4MealsAreCounted`.
- Vitest `a booked row says how many are expected to be eaten when that differs`.
