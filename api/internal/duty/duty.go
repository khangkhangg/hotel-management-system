// Package duty records who is working now: shifts with a break, auto-close,
// manager correction, labour rule warnings and who is on duty (spec team-duty-triage-rooms, part 1).
package duty

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

const (
	grace        = time.Hour       // a shift left open closes this long after its planned end
	undoWindow   = 2 * time.Minute // a clock-in can be taken back for this long
	defaultShift = 8 * time.Hour
)

type handler struct{ httpx.Deps }

// problem is an answer the person can act on. Handlers return it from inside a transaction.
type problem struct {
	status    int
	code, msg string
}

func (p *problem) Error() string { return p.msg }

func refuse(status int, code, msg string) error { return &problem{status, code, msg} }

// fail answers a database or rule error and says whether there was one.
func fail(w http.ResponseWriter, err error) bool {
	var p *problem
	var pg *pgconn.PgError
	switch {
	case err == nil:
		return false
	case errors.As(err, &p):
		httpx.Error(w, p.status, p.code, p.msg)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.As(err, &pg) && pg.ConstraintName == "duty_shift_one_open":
		httpx.Error(w, http.StatusConflict, "already_on_shift", "You are already on a shift.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
	return true
}

func bad(w http.ResponseWriter, msg string) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", msg)
}

// scope is the signed-in person and the property they work in.
func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		bad(w, "Choose a property first.")
		return a, false
	}
	return a, true
}

// run opens the organization's transaction, closes forgotten shifts first, then runs f.
func (h *handler) run(w http.ResponseWriter, r *http.Request, a access.Actor, f func(tx pgx.Tx, now time.Time) error) bool {
	now := h.Clock()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := closeStale(r.Context(), tx, a.OrgID, now); err != nil {
			return err
		}
		return f(tx, now)
	})
	return !fail(w, err)
}

// closeStale ends every shift that is past its planned end plus the grace period.
// The end is the planned end, and the shift is marked auto-closed for a manager to fix.
func closeStale(ctx context.Context, tx pgx.Tx, org uuid.UUID, now time.Time) error {
	rows, err := tx.Query(ctx, `update duty_shift set ended_at = planned_end, end_kind = 'auto_closed',
		break_seconds = break_seconds + case when break_started_at is null then 0
			else greatest(0, extract(epoch from planned_end - break_started_at))::int end,
		break_started_at = null
		where organization_id = $1 and ended_at is null and planned_end + $2 * interval '1 second' <= $3
		returning id, planned_end`, org, int(grace.Seconds()), now)
	if err != nil {
		return err
	}
	type closed struct {
		id  uuid.UUID
		end time.Time
	}
	var all []closed
	for rows.Next() {
		var c closed
		if err := rows.Scan(&c.id, &c.end); err != nil {
			return err
		}
		all = append(all, c)
	}
	rows.Close()
	if rows.Err() != nil {
		return rows.Err()
	}
	for _, c := range all {
		if err := audit.RecordSystem(ctx, tx, org, "duty.auto_close", audit.Entry{Action: "duty.shift.auto_closed", TargetType: "duty_shift", TargetID: c.id,
			After: map[string]string{"endedAt": c.end.UTC().Format(time.RFC3339)}}); err != nil {
			return err
		}
	}
	return nil
}

