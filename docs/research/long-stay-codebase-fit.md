# Long-term stay: how well the codebase fits

Status: research, written 2026-11-30 on `milestone-2-core-pms`. Nothing was run and no code changed. Line numbers are from the current tree.

Names used below: "stay" is a `reservation` with its `reservation_room` rows. "Model A" is the hotel or Airbnb style (one all-in rate, a cleaning fee, a deposit, services included). "Model B" is the mini-apartment style (base rent plus itemized extras billed each month: metered electricity and water, internet, parking, laundry, extra cleaning, service fee, deposit, late fee, damage).

## 1. Summary

1. The stay, its nights and its folio can carry a 12 month stay with few changes, because every night is already its own row (`reservation_night`) and money is already lines, payments and refunds.
2. Four hard limits stop a 28+ night stay today: 60 nights at booking, 60 nights at reschedule, 60 nights in the quote, and a 62 day calendar window. A fifth is soft: inventory rows exist for only 400 days.
3. Pricing is nightly only (`rate.price` per date). There is no monthly price, no per-month billing and no per-unit price (meters).
4. A folio has one invoice at a time and an invoice needs a zero balance. A monthly statement needs one invoice per month, so that rule must change.
5. Deposits do not exist in code. Only the spec says a hotel "sets a deposit". A deposit payment would show as a credit on the folio, so deposits need their own ledger.
6. Cancellation fees are "first night, percent or full" of the whole stay. For a 12 month stay "full" is a year of rent, so long stays need a notice rule.
7. Housekeeping creates a task only at check-out. The task kind `stayover` is allowed by the database but nothing creates it.
8. The plan: keep `reservation_night` as the price truth, add 9 small tables, extend 6 existing ones, and add one background package `longstay` with a monthly sweeper.
9. Both models share one engine. Model A is a plan with no recurring extras and no meters. Model B is the same plan plus recurring charges and meters.
10. Build order is 10 small slices. The first (lift the limits, no new money) can ship alone and unlocks manual long stays at once.

## 2. How a stay is stored and priced today

### Tables (all in `api/migrations`, all with `organization_id` and FORCE row-level security)

| Table | Migration | What matters for long stays |
| --- | --- | --- |
| `reservation` | `0014_reservations.sql` | One total, one currency, status pending, confirmed, checked_in, checked_out, cancelled, no_show |
| `reservation_room` | `0014_reservations.sql` | `stay daterange`, one room, one rate plan, adults, children. Exclusion constraint stops two active stays on one room |
| `reservation_night` | `0014_reservations.sql` | One row per night with `price`. This is the price truth |
| `folio`, `folio_line` | `0015_folio.sql` | One folio per reservation. Lines are kind room, extra, tax or adjustment. Auto lines are rebuilt, hand lines are kept |
| `payment`, `refund`, `refund_limit` | `0015_folio.sql` | Payment methods cash, card_terminal, bank_transfer, other. Refund waits for approval above the role limit |
| `rate_plan`, `rate`, `inventory`, `tax_rule` | `0013_rooms.sql` | Rate per plan per date. Inventory total, sold, blocked, oversold per room type per night |
| `vat_period` | `0322_vat_period.sql` | A VAT rate for a run of nights (for example Tet) |
| `invoice`, `invoice_line`, `invoice_counter` | `0110_invoice.sql`, `0325_invoice_line_vat.sql` | One issued invoice per folio, number sequence per property with no gaps |
| `extra`, `extra_package`, `extra_sale` | `0023_extras.sql`, `0220_extras_channel.sql` | Units each, per_night, per_person, per_person_night. Sale records cost and commission |
| `housekeeping_task` | `0016_housekeeping.sql` | Kinds checkout_clean, stayover, inspection, other. One open task per room, day and kind |
| `automation_setting`, `automation_run` | `0080_automations.sql`, `0288_message_rules.sql` | Kinds no_show, room_ready, review_request, plus message rules. One run per kind per reservation |
| `expected_transfer` | `0303_expected_transfer.sql` | Matches a bank transfer by the reference in the payment note |

Next free migration number: the last file is `0325_invoice_line_vat.sql`. `docs/specs/wave2/guest-pages.md` reserves 0320 to 0329 for wave 2, so this plan starts at `0330`.

### How a booking is created and priced

