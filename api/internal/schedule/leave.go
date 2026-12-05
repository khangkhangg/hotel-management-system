package schedule

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/duty"
	"hotelpms/api/internal/ids"
)

// Swap is one person handing a shift to another.
type Swap struct {
	ID       uuid.UUID `json:"id"`
	ShiftID  uuid.UUID `json:"shiftId"`
	Day      string    `json:"day"`
	Start    int       `json:"start"`
	End      int       `json:"end"`
	FromID   uuid.UUID `json:"fromUserId"`
	FromName string    `json:"fromName"`
	ToID     uuid.UUID `json:"toUserId"`
	ToName   string    `json:"toName"`
	State    string    `json:"state"`
}

// leaveList is the Time off tab: requests from the last 30 days on, waiting ones first, and swaps not yet decided.
func (h *handler) leaveList(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		since := h.Clock().AddDate(0, 0, -30).Format(day)
		rows, err := tx.Query(ctx, `select `+leaveCols+` from schedule_leave l join app_user u on u.id = l.user_id
			left join app_user c on c.id = l.cover_user_id
			where l.property_id = $1 and l.last_day >= $2 order by l.state <> 'asked', l.first_day, l.created_at`, a.PropertyID, since)
		if err != nil {
			return nil, err
		}
		leave, err := pgx.CollectRows(rows, scanLeave)
		if err != nil {
			return nil, err
		}
		rows, err = tx.Query(ctx, `select w.id, s.id, s.day::text, s.start_minute, s.end_minute, w.from_user_id, f.name, w.to_user_id, t.name, w.state
			from schedule_swap w join schedule_shift s on s.id = w.shift_id join app_user f on f.id = w.from_user_id join app_user t on t.id = w.to_user_id
			where w.property_id = $1 and w.state in ('asked', 'accepted') order by s.day`, a.PropertyID)
		if err != nil {
			return nil, err
		}
		swaps, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Swap, error) {
			var s Swap
			err := r.Scan(&s.ID, &s.ShiftID, &s.Day, &s.Start, &s.End, &s.FromID, &s.FromName, &s.ToID, &s.ToName, &s.State)
			return s, err
		})
		return map[string]any{"leave": leave, "swaps": swaps}, err
	})
}

// askLeave is a person asking for days off for themselves.
func (h *handler) askLeave(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusCreated, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		var in struct {
			FirstDay string `json:"firstDay"`
			LastDay  string `json:"lastDay"`
			Note     string `json:"note"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		if !validDay(in.FirstDay) || !validDay(in.LastDay) || in.LastDay < in.FirstDay {
			return nil, bad("Give the first and last day off as YYYY-MM-DD, the last on or after the first.")
		}
		note := strings.TrimSpace(in.Note)
		id, err := duty.AskLeave(ctx, tx, a, in.FirstDay, in.LastDay, note, false, h.Clock())
		if err != nil {
			return nil, err
		}
		return Leave{ID: id, UserID: a.UserID, FirstDay: in.FirstDay, LastDay: in.LastDay, Note: note, State: "asked"}, nil
	})
}

func getLeave(ctx context.Context, tx pgx.Tx, property, id uuid.UUID, lock bool) (Leave, error) {
	q := `select ` + leaveCols + ` from schedule_leave l join app_user u on u.id = l.user_id left join app_user c on c.id = l.cover_user_id
		where l.id = $1 and l.property_id = $2`
	if lock {
		q += ` for update of l`
	}
	rows, err := tx.Query(ctx, q, id, property)
	if err != nil {
		return Leave{}, err
	}
	return pgx.CollectExactlyOneRow(rows, scanLeave)
}

// DayEffect is one day of a leave request: the team's cover as it stands and with the leave approved.
type DayEffect struct {
	Day       string `json:"day"`
	Team      string `json:"team"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
	Cover     Cover  `json:"cover"`
	WithCover *Cover `json:"withCover"`
}

// leaveEffect shows what approving does to each day the person was planned, and who could cover, best first.
func (h *handler) leaveEffect(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		l, err := getLeave(ctx, tx, a.PropertyID, id, false)
		if err != nil {
			return nil, err
		}
		out := struct {
			Leave  Leave       `json:"leave"`
			Days   []DayEffect `json:"days"`
			Covers []Candidate `json:"covers"`
			Hours  int         `json:"weekMinutes"`
		}{Leave: l, Days: []DayEffect{}, Covers: []Candidate{}}
		weeks := map[string]*Week{}
		for d := l.FirstDay; d <= l.LastDay; d = addDays(d, 1) {
			ws := weekStartOf(d)
			if weeks[ws] == nil {
				if weeks[ws], err = loadWeek(ctx, tx, a.PropertyID, ws); err != nil {
					return nil, err
				}
			}
			wk := weeks[ws]
			for _, s := range wk.Shifts {
				if s.UserID == nil || *s.UserID != l.UserID || s.Day != d {
					continue
				}
				asked := wk.asked(d)
				asked[l.UserID] = true
				shifts := wk.dayShifts(d, s.Team)
				e := DayEffect{Day: d, Team: s.Team, Start: s.Start, End: s.End, Cover: CoverFor(wk.need[d][s.Team], shifts, asked)}
				ranked := Rank(wk.Candidates(d, s.Start, s.End, &l.UserID), s.Team, s.End-s.Start)
				if len(out.Covers) == 0 {
					out.Covers = ranked
				}
				if len(ranked) > 0 {
					c := ranked[0].UserID
					with := CoverFor(wk.need[d][s.Team], append(shifts, Shift{ID: ids.New(), UserID: &c, Day: d, Start: s.Start, End: s.End, Team: s.Team}), asked)
					e.WithCover = &with
				}
				out.Days = append(out.Days, e)
			}
			if p := wk.person(l.UserID); p != nil && ws == weekStartOf(l.FirstDay) {
				out.Hours = p.WeekMinutes
			}
		}
		return out, nil
	})
}

