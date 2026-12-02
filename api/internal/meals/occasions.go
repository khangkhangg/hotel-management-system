package meals

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/notify"
)

// NoticeError is an order closer to its meal than the package's notice, in hours.
type NoticeError int

func (h NoticeError) Error() string {
	return fmt.Sprintf("This needs %d hours notice. Give a reason to add it anyway.", int(h))
}

func isOccasion(category string) bool { return category == "birthday" || category == "anniversary" }

// insideNotice reports whether now is closer than the notice to hh:mm on the date, hotel time.
func insideNotice(now, date time.Time, at string, hours *int, zone *time.Location) bool {
	if hours == nil || *hours == 0 {
		return false
	}
	clock, _ := time.Parse("15:04", at)
	meal := time.Date(date.Year(), date.Month(), date.Day(), clock.Hour(), clock.Minute(), 0, 0, zone)
	return now.After(meal.Add(-time.Duration(*hours) * time.Hour))
}

// keepOccasion copies the package's setup details for an occasion. A second order of the same day adds none.
func keepOccasion(ctx context.Context, tx pgx.Tx, org, property, reservation, extra uuid.UUID, date time.Time, at string) error {
	_, err := tx.Exec(ctx, `insert into meal_occasion (organization_id, property_id, reservation_id, extra_id, date, at_time, staff_owner, setup_note)
		select $1, $2, $3, id, $5, $6::time, staff_owner, setup_note from extra where id = $4 on conflict do nothing`,
		org, property, reservation, extra, date, at)
	return err
}

// occasion is what the desk reads about 1 occasion. It carries no money.
type occasion struct {
	ReservationID uuid.UUID `json:"reservationId"`
	PackageID     uuid.UUID `json:"packageId"`
	Date          string    `json:"date"`
	Name          string    `json:"name"`
	Time          string    `json:"time"`
	Room          string    `json:"room"`
	Guest         string    `json:"guest"`
	SetupNote     string    `json:"setupNote"`
	Owner         string    `json:"owner"`
	Done          bool      `json:"done"`

	propertyID uuid.UUID
	staffOwner *uuid.UUID
}

// occasions are the property's occasions of its own today, or of every property's today when property is nil.
// An occasion of a cancelled or moved stay, or whose orders were cancelled or still wait, is left out.
func occasions(ctx context.Context, tx pgx.Tx, property *uuid.UUID, now time.Time, unreminded bool) ([]occasion, error) {
	rows, err := tx.Query(ctx, `select c.reservation_id, c.extra_id, c.date::text, e.name, to_char(c.at_time, 'HH24:MI'),
		coalesce((select min(x.number) from reservation_room rr join room x on x.id = rr.room_id where rr.reservation_id = r.id and rr.active), ''),
		g.name, c.setup_note, coalesce(u.name, ''), c.done_at is not null, c.property_id, c.staff_owner
		from meal_occasion c join property p on p.id = c.property_id join extra e on e.id = c.extra_id
		join reservation r on r.id = c.reservation_id join guest g on g.id = r.guest_id left join app_user u on u.id = c.staff_owner
		where ($1::uuid is null or c.property_id = $1) and c.date = ($2::timestamptz at time zone p.time_zone)::date
			and r.status not in ('cancelled', 'no_show')
			and exists (select 1 from reservation_room rr where rr.reservation_id = r.id and rr.active and c.date between lower(rr.stay) and upper(rr.stay))
			and exists (select 1 from meal_order o where o.reservation_id = c.reservation_id and o.extra_id = c.extra_id and o.date = c.date and o.status in ('ordered', 'served'))
			and (not $3 or (c.reminded_at is null and c.done_at is null))
		order by c.at_time, 6, e.name`, property, now, unreminded)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (o occasion, err error) {
		err = row.Scan(&o.ReservationID, &o.PackageID, &o.Date, &o.Name, &o.Time, &o.Room, &o.Guest, &o.SetupNote, &o.Owner, &o.Done, &o.propertyID, &o.staffOwner)
		return o, err
	})
}

func reminderKey(reservation, extra uuid.UUID, date string) string {
	return "occasion:" + reservation.String() + ":" + extra.String() + ":" + date
}

var deskRoles = []string{string(access.Owner), string(access.Manager), string(access.FrontDesk)}

// worksTheDesk reports whether the person may own an occasion here: the reminder and Done are on the desk's Today.
func worksTheDesk(ctx context.Context, tx pgx.Tx, property, user uuid.UUID) (ok bool, err error) {
	err = tx.QueryRow(ctx, `select exists (select 1 from membership where user_id = $1 and status = 'active' and role = any($2)
		and (property_id is null or property_id = $3))`, user, deskRoles, property).Scan(&ok)
	return ok, err
}