// Mount adds the routes. Everyone clocks themselves in and out; managers and owners see the team.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	routes := map[string]map[string]http.HandlerFunc{}
	add := func(p access.Permission) func(m, path string, f http.HandlerFunc) {
		return func(m, path string, f http.HandlerFunc) {
			if routes[path] == nil {
				routes[path] = map[string]http.HandlerFunc{}
			}
			routes[path][m] = httpx.Wrap(access.Require(d, p)(f))
		}
	}
	clock, manage := add(access.DutyClock), add(access.DutyManage)
	clock(http.MethodGet, "/api/duty/me", h.me)
	clock(http.MethodPost, "/api/duty/start", h.start)
	clock(http.MethodPost, "/api/duty/break/start", h.breakStart)
	clock(http.MethodPost, "/api/duty/break/end", h.breakEnd)
	clock(http.MethodPost, "/api/duty/end", h.end)
	clock(http.MethodPost, "/api/duty/undo", h.undo)
	clock(http.MethodPost, "/api/duty/wrong", h.wrong)
	clock(http.MethodGet, "/api/duty/week", h.week)
	clock(http.MethodGet, "/api/duty/leave", h.leaveList)
	clock(http.MethodPost, "/api/duty/leave", h.leaveAsk)
	clock(http.MethodGet, "/api/duty/staff/me", h.staffGet)
	clock(http.MethodPut, "/api/duty/staff/me", h.staffPutMe)
	clock(http.MethodGet, "/api/duty/kiosk", h.kiosk)
	clock(http.MethodPost, "/api/duty/kiosk/clock", h.kioskClock)
	clock(http.MethodPost, "/api/duty/kiosk/fix", h.kioskFix)
	clock(http.MethodPost, "/api/duty/kiosk/enter", h.kioskEnter)
	clock(http.MethodPost, "/api/duty/kiosk/leave", h.kioskLeave)
	manage(http.MethodGet, "/api/duty/now", h.now)
	manage(http.MethodGet, "/api/duty/shifts", h.shifts)
	manage(http.MethodGet, "/api/duty/fixes", h.fixes)
	manage(http.MethodPost, "/api/duty/shifts/{id}/correct", h.correct)
	manage(http.MethodPut, "/api/duty/staff/{id}", h.staffPutOther)
	manage(http.MethodPut, "/api/duty/staff/{id}/pin", h.pinSet)
	manage(http.MethodGet, "/api/duty/rules", h.rulesGet)
	manage(http.MethodPut, "/api/duty/rules", h.rulesPut)
	for path, byMethod := range routes {
		mux.HandleFunc(path, httpx.Methods(byMethod))
	}
}

func utc(t time.Time) time.Time { return t.UTC() }

