package longstay

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Held is the deposit still free to apply or refund: a waiting refund already holds its share.
func Held(ctx context.Context, tx pgx.Tx, reservationID uuid.UUID) (held int64, err error) {
	err = tx.QueryRow(ctx, `select coalesce(sum(case when e.kind in ('hold', 'release') then e.amount else -e.amount end), 0)::bigint
		from deposit_entry e left join refund r on r.id = e.refund_id
		where e.reservation_id = $1 and (r.id is null or r.status in ('done', 'pending'))`, reservationID).Scan(&held)
	return held, err
}