- `booking.Create` (`api/internal/booking/booking.go:124`) takes the rooms, checks 1 to 10 rooms, rejects `nights > 60` (line 140), prices each room with `rooms.Price`, runs `checkRules` (line 233), locks inventory rows in a fixed order (around line 168), inserts the reservation, rooms and one `reservation_night` per night (around line 222).
- `rooms.Price` (`api/internal/rooms/rooms.go:28`) reads one `rate` row per night and adds an extra-guest price per night above the base guests. If one date has no row it returns `ErrNoRate` (line 67 area). So every night of the stay needs a rate row.
- `checkRules` (`booking.go:233`) reads `min_nights`, `closed`, `closed_to_arrival` and `closed_to_departure` from the rate rows of the arrival and departure dates. There is no maximum.
- `EnsureInventory` (`rooms.go:81`) creates inventory rows for 400 days from today (`generate_series` of 0 to 400). The booking update raises `sold` for each night and fails with `ErrSoldOut` if a row is missing or full (`booking.go` line 175).
- `Cancel` (`booking.go:280`) gives the nights back to inventory and marks the stay cancelled.

### How stays change

- `Reschedule` (`api/internal/booking/reschedule.go:29`) moves dates, keeps the price of nights the guest already holds, prices new nights at today's rate, and rejects `nights > 60` (line 40).
- `CheckOut` (`api/internal/booking/stay.go:150`) trims unused nights, marks the room dirty, calls `housekeeping.EnsureCheckoutTask` (line 202) and `folio.ChargeLateCheckOut`.
- `Assign`, `CheckIn`, `NoShow` and `Move` are at `stay.go:53`, `:103`, `:213`, `:243`.

### How charges, payments, invoices and deposits attach

- `folio.Ensure` and `sync` (`api/internal/folio/folio.go:36`, `:53`) rebuild one `room` line per night from `reservation_night`, plus tax lines. For a 365 night stay that is 365 room lines. A checked-out folio is frozen (line 63).
- Tax: `tax_rule` percent with an inclusive flag and `applies_to` all, room or extra (`folio.go` lines 77 to 150). Tax is computed on the room total as one sum, rounded once.
- `AddLine` (`folio.go:160`) adds an extra or adjustment. `AddPayment` (`folio.go:189`) records money taken by hand, and a bank transfer marks a matching `expected_transfer` as matched.
- `Refund`, `RefundVia`, `Decide`, `Withdraw` (`folio.go:231`, `:260`, `:311`, `:355`) lock the payment row, cap the refund at what is left, and wait for approval above `RefundLimit` (`folio.go:217`, default 5000 in the smallest unit at line 28).
- `Balance` (`folio.go:392`) is lines minus payments plus done refunds. One number for the whole stay.
- `cancelFee` and `penaltyLines` (`folio.go:406`, `:471`) charge `first_night`, `percent` or `full` of the stay on cancel or no-show.
- `invoices.Issue` (`api/internal/invoices/invoices.go:197`) locks the folio, allows one active invoice per folio (`invoice_one_active_idx` in `0110_invoice.sql`), requires balance 0 or less (`ErrNotSettled`, line 181 area), copies folio lines and picks the VAT rate per night from `vat_period` (lines 165 to 175). `Fix` (`:312`) voids and reissues.
- Extras: `extras.Add` (`api/internal/extras/handlers.go:290`) copies the price at sale time into a folio line and an `extra_sale` row. `extras.Resolve` (`api/internal/extras/price.go:124`) reads price and cost.
- Deposits: none in code. The only mention is `docs/specs/06-payments.md` ("A hotel that wants protection sets a deposit").
- Guest booking: `guestbooking.price` (`api/internal/guestbooking/guestbooking.go:393`) books, applies a promo, adds extras and returns the folio balance. `create` is at `:533`. Unpaid bookings hold the room for `hold_hours` and `ExpireHolds` (`:866`) releases it. `manage.go` `settle` (`:170`) refunds card payments on cancel, `cancel` is at `:301`.

### Background jobs that exist

`api/cmd/server/main.go:118` to `:125` starts these sweepers: notify, alerts, workitems, automation, guestbooking, guestcare, pricingengine, channels. Each is a loop with a ticker. `automation.Run` (`api/internal/automation/automation.go:44`) is the pattern to copy: find candidates, act once, record a run row.

## 3. What already works for long stays and what breaks at 28+ nights

### Works as is

| Area | Why it works |
| --- | --- |
| Storing nights | `reservation_night` has one row per night with no upper limit. 365 rows is small |
| Room overlap | The exclusion constraint on `reservation_room` works for any range |
| Inventory guard | `sold` per room type per night with the CHECK works for any length |
| Folio arithmetic | Lines, payments and refunds are plain sums |
| Refund rules | Per-payment cap and role limit work for a deposit refund too |
| Idempotency | `access/idempotency.go` and migration `0280_idempotency_key.sql` already protect POST calls |
| Role permissions | `access/roles.go:22` to `:40` has `payments.take`, `refunds.approve`, `housekeeping.update`, `extras.manage` |

### Breaks or misleads

