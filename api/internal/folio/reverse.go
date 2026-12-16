package folio

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/ids"
)

// Reverse takes amount off a bill line and off the sale recorded for it, on a new line, so an issued bill
// keeps what it said. A negative amount charges it again. order is the meal order it belongs to, if any.
func Reverse(ctx context.Context, tx pgx.Tx, line uuid.UUID, order *uuid.UUID, amount int64, byStay bool, by uuid.UUID, now time.Time) error {
	id := ids.New()
	var poster *uuid.UUID
	if by != uuid.Nil {
		poster = &by
	}
	var org, property, reservation, folioID uuid.UUID
	if err := tx.QueryRow(ctx, `with added as (
			insert into folio_line (id, organization_id, folio_id, kind, description, quantity, unit_price, posted_by, created_at, vat_percent, reverses, meal_order_id, by_stay)
			select $2, l.organization_id, l.folio_id, 'extra', case when $3::bigint > 0 then case when $6::uuid is not null then 'Meal charge reversed: ' else 'Reversal: ' end else 'Charged again: ' end || l.description,
				1, -$3::bigint, $4, $5, l.vat_percent, l.id, $6, $7 from folio_line l where l.id = $1
			returning folio_id)
		select f.organization_id, f.property_id, f.reservation_id, f.id from folio f join added a on a.folio_id = f.id`,
		line, id, amount, poster, now, order, byStay).Scan(&org, &property, &reservation, &folioID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `insert into extra_sale (folio_line_id, organization_id, property_id, reservation_id, extra_id, package_id, source, quantity, amount, cost, commission, sold_at)
		select $2, organization_id, property_id, reservation_id, extra_id, package_id, source,
			-(quantity * $3::bigint / amount), -$3::bigint, -(cost * $3::bigint / amount), -(commission * $3::bigint / amount), $4
		from extra_sale where folio_line_id = $1 and amount <> 0`, line, id, amount, now); err != nil {
		return err
	}
	// shortcut: sync skips a checked-out folio, so tax added on top stays as it was, as for a late charge.
	return sync(ctx, tx, org, property, folioID, reservation, now)
}

// CancelFee is what the rate plan charges for the room if the stay ends as status, 0 while cancelling is free.
func CancelFee(ctx context.Context, tx pgx.Tx, reservation uuid.UUID, status string, cancelledAt *time.Time, now time.Time) (int64, error) {
	fee, _, err := cancelFee(ctx, tx, reservation, status, cancelledAt, now)
	return fee, err
}
