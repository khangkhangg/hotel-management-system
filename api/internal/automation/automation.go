// Package automation runs the switchable automatic actions of a hotel: a no-show after the cut-off
// time, a room-ready message, and a review request after check-out. Each one is off until a manager
// switches it on. Every action is written into the stay's history as done by "Automatic" and can be
// undone like a person's action (booking.Restore). One run row per booking and kind stops an action
// from happening twice, also after an undo.
package automation

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/messaging"
)

const (
	NoShow        = "no_show"
	RoomReady     = "room_ready"
	ReviewRequest = "review_request"
)

// Kinds lists the automatic actions in the order the settings screen shows them.
var Kinds = []string{NoShow, RoomReady, ReviewRequest}

const DefaultCutoff = "18:00"

const (
	roomReadyText     = "Your room is ready. You can come to the front desk any time to get your key."
	reviewRequestText = "Thank you for staying with us. We would be glad to hear how it went: you can leave a short review from your booking page."
)

// Run does the work of every switched-on action for every property. It returns the failures joined,
// after trying all of them, so one bad booking never blocks the others.
func Run(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	type pair struct{ org, property uuid.UUID }
	var pairs []pair
	if err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select organization_id, property_id from all_properties()`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p pair
			if err := rows.Scan(&p.org, &p.property); err != nil {
				return err
			}
			pairs = append(pairs, p)
		}
		return rows.Err()
	}); err != nil {
		return err
	}
	var failures []error
	for _, p := range pairs {
		var jobs []job
		if err := db.WithOrg(ctx, pool, p.org, func(tx pgx.Tx) (err error) { jobs, err = candidates(ctx, tx, p.org, p.property, now); return }); err != nil {
			failures = append(failures, fmt.Errorf("property %s: %w", p.property, err))
			continue
		}
		// One transaction per booking: a long one would hold inventory locks while guests are booking.
		for _, j := range jobs {
			actx := booking.AsAutomation(ctx)
			if err := db.WithOrg(actx, pool, p.org, func(tx pgx.Tx) error { return act(actx, tx, p.org, p.property, j.kind, j.id, now) }); err != nil {
				failures = append(failures, fmt.Errorf("%s %s: %w", j.kind, j.id, err))
			}
		}
	}
	return errors.Join(failures...)
}

type job struct {
	kind string
	id   uuid.UUID
}

// candidates finds the bookings each switched-on action is due for.
func candidates(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, now time.Time) ([]job, error) {
	settings, err := load(ctx, tx, property)
	if err != nil {
		return nil, err
	}
	today, _, err := booking.HotelToday(ctx, tx, org, property, now)
	if err != nil {
		return nil, err
	}
	var zone string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, property).Scan(&zone); err != nil {
		return nil, err
	}
	loc, lerr := time.LoadLocation(zone)
	if lerr != nil {
		loc = time.UTC
	}
	local := now.In(loc).Format("15:04")
	var jobs []job
	for _, s := range settings {
		if !s.Enabled {
			continue
		}
		var q string
		args := []any{property, today}
		switch s.Kind {
		case NoShow:
			// Arrival days before today are past any cut-off; today counts once the cut-off time has come.
			q = `select r.id from reservation r where r.property_id = $1 and r.status = 'confirmed'
			       and (select min(lower(stay)) from reservation_room where reservation_id = r.id and active) <= case when $3::text >= $4::text then $2::date else $2::date - 1 end`
			args = append(args, local, s.Cutoff)
		case RoomReady:
			q = `select r.id from reservation r where r.property_id = $1 and r.status = 'confirmed'
			       and exists (select 1 from reservation_room x where x.reservation_id = r.id and x.active and x.room_id is not null and lower(x.stay) = $2::date)
			       and not exists (select 1 from reservation_room x join room rm on rm.id = x.room_id where x.reservation_id = r.id and x.active and rm.status <> 'clean')`
		case ReviewRequest:
			q = `select r.id from reservation r where r.property_id = $1 and r.status = 'checked_out'
			       and (select max(upper(stay)) from reservation_room where reservation_id = r.id and active) >= $2::date - 2`
		}
		rows, err := tx.Query(ctx, q+` and not exists (select 1 from automation_run a where a.kind = '`+s.Kind+`' and a.reservation_id = r.id)`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			jobs = append(jobs, job{s.Kind, id})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return jobs, nil
}

func act(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, kind string, id uuid.UUID, now time.Time) error {
	if _, err := tx.Exec(ctx, `insert into automation_run (id, organization_id, property_id, kind, reservation_id, ran_at) values ($1, $2, $3, $4, $5, $6)`,
		ids.New(), org, property, kind, id, now); err != nil {
		return err
	}
	if kind == NoShow {
		return booking.NoShow(ctx, tx, org, property, id, now)
	}
	action, text := booking.ActionRoomReady, roomReadyText
	if kind == ReviewRequest {
		action, text = booking.ActionReviewRequest, reviewRequestText
	}
	var code, guest, hotel, arrive string
	if err := tx.QueryRow(ctx, `select r.code, g.name, p.name, coalesce((select to_char(min(lower(x.stay)), 'YYYY-MM-DD') from reservation_room x where x.reservation_id = r.id and x.active), '')
		from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id where r.id = $1`, id).Scan(&code, &guest, &hotel, &arrive); err != nil {
		return err
	}
	text = messaging.Fill(messaging.Text(ctx, tx, property, kind, text), map[string]string{"guest name": guest, "booking code": code, "hotel": hotel, "arrival date": arrive})
	msg := ids.New()
	if _, err := tx.Exec(ctx, `insert into guest_message (id, organization_id, property_id, reservation_id, sender, body, created_at) values ($1, $2, $3, $4, 'staff', $5, $6)`,
		msg, org, property, id, text, now); err != nil {
		return err
	}
	if err := messaging.Log(ctx, tx, org, property, id, guest, kind, "chat", "sent", now); err != nil {
		return err
	}
	return audit.RecordSystem(ctx, tx, org, booking.AutomationJob, audit.Entry{Action: action, TargetType: "reservation", TargetID: id, TargetLabel: code,
		After: map[string]string{"messageId": msg.String()}})
}

// RunSweeper runs the automatic actions every interval until ctx ends.
func RunSweeper(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("automation")
			if err := Run(ctx, pool, time.Now()); err != nil {
				log.Printf("automation: %v", err)
			}
		}
	}
}

type Setting struct {
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
	Cutoff  string `json:"cutoff"`
}

// load returns one setting for each kind, with the defaults for the ones never saved.
func load(ctx context.Context, tx pgx.Tx, property uuid.UUID) ([]Setting, error) {
	out := make([]Setting, len(Kinds))
	for i, k := range Kinds {
		out[i] = Setting{Kind: k, Cutoff: DefaultCutoff}
		err := tx.QueryRow(ctx, `select enabled, cutoff from automation_setting where property_id = $1 and kind = $2`, property, k).Scan(&out[i].Enabled, &out[i].Cutoff)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	return out, nil
}