| # | Area | Where | What goes wrong |
| --- | --- | --- | --- |
| 1 | Booking length | `booking.go:140` | 60 nights maximum, returns "bad input" |
| 2 | Reschedule length | `reschedule.go:40` | 60 nights maximum, so a long stay cannot be extended past 60 |
| 3 | Quote length | `booking/calendar.go:222` | 60 nights maximum in `/api/quote` |
| 4 | Calendar window | `booking/calendar.go` (handler at line 18, window check near line 24) | 62 days maximum per request. A 365 night bar needs clipping and a "continues" cue |
| 5 | Inventory window | `rooms.go:81` | Rows only 400 days ahead. A 365 night stay starting day 100 fails with `ErrSoldOut`, which is the wrong message |
| 6 | Nightly-only price | `rooms.go:28`, `rate` table | No monthly price. Every date needs a rate row, up to 365 rows per plan |
| 7 | Rate editing | `pricing/grid.go:104`, `pricing/handlers.go:212`, `:337` | 400 changes per call and a 400 day range. Fine for nightly, awkward for a monthly price |
| 8 | Folio size | `folio.go:53` sync | 365 room lines and per-night tax lines. The folio panel and the invoice would list 365 rows |
| 9 | One invoice per folio | `0110_invoice.sql`, `invoices.go:181` | A second monthly invoice is refused. An invoice also needs a zero balance |
| 10 | Cancellation | `folio.go:406` | `full` means every night of the stay. 12 months of rent on a cancel |
| 11 | No deposit | none | A deposit stored as a payment makes the folio balance negative |
| 12 | Housekeeping | `housekeeping.go:24`, `stay.go:202` | A task only at check-out. A guest staying 6 months gets no cleaning task |
| 13 | Automations | `0080_automations.sql` | `unique (kind, reservation_id)` allows one reminder of a kind per stay, not one per month |
| 14 | Tax | `folio.go` tax block, `invoices.go:165` | No rule that tax stops after N nights. Some markets exempt long stays |
| 15 | Early check-out | `stay.go:150` | It trims unused nights and refunds nothing, but ignores a notice period |
| 16 | Guest page | `guestbooking/manage.go` | One total and one balance. No month by month view |
| 17 | Channels | `channel_mapping` is per rate plan | Safe: a long-stay plan that is not mapped is never sent to a booking site. Inventory still drops, which is correct |

## 4. Proposed data model

Convention for every new table (copied from `0014_reservations.sql`, `0150_pricing_season.sql`): goose `Up` and `Down` blocks, `organization_id` with a foreign key, `unique (id, organization_id)`, composite foreign keys `(x_id, organization_id)`, a `StatementBegin` block that enables and forces row-level security and creates the policy `<table>_isolation`, `grant select, insert, update on ... to app`. Money in the smallest unit as `bigint`. Never delete rows that carry money. Dates are property-local dates.

### 4.1 Rule that keeps the change small

`reservation_night.price` stays the price truth. A long stay still has one row per night. For a monthly rent R and a billing period of n nights, each night gets R divided by n, rounded, and the rounding remainder goes on the last night of the period, so the period adds up to exactly R. Because of this, `Reschedule` price holding, `cancelFee`, `sync`, reports and the `CHECK` on inventory keep working with no change.

### 4.2 New tables

**`long_stay_plan`** (migration `0330`). Terms of a long-stay rate plan. One row per `rate_plan`.

| Column | Type | Notes |
| --- | --- | --- |
| `rate_plan_id` | uuid PK | Foreign key `(rate_plan_id, organization_id)`. A plan with a row here is a long-stay plan |
| `model` | text | `all_in` or `mini_apartment`. Check constraint. Changes what the UI shows, not how the engine works |
| `monthly_rent` | bigint > 0 | Per 30 day period |
| `min_nights` | int default 28 | Checked on booking |
| `max_nights` | int default 365 | Checked on booking |
| `bill_on` | text | `anniversary` (periods start on the arrival day) or `calendar_month` (first period is a part month). Default `anniversary` |
| `due_days` | int default 5 | Days after the period starts that rent is due. Can be negative to mean "in advance": default 0 means due on the first day |
| `cleaning_fee` | bigint default 0 | One time, posted in period 1 |
| `deposit` | bigint default 0 | Amount asked at booking |
| `notice_days` | int default 30 | Notice to end early |
| `grace_days` | int default 5 | Days after due date before a late fee |
| `late_fee_flat` | bigint default 0 | One late fee per period |
| `late_fee_percent` | int default 0 | Percent of the unpaid amount, 0 to 100 |
| `clean_every_days` | int default 0 | Stay-over clean cadence. 0 means none |
| `includes` | text default '' | Words shown to the guest for Model A ("weekly cleaning, wifi, water") |

