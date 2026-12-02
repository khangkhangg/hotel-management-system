package longstay

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/ids"
)

// Draft makes an upcoming month a draft bill with its own bank reference.
func Draft(ctx context.Context, tx pgx.Tx, periodID uuid.UUID) error {
	_, err := tx.Exec(ctx, `update billing_period set status = 'draft', reference = coalesce(reference, $2) where id = $1 and status = 'upcoming'`,
		periodID, "LS-"+rand.Text()[:6])
	return err
}

// postMeters adds the meter lines for the nights from and to that no bill has yet, and tells
// whether a reading or a price was missing. A nil periodID puts them on the folio outside any bill.
func postMeters(ctx context.Context, tx pgx.Tx, orgID, folioID, reservationID uuid.UUID, periodID any, from, to, now time.Time) (missing bool, err error) {
	lines, err := MeterCharges(ctx, tx, reservationID, from, to)
	if err != nil {
		return false, err
	}
	for _, l := range lines {
		if l.Missing != "" {
			missing = true
			continue
		}
		text := fmt.Sprintf("%s%s, %s %s, read %s", strings.ToUpper(l.Kind[:1]), l.Kind[1:], strconv.FormatFloat(l.Units, 'f', -1, 64), l.Unit, l.ReadOn)
		if _, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, billing_period_id, meter_reading_id, kind, description, unit_price, created_at)
			values ($1, $2, $3, $4, $5, 'extra', $6, $7, $8) on conflict (meter_reading_id) do nothing`,
			ids.New(), orgID, folioID, periodID, l.ReadingID, text, l.Amount, now); err != nil {
			return false, err
		}
	}
	return missing, nil
}

// PostMeterLines puts the meters of the month before a bill onto it, because meters are billed
// in arrears. A draft is worked out again. A sent bill only gains the lines it was missing.
func PostMeterLines(ctx context.Context, tx pgx.Tx, orgID, periodID uuid.UUID, now time.Time) (missing bool, err error) {
	var folioID, reservationID uuid.UUID
	var status string
	// The folio is locked first, as the folio's own sync does.
	if err := tx.QueryRow(ctx, `select f.id, p.reservation_id from billing_period p join folio f on f.id = p.folio_id where p.id = $1 for update of f`, periodID).
		Scan(&folioID, &reservationID); err != nil {
		return false, err
	}
	if err := tx.QueryRow(ctx, `select status from billing_period where id = $1`, periodID).Scan(&status); err != nil {
		return false, err
	}
	if status != "draft" && status != "open" {
		return false, nil
	}
	if status == "draft" {
		if err := postCharges(ctx, tx, periodID, now); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx, `delete from folio_line where billing_period_id = $1 and meter_reading_id is not null`, periodID); err != nil {
			return false, err
		}
	}
	var from, to time.Time
	// The month before: from the arrival day for month 1, else the last night of the month before it.
	err = tx.QueryRow(ctx, `select case when exists (select 1 from billing_period e where e.reservation_id = b.reservation_id and e.status <> 'void' and lower(e.period) < lower(b.period))
			then lower(b.period) - 1 else lower(b.period) end, upper(b.period) - 1
		from billing_period p join billing_period b on b.reservation_id = p.reservation_id and b.status <> 'void' and lower(b.period) < lower(p.period)
		where p.id = $1 order by lower(b.period) desc limit 1`, periodID).Scan(&from, &to)
	if err == nil {
		missing, err = postMeters(ctx, tx, orgID, folioID, reservationID, periodID, from, to, now)
	} else if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `update billing_period set meters_missing = $2 where id = $1`, periodID, missing)
	return missing, err
}

type job func(tx pgx.Tx) error

// jobs lists what a property's long stays are due today.
func jobs(ctx context.Context, tx pgx.Tx, orgID, propertyID uuid.UUID, now time.Time) ([]job, error) {
	today, err := hotelToday(ctx, tx, propertyID, now)
	if err != nil {
		return nil, err
	}
	rules, err := Rules(ctx, tx, propertyID)
	if err != nil {
		return nil, err
	}
	var out []job
	each := func(query string, run func(tx pgx.Tx, id uuid.UUID) error, args ...any) error {
		rows, err := tx.Query(ctx, query, append([]any{propertyID, today}, args...)...)
		if err != nil {
			return err
		}
		found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		for _, id := range found {
			out = append(out, func(tx pgx.Tx) error { return run(tx, id) })
		}
		return err
	}
	// Bills to draft, and drafts to work out again as readings arrive.
	err = each(`select p.id from billing_period p join reservation r on r.id = p.reservation_id
		where r.property_id = $1 and r.status in ('confirmed', 'checked_in', 'checked_out') and (p.status = 'draft' or p.status = 'upcoming' and p.due_on <= $2::date + $3::int)
		order by p.due_on`, func(tx pgx.Tx, id uuid.UUID) error {
		if err := Draft(ctx, tx, id); err != nil {
			return err
		}
		_, err := PostMeterLines(ctx, tx, orgID, id, now)
		return err
	}, rules.BillDaysBefore)
	if err != nil {
		return nil, err
	}
	// Ask once, from 2 days before a month's last night. A task of any status means it was asked.
	err = each(`select r.id from billing_period p join reservation r on r.id = p.reservation_id
		where r.property_id = $1 and r.status in ('confirmed', 'checked_in') and p.status <> 'void' and $2::date between upper(p.period) - 3 and upper(p.period) - 1
		and not exists (select 1 from reservation_room rr join housekeeping_task t on t.room_id = rr.room_id
			where rr.reservation_id = r.id and rr.active and t.kind = 'meter_read' and t.date >= upper(p.period) - 3)`, func(tx pgx.Tx, id uuid.UUID) error {
		if err := AskReading(ctx, tx, orgID, id, now); !errors.Is(err, ErrNoMeters) {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = each(`select p.id`+chased+` and p.late_fee_line_id is null
		and $2::date >= greatest(p.due_on, (p.issued_at at time zone (select time_zone from property where id = $1))::date)
		+ greatest((select grace_days from long_stay where reservation_id = r.id), 1)`, func(tx pgx.Tx, id uuid.UUID) error {
		return postLateFee(ctx, tx, orgID, id, now)
	})
	if err != nil {
		return nil, err
	}
	err = each(`select p.id`+chased+` and p.reminded_before is null and $2::date between p.due_on - 2 and p.due_on`, func(tx pgx.Tx, id uuid.UUID) error {
		return remind(ctx, tx, orgID, propertyID, id, "reminded_before", "Reminder: your monthly bill is due on", now)
	})
	if err != nil {
		return nil, err
	}
	err = each(`select p.id`+chased+` and p.reminded_after is null and $2::date > p.due_on`, func(tx pgx.Tx, id uuid.UUID) error {
		return remind(ctx, tx, orgID, propertyID, id, "reminded_after", "Your monthly bill is not paid yet. It was due on", now)
	})
	if err != nil {
		return nil, err
	}
	// The last month has no next bill, so its use goes on the folio when it is read.
	err = each(`select p.id from billing_period p join reservation r on r.id = p.reservation_id
		where r.property_id = $1 and r.status in ('confirmed', 'checked_in', 'checked_out') and p.status <> 'void'
		and $2::date between upper(p.period) - 3 and upper(p.period) + 14
		and not exists (select 1 from billing_period n where n.reservation_id = p.reservation_id and n.status <> 'void' and lower(n.period) > lower(p.period))`, func(tx pgx.Tx, id uuid.UUID) error {
		var folioID, reservationID uuid.UUID
		var from, to time.Time
		if err := tx.QueryRow(ctx, `select f.id, p.reservation_id, case when p.seq = 1 then lower(p.period) else lower(p.period) - 1 end, upper(p.period) - 1
			from billing_period p join folio f on f.id = p.folio_id where p.id = $1 for update of f`, id).Scan(&folioID, &reservationID, &from, &to); err != nil {
			return err
		}
		_, err := postMeters(ctx, tx, orgID, folioID, reservationID, nil, from, to, now)
		return err
	})
	return out, err
}

// Sweep drafts the bills that are due soon and asks for readings. It is safe to run again.
func Sweep(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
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
		var due []job
		if err := db.WithOrg(ctx, pool, p.Org, func(tx pgx.Tx) (err error) {
			due, err = jobs(ctx, tx, p.Org, p.Property, now)
			return err
		}); err != nil {
			failures = append(failures, fmt.Errorf("property %s: %w", p.Property, err))
		}
		// One transaction each, so one bad stay never blocks the others.
		for _, run := range due {
			if err := db.WithOrg(ctx, pool, p.Org, run); err != nil {
				failures = append(failures, fmt.Errorf("property %s: %w", p.Property, err))
			}
		}
	}
	return errors.Join(failures...)
}

// RunSweeper runs Sweep every interval until ctx ends.
func RunSweeper(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("longstay bills")
			if err := Sweep(ctx, pool, time.Now()); err != nil {
				log.Printf("longstay: %v", err)
			}
		}
	}
}