// Sweep sends each of today's occasion reminders once. The mark is stored with the notification, so a restart
// sends nothing again.
func Sweep(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	var orgs []uuid.UUID
	if err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select distinct organization_id from all_properties()`)
		if err != nil {
			return err
		}
		orgs, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	}); err != nil {
		return err
	}
	var failures []error
	for _, org := range orgs {
		failures = append(failures, db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error { return remind(ctx, tx, org, now) }),
			db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error { return answerLate(ctx, tx, org, now) }))
	}
	return errors.Join(failures...)
}

func remind(ctx context.Context, tx pgx.Tx, org uuid.UUID, now time.Time) error {
	due, err := occasions(ctx, tx, nil, now, true)
	if err != nil {
		return err
	}
	for _, o := range due {
		// 2 sweepers at once: only the one that takes the mark sends
		tag, err := tx.Exec(ctx, `update meal_occasion set reminded_at = $4 where reservation_id = $1 and extra_id = $2 and date = $3 and reminded_at is null`,
			o.ReservationID, o.PackageID, o.Date, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		title := "Set up: " + o.Name
		if o.Room != "" {
			title += ", room " + o.Room
		}
		in := notify.Input{OrgID: org, PropertyID: o.propertyID, ToRole: access.FrontDesk, Level: notify.ActionNeeded,
			Key: reminderKey(o.ReservationID, o.PackageID, o.Date), Title: title + " at " + o.Time, Body: o.SetupNote, ActionURL: "/today", Now: now}
		if o.staffOwner != nil {
			ok, err := worksTheDesk(ctx, tx, o.propertyID, *o.staffOwner)
			if err != nil {
				return err
			}
			if ok {
				in.ToUser = o.staffOwner
			}
		}
		if err := notify.Send(ctx, tx, in); err != nil {
			return err
		}
	}
	return nil
}

// RunSweeper sends the occasion reminders every interval until ctx ends.
func RunSweeper(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("meals")
			if err := Sweep(ctx, pool, time.Now()); err != nil {
				log.Printf("meal reminders and approvals: %v", err)
			}
		}
	}
}

func (h *handler) mountOccasions(mux *http.ServeMux) {
	route := func(path, method string, p access.Permission, f http.HandlerFunc) {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{method: httpx.Wrap(access.Require(h.Deps, p)(f))}))
	}
	route("/api/meals/today", http.MethodGet, access.OrdersView, h.today)
	route("/api/meals/occasions/done", http.MethodPost, access.OrdersEdit, h.occasionDone)
	route("/api/meals/setups", http.MethodGet, access.HousekeepingView, h.setups)
}

type slotPortions struct {
	Slot     string `json:"slot"`
	Portions int    `json:"portions"`
}

// today is the Meals line of the desk's Today and the occasions under it.
func (h *handler) today(w http.ResponseWriter, r *http.Request) {
	var res struct {
		Portions  []slotPortions `json:"portions"`
		Occasions []occasion     `json:"occasions"`
	}
	res.Portions = []slotPortions{}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		ctx := r.Context()
		var today time.Time // not booking.HotelToday, because booking imports this package
		if err := tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date from property where id = $1`, a.PropertyID, h.Clock()).Scan(&today); err != nil {
			return err
		}
		counts, err := Counts(ctx, tx, a.PropertyID, today, today)
		if err != nil {
			return err
		}
		for _, c := range counts { // sorted by meal time
			i := slices.IndexFunc(res.Portions, func(p slotPortions) bool { return p.Slot == c.Slot })
			if i < 0 {
				i, res.Portions = len(res.Portions), append(res.Portions, slotPortions{Slot: c.Slot})
			}
			res.Portions[i].Portions += c.Included + c.Ordered
		}
		res.Occasions, err = occasions(ctx, tx, &a.PropertyID, h.Clock(), false)
		return err
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

// setupLine is all housekeeping gets of an occasion.
type setupLine struct {
	Room string `json:"room"`
	Time string `json:"time"`
	Note string `json:"note"`
}

func (h *handler) setups(w http.ResponseWriter, r *http.Request) {
	out := []setupLine{}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		all, err := occasions(r.Context(), tx, &a.PropertyID, h.Clock(), false)
		for _, o := range all {
			if o.Room != "" && !o.Done {
				out = append(out, setupLine{o.Room, o.Time, o.SetupNote})
			}
		}
		return err
	}, func() { httpx.JSON(w, http.StatusOK, out) })
}

func (h *handler) occasionDone(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ReservationID uuid.UUID `json:"reservationId"`
		PackageID     uuid.UUID `json:"packageId"`
		Date          string    `json:"date"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		if _, err := time.Parse("2006-01-02", in.Date); err != nil {
			return pgx.ErrNoRows
		}
		var done bool
		var name string
		if err := tx.QueryRow(ctx, `select c.done_at is not null, e.name from meal_occasion c join extra e on e.id = c.extra_id
			where c.property_id = $1 and c.reservation_id = $2 and c.extra_id = $3 and c.date = $4 for update of c`,
			a.PropertyID, in.ReservationID, in.PackageID, in.Date).Scan(&done, &name); err != nil {
			return err
		}
		if done {
			return nil
		}
		if _, err := tx.Exec(ctx, `update meal_occasion set done_at = $4, done_by = $5 where reservation_id = $1 and extra_id = $2 and date = $3`,
			in.ReservationID, in.PackageID, in.Date, h.Clock(), a.UserID); err != nil {
			return err
		}
		if err := notify.Resolve(ctx, tx, a.OrgID, reminderKey(in.ReservationID, in.PackageID, in.Date), a.UserID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "meal_occasion.done", TargetType: "reservation", TargetID: in.ReservationID, TargetLabel: name})
	}, func() { w.WriteHeader(http.StatusNoContent) })
}
