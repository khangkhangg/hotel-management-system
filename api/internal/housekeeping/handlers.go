package housekeeping

import (
	"context"
	"errors"
	"net/http"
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

type handler struct{ httpx.Deps }

func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	view, update, stop := access.HousekeepingView, access.HousekeepingUpdate, access.StopSelling
	route := func(m map[string]http.HandlerFunc, p map[string]access.Permission) http.HandlerFunc {
		out := map[string]http.HandlerFunc{}
		for method, f := range m {
			out[method] = httpx.Wrap(access.Require(d, p[method])(f))
		}
		return httpx.Methods(out)
	}
	mux.HandleFunc("/api/housekeeping/tasks", route(map[string]http.HandlerFunc{http.MethodGet: h.listTasks}, map[string]access.Permission{http.MethodGet: view}))
	mux.HandleFunc("/api/housekeeping/tasks/{id}", route(map[string]http.HandlerFunc{http.MethodPatch: h.patchTask}, map[string]access.Permission{http.MethodPatch: update}))
	mux.HandleFunc("/api/rooms/{id}/status", route(map[string]http.HandlerFunc{http.MethodPatch: h.setRoomStatus}, map[string]access.Permission{http.MethodPatch: update}))
	mux.HandleFunc("/api/maintenance-tickets/{id}/photo", route(map[string]http.HandlerFunc{http.MethodGet: h.getPhoto, http.MethodPost: h.putPhoto},
		map[string]access.Permission{http.MethodGet: view, http.MethodPost: access.IssuesReport}))
	h.mountHolds(mux)
	mux.HandleFunc("/api/maintenance-tickets", route(
		map[string]http.HandlerFunc{http.MethodGet: h.listTickets, http.MethodPost: h.createTicket},
		map[string]access.Permission{http.MethodGet: view, http.MethodPost: access.IssuesReport}))
	mux.HandleFunc("/api/maintenance-tickets/{id}/stop-tonight", route(map[string]http.HandlerFunc{http.MethodPost: h.stopTonight}, map[string]access.Permission{http.MethodPost: stop}))
	mux.HandleFunc("/api/maintenance-tickets/{id}", route(map[string]http.HandlerFunc{http.MethodPatch: h.patchTicket}, map[string]access.Permission{http.MethodPatch: update}))
}

func bad(w http.ResponseWriter, msg string) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", msg)
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		bad(w, "Choose a property first.")
		return a, false
	}
	return a, true
}

// changed is a save that lost to somebody else: it carries who got there first and what the row is now.
type changed struct {
	code, who, current, resolution string
	at                             time.Time
}

func (*changed) Error() string { return "housekeeping: changed by someone else" }

func newChanged(ctx context.Context, tx pgx.Tx, org uuid.UUID, targetType string, id uuid.UUID, prefix, code, current, resolution string) *changed {
	who, at := audit.LastChange(ctx, tx, org, targetType, id, prefix)
	return &changed{code: code, who: who, at: at, current: current, resolution: resolution}
}