func utcp(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// MyShift is the open shift of the signed-in person.
type MyShift struct {
	ID           uuid.UUID `json:"id"`
	StartedAt    time.Time `json:"startedAt"`
	PlannedEnd   time.Time `json:"plannedEnd"`
	OnBreak      bool      `json:"onBreak"`
	BreakSeconds int       `json:"breakSeconds"`
	CanUndo      bool      `json:"canUndo"`
}

func (h *handler) me(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out struct {
		TimeZone   string   `json:"timeZone"`
		Today      string   `json:"today"`
		Shift      *MyShift `json:"shift"`
		AutoClosed *struct {
			EndedAt    time.Time `json:"endedAt"`
			PlannedEnd time.Time `json:"plannedEnd"`
		} `json:"autoClosed"`
	}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		if err := tx.QueryRow(r.Context(), `select time_zone, to_char(($1::timestamptz at time zone time_zone)::date, 'YYYY-MM-DD') from property where id = $2`,
			now, a.PropertyID).Scan(&out.TimeZone, &out.Today); err != nil {
			return err
		}
		var s MyShift
		err := tx.QueryRow(r.Context(), `select id, started_at, planned_end, break_started_at is not null,
			break_seconds + case when break_started_at is null then 0 else extract(epoch from $2::timestamptz - break_started_at)::int end,
			started_at > $2::timestamptz - $3 * interval '1 second'
			from duty_shift where user_id = $1 and ended_at is null`, a.UserID, now, int(undoWindow.Seconds())).
			Scan(&s.ID, &s.StartedAt, &s.PlannedEnd, &s.OnBreak, &s.BreakSeconds, &s.CanUndo)
		if err == nil {
			s.StartedAt, s.PlannedEnd = utc(s.StartedAt), utc(s.PlannedEnd)
			out.Shift = &s
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var e, p time.Time
		err = tx.QueryRow(r.Context(), `select ended_at, planned_end from duty_shift where user_id = $1 and end_kind = 'auto_closed'
			and ended_at > $2::timestamptz - interval '36 hours' order by ended_at desc limit 1`, a.UserID, now).Scan(&e, &p)
		if err == nil {
			out.AutoClosed = &struct {
				EndedAt    time.Time `json:"endedAt"`
				PlannedEnd time.Time `json:"plannedEnd"`
			}{utc(e), utc(p)}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return nil
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	// Only the planned end is read. A user id in the body is ignored on purpose: a session clocks in its own person.
	var in struct {
		PlannedEnd *time.Time `json:"plannedEnd"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&in); err != nil && !errors.Is(err, io.EOF) {
		bad(w, "The request could not be read.")
		return
	}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		end := now.Add(defaultShift)
		if in.PlannedEnd != nil {
			end = *in.PlannedEnd
		}
		if !end.After(now) {
			return refuse(http.StatusBadRequest, "bad_request", "The planned end must be later than now.")
		}
		return openShift(r.Context(), tx, a.OrgID, a.PropertyID, a.UserID, now, end)
	}) {
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func openShift(ctx context.Context, tx pgx.Tx, org, property, user uuid.UUID, now, end time.Time) error {
	_, err := tx.Exec(ctx, `insert into duty_shift (id, organization_id, property_id, user_id, started_at, planned_end)
		values ($1, $2, $3, $4, $5, $6)`, ids.New(), org, property, user, now, end)
	return err
}

// closeShift ends the open shift of a person. A break still running ends with it.
func closeShift(ctx context.Context, tx pgx.Tx, org, user uuid.UUID, now time.Time, note string) error {
	tag, err := tx.Exec(ctx, `update duty_shift set ended_at = $3, end_kind = 'manual', handover_note = $4,
		break_seconds = break_seconds + case when break_started_at is null then 0 else extract(epoch from $3::timestamptz - break_started_at)::int end,
		break_started_at = null
		where organization_id = $1 and user_id = $2 and ended_at is null`, org, user, now, note)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return refuse(http.StatusConflict, "not_on_shift", "You are not on a shift.")
	}
	return nil
}

func (h *handler) end(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&in); err != nil && !errors.Is(err, io.EOF) {
		bad(w, "The request could not be read.")
		return
	}
	if utf8.RuneCountInString(in.Note) > 500 {
		bad(w, "The note is too long.")
		return
	}
	if h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		return closeShift(r.Context(), tx, a.OrgID, a.UserID, now, in.Note)
	}) {
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func (h *handler) breakStart(w http.ResponseWriter, r *http.Request) {
	h.breakTo(w, r, `update duty_shift set break_started_at = $3 where organization_id = $1 and user_id = $2
		and ended_at is null and break_started_at is null`, "You are not on a shift, or already on a break.")
}

func (h *handler) breakEnd(w http.ResponseWriter, r *http.Request) {
	h.breakTo(w, r, `update duty_shift set break_seconds = break_seconds + extract(epoch from $3::timestamptz - break_started_at)::int,
		break_started_at = null where organization_id = $1 and user_id = $2 and ended_at is null and break_started_at is not null`, "You are not on a break.")
}

func (h *handler) breakTo(w http.ResponseWriter, r *http.Request, query, msg string) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		tag, err := tx.Exec(r.Context(), query, a.OrgID, a.UserID, now)
		if err == nil && tag.RowsAffected() == 0 {
			err = refuse(http.StatusConflict, "no_change", msg)
		}
		return err
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// undo takes back a clock-in made in the last 2 minutes.
func (h *handler) undo(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		tag, err := tx.Exec(r.Context(), `delete from duty_shift where organization_id = $1 and user_id = $2 and ended_at is null
			and started_at > $3::timestamptz - $4 * interval '1 second'`, a.OrgID, a.UserID, now, int(undoWindow.Seconds()))
		if err == nil && tag.RowsAffected() == 0 {
			err = refuse(http.StatusConflict, "too_late", "The 2 minutes to undo are over.")
		}
		return err
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// Rule is the labour rule of a property. It only warns.
type Rule struct {
	Country         string `json:"country"`
	Enabled         bool   `json:"enabled"`
	MaxShiftMinutes int    `json:"maxShiftMinutes"`
	MinBreakMinutes int    `json:"minBreakMinutes"`
	MinRestMinutes  int    `json:"minRestMinutes"`
}

func loadRule(ctx context.Context, tx pgx.Tx, property uuid.UUID) (Rule, error) {
	r := Rule{Country: "VN", MaxShiftMinutes: 600, MinBreakMinutes: 30, MinRestMinutes: 660}
	err := tx.QueryRow(ctx, `select country, enabled, max_shift_minutes, min_break_minutes, min_rest_minutes
		from duty_labour_rule where property_id = $1`, property).Scan(&r.Country, &r.Enabled, &r.MaxShiftMinutes, &r.MinBreakMinutes, &r.MinRestMinutes)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return r, err
}

func (h *handler) rulesGet(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out Rule
	if h.run(w, r, a, func(tx pgx.Tx, _ time.Time) (err error) { out, err = loadRule(r.Context(), tx, a.PropertyID); return }) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) rulesPut(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in Rule
	if !httpx.Decode(w, r, &in) {
		return
	}
	if len(in.Country) != 2 || in.Country != string([]byte{upper(in.Country[0]), upper(in.Country[1])}) || in.MaxShiftMinutes < 60 || in.MaxShiftMinutes > 1440 ||
		in.MinBreakMinutes < 0 || in.MinBreakMinutes > 240 || in.MinRestMinutes < 0 || in.MinRestMinutes > 1440 {
		bad(w, "Check the country code and the limits.")
		return
	}
	if !h.run(w, r, a, func(tx pgx.Tx, _ time.Time) error {
		before, err := loadRule(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(r.Context(), `insert into duty_labour_rule (organization_id, property_id, country, enabled, max_shift_minutes, min_break_minutes, min_rest_minutes)
			values ($1, $2, $3, $4, $5, $6, $7)
			on conflict (organization_id, property_id) do update set country = $3, enabled = $4, max_shift_minutes = $5, min_break_minutes = $6, min_rest_minutes = $7`,
			a.OrgID, a.PropertyID, in.Country, in.Enabled, in.MaxShiftMinutes, in.MinBreakMinutes, in.MinRestMinutes); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "duty.rules.changed", TargetType: "property", TargetID: a.PropertyID, Before: before, After: in})
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

func upper(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - 32
	}
	return b
}

// ShiftRow is one shift as a manager sees it.
type ShiftRow struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"userId"`
	Name          string     `json:"name"`
	StartedAt     time.Time  `json:"startedAt"`
	PlannedEnd    time.Time  `json:"plannedEnd"`
	EndedAt       *time.Time `json:"endedAt"`
	EndKind       string     `json:"endKind"`
	BreakMinutes  int        `json:"breakMinutes"`
	WorkedMinutes int        `json:"workedMinutes"`
	HandoverNote  string     `json:"handoverNote"`
	Warnings      []string   `json:"warnings"`
}

func (h *handler) shifts(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out = []ShiftRow{}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		from, to := now.AddDate(0, 0, -14), now.AddDate(0, 0, 1)
		if v, err := time.Parse("2006-01-02", r.URL.Query().Get("from")); err == nil {
			from = v
		}
		if v, err := time.Parse("2006-01-02", r.URL.Query().Get("to")); err == nil {
			to = v.AddDate(0, 0, 1)
		}
		rule, err := loadRule(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select s.id, s.user_id, u.name, s.started_at, s.planned_end, s.ended_at, coalesce(s.end_kind, ''), s.handover_note,
			(s.break_seconds + case when s.break_started_at is null then 0 else extract(epoch from $4::timestamptz - s.break_started_at)::int end) / 60,
			extract(epoch from coalesce(s.ended_at, $4::timestamptz) - s.started_at)::int / 60, s.prev_end
			from (select *, lag(ended_at) over (partition by user_id order by started_at) as prev_end
				from duty_shift where property_id = $1) s
			join app_user u on u.id = s.user_id
			where s.started_at >= $2 and s.started_at < $3 order by s.started_at desc`, a.PropertyID, from, to, now)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s ShiftRow
			var wall int
			var prev *time.Time
			if err := rows.Scan(&s.ID, &s.UserID, &s.Name, &s.StartedAt, &s.PlannedEnd, &s.EndedAt, &s.EndKind, &s.HandoverNote, &s.BreakMinutes, &wall, &prev); err != nil {
				return err
			}
			s.StartedAt, s.PlannedEnd, s.EndedAt = utc(s.StartedAt), utc(s.PlannedEnd), utcp(s.EndedAt)
			s.WorkedMinutes = wall - s.BreakMinutes
			s.Warnings = []string{}
			if rule.Enabled {
				if wall > rule.MaxShiftMinutes {
					s.Warnings = append(s.Warnings, "max_hours")
				}
				if wall > 360 && s.BreakMinutes < rule.MinBreakMinutes {
					s.Warnings = append(s.Warnings, "break")
				}
				if prev != nil && s.StartedAt.Sub(*prev) < time.Duration(rule.MinRestMinutes)*time.Minute {
					s.Warnings = append(s.Warnings, "rest")
				}
			}
			out = append(out, s)
		}
		return rows.Err()
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// Fix is a shift the system closed at the planned end, waiting for a manager. The suggested end is the last
// cleaning task the person finished in that shift; anyone else has none. Nothing changes until /correct is called.
type Fix struct {
	ShiftID      uuid.UUID  `json:"shiftId"`
	Name         string     `json:"name"`
	StartedAt    time.Time  `json:"startedAt"`
	EndedAt      time.Time  `json:"endedAt"`
	SuggestedEnd *time.Time `json:"suggestedEnd"`
}

// fixes lists the shifts closed by the system in the last 7 days.
func (h *handler) fixes(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []Fix{}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		rows, err := tx.Query(r.Context(), `select s.id, u.name, s.started_at, s.ended_at,
			(select max(t.done_at) from housekeeping_task t where t.assigned_to = s.user_id and t.property_id = s.property_id and t.done_at > s.started_at and t.done_at < s.ended_at)
			from duty_shift s join app_user u on u.id = s.user_id
			where s.property_id = $1 and s.end_kind = 'auto_closed' and s.ended_at >= $2 order by s.started_at desc`, a.PropertyID, now.AddDate(0, 0, -7))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var f Fix
			if err := rows.Scan(&f.ShiftID, &f.Name, &f.StartedAt, &f.EndedAt, &f.SuggestedEnd); err != nil {
				return err
			}
			f.StartedAt, f.EndedAt, f.SuggestedEnd = utc(f.StartedAt), utc(f.EndedAt), utcp(f.SuggestedEnd)
			out = append(out, f)
		}
		return rows.Err()
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// correct sets the end of a shift. It is how a manager fixes an auto-closed shift.
func (h *handler) correct(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	var in struct {
		EndedAt time.Time `json:"endedAt"`
		Note    string    `json:"note"`
	}
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if utf8.RuneCountInString(in.Note) > 500 {
		bad(w, "The note is too long.")
		return
	}
	if h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		return correctShift(r.Context(), tx, a.PropertyID, id, in.EndedAt, in.Note, a.UserID, now)
	}) {
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func correctShift(ctx context.Context, tx pgx.Tx, property, id uuid.UUID, end time.Time, note string, by uuid.UUID, now time.Time) error {
	var started time.Time
	var oldEnd *time.Time
	var oldKind string
	if err := tx.QueryRow(ctx, `select started_at, ended_at, coalesce(end_kind, '') from duty_shift where id = $1 and property_id = $2 for update`, id, property).
		Scan(&started, &oldEnd, &oldKind); err != nil {
		return err
	}
	if end.Before(started) || end.After(now) {
		return refuse(http.StatusBadRequest, "bad_request", "The end must be after the start and not in the future.")
	}
	if _, err := tx.Exec(ctx, `update duty_shift set ended_at = $2, end_kind = 'corrected', correction_note = $3, corrected_by = $4,
		break_seconds = break_seconds + case when break_started_at is null then 0 else greatest(0, extract(epoch from $2::timestamptz - break_started_at))::int end,
		break_started_at = null where id = $1`, id, end, note, by); err != nil {
		return err
	}
	before := map[string]string{"endKind": oldKind}
	if oldEnd != nil {
		before["endedAt"] = oldEnd.UTC().Format(time.RFC3339)
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "duty.shift.corrected", TargetType: "duty_shift", TargetID: id, Reason: note, Before: before,
		After: map[string]string{"endKind": "corrected", "endedAt": end.UTC().Format(time.RFC3339)}})
}

// Person is someone on duty now.
type Person struct {
	UserID    uuid.UUID `json:"userId"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Since     time.Time `json:"since"`
	OnBreak   bool      `json:"onBreak"`
	OpenCount int       `json:"openCount"`
	Languages []string  `json:"languages"`
	Skills    []string  `json:"skills"`
}

// OnDuty lists the people on an open shift at a property, for the work list to pick an owner from.
// An empty role means every role. People on a break are left out. Call it inside the organization's transaction.
func OnDuty(ctx context.Context, tx pgx.Tx, property uuid.UUID, role string) ([]Person, error) {
	return onDuty(ctx, tx, property, role, false)
}

func onDuty(ctx context.Context, tx pgx.Tx, property uuid.UUID, role string, withBreak bool) ([]Person, error) {
	rows, err := tx.Query(ctx, `select s.user_id, u.name, m.role, s.started_at, s.break_started_at is not null,
		(select count(*) from housekeeping_task t where t.assigned_to = s.user_id and t.property_id = s.property_id and t.status <> 'done'),
		coalesce(d.languages, '{}'), coalesce(d.skills, '{}')
		from duty_shift s
		join app_user u on u.id = s.user_id
		join lateral (select role from membership where user_id = s.user_id and organization_id = s.organization_id
			and (property_id = s.property_id or property_id is null) order by property_id nulls first limit 1) m on true
		left join duty_staff d on d.user_id = s.user_id and d.organization_id = s.organization_id
		where s.property_id = $1 and s.ended_at is null and ($2 = '' or m.role = $2) and ($3 or s.break_started_at is null)
		order by s.started_at, u.name`, property, role, withBreak)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Person{}
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.UserID, &p.Name, &p.Role, &p.Since, &p.OnBreak, &p.OpenCount, &p.Languages, &p.Skills); err != nil {
			return nil, err
		}
		p.Since = utc(p.Since)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (h *handler) now(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out []Person
	if h.run(w, r, a, func(tx pgx.Tx, _ time.Time) (err error) {
		out, err = onDuty(r.Context(), tx, a.PropertyID, "", true)
		return
	}) {
		httpx.JSON(w, http.StatusOK, out)
	}
}
