package housekeeping

import (
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// InspectionItems are the fixed points of the inspection checklist. The screen words them.
var InspectionItems = []string{"bed", "bathroom", "floor", "supplies", "equipment"}

func (h *handler) mountHolds(mux *http.ServeMux) {
	d := h.Deps
	mux.HandleFunc("/api/housekeeping/holds", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: httpx.Wrap(access.Require(d, access.HousekeepingView)(http.HandlerFunc(h.listHolds)))}))
	mux.HandleFunc("/api/housekeeping/holds/{id}", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPut: httpx.Wrap(access.Require(d, access.HousekeepingUpdate)(http.HandlerFunc(h.setHold)))}))
	mux.HandleFunc("/api/rooms/{id}/inspection", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPost: httpx.Wrap(access.Require(d, access.HousekeepingUpdate)(http.HandlerFunc(h.inspect)))}))
	mux.HandleFunc("/api/rooms/{id}/inspections", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: httpx.Wrap(access.Require(d, access.HousekeepingView)(http.HandlerFunc(h.listInspections)))}))
	mux.HandleFunc("/api/rooms/{id}/inspection-photo", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  httpx.Wrap(access.Require(d, access.HousekeepingView)(http.HandlerFunc(h.getInspectionPhoto))),
		http.MethodPost: httpx.Wrap(access.Require(d, access.HousekeepingUpdate)(http.HandlerFunc(h.putInspectionPhoto)))}))
}

type holdOut struct {
	RoomID     uuid.UUID `json:"roomId"`
	RoomNumber string    `json:"roomNumber"`
	Hold       string    `json:"hold"`
	Reason     string    `json:"reason"`
	SetBy      string    `json:"setBy"`
}

