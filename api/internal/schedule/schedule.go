// Package schedule plans who works when: shifts per person and day, the need per hour, cover checks,
// leave with its effect and a ranked cover, swaps, and publishing a week to staff. Rules only warn.
// Owners and managers plan; every member reads their own published shifts and asks for leave or a swap.
package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

type handler struct{ httpx.Deps }

// problem is an answer the person can act on: a status, a code and what to change.
type problem struct {
	status        int
	code, message string
}

func (p problem) Error() string { return p.message }

func bad(message string) problem      { return problem{http.StatusBadRequest, "bad_request", message} }
func conflict(message string) problem { return problem{http.StatusConflict, "conflict", message} }

var (
	notFound  = problem{http.StatusNotFound, "not_found", "There is nothing at this address."}
	forbidden = problem{http.StatusForbidden, "forbidden", "You do not have permission to do that."}
)

// Mount adds the routes.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	manage := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(d, access.ScheduleManage)(f))
	}
	member := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.RequireAny(d, access.AllPermissions...)(f))
	}
	route := func(path string, m map[string]http.HandlerFunc) { mux.HandleFunc(path, httpx.Methods(m)) }
	route("/api/schedule/week", map[string]http.HandlerFunc{http.MethodGet: manage(h.week)})
	route("/api/schedule/mine", map[string]http.HandlerFunc{http.MethodGet: member(h.mine)})
	route("/api/schedule/settings", map[string]http.HandlerFunc{http.MethodPut: manage(h.settings)})
	route("/api/schedule/need", map[string]http.HandlerFunc{http.MethodPut: manage(h.setNeed)})
	route("/api/schedule/people/{id}", map[string]http.HandlerFunc{http.MethodPut: manage(h.setPerson)})
	route("/api/schedule/shifts", map[string]http.HandlerFunc{http.MethodPost: manage(h.addShift)})
	route("/api/schedule/shifts/{id}", map[string]http.HandlerFunc{http.MethodPut: manage(h.putShift), http.MethodDelete: manage(h.deleteShift)})
	route("/api/schedule/cover", map[string]http.HandlerFunc{http.MethodGet: manage(h.cover)})
	route("/api/schedule/publish", map[string]http.HandlerFunc{http.MethodPost: manage(h.publish)})
	route("/api/schedule/copy", map[string]http.HandlerFunc{http.MethodPost: manage(h.copyLastWeek)})
	route("/api/schedule/draft", map[string]http.HandlerFunc{http.MethodPost: manage(h.draft)})
	route("/api/schedule/leave", map[string]http.HandlerFunc{http.MethodGet: manage(h.leaveList), http.MethodPost: member(h.askLeave)})
	route("/api/schedule/leave/{id}/effect", map[string]http.HandlerFunc{http.MethodGet: manage(h.leaveEffect)})
	route("/api/schedule/leave/{id}/approve", map[string]http.HandlerFunc{http.MethodPost: manage(h.approveLeave)})
	route("/api/schedule/leave/{id}/decline", map[string]http.HandlerFunc{http.MethodPost: manage(h.declineLeave)})
	route("/api/schedule/swaps", map[string]http.HandlerFunc{http.MethodPost: member(h.askSwap)})
	route("/api/schedule/swaps/{id}/accept", map[string]http.HandlerFunc{http.MethodPost: member(h.acceptSwap)})
	route("/api/schedule/swaps/{id}/approve", map[string]http.HandlerFunc{http.MethodPost: manage(h.approveSwap)})
	route("/api/schedule/swaps/{id}/decline", map[string]http.HandlerFunc{http.MethodPost: manage(h.declineSwap)})
}

// run does f in the organization's transaction for the property in the request and writes the answer.
func (h *handler) run(w http.ResponseWriter, r *http.Request, status int, f func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error)) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return
	}
	var out any
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var err error
		out, err = f(r.Context(), tx, a)
		return err
	})
	var p problem
	switch {
	case err == nil && out == nil:
		w.WriteHeader(http.StatusNoContent)
	case err == nil:
		httpx.JSON(w, status, out)
	case errors.As(err, &p):
		httpx.Error(w, p.status, p.code, p.message)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, notFound.code, notFound.message)
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
}