**`long_stay`** (migration `0330`). A copy of the terms at booking, so changing the plan later never rewrites a stay (the same rule as extras in `docs/specs/07-extras.md`).

| Column | Type | Notes |
| --- | --- | --- |
| `reservation_id` | uuid PK | One long stay per reservation. Foreign key `(reservation_id, organization_id)` |
| `plan_id` | uuid | Source plan, for display only |
| `model`, `monthly_rent`, `bill_on`, `due_days`, `cleaning_fee`, `deposit`, `notice_days`, `grace_days`, `late_fee_flat`, `late_fee_percent`, `clean_every_days` | as above | Copied at booking |
| `ends_on` | date null | Set when the guest gives notice. The last night is `ends_on - 1` |

A `reservation` that has a `long_stay` row is a long stay. No new column on `reservation` is needed. Reports and the calendar join to it.

**`billing_period`** (migration `0331`). The recurring billing schedule and the monthly statement in one row.

| Column | Type | Notes |
| --- | --- | --- |
| `id` | uuid PK | |
| `reservation_id`, `folio_id` | uuid | Composite foreign keys |
| `seq` | int | 1, 2, 3 ... `unique (reservation_id, seq)` |
| `period` | daterange | Half-open like `stay`. Must not overlap another period of the stay (exclusion constraint) |
| `due_on` | date | |
| `status` | text | `upcoming`, `open` (statement built), `issued` (invoice issued), `void` |
| `rent` | bigint | Sum of that period's night prices, copied when the statement is built |
| `statement_at` | timestamptz null | When the statement was built. The idempotency mark for the monthly job |
| `reminded_at` | timestamptz null | Reminder sent |
| `late_fee_line_id` | uuid null | The folio line of the late fee. Unique where not null, so a period gets at most one |

Created at booking for the whole stay (at most about 13 rows for 365 nights). When the stay is shortened or extended, periods are changed in the same transaction.

**`recurring_charge`** (migration `0332`). A charge posted every period. Model B: internet, parking, laundry plan, service fee.

| Column | Type | Notes |
| --- | --- | --- |
| `id` | uuid PK | |
| `reservation_id` | uuid | |
| `extra_id` | uuid null | Optional link to the catalog item for name, tax rule and the `extra_sale` report |
| `description` | text | |
| `quantity` | int default 1 | |
| `unit_price` | bigint | Copied, like every price |
| `from_date`, `to_date` | date, date null | Active window. Null `to_date` means to the end of the stay |

**`meter`** and **`meter_reading`** (migration `0333`).

| Table | Columns |
| --- | --- |
| `meter` | `id`, `room_id`, `kind` (`electricity`, `water`, `gas`), `unit` (`kWh`, `m3`), `active`, `unique (room_id, kind)` |
| `meter_reading` | `id`, `meter_id`, `reservation_id` null, `read_on` date, `value` numeric(12,2) with a check that it never goes down for the same meter (enforced in code, because a meter can be replaced, see the `replaced` flag), `reading_kind` (`move_in`, `regular`, `move_out`), `photo_file_id` null (reuses the `file` table), `taken_by` uuid, `replaced` bool default false, `unique (meter_id, read_on, reading_kind)` |

**`tariff`** (migration `0333`). The per-unit price with effective dates.

| Column | Type | Notes |
| --- | --- | --- |
| `id` | uuid PK | |
| `property_id` | uuid | |
| `meter_kind` | text | Same values as `meter.kind` |
| `effective_from` | date | The price applies to readings on or after this date |
| `tier_from` | numeric default 0 | Units above this value use this row's price. One tier is the default. More rows allow stepped prices later |
| `price_milli` | bigint | Price per unit in thousandths of the smallest currency unit. Needed because 1 cent per kWh is too coarse. The charge is `round(units * price_milli / 1000)`, an integer |
| | | `unique (property_id, meter_kind, effective_from, tier_from)` |

**`deposit_entry`** (migration `0334`). The deposit ledger. A deposit is the sum of its entries, never an edited balance.

| Column | Type | Notes |
| --- | --- | --- |
| `id` | uuid PK | |
| `reservation_id`, `folio_id` | uuid | |
| `kind` | text | `hold` (money received), `apply` (used for rent or damage), `refund` (returned), `forfeit` (kept, with reason) |
| `amount` | bigint > 0 | |
| `payment_id` | uuid null | The deposit payment for `hold`, the `deposit` payment for `apply` |
| `refund_id` | uuid null | The existing `refund` row for a `refund` entry |
| `folio_line_id` | uuid null | The adjustment line the money was applied to or kept against (damage, unpaid rent) |
| `reason` | text | Required for `apply` and `forfeit` |
| `by` | uuid | |
| `created_at` | timestamptz | |

