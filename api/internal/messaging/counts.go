package messaging

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// counts adds the one number the Messages screen shows beside a message that leads somewhere: how many invited guests
// filled in the registration, how many asked guests left a review, how many guests wait for a room now.
func counts(ctx context.Context, tx pgx.Tx, property uuid.UUID, kind string, since time.Time, x *rule) error {
	switch kind {
	case "checkin_invite":
		return tx.QueryRow(ctx, `select count(distinct l.reservation_id) from message_log l
			where l.property_id = $1 and l.kind = $2 and l.status = 'sent' and l.sent_at >= $3
			and exists (select 1 from stay_registration s where s.reservation_id = l.reservation_id)`, property, kind, since).Scan(&x.FilledIn)
	case "review_request":
		return tx.QueryRow(ctx, `select count(distinct l.reservation_id) from message_log l
			where l.property_id = $1 and l.kind = $2 and l.status = 'sent' and l.sent_at >= $3
			and exists (select 1 from review v where v.reservation_id = l.reservation_id)`, property, kind, since).Scan(&x.Reviews)
	case "waiting_list":
		return tx.QueryRow(ctx, `select count(*) from waitlist where property_id = $1 and notified_at is null`, property).Scan(&x.Waiting)
	}
	return nil
}