func monday(r *http.Request) (string, error) {
	s := r.URL.Query().Get("start")
	t, err := time.Parse(day, s)
	if err != nil || t.Weekday() != time.Monday {
		return "", bad("Give the week as start=YYYY-MM-DD, a Monday.")
	}
	return s, nil
}

func pathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return id, notFound
	}
	return id, nil
}

func decode(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return bad("The request body is not valid JSON.")
	}
	return nil
}

func validTeam(t string) bool { return t == Housekeeping || t == FrontDesk }

func validDay(d string) bool {
	_, err := time.Parse(day, d)
	return err == nil
}

func (h *handler) week(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		start, err := monday(r)
		if err != nil {
			return nil, err
		}
		return loadWeek(ctx, tx, a.PropertyID, start)
	})
}

// mine is the person's own shifts from the published copy only: a draft never reaches staff.
func (h *handler) mine(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		start, err := monday(r)
		if err != nil {
			return nil, err
		}
		var snapshot []byte
		out := struct {
			Published bool    `json:"published"`
			Shifts    []Shift `json:"shifts"`
		}{Shifts: []Shift{}}
		err = tx.QueryRow(ctx, `select shifts from schedule_week where property_id = $1 and week_start = $2`, a.PropertyID, start).Scan(&snapshot)
		if errors.Is(err, pgx.ErrNoRows) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		var all []Shift
		if err := json.Unmarshal(snapshot, &all); err != nil {
			return nil, err
		}
		out.Published = true
		for _, s := range all {
			if s.UserID != nil && *s.UserID == a.UserID {
				out.Shifts = append(out.Shifts, s)
			}
		}
		return out, nil
	})
}

func (h *handler) settings(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		var in struct {
			BudgetMinutes int        `json:"budgetMinutes"`
			NightUserID   *uuid.UUID `json:"nightUserId"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if in.BudgetMinutes < 0 {
			return nil, bad("The staff budget cannot be below zero hours.")
		}
		if in.NightUserID != nil {
			var ok bool
			if err := tx.QueryRow(ctx, `select exists (select 1 from schedule_person where property_id = $1 and user_id = $2 and team = 'front_desk')`,
				a.PropertyID, *in.NightUserID).Scan(&ok); err != nil {
				return nil, err
			}
			if !ok {
				return nil, bad("The night phone goes to someone on the front desk schedule.")
			}
		}
		if _, err := tx.Exec(ctx, `insert into schedule_setting (property_id, organization_id, budget_minutes, night_user_id) values ($1, $2, $3, $4)
			on conflict (property_id) do update set budget_minutes = excluded.budget_minutes, night_user_id = excluded.night_user_id`,
			a.PropertyID, a.OrgID, in.BudgetMinutes, in.NightUserID); err != nil {
			return nil, err
		}
		return in, audit.Record(ctx, tx, audit.Entry{Action: "schedule.budget.set", TargetType: "property", TargetID: a.PropertyID, After: in})
	})
}

func (h *handler) setNeed(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		var in struct {
			Day    string  `json:"day"`
			Team   string  `json:"team"`
			Blocks []Block `json:"blocks"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if !validDay(in.Day) || !validTeam(in.Team) {
			return nil, bad("Give a day as YYYY-MM-DD and a team: housekeeping or front_desk.")
		}
		if _, err := tx.Exec(ctx, `delete from schedule_need where property_id = $1 and day = $2 and team = $3`, a.PropertyID, in.Day, in.Team); err != nil {
			return nil, err
		}
		for _, b := range in.Blocks {
			if b.Start < 0 || b.End <= b.Start || b.End > 1440 || b.People < 1 {
				return nil, bad("Each need runs from a start to a later end, with at least one person.")
			}
			if _, err := tx.Exec(ctx, `insert into schedule_need (organization_id, property_id, day, team, start_minute, end_minute, people)
				values ($1, $2, $3, $4, $5, $6, $7)`, a.OrgID, a.PropertyID, in.Day, in.Team, b.Start, b.End, b.People); err != nil {
				return nil, conflict("Two needs start at the same time. Put them in one.")
			}
		}
		return in, audit.Record(ctx, tx, audit.Entry{Action: "schedule.need.set", TargetType: "property", TargetID: a.PropertyID, After: in})
	})
}

