// Package housekeeping holds cleaning tasks, room status and maintenance tickets (spec 03 and 01).
// Nothing here reads a guest's name, contact details or prices: housekeeping must never see them.
package housekeeping

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/ids"
)

var (
	ErrNotFound       = errors.New("housekeeping: not found")
	ErrBad            = errors.New("housekeeping: bad input")
	ErrAlreadyClosed  = errors.New("housekeeping: already closed")
	ErrAlreadyBlocked = errors.New("housekeeping: already blocked")
)

// EnsureCheckoutTask makes sure the room has an open cleaning task for the day. Calling it again changes nothing.
func EnsureCheckoutTask(ctx context.Context, tx pgx.Tx, orgID, propertyID, roomID uuid.UUID, date, now time.Time) error {
	// The guest has left, so the day's open stay-over clean becomes the check-out clean instead of a second card.
	if _, err := tx.Exec(ctx, `update housekeeping_task set kind = 'checkout_clean' where room_id = $1 and date = $2 and kind = 'stayover' and status <> 'done'
		and not exists (select 1 from housekeeping_task c where c.room_id = $1 and c.date = $2 and c.kind = 'checkout_clean' and c.status <> 'done')`, roomID, date); err != nil {
		return err
	}
	_, err := tx.Exec(ctx,
		`insert into housekeeping_task (id, organization_id, property_id, room_id, date, created_at) values ($1, $2, $3, $4, $5, $6)
		 on conflict (room_id, date, kind) where status <> 'done' do nothing`, ids.New(), orgID, propertyID, roomID, date, now)
	return err
}

// EnsureStayoverTask puts an occupied room on the cleaning list for the day. Calling it again changes nothing.
func EnsureStayoverTask(ctx context.Context, tx pgx.Tx, orgID, propertyID, roomID uuid.UUID, date, now time.Time) error {
	_, err := tx.Exec(ctx,
		`insert into housekeeping_task (id, organization_id, property_id, room_id, date, kind, created_at) values ($1, $2, $3, $4, $5, 'stayover', $6)
		 on conflict (room_id, date, kind) where status <> 'done' do nothing`, ids.New(), orgID, propertyID, roomID, date, now)
	return err
}

// EnsureMeterReadTask puts a room on the reading list for the day. Calling it again changes nothing.
func EnsureMeterReadTask(ctx context.Context, tx pgx.Tx, orgID, propertyID, roomID uuid.UUID, date, now time.Time) error {
	_, err := tx.Exec(ctx,
		`insert into housekeeping_task (id, organization_id, property_id, room_id, date, kind, created_at) values ($1, $2, $3, $4, $5, 'meter_read', $6)
		 on conflict (room_id, date, kind) where status <> 'done' do nothing`, ids.New(), orgID, propertyID, roomID, date, now)
	return err
}
