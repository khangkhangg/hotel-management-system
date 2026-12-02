package longstay

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/housekeeping"
)

// stayoverDue puts today's clean on the list of every long stay in the house that is due one. Running it again changes nothing.
func stayoverDue(ctx context.Context, tx pgx.Tx, orgID, propertyID uuid.UUID, now time.Time) error {
	today, err := hotelToday(ctx, tx, propertyID, now)
	if err != nil {
		return err
	}
	// Done tasks count too, and a missed day is caught up on the next run. The departure day has its check-out clean.
	rows, err := tx.Query(ctx, `select rr.room_id from long_stay l
		join reservation r on r.id = l.reservation_id
		join reservation_room rr on rr.reservation_id = r.id and rr.active and rr.room_id is not null
		where r.property_id = $1 and r.status = 'checked_in' and l.clean_every_days > 0
		  and upper(rr.stay) > $2::date and lower(rr.stay) <= $2::date - l.clean_every_days
		  and not exists (select 1 from housekeeping_task t where t.room_id = rr.room_id and t.kind = 'stayover' and t.date > $2::date - l.clean_every_days)`,
		propertyID, today)
	if err != nil {
		return err
	}
	rooms, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, room := range rooms {
		if err := housekeeping.EnsureStayoverTask(ctx, tx, orgID, propertyID, room, today, now); err != nil {
			return err
		}
	}
	return nil
}

// RunStayovers does it for every property and returns the failures joined, so one property never blocks the others.
func RunStayovers(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	type pair struct{ Org, Property uuid.UUID }
	var pairs []pair
	if err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select organization_id, property_id from all_properties()`)
		if err != nil {
			return err
		}
		pairs, err = pgx.CollectRows(rows, pgx.RowToStructByPos[pair])
		return err
	}); err != nil {
		return err
	}
	var failures []error
	for _, p := range pairs {
		if err := db.WithOrg(ctx, pool, p.Org, func(tx pgx.Tx) error { return stayoverDue(ctx, tx, p.Org, p.Property, now) }); err != nil {
			failures = append(failures, fmt.Errorf("property %s: %w", p.Property, err))
		}
	}
	return errors.Join(failures...)
}

// RunStayoverSweeper runs the job every interval until ctx ends.
func RunStayoverSweeper(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("long stay stayovers")
			if err := RunStayovers(ctx, pool, time.Now()); err != nil {
				log.Printf("stayover cleans: %v", err)
			}
		}
	}
}