func (h *handler) setPerson(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in := Person{Kind: "full", MaxWeekMinutes: 48 * 60, FreeDays: []int16{}}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if !validTeam(in.Team) || !slices.Contains([]string{"full", "part", "casual"}, in.Kind) || in.MaxWeekMinutes < 0 {
			return nil, bad("Give a team (housekeeping or front_desk), a kind (full, part or casual) and the most hours a week.")
		}
		var name string
		err = tx.QueryRow(ctx, `select u.name from membership m join app_user u on u.id = m.user_id where m.user_id = $1
			and m.organization_id = $2 and m.status = 'active' and (m.property_id is null or m.property_id = $3) limit 1`, id, a.OrgID, a.PropertyID).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, bad("Only people who work at this property can be put on the schedule.")
		}
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `insert into schedule_person (organization_id, property_id, user_id, team, kind, label, max_week_minutes, free_days)
			values ($1, $2, $3, $4, $5, $6, $7, $8) on conflict (property_id, user_id) do update set team = excluded.team, kind = excluded.kind,
			label = excluded.label, max_week_minutes = excluded.max_week_minutes, free_days = excluded.free_days`,
			a.OrgID, a.PropertyID, id, in.Team, in.Kind, in.Label, in.MaxWeekMinutes, in.FreeDays); err != nil {
			return nil, err
		}
		in.UserID, in.Name = id, name
		return in, audit.Record(ctx, tx, audit.Entry{Action: "schedule.person.set", TargetType: "user", TargetID: id, TargetLabel: name, After: in})
	})
}

type shiftIn struct {
	UserID *uuid.UUID `json:"userId"`
	Day    string     `json:"day"`
	Start  int        `json:"start"`
	End    int        `json:"end"`
	Team   string     `json:"team"`
}

// checkShift validates a shift and returns the warnings it raises against the person's week.
func checkShift(ctx context.Context, tx pgx.Tx, property uuid.UUID, s Shift) ([]Warning, error) {
	if !validDay(s.Day) || !validTeam(s.Team) {
		return nil, bad("Give a day as YYYY-MM-DD and a team: housekeeping or front_desk.")
	}
	if s.Start < 0 || s.End <= s.Start || s.End > 1440 {
		return nil, bad("A shift must end after it starts, on the same day.")
	}
	if s.UserID == nil {
		return []Warning{}, nil
	}
	var max int
	err := tx.QueryRow(ctx, `select max_week_minutes from schedule_person where property_id = $1 and user_id = $2`, property, *s.UserID).Scan(&max)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, bad("Add this person to the schedule first.")
	}
	if err != nil {
		return nil, err
	}
	// shortcut: rest is checked inside the week only, so Sunday night to Monday morning is not warned about.
	start := weekStartOf(s.Day)
	all, err := loadShifts(ctx, tx, property, start, addDays(start, 6))
	if err != nil {
		return nil, err
	}
	mine := slices.DeleteFunc(all, func(o Shift) bool { return o.UserID == nil || *o.UserID != *s.UserID })
	return Warnings(s, mine, max), nil
}