Rule in code: held = sum of `hold` minus sum of `apply`, `refund` and `forfeit`, never below 0. The check runs with the folio row locked (`select ... for update`), the same way `RefundVia` locks the payment (`folio.go:266`). RLS note: the same `_isolation` policy as every table.

### 4.3 Extending existing tables (prefer this to new tables)

| Table | Change | Why |
| --- | --- | --- |
| `payment` | Add `purpose text not null default 'stay' check (purpose in ('stay','deposit'))` and `billing_period_id uuid null` | A deposit payment must not count as rent paid. A payment can be pointed at one month |
| `payment` | Add `deposit` to the `method` check (and to `methods` in `folio.go:186`) | The way a deposit is applied to rent or damage |
| `folio_line` | Add `billing_period_id uuid null`, `recurring_charge_id uuid null`, `meter_reading_id uuid null` and `period_to date null` | Links a line to its month and to what created it. Partial unique indexes on `(billing_period_id, recurring_charge_id)` and on `meter_reading_id` make the monthly job safe to repeat |
| `invoice` | Add `billing_period_id uuid null`. Replace the unique index `invoice_one_active_idx` with `unique (folio_id, coalesce(billing_period_id, '0000...')) where status = 'issued'` | One issued invoice per folio per month. Short stays are unchanged |
| `extra` | Add `per_month` to the `unit` check | A catalog item such as "Parking, per month" |
| `rate_plan` | Add `first_period` to `late_cancel_penalty`'s check | Cancelling a long stay late costs the first month, not the whole stay |
| `housekeeping_task` | Add `meter_read` to the `kind` check | A meter reading task on the phone list. Kind `stayover` already exists (`0016_housekeeping.sql`) |
| `automation_setting`, `automation_run` | Add kinds `statement_ready`, `payment_reminder`. Add `billing_period_id` to `automation_run` and change `unique (kind, reservation_id)` to include it | One message per month |
| `tax_rule` | Add `exempt_after_nights int null` | Tax rules that stop after N nights of one stay. See risks |

Why not a new `statement` table: `billing_period` already is the statement header, and `invoice` already is the legal document. A second table would copy both.

### 4.4 How it ties to payments and invoices

- Rent: `folio.sync` writes one `room` line per billing period (not per night) when the stay has a `long_stay` row. The line carries `billing_period_id`, `night` = period start and `period_to`. If a `vat_period` or a tax change cuts a period, the sync splits the line at the edge, so VAT stays per night correct (`invoices.go:165`).
- Extras: recurring charges and meter charges are `folio_line` rows of kind `extra`, with `auto = false` so `sync` never deletes them (`folio.go:65` to `:75` deletes only `auto` lines).
- Deposit: a `payment` with `purpose = 'deposit'`. `folio.Balance` (`folio.go:392`) counts only `purpose = 'stay'` payments. Applying a deposit inserts a `payment` of method `deposit` with purpose `stay` and a `deposit_entry` of kind `apply`, in one transaction. Refunding a deposit uses the existing `RefundVia` against the deposit payment, so role limits, card provider refunds and the audit row are reused. The `deposit_entry` of kind `refund` points at the new `refund` row.
- Damage: a positive `adjustment` line through `AddLine` (`folio.go:160`) with a reason, then a deposit `apply` against it, or a `forfeit`.
- Monthly invoice: `invoices.Issue` takes an optional `billing_period_id`. It copies that period's lines only, uses the balance of that period, and keeps the rule "issue when paid" per period. `ErrNotSettled` at `invoices.go:181` becomes a per-period check.
- Bank transfer: the statement shows a reference code. Staff or the guest records the transfer, and `expected_transfer` matching (`0303_expected_transfer.sql`) works as it does today, with the statement code as the reference.
- Allocation: a payment with no `billing_period_id` goes to the oldest open period when the period balance is computed. A payment can be pointed at one month by staff.

## 5. Proposed API endpoints and background jobs

Router style follows `api/internal/folio/handlers.go:59` to `:86` and `api/internal/booking/stay.go:314` to `:323`: `mux.HandleFunc(path, route(...))` with a permission. All POST endpoints accept the existing `Idempotency-Key` header (`api/internal/access/idempotency.go`).