// approveLeave approves the request. With a cover the person's shifts on those days go to the cover;
// without one they are removed and the days show as short.
func (h *handler) approveLeave(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		var in struct {
			CoverUserID *uuid.UUID `json:"coverUserId"`
		}
		if r.ContentLength != 0 {
			if err := decode(r, &in); err != nil {
				return nil, err
			}
		}
		l, err := getLeave(ctx, tx, a.PropertyID, id, true)
		if err != nil {
			return nil, err
		}
		if l.State != "asked" {
			return nil, conflict("This request has already been decided.")
		}
		if in.CoverUserID != nil {
			var ok bool
			if err := tx.QueryRow(ctx, `select exists (select 1 from schedule_person where property_id = $1 and user_id = $2)`, a.PropertyID, *in.CoverUserID).Scan(&ok); err != nil {
				return nil, err
			}
			if !ok || *in.CoverUserID == l.UserID {
				return nil, bad("Choose a cover who is on the schedule and is not the person taking leave.")
			}
			_, err = tx.Exec(ctx, `update schedule_shift set user_id = $4 where property_id = $1 and user_id = $2 and day between $3 and $5`,
				a.PropertyID, l.UserID, l.FirstDay, *in.CoverUserID, l.LastDay)
		} else {
			_, err = tx.Exec(ctx, `delete from schedule_shift where property_id = $1 and user_id = $2 and day between $3 and $4`,
				a.PropertyID, l.UserID, l.FirstDay, l.LastDay)
		}
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `update schedule_leave set state = 'approved', cover_user_id = $2, decided_by = $3, decided_at = $4 where id = $1`,
			l.ID, in.CoverUserID, a.UserID, h.Clock()); err != nil {
			return nil, err
		}
		l.State, l.CoverID = "approved", in.CoverUserID
		return l, audit.Record(ctx, tx, audit.Entry{Action: "schedule.leave.approved", TargetType: "leave", TargetID: l.ID, TargetLabel: l.Name,
			Before: map[string]string{"state": "asked"}, After: map[string]any{"state": "approved", "cover": in.CoverUserID}})
	})
}