// listHolds returns the rooms on do not disturb or refused service on one day.
func (h *handler) listHolds(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	date, err := time.Parse(day, r.URL.Query().Get("date"))
	if err != nil {
		bad(w, "Give the date like 2026-12-31.")
		return
	}
	out := []holdOut{}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(),
			`select rm.id, rm.number, k.hold, k.reason, coalesce(u.name, '') from room_hold k join room rm on rm.id = k.room_id left join app_user u on u.id = k.set_by
			 where k.property_id = $1 and k.date = $2 order by rm.floor, rm.number`, a.PropertyID, date)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x holdOut
			if err := rows.Scan(&x.RoomID, &x.RoomNumber, &x.Hold, &x.Reason, &x.SetBy); err != nil {
				return err
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// setHold sets, changes or (with an empty hold) removes a room's hold for one day.
func (h *handler) setHold(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Date     string  `json:"date"`
		Hold     string  `json:"hold"`
		Reason   string  `json:"reason"`
		Expected *string `json:"expected"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	date, err := time.Parse(day, in.Date)
	in.Reason = strings.TrimSpace(in.Reason)
	if err != nil || (in.Hold != "" && in.Hold != "dnd" && in.Hold != "refused") || utf8.RuneCountInString(in.Reason) > 200 {
		bad(w, "Give the date like 2026-12-31, a hold of dnd or refused, and a reason of up to 200 characters.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var number, before string
		if err := tx.QueryRow(r.Context(), `select number, coalesce((select hold from room_hold where room_id = room.id and date = $3), '') from room where id = $1 and property_id = $2`,
			id, a.PropertyID, date).Scan(&number, &before); err != nil {
			return ErrNotFound
		}
		if in.Expected != nil && *in.Expected != before {
			return newChanged(r.Context(), tx, a.OrgID, "room", id, "room.hold", "changed", before, "")
		}
		if in.Hold == "" {
			_, err = tx.Exec(r.Context(), `delete from room_hold where room_id = $1 and date = $2`, id, date)
		} else {
			_, err = tx.Exec(r.Context(), `insert into room_hold (organization_id, property_id, room_id, date, hold, reason, set_by, created_at) values ($1, $2, $3, $4, $5, $6, $7, $8)
				on conflict (room_id, date) do update set hold = excluded.hold, reason = excluded.reason, set_by = excluded.set_by, created_at = excluded.created_at`,
				a.OrgID, a.PropertyID, id, date, in.Hold, in.Reason, a.UserID, h.Clock())
		}
		if err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "room.hold_changed", TargetType: "room", TargetID: id, TargetLabel: number,
			Before: map[string]string{"hold": before}, After: map[string]string{"hold": in.Hold, "date": in.Date}, Reason: in.Reason})
	})
	if fail(w, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// inspect records the checklist of a room that waits for inspection. A room with nothing failed is clean;
// otherwise it goes back to dirty, with a cleaning task for the day so it shows on the housekeeper's list.
func (h *handler) inspect(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Failed []string `json:"failed"`
		Fixed  []string `json:"fixed"` // problems the inspector fixed on the spot; they are kept but do not send the room back
		Note   string   `json:"note"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	for _, f := range in.Fixed {
		if !slices.Contains(in.Failed, f) {
			bad(w, "Only a problem you marked can be fixed on the spot.")
			return
		}
	}
	for _, f := range in.Failed {
		if !slices.Contains(InspectionItems, f) {
			bad(w, "Choose items from the checklist.")
			return
		}
	}
	if utf8.RuneCountInString(in.Note) > 500 {
		bad(w, "The note is too long.")
		return
	}
	if in.Fixed == nil {
		in.Fixed = []string{}
	}
	if in.Failed == nil {
		in.Failed = []string{}
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var status, number string
		if err := tx.QueryRow(r.Context(), `select status, number from room where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&status, &number); err != nil {
			return ErrNotFound
		}
		if status != "inspect" {
			return ErrBad
		}
		now := h.Clock()
		passed := len(in.Failed) == len(in.Fixed)
		to := "clean"
		if !passed {
			to = "dirty"
		}
		if _, err := tx.Exec(r.Context(), `update room set status = $2 where id = $1`, id, to); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into room_inspection (id, organization_id, property_id, room_id, inspector, passed, failed, fixed, note, created_at) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			ids.New(), a.OrgID, a.PropertyID, id, a.UserID, passed, in.Failed, in.Fixed, in.Note, now); err != nil {
			return err
		}
		if !passed {
			var today time.Time
			if err := tx.QueryRow(r.Context(), `select ($2::timestamptz at time zone time_zone)::date from property where id = $1`, a.PropertyID, now).Scan(&today); err != nil {
				return err
			}
			if err := EnsureCheckoutTask(r.Context(), tx, a.OrgID, a.PropertyID, id, today, now); err != nil {
				return err
			}
			// Sending a room back costs the cleaner 15 minutes more (Inspection-sendback).
			if _, err := tx.Exec(r.Context(), `update housekeeping_task set extra_minutes = 15 where room_id = $1 and date = $2 and kind = 'checkout_clean' and status <> 'done'`, id, today); err != nil {
				return err
			}
		} else if _, err := tx.Exec(r.Context(), `update housekeeping_task set status = 'done', done_at = $3 where room_id = $1 and kind = 'checkout_clean' and status <> 'done'
			and date = ($3::timestamptz at time zone (select time_zone from property where id = $2))::date`, id, a.PropertyID, now); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "room.inspected", TargetType: "room", TargetID: id, TargetLabel: number,
			Before: map[string]string{"status": status}, After: map[string]any{"status": to, "failed": in.Failed}, Reason: in.Note})
	})
	if fail(w, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// listInspections reads every inspection of a room on the hotel's date today, newest first.
// A "second" one is any inspection that follows an earlier one the same day (after a send-back).
func (h *handler) listInspections(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	type row struct {
		ID        uuid.UUID `json:"id"`
		Inspector string    `json:"inspector"`
		At        time.Time `json:"at"`
		Passed    bool      `json:"passed"`
		Failed    []string  `json:"failed"`
		Fixed     []string  `json:"fixed"`
		Note      string    `json:"note"`
		HasPhoto  bool      `json:"hasPhoto"`
		Second    bool      `json:"second"`
	}
	out := []row{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select i.id, coalesce(u.name, ''), i.created_at, i.passed, i.failed, i.fixed, i.note,
				exists (select 1 from inspection_photo p where p.inspection_id = i.id),
				exists (select 1 from room_inspection o where o.room_id = i.room_id and o.created_at < i.created_at and (o.created_at at time zone pr.time_zone)::date = (i.created_at at time zone pr.time_zone)::date)
			from room_inspection i join property pr on pr.id = i.property_id left join app_user u on u.id = i.inspector
			where i.room_id = $1 and i.property_id = $2 and (i.created_at at time zone pr.time_zone)::date = ($3::timestamptz at time zone pr.time_zone)::date
			order by i.created_at desc`, id, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x row
			if err := rows.Scan(&x.ID, &x.Inspector, &x.At, &x.Passed, &x.Failed, &x.Fixed, &x.Note, &x.HasPhoto, &x.Second); err != nil {
				return err
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