| Method and path | Permission | Does |
| --- | --- | --- |
| `GET`, `PUT /api/long-stay-plans/{ratePlanId}` | `rates.edit` | Read and set the terms of a plan. Creating the row makes the rate plan a long-stay plan |
| `POST /api/reservations` (existing) | existing | If the chosen rate plan has a long-stay row, nights are priced from `monthly_rent`, limits become the plan's `min_nights` and `max_nights`, and `long_stay`, `billing_period` and the cleaning fee line are created in the same transaction |
| `GET /api/reservations/{id}/long-stay` | `reservations.view` | Terms, periods with status and balance, recurring charges, deposit balance, meters and last readings |
| `POST /api/reservations/{id}/long-stay/notice` | `reservations.edit` | Sets `ends_on` from a notice date, trims nights and periods, and shows the rent still owed through the notice period before it commits |
| `POST /api/reservations/{id}/recurring-charges`, `DELETE .../{chargeId}` | `extras.manage` or `payments.take` | Add or end a monthly charge. Delete sets `to_date`, it never deletes posted lines |
| `GET`, `PUT /api/tariffs` | `extras.manage` | Per-unit prices with effective dates |
| `POST /api/rooms/{id}/meters`, `POST /api/meters/{id}/readings` | `housekeeping.update` | Add a meter, record a reading with an optional photo. A reading lower than the last one is refused unless `replaced` is true |
| `GET /api/statements?status=open&to=` | `payments.take` | The Money tab list: periods that are open, late or due soon, with name, room, amount and days late |
| `POST /api/billing-periods/{id}/statement` | `payments.take` | Builds the statement for one period: posts recurring charges and meter charges, sets `rent`, status `open`. Safe to repeat, because the unique indexes in 4.3 stop duplicate lines |
| `POST /api/billing-periods/{id}/invoice` | `payments.take` | Issues the e-invoice for a paid period (reuses `invoices.Issue`) |
| `POST /api/reservations/{id}/deposit` | `payments.take` | Takes the deposit: payment with `purpose = 'deposit'` and a `hold` entry |
| `POST /api/reservations/{id}/deposit/apply` | `refunds.approve` | Applies part of the deposit to a line, with a reason |
| `POST /api/reservations/{id}/deposit/refund` | `refunds.request` | Returns the deposit through the existing refund flow. Above the role limit it waits for approval |
| `GET /api/guest/manage/statements` (token auth, like `guestbooking/manage.go:39`) | guest link | The guest sees months, what is due and the bank reference or the pay-by-card link |

### Background jobs

One new package, `api/internal/longstay`, with `RunSweeper(ctx, pool, time.Hour)` registered next to the others in `api/cmd/server/main.go:118` to `:125`. Each step claims work in its own transaction and is safe to run twice.

| Job | Rule | Idempotency |
| --- | --- | --- |
| Monthly statement | For each `billing_period` with `status = 'upcoming'` whose `lower(period)` is within 3 days (property time zone, `booking.HotelToday` at `booking.go:90`): post recurring charges, post meter charges, set `rent`, `status = 'open'`, `statement_at = now` | `update ... where statement_at is null returning id` claims the row. Folio lines are protected by the partial unique indexes |
| Meter reading request | 2 days before the period end, create a `housekeeping_task` kind `meter_read` for the room | The existing unique index on `(room_id, date, kind)` where status is not done (`0016_housekeeping.sql`) |
| Payment reminder | `due_on - 2` and `due_on + 1` if unpaid: message the guest | `automation_run` gets `billing_period_id`, so one reminder per kind per month |
| Late fee | If unpaid `grace_days` after `due_on`: post one adjustment line (flat plus percent of the unpaid amount) | `billing_period.late_fee_line_id` is set in the same transaction as the line, unique where not null |
| Stay-over clean | Every `clean_every_days`, create a `stayover` housekeeping task for an in-house long stay | Same unique index on `housekeeping_task` |
| Rolling inventory | Daily `EnsureInventory` for 800 days | `on conflict do nothing` (already in `rooms.go:81`) |

Meter charge rule: units are the end reading minus the start reading of the period, where the start is the last reading at or before the period start and the end is the reading at the period end. The price comes from the tariff in force at the end reading date. If the end reading is missing, the statement is still built but the line reads "Electricity: reading missing", the period shows a red flag, and a late reading can be added with `POST .../statement` again, which only adds the missing lines.

## 6. UI surfaces by role

Menus and screens follow `docs/target-model.md` (sections 2 to 4) and `docs/personas.md`. No new menu item is needed.