func (h *handler) declineLeave(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		l, err := getLeave(ctx, tx, a.PropertyID, id, true)
		if err != nil {
			return nil, err
		}
		if l.State != "asked" {
			return nil, conflict("This request has already been decided.")
		}
		var in struct {
			Reason string `json:"reason"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		reason := strings.TrimSpace(in.Reason)
		if reason == "" || utf8.RuneCountInString(reason) > 300 {
			return nil, bad("Say why in a few words, up to 300 characters, so the person knows.")
		}
		if _, err := tx.Exec(ctx, `update schedule_leave set state = 'declined', decided_by = $2, decided_at = $3, decline_reason = $4 where id = $1`, l.ID, a.UserID, h.Clock(), reason); err != nil {
			return nil, err
		}
		l.State, l.DeclineReason = "declined", reason
		return l, audit.Record(ctx, tx, audit.Entry{Action: "schedule.leave.declined", TargetType: "leave", TargetID: l.ID, TargetLabel: l.Name,
			Before: map[string]string{"state": "asked"}, After: map[string]string{"state": "declined"}})
	})
}

// askSwap is a person offering their own shift to someone else on the schedule.
func (h *handler) askSwap(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, http.StatusCreated, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		var in struct {
			ShiftID  uuid.UUID `json:"shiftId"`
			ToUserID uuid.UUID `json:"toUserId"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		var owner *uuid.UUID
		if err := tx.QueryRow(ctx, `select user_id from schedule_shift where id = $1 and property_id = $2`, in.ShiftID, a.PropertyID).Scan(&owner); err != nil {
			return nil, err
		}
		if owner == nil || *owner != a.UserID {
			return nil, forbidden
		}
		var ok bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from schedule_person where property_id = $1 and user_id = $2)`, a.PropertyID, in.ToUserID).Scan(&ok); err != nil {
			return nil, err
		}
		if !ok || in.ToUserID == a.UserID {
			return nil, bad("Choose someone else who is on the schedule.")
		}
		id := ids.New()
		if _, err := tx.Exec(ctx, `insert into schedule_swap (id, organization_id, property_id, shift_id, from_user_id, to_user_id)
			values ($1, $2, $3, $4, $5, $6)`, id, a.OrgID, a.PropertyID, in.ShiftID, a.UserID, in.ToUserID); err != nil {
			return nil, err
		}
		return map[string]any{"id": id, "state": "asked"}, audit.Record(ctx, tx, audit.Entry{Action: "schedule.swap.asked", TargetType: "shift", TargetID: in.ShiftID})
	})
}

// moveSwap changes a swap from one state to another; who may do it is checked by the caller.
func (h *handler) moveSwap(w http.ResponseWriter, r *http.Request, from []string, to string, allowed func(a access.Actor, toUser uuid.UUID) bool) {
	h.run(w, r, http.StatusOK, func(ctx context.Context, tx pgx.Tx, a access.Actor) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		var state string
		var shift, toUser uuid.UUID
		if err := tx.QueryRow(ctx, `select state, shift_id, to_user_id from schedule_swap where id = $1 and property_id = $2 for update`, id, a.PropertyID).
			Scan(&state, &shift, &toUser); err != nil {
			return nil, err
		}
		if !allowed(a, toUser) {
			return nil, forbidden
		}
		if !slices.Contains(from, state) {
			if state == "asked" && to == "approved" {
				return nil, conflict("The other person has not accepted the swap yet.")
			}
			return nil, conflict("This swap has already been decided.")
		}
		if to == "approved" {
			if _, err := tx.Exec(ctx, `update schedule_shift set user_id = $2 where id = $1`, shift, toUser); err != nil {
				return nil, err
			}
		}
		if _, err := tx.Exec(ctx, `update schedule_swap set state = $2 where id = $1`, id, to); err != nil {
			return nil, err
		}
		return map[string]any{"id": id, "state": to}, audit.Record(ctx, tx, audit.Entry{Action: "schedule.swap." + to, TargetType: "shift", TargetID: shift,
			Before: map[string]string{"state": state}, After: map[string]string{"state": to}})
	})
}

func (h *handler) acceptSwap(w http.ResponseWriter, r *http.Request) {
	h.moveSwap(w, r, []string{"asked"}, "accepted", func(a access.Actor, to uuid.UUID) bool { return a.UserID == to })
}

func (h *handler) approveSwap(w http.ResponseWriter, r *http.Request) {
	h.moveSwap(w, r, []string{"accepted"}, "approved", func(access.Actor, uuid.UUID) bool { return true })
}

func (h *handler) declineSwap(w http.ResponseWriter, r *http.Request) {
	h.moveSwap(w, r, []string{"asked", "accepted"}, "declined", func(access.Actor, uuid.UUID) bool { return true })
}