func (h *handler) saveShift(w http.ResponseWriter, r *http.Request, id *uuid.UUID) {
	status := http.StatusOK
	if id == nil {
		status = http.StatusCreated
	}
	h.run(w, r, status, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		var in shiftIn
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		s := Shift{UserID: in.UserID, Day: in.Day, Start: in.Start, End: in.End, Team: in.Team}
		action := "schedule.shift.added"
		if id == nil {
			s.ID = ids.New()
		} else {
			s.ID, action = *id, "schedule.shift.changed"
		}
		warnings, err := checkShift(ctx, tx, a.PropertyID, s)
		if err != nil {
			return nil, err
		}
		if id == nil {
			_, err = tx.Exec(ctx, `insert into schedule_shift (id, organization_id, property_id, user_id, day, start_minute, end_minute, team)
				values ($1, $2, $3, $4, $5, $6, $7, $8)`, s.ID, a.OrgID, a.PropertyID, s.UserID, s.Day, s.Start, s.End, s.Team)
		} else {
			tag, e := tx.Exec(ctx, `update schedule_shift set user_id = $3, day = $4, start_minute = $5, end_minute = $6, team = $7
				where id = $1 and property_id = $2`, s.ID, a.PropertyID, s.UserID, s.Day, s.Start, s.End, s.Team)
			if e == nil && tag.RowsAffected() == 0 {
				return nil, notFound
			}
			err = e
		}
		if err != nil {
			return nil, err
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: action, TargetType: "shift", TargetID: s.ID, TargetLabel: s.Day, After: s}); err != nil {
			return nil, err
		}
		return struct {
			Shift    Shift     `json:"shift"`
			Warnings []Warning `json:"warnings"`
		}{s, warnings}, nil
	})
}

func (h *handler) addShift(w http.ResponseWriter, r *http.Request) { h.saveShift(w, r, nil) }

func (h *handler) putShift(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, notFound.code, notFound.message)
		return
	}
	h.saveShift(w, r, &id)
}

func (h *handler) deleteShift(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, 0, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		var d string
		if err := tx.QueryRow(ctx, `delete from schedule_shift where id = $1 and property_id = $2 returning day::text`, id, a.PropertyID).Scan(&d); err != nil {
			return nil, err
		}
		return nil, audit.Record(ctx, tx, audit.Entry{Action: "schedule.shift.removed", TargetType: "shift", TargetID: id, TargetLabel: d})
	})
}

// cover ranks the people who could work a stretch of a day.
func (h *handler) cover(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		q := r.URL.Query()
		var s Shift
		s.Day, s.Team = q.Get("day"), q.Get("team")
		var e1, e2 error
		s.Start, e1 = strconv.Atoi(q.Get("start"))
		s.End, e2 = strconv.Atoi(q.Get("end"))
		if e1 != nil || e2 != nil || !validDay(s.Day) || !validTeam(s.Team) || s.End <= s.Start {
			return nil, bad("Give a day, a team and a start before the end.")
		}
		wk, err := loadWeek(ctx, tx, a.PropertyID, weekStartOf(s.Day))
		if err != nil {
			return nil, err
		}
		return Rank(wk.Candidates(s.Day, s.Start, s.End, nil), s.Team, s.End-s.Start), nil
	})
}

func (h *handler) publish(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		start, err := monday(r)
		if err != nil {
			return nil, err
		}
		shifts, err := loadShifts(ctx, tx, a.PropertyID, start, addDays(start, 6))
		if err != nil {
			return nil, err
		}
		people := map[uuid.UUID]bool{}
		for _, s := range shifts {
			if s.UserID != nil {
				people[*s.UserID] = true
			}
		}
		snapshot, err := json.Marshal(shifts)
		if err != nil {
			return nil, err
		}
		// shortcut: staff are not notified; they see the week on their phones the next time they open it.
		if _, err := tx.Exec(ctx, `insert into schedule_week (organization_id, property_id, week_start, published_at, published_by, shifts)
			values ($1, $2, $3, $4, $5, $6) on conflict (property_id, week_start) do update set published_at = excluded.published_at,
			published_by = excluded.published_by, shifts = excluded.shifts`, a.OrgID, a.PropertyID, start, h.Clock(), a.UserID, snapshot); err != nil {
			return nil, err
		}
		out := map[string]any{"published": true, "people": len(people)}
		return out, audit.Record(ctx, tx, audit.Entry{Action: "schedule.week.published", TargetType: "property", TargetID: a.PropertyID, TargetLabel: start, After: out})
	})
}