| Role | Existing screen | Long-stay addition |
| --- | --- | --- |
| Owner (Linh) | Today, Prices > Plans, Money | Prices > Plans gets a "Long stay" switch on a plan and the terms form (model, monthly rent, deposit, cleaning fee, notice, late fee). Today > Decisions shows "3 statements unpaid more than 5 days". Money > Statements shows the month's total rent billed and collected |
| Manager (Daniel) | Today, Stay panel, Rooms | Today > Stuck today adds "Statement late" and "Reading missing". The Stay panel Money tab (see below). Rooms board shows `stayover` and `meter_read` tasks |
| Front desk (Lan, Mai) | Stay panel, Calendar, Money | Booking dialog (`web/src/lib/booking/BookingDialog.svelte`) shows a monthly price and the deposit line when a long-stay plan is picked. Money > Today lists statements due. Take deposit and Take payment live in the Stay panel |
| Revenue (Rita) | Prices > Rates, Plans | Sets the monthly rent. A bulk edit changes `long_stay_plan.monthly_rent`, not 365 nightly rows. Sees how many nights are held by long stays (occupancy view) |
| Housekeeping (Tuan) | My rooms (`web/src/lib/housekeeping`) | A card "Stay-over clean" and a card "Read meter" with a number field and a photo button. No prices are shown |
| Guest (Ana) | Manage (`web/src/lib/guest/stay.ts` and the manage page) | A "Your bills" list by month with amount, due date and bank reference or pay-by-card, and a "Give notice" button that shows the cost first |

### Mapped to existing screens

- **Stay panel, Money tab** (`web/src/lib/booking/ReservationPanel.svelte`, `InvoiceBlock.svelte`): when the stay is long, replace the one line list by a table of months. Each row shows period, rent, extras, meters, paid, due and a status chip. The row action is Take payment, Issue invoice or Add reading. A block above it shows "Deposit held 5,000,000 with Apply and Refund". The footer button follows the stay, per `docs/target-model.md` 4.2: with a statement due it reads "Take payment".
- **Calendar** (`web/src/lib/booking/CalendarGrid.svelte`): a bar longer than the window is clipped and shows an arrow and "Month 3 of 12". Hover shows the next statement date. The unpaid dot (target model 4.3) is set when a statement is late.
- **Rate plans** (`web/src/routes/(app)/rate-plans/+page.svelte`, later Prices > Plans): the terms form above.
- **Setup**: Rooms get a "Meters" section (kind, unit, last reading). A "Meter prices" page holds the tariffs. It sits in Setup > Payments and taxes, not as a new tab.
- **Money**: a new "Statements" tab next to Today, End of day, Folios and Invoices (`web/src/routes/(app)/money`). It lists open and late statements. End of day treats a deposit as money held, not taken: the per-method "taken" total excludes `purpose = 'deposit'` and shows deposits held in a separate line.
- **Guest booking page** (`web/src/routes/book`): when the chosen plan is long, show "From 12,000,000 per month, 28 nights or more", what is included, deposit, cleaning fee and the notice rule before payment, as `docs/specs/05-guest-booking.md` requires for cancellation.

Four design questions for every screen (value, friendly, space, intuitive) apply as in the memory notes. The statement table must reflow at 390, 744 and 1280 width with no sideways scroll, like the Money boards in `docs/specs/wave2/money.md`.

## 7. Risks, build order and test strategy

### Risks

| # | Risk | Cost if wrong | Mitigation |
| --- | --- | --- | --- |
| 1 | Tax on long stays. Some markets drop hotel occupancy tax after about 30 days, and a monthly rental may be a lease with a different VAT rule | Wrong VAT on invoices | `tax_rule.exempt_after_nights` is off by default. Ask the owner's accountant for the rule per country before using it. Keep it pluggable per the global markets goal |
| 2 | Folio lines per period instead of per night change `sync` and the invoice VAT split | Money mismatch | Keep `reservation_night` as truth and add a test that sum of period lines equals sum of nights, including across a `vat_period` edge |
| 3 | `invoice_one_active_idx` change touches the e-invoice path (`invoices.go`, `provider_handlers.go`) | Two invoices for one month, or a refused invoice | New unique index per folio and period. Test: second issue for the same period fails, a different period works |
| 4 | Deposit counted as rent paid | Wrong balance, wrong end of day | `purpose` column and a test that balance is unchanged after a deposit |
| 5 | Monthly job runs twice or after a restart | Double rent or double late fee | Claim rows by update, partial unique indexes, run each step twice in a test |
| 6 | Meter reading mistakes (typo, replaced meter, missing reading) | Wrong bill | Photo, refuse lower readings unless `replaced`, show the units before the charge is posted, staff may fix a reading before the statement is issued only |
| 7 | Inventory window of 400 days (`rooms.go:81`) | Wrong "sold out" | Move to 800 days and cap booking arrival and end dates to the window with a clear message |
| 8 | Cancellation `full` on a year | A guest is told to pay 12 months | The `first_period` penalty and `notice_days`. Test the cancel preview for a long stay |
| 9 | Rate rows for every night (`ErrNoRate`) | Staff must fill 365 rows for a monthly plan | For a long-stay plan, `rooms.Price` skips the per-night price and reads only the open or closed flags where a row exists |
| 10 | Channel parity for long stays | Booking site shows a cheaper nightly rate than a month | Do not map long-stay plans to channels in the first release |
| 11 | Housekeeping workload from stay-over tasks | A flood of tasks | Default `clean_every_days = 0` for Model B, 7 for Model A |
| 12 | Time zone on due dates | A statement runs a day early or late | Use property-local dates through `booking.HotelToday` (`booking.go:90`) for every job, as everywhere else |
| 13 | Housekeeping sees prices | Breaks `docs/personas.md` (Tuan never sees money) | The `meter_read` card shows only room, meter and last reading |