func fail(w http.ResponseWriter, err error) bool {
	var c *changed
	switch {
	case err == nil:
		return false
	case errors.As(err, &c):
		httpx.Conflict(w, c.code, "Someone saved this before you did.", map[string]any{"changedBy": c.who, "at": c.at, "current": c.current, "resolution": c.resolution})
	case errors.Is(err, ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.Is(err, ErrBad):
		bad(w, "Check the status, the dates and the text.")
	case errors.Is(err, ErrAlreadyBlocked):
		httpx.Error(w, http.StatusConflict, "already_blocked", "This room is already out of sale for this problem.")
		return true
	case errors.Is(err, ErrAlreadyClosed):
		httpx.Error(w, http.StatusConflict, "already_closed", "That ticket is already closed.")
	default:
		httpx.InternalError(w, err)
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	}
	return id, err == nil
}

const day = "2006-01-02"

func (h *handler) listTasks(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	date, err := time.Parse(day, r.URL.Query().Get("date"))
	if err != nil {
		bad(w, "Give the date like 2026-12-31.")
		return
	}
	type sentBack struct {
		Items []string `json:"items"`
		Note  string   `json:"note"`
	}
	type row struct {
		ID             uuid.UUID  `json:"id"`
		RoomID         uuid.UUID  `json:"roomId"`
		RoomNumber     string     `json:"roomNumber"`
		Floor          int        `json:"floor"`
		RoomType       string     `json:"roomType"`
		Kind           string     `json:"kind"`
		Status         string     `json:"status"`
		RoomStatus     string     `json:"roomStatus"`
		AssignedTo     *uuid.UUID `json:"assignedTo"`
		ArrivalToday   bool       `json:"arrivalToday"`
		DepartureToday bool       `json:"departureToday"`
		Occupied       bool       `json:"occupied"` // the guest who leaves today is still in the room
		LeavesBy       string     `json:"leavesBy"` // the hotel's check-out time
		StartedAt      *time.Time `json:"startedAt"`
		UsualMinutes   int        `json:"usualMinutes"` // median of finished cleanings of this room type, 0 when none was timed
		SentBack       *sentBack  `json:"sentBack"`
		ExtraMinutes   int        `json:"extraMinutes"`
		Requests       string     `json:"requests"`                // what the arriving guest asked for, never who
		CareNote       string     `json:"careNote"`                // what the desk passed on from the guest's care needs
		OpenIssue      bool       `json:"openIssue"`               // an issue about the room is still open
		OpenIssueText  string     `json:"openIssueText,omitempty"` // the newest of them, shown in the warning
	}
	out := []row{}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		// Only the room, its cleaning and whether someone arrives or leaves today. Never who.
		rows, err := tx.Query(r.Context(),
			`select t.id, rm.id, rm.number, rm.floor, rt.name, t.kind, t.status, rm.status, t.assigned_to,
			        exists (select 1 from reservation_room x join reservation rv on rv.id = x.reservation_id where x.room_id = rm.id and x.active and rv.status in ('confirmed', 'pending') and lower(x.stay) = $2),
			        exists (select 1 from reservation_room x where x.room_id = rm.id and x.active and upper(x.stay) = $2),
			        exists (select 1 from reservation_room x join reservation rv on rv.id = x.reservation_id where x.room_id = rm.id and x.active and rv.status = 'checked_in' and upper(x.stay) = $2),
			        t.started_at,
			        (select coalesce(round(percentile_cont(0.5) within group (order by extract(epoch from d.done_at - d.started_at) / 60)), 0)::int
			           from housekeeping_task d join room dr on dr.id = d.room_id
			          where d.property_id = t.property_id and dr.room_type_id = rm.room_type_id and d.status = 'done' and d.started_at is not null and d.done_at is not null),
			        si.failed, coalesce(si.note, ''), t.extra_minutes, to_char(pr.checkout_cutoff, 'HH24:MI'),
				coalesce((select left(sr.requests, 140) from stay_registration sr join reservation_room q on q.reservation_id = sr.reservation_id where q.room_id = rm.id and q.active and lower(q.stay) = $2 and sr.requests <> '' order by sr.created_at limit 1), ''), t.note,
			 exists (select 1 from maintenance_ticket mt2 where mt2.room_id = rm.id and mt2.status <> 'done'),
			    coalesce((select mt3.description from maintenance_ticket mt3 where mt3.room_id = rm.id and mt3.status <> 'done' order by mt3.created_at desc limit 1), '') from housekeeping_task t join room rm on rm.id = t.room_id join room_type rt on rt.id = rm.room_type_id join property pr on pr.id = t.property_id
			 left join lateral (select failed, note from (select passed, failed, note from room_inspection i where i.room_id = rm.id and (i.created_at at time zone pr.time_zone)::date = t.date order by i.created_at desc limit 1) z where not z.passed and t.status <> 'done') si on true
			 where t.property_id = $1 and t.date = $2 and t.kind <> 'meter_read' and not exists (select 1 from maintenance_ticket mt where mt.room_id = rm.id and mt.status <> 'done' and mt.blocks_from <= $2 and mt.blocks_to > $2) order by t.status = 'done', rm.floor, rm.number`, a.PropertyID, date)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x row
			var failed []string
			var note string
			if err := rows.Scan(&x.ID, &x.RoomID, &x.RoomNumber, &x.Floor, &x.RoomType, &x.Kind, &x.Status, &x.RoomStatus, &x.AssignedTo, &x.ArrivalToday, &x.DepartureToday, &x.Occupied, &x.StartedAt, &x.UsualMinutes, &failed, &note, &x.ExtraMinutes, &x.LeavesBy, &x.Requests, &x.CareNote, &x.OpenIssue, &x.OpenIssueText); err != nil {
				return err
			}
			if failed != nil {
				x.SentBack = &sentBack{Items: failed, Note: note}
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) patchTask(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Status     *string `json:"status"`
		AssignedTo *string `json:"assignedTo"`
		Expected   *string `json:"expected"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Status != nil && *in.Status != "todo" && *in.Status != "in_progress" && *in.Status != "done" {
		bad(w, "Status is todo, in_progress or done.")
		return
	}
	var assignee *uuid.UUID
	if in.AssignedTo != nil {
		v, err := uuid.Parse(*in.AssignedTo)
		if err != nil {
			bad(w, "Choose a person.")
			return
		}
		assignee = &v
	}
	ctx := r.Context()
	err := db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var roomID uuid.UUID
		var before string
		if err := tx.QueryRow(ctx, `select room_id, status from housekeeping_task where id = $1 and property_id = $2 and kind <> 'meter_read' for update`, id, a.PropertyID).Scan(&roomID, &before); err != nil {
			return ErrNotFound
		}
		if in.Expected != nil && *in.Expected != before {
			return newChanged(ctx, tx, a.OrgID, "room", roomID, "housekeeping.task", "changed", before, "")
		}
		if in.Status != nil {
			var done *time.Time
			if *in.Status == "done" {
				now := h.Clock()
				done = &now
			}
			if _, err := tx.Exec(ctx, `update housekeeping_task set status = $2, done_at = $3, started_at = case when $2 = 'in_progress' and started_at is null then $4 else started_at end where id = $1`, id, *in.Status, done, h.Clock()); err != nil {
				return err
			}
			if *in.Status == "done" && before != "done" {
				if _, err := tx.Exec(ctx, `update room set status = 'clean' where id = $1 and status = 'dirty'`, roomID); err != nil {
					return err
				}
			}
		}
		if assignee != nil {
			if _, err := tx.Exec(ctx, `update housekeeping_task set assigned_to = $2 where id = $1`, id, *assignee); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "housekeeping.task_changed", TargetType: "room", TargetID: roomID, Before: map[string]string{"status": before}, After: in})
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) setRoomStatus(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Status   string
		Expected *string `json:"expected"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Status != "clean" && in.Status != "dirty" && in.Status != "inspect" {
		bad(w, "Status is clean, dirty or inspect. A room goes out of order through a maintenance ticket.")
		return
	}
	ctx := r.Context()
	err := db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var before, number string
		if err := tx.QueryRow(ctx, `select status, number from room where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&before, &number); err != nil {
			return ErrNotFound
		}
		if before == "out_of_order" {
			return ErrBad
		}
		if in.Expected != nil && *in.Expected != before {
			return newChanged(ctx, tx, a.OrgID, "room", id, "room.status", "changed", before, "")
		}
		if _, err := tx.Exec(ctx, `update room set status = $2 where id = $1`, id, in.Status); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "room.status_changed", TargetType: "room", TargetID: id, TargetLabel: number,
			Before: map[string]string{"status": before}, After: map[string]string{"status": in.Status}})
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

type ticketOut struct {
	ID          uuid.UUID `json:"id"`
	RoomID      uuid.UUID `json:"roomId"`
	RoomNumber  string    `json:"roomNumber"`
	Floor       int       `json:"floor"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	BlocksFrom  *string   `json:"blocksFrom"`
	BlocksTo    *string   `json:"blocksTo"`
	Resolution  string    `json:"resolution"`
	CreatedAt   time.Time `json:"createdAt"`
	HasPhoto    bool      `json:"hasPhoto"`
	AskedBy     string    `json:"askedBy"`
	StoppedBy   string    `json:"stoppedBy"` // who stopped selling the night
	Escalated   bool      `json:"escalated"` // nobody took it in for 30 minutes, so the owner is asked
	WaitingMin  int       `json:"waitingMin"`
}

func (h *handler) listTickets(w http.ResponseWriter, r *http.Request) {
	now := h.Clock()
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []ticketOut{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(),
			`select t.id, rm.id, rm.number, rm.floor, t.description, t.status, to_char(t.blocks_from, 'YYYY-MM-DD'), to_char(t.blocks_to, 'YYYY-MM-DD'), t.resolution, t.created_at, exists (select 1 from ticket_photo p where p.ticket_id = t.id),
				coalesce((select name from app_user u where u.id = t.created_by), ''),
				case when t.blocks_from is null then '' else coalesce((select name from app_user u where u.id = coalesce(t.blocked_by, t.created_by)), '') end,
				t.status = 'open' and t.created_at <= $2::timestamptz - interval '30 minutes'
			 from maintenance_ticket t join room rm on rm.id = t.room_id where t.property_id = $1 and (t.created_by = $3 or $4 <> 'housekeeping') order by t.status = 'done', t.created_at desc`, a.PropertyID, now, a.UserID, string(a.Role))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x ticketOut
			if err := rows.Scan(&x.ID, &x.RoomID, &x.RoomNumber, &x.Floor, &x.Description, &x.Status, &x.BlocksFrom, &x.BlocksTo, &x.Resolution, &x.CreatedAt, &x.HasPhoto, &x.AskedBy, &x.StoppedBy, &x.Escalated); err != nil {
				return err
			}
			x.WaitingMin = int(now.Sub(x.CreatedAt) / time.Minute)
			out = append(out, x)
		}
		return rows.Err()
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

// block takes the room out of sale for the nights it still can: a night already full of bookings cannot lose a room.
// Closing the ticket gives back exactly the nights recorded here.
func block(ctx context.Context, tx pgx.Tx, orgID, ticketID, roomID uuid.UUID, from, to time.Time) error {
	_, err := tx.Exec(ctx,
		`with typ as (select room_type_id as id from room where id = $3),
		      locked as (select i.date from inventory i, typ where i.room_type_id = typ.id and i.date >= $4 and i.date < $5 and i.sold + i.blocked < i.total order by i.date for update),
		      bumped as (update inventory i set blocked = blocked + 1 from locked l, typ where i.room_type_id = typ.id and i.date = l.date returning i.date)
		 insert into ticket_block (ticket_id, date, organization_id) select $1, date, $2 from bumped`, ticketID, orgID, roomID, from, to)
	return err
}

func (h *handler) createTicket(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		RoomID      string  `json:"roomId"`
		Description string  `json:"description"`
		BlocksFrom  *string `json:"blocksFrom"`
		BlocksTo    *string `json:"blocksTo"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Description = strings.TrimSpace(in.Description)
	roomID, rerr := uuid.Parse(in.RoomID)
	var from, to *time.Time
	if (in.BlocksFrom == nil) != (in.BlocksTo == nil) {
		bad(w, "Give both dates of the block, or neither.")
		return
	}
	if in.BlocksFrom != nil {
		f, e1 := time.Parse(day, *in.BlocksFrom)
		t, e2 := time.Parse(day, *in.BlocksTo)
		if e1 != nil || e2 != nil || !t.After(f) || t.Sub(f) > 400*24*time.Hour {
			bad(w, "The block needs a first date and a later last date within 400 days.")
			return
		}
		from, to = &f, &t
	}
	if utf8.RuneCountInString(in.Description) > 1000 {
		bad(w, "Keep the description under 1000 letters.")
		return
	}
	if in.Description == "" || rerr != nil {
		bad(w, "Describe the problem and choose a room.")
		return
	}
	id := ids.New()
	clashes := []uuid.UUID{}
	ctx := r.Context()
	err := db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var number string
		if err := tx.QueryRow(ctx, `select number from room where id = $1 and property_id = $2`, roomID, a.PropertyID).Scan(&number); err != nil {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx, `insert into maintenance_ticket (id, organization_id, property_id, room_id, description, blocks_from, blocks_to, created_by, created_at) values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			id, a.OrgID, a.PropertyID, roomID, in.Description, from, to, a.UserID, h.Clock()); err != nil {
			return err
		}
		if from != nil {
			if err := block(ctx, tx, a.OrgID, id, roomID, *from, *to); err != nil {
				return err
			}
			rows, err := tx.Query(ctx, `select distinct r.id from reservation_room rr join reservation r on r.id = rr.reservation_id where rr.room_id = $1 and rr.active and rr.stay && daterange($2, $3, '[)')`, roomID, *from, *to)
			if err != nil {
				return err
			}
			for rows.Next() {
				var rid uuid.UUID
				if err := rows.Scan(&rid); err != nil {
					rows.Close()
					return err
				}
				clashes = append(clashes, rid)
			}
			rows.Close()
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "maintenance.opened", TargetType: "room", TargetID: roomID, TargetLabel: number, After: map[string]any{"description": in.Description, "blocks": from != nil}})
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusCreated, map[string]any{"id": id, "clashes": clashes})
	}
}