func emptyWeek(ctx context.Context, tx pgx.Tx, property uuid.UUID, start string) error {
	var n int
	if err := tx.QueryRow(ctx, `select count(*) from schedule_shift where property_id = $1 and day between $2 and $3`, property, start, addDays(start, 6)).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return conflict("This week already has shifts. Remove them first, or change them one by one.")
	}
	return nil
}

func insertShift(ctx context.Context, tx pgx.Tx, a access.Actor, s Shift) error {
	_, err := tx.Exec(ctx, `insert into schedule_shift (id, organization_id, property_id, user_id, day, start_minute, end_minute, team)
		values ($1, $2, $3, $4, $5, $6, $7, $8)`, ids.New(), a.OrgID, a.PropertyID, s.UserID, s.Day, s.Start, s.End, s.Team)
	return err
}

// copyLastWeek copies the week before into an empty week, leaving out days a person has leave.
func (h *handler) copyLastWeek(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		start, err := monday(r)
		if err != nil {
			return nil, err
		}
		if err := emptyWeek(ctx, tx, a.PropertyID, start); err != nil {
			return nil, err
		}
		before, err := loadShifts(ctx, tx, a.PropertyID, addDays(start, -7), addDays(start, -1))
		if err != nil {
			return nil, err
		}
		leave, err := loadLeave(ctx, tx, a.PropertyID, start, addDays(start, 6))
		if err != nil {
			return nil, err
		}
		added := 0
		for _, s := range before {
			s.Day = addDays(s.Day, 7)
			if s.UserID != nil && slices.ContainsFunc(leave, func(l Leave) bool { return l.UserID == *s.UserID && l.covers(s.Day) }) {
				continue
			}
			if err := insertShift(ctx, tx, a, s); err != nil {
				return nil, err
			}
			added++
		}
		out := map[string]int{"added": added}
		return out, audit.Record(ctx, tx, audit.Entry{Action: "schedule.week.copied", TargetType: "property", TargetID: a.PropertyID, TargetLabel: start, After: out})
	})
}

// draft fills an empty week from the need: people already on the schedule only, within their week
// limit, leave, free days and rest. What nobody can take stays an open shift.
func (h *handler) draft(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		start, err := monday(r)
		if err != nil {
			return nil, err
		}
		if err := emptyWeek(ctx, tx, a.PropertyID, start); err != nil {
			return nil, err
		}
		wk, err := loadWeek(ctx, tx, a.PropertyID, start)
		if err != nil {
			return nil, err
		}
		added, open := 0, 0
		for _, d := range wk.Days {
			for _, team := range []string{Housekeeping, FrontDesk} {
				for _, b := range wk.need[d][team] {
					for _, part := range pieces(b) {
						for range b.People {
							s := Shift{ID: ids.New(), Day: d, Start: part.Start, End: part.End, Team: team}
							for _, c := range Rank(wk.Candidates(d, s.Start, s.End, nil), team, s.End-s.Start) {
								mine := slices.DeleteFunc(slices.Clone(wk.Shifts), func(o Shift) bool { return o.UserID == nil || *o.UserID != c.UserID })
								if c.Team != team || len(Warnings(s, mine, wk.person(c.UserID).MaxWeekMinutes)) > 0 {
									continue
								}
								s.UserID = &c.UserID
								break
							}
							if err := insertShift(ctx, tx, a, s); err != nil {
								return nil, err
							}
							wk.Shifts = append(wk.Shifts, s)
							if s.UserID == nil {
								open++
							} else {
								added++
								wk.person(*s.UserID).WeekMinutes += s.minutes()
							}
						}
					}
				}
			}
		}
		out := map[string]int{"added": added, "open": open}
		return out, audit.Record(ctx, tx, audit.Entry{Action: "schedule.week.drafted", TargetType: "property", TargetID: a.PropertyID, TargetLabel: start, After: out})
	})
}

// pieces splits a long need into shifts of at most 8 hours, so a 06 to 22 desk becomes two shifts.
func pieces(b Block) []Block {
	out := []Block{}
	for s := b.Start; s < b.End; s += 8 * 60 {
		out = append(out, Block{Start: s, End: min(s+8*60, b.End), People: b.People})
	}
	return out
}