### Build order: 10 small slices, each test first

| # | Slice | Result | Tests to add |
| --- | --- | --- | --- |
| 1 | Lift limits: plan-aware `maxNights`, inventory 800 days, calendar clip and "continues" bar | A long stay can be booked and seen with nightly prices | Go: `TestBookingAllowsUpTo365Nights`, `TestInventoryReaches800Days`. Vitest: `overlapColumns` clips a long bar. Playwright: `web/e2e/long-stay-calendar.spec.ts` |
| 2 | `long_stay_plan`, `long_stay` and monthly price rule (4.1), `rooms.Price` for long plans | A monthly plan prices the stay and nights add up to the rent | Go: price per night sums to R, remainder on the last night |
| 3 | `billing_period` plus per-period folio lines in `sync`, VAT split at edges | The folio shows months, not 365 lines | Go: lines per period, tax across a `vat_period` edge |
| 4 | Deposit: `payment.purpose`, `deposit_entry`, take, apply, refund | Deposit works and does not touch balance | Go: balance unchanged, refund above limit waits, apply cannot exceed held |
| 5 | Monthly statement job and Money > Statements tab | Rent statement every month, idempotent | Go: run twice gives one statement. Playwright: front desk takes a month's payment |
| 6 | Per-period invoice (`invoice.billing_period_id`, new unique index) | One e-invoice per paid month | Go: two periods, two invoices, same period refused |
| 7 | Recurring charges (Model B fixed extras) and `extra.unit = per_month` | Internet, parking, service fee posted each month | Go: charge posted once per period, ended charge stops |
| 8 | Meters, readings, tariffs and the `meter_read` task | Metered electricity and water on the statement | Go: tier and effective date maths, missing reading flag. Vitest: reading form. Playwright: housekeeping reads a meter on a phone at 390 width |
| 9 | Late fee, reminders, notice and early end, `first_period` penalty | The money rules at the edges | Go: one late fee per period, notice cost preview, cancel preview |
| 10 | Stay-over cleaning, guest "Your bills" page, guest notice | Housekeeping and guest sides | Go: one stay-over task per cadence day. Playwright: `web/e2e/long-stay-guest.spec.ts` |

Test strategy: strict test first, watch each test fail, then pass (see the memory note "Strict TDD"). Go tests use `api/internal/db/testdb` and follow `folio_test.go` and `booking_test.go`. Add a RLS isolation test for each new table, like `api/internal/db/user_scope_test.go`. Add a journey to `web/e2e/journeys-*.spec.ts` for "Front desk takes a monthly payment" with a click budget of 3. Verify each merged screen in Neo with screenshots (memory note "Neo verify every change").

## 8. Open questions for the owner

1. Which markets come first, and what is the tax rule for a stay over about 30 days in each? In Vietnam, is a monthly rent still a hotel service for VAT and the e-invoice, or a lease?
2. Is the deposit held in the hotel's account only, or can a card be authorised and held? The spec says cards are not saved in the first release.
3. Do guests pay a month in advance or in arrears? This plan defaults to the first day of each period. Both can be set with `due_days`.
4. Is a stay billed from the arrival day (anniversary) or by calendar month with a part first month? Both are in the plan, one must be the default.
5. Does the electricity price have steps (stepped tariffs are common in Vietnam)? The `tier_from` column allows it, but the screens and the maths for steps are extra work.
6. Who reads the meters, housekeeping or the front desk or the guest by photo? This plan has housekeeping and front desk.
7. What does early departure cost: the notice period, the rest of the month, or the rest of the contract? This plan uses `notice_days`.
8. Should a long stay be allowed to change rent mid-stay (renewal at a new price)? This plan keeps the booked rent and adds a "Renew at new rent" action later.
9. Late fee: a flat amount, a percent or both? Is a late fee allowed by law in each market?
10. Do long stays appear on booking sites at all? This plan keeps them off all channels in the first release.
11. Should the guest see statements without signing in, through the emailed link, like Manage? This plan says yes.
12. Is a long stay one room only, or can a company rent several rooms on one statement? This plan supports one room per stay in the first release. The code allows 10 rooms per booking (`booking.go:124` area), and several periods across rooms would need grouping.