func (h *handler) patchTicket(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Status     string  `json:"status"`
		Resolution string  `json:"resolution"`
		Expected   *string `json:"expected"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Status != "open" && in.Status != "in_progress" && in.Status != "done" {
		bad(w, "Status is open, in_progress or done.")
		return
	}
	ctx := r.Context()
	tooLong := false
	err := db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var before, was string
		var roomID uuid.UUID
		if err := tx.QueryRow(ctx, `select status, room_id, resolution from maintenance_ticket where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&before, &roomID, &was); err != nil {
			return ErrNotFound
		}
		// Only new text is capped: an old long note must not block a status change.
		if r := strings.TrimSpace(in.Resolution); r != was && utf8.RuneCountInString(r) > 1000 {
			tooLong = true
			return ErrBad
		}
		if before == "done" {
			return newChanged(ctx, tx, a.OrgID, "room", roomID, "maintenance.", "already_closed", before, was)
		}
		if in.Expected != nil && *in.Expected != before {
			return newChanged(ctx, tx, a.OrgID, "room", roomID, "maintenance.", "changed", before, was)
		}
		var closed *time.Time
		if in.Status == "done" {
			now := h.Clock()
			closed = &now
			if _, err := tx.Exec(ctx,
				`update inventory i set blocked = blocked - 1 from ticket_block b, room rm
				 where b.ticket_id = $1 and rm.id = $2 and i.room_type_id = rm.room_type_id and i.date = b.date`, id, roomID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update maintenance_ticket set status = $2, resolution = $3, closed_at = $4 where id = $1`, id, in.Status, strings.TrimSpace(in.Resolution), closed); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "maintenance." + in.Status, TargetType: "room", TargetID: roomID, Before: map[string]string{"status": before}, After: map[string]string{"status": in.Status}})
	})
	if tooLong {
		bad(w, "That text is too long. Use at most 1000 characters.")
		return
	}
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// stopTonight takes the ticket's room out of sale for the property's tonight; closing the ticket gives the night back.
func (h *handler) stopTonight(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var out struct {
		RoomType string `json:"roomType"`
		Before   int    `json:"before"`
		After    int    `json:"after"`
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var roomID uuid.UUID
		var status string
		var blocked bool
		if err := tx.QueryRow(r.Context(), `select room_id, status, blocks_from is not null from maintenance_ticket where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&roomID, &status, &blocked); err != nil {
			return ErrNotFound
		}
		if status == "done" {
			return ErrAlreadyClosed
		}
		if blocked {
			return ErrAlreadyBlocked
		}
		var today string // the hotel's own date, not the server's
		if err := tx.QueryRow(r.Context(), `select to_char($1::timestamptz at time zone time_zone, 'YYYY-MM-DD') from property where id = $2`, h.Clock(), a.PropertyID).Scan(&today); err != nil {
			return err
		}
		night, _ := time.Parse(day, today)
		if _, err := tx.Exec(r.Context(), `update maintenance_ticket set blocks_from = $2, blocks_to = $3, blocked_by = $4 where id = $1`, id, night, night.AddDate(0, 0, 1), a.UserID); err != nil {
			return err
		}
		var err error
		if out.RoomType, out.Before, err = leftToSell(r.Context(), tx, roomID, night); err != nil {
			return err
		}
		if err := block(r.Context(), tx, a.OrgID, id, roomID, night, night.AddDate(0, 0, 1)); err != nil {
			return err
		}
		if _, out.After, err = leftToSell(r.Context(), tx, roomID, night); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "maintenance.stop_tonight", TargetType: "room", TargetID: roomID, After: map[string]string{"night": night.Format(day)}})
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// leftToSell counts the rooms of this room's type still on sale that night.
func leftToSell(ctx context.Context, tx pgx.Tx, roomID uuid.UUID, night time.Time) (name string, n int, err error) {
	err = tx.QueryRow(ctx, `select rt.name, coalesce((select i.total - i.sold - i.blocked from inventory i where i.room_type_id = rt.id and i.date = $2), 0) from room rm join room_type rt on rt.id = rm.room_type_id where rm.id = $1`, roomID, night).Scan(&name, &n)
	return
}
