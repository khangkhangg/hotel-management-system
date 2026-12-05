package schedule

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Person is someone on the schedule. Managers see hours only: nothing here is pay.
type Person struct {
	UserID         uuid.UUID `json:"userId"`
	Name           string    `json:"name"`
	Team           string    `json:"team"`
	Kind           string    `json:"kind"`
	Label          string    `json:"label"`
	MaxWeekMinutes int       `json:"maxWeekMinutes"`
	FreeDays       []int16   `json:"freeDays"`
	WeekMinutes    int       `json:"weekMinutes"`
	AtLimit        bool      `json:"atLimit"`
	pastCleans     int
}

// Leave is a request for days off.
type Leave struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"userId"`
	Name          string     `json:"name"`
	FirstDay      string     `json:"firstDay"`
	LastDay       string     `json:"lastDay"`
	Note          string     `json:"note"`
	State         string     `json:"state"`
	CoverID       *uuid.UUID `json:"coverUserId"`
	CoverName     string     `json:"coverName"`
	DeclineReason string     `json:"declineReason"`
	CreatedAt     time.Time  `json:"createdAt"`
}

func (l Leave) covers(day string) bool { return l.FirstDay <= day && day <= l.LastDay }

// DayLoad is what drives a day's housekeeping need.
type DayLoad struct {
	Arrivals         int  `json:"arrivals"`
	Departures       int  `json:"departures"`
	CleanMinutes     int  `json:"cleanMinutes"`
	OccupancyPercent int  `json:"occupancyPercent"`
	NeedSet          bool `json:"needSet"`
}

// Fix is the one suggested change for a day that is short, waits on leave or has hours to spare.
type Fix struct {
	Day        string      `json:"day"`
	Team       string      `json:"team"`
	Kind       string      `json:"kind"` // short, leave, extra
	Start      int         `json:"start"`
	End        int         `json:"end"`
	Minutes    int         `json:"minutes"`
	LeaveID    *uuid.UUID  `json:"leaveId,omitempty"`
	Suggestion *Suggestion `json:"suggestion"`
}

// Suggestion names who would do what. ShiftID is set when an existing shift changes.
type Suggestion struct {
	UserID  uuid.UUID  `json:"userId"`
	Name    string     `json:"name"`
	Kind    string     `json:"kind"`
	Start   int        `json:"start"`
	End     int        `json:"end"`
	ShiftID *uuid.UUID `json:"shiftId,omitempty"`
}

// Week is the schedule for seven days from a Monday, worked out in full.
type Week struct {
	Start          string                      `json:"start"`
	Days           []string                    `json:"days"`
	BudgetMinutes  int                         `json:"budgetMinutes"`
	PlannedMinutes int                         `json:"plannedMinutes"`
	NightOnCall    string                      `json:"nightOnCall"`
	Published      bool                        `json:"published"`
	PublishedAt    *time.Time                  `json:"publishedAt"`
	Changed        bool                        `json:"changed"`
	People         []Person                    `json:"people"`
	Shifts         []Shift                     `json:"shifts"`
	Leave          []Leave                     `json:"leave"`
	Load           map[string]DayLoad          `json:"load"`
	Cover          map[string]map[string]Cover `json:"cover"`
	Fixes          []Fix                       `json:"fixes"`
	need           map[string]map[string][]Block
	published      []Shift
}

const day = time.DateOnly

func addDays(d string, n int) string {
	t, _ := time.Parse(day, d)
	return t.AddDate(0, 0, n).Format(day)
}

func weekStartOf(d string) string {
	t, _ := time.Parse(day, d)
	return t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7)).Format(day)
}

func isoWeekday(d string) int16 {
	t, _ := time.Parse(day, d)
	return int16((int(t.Weekday())+6)%7 + 1)
}

// loadWeek reads everything one week needs and works the cover out.
func loadWeek(ctx context.Context, tx pgx.Tx, property uuid.UUID, start string) (*Week, error) {
	end := addDays(start, 6)
	w := &Week{Start: start, Load: map[string]DayLoad{}, Cover: map[string]map[string]Cover{}, Fixes: []Fix{},
		need: map[string]map[string][]Block{}, Shifts: []Shift{}, Leave: []Leave{}, People: []Person{}}
	for i := range 7 {
		w.Days = append(w.Days, addDays(start, i))
	}
	if err := tx.QueryRow(ctx, `select coalesce(max(s.budget_minutes), 0), coalesce(max(u.name), '') from schedule_setting s
		left join app_user u on u.id = s.night_user_id where s.property_id = $1`, property).Scan(&w.BudgetMinutes, &w.NightOnCall); err != nil {
		return nil, err
	}
	var err error
	if w.People, err = loadPeople(ctx, tx, property); err != nil {
		return nil, err
	}
	if w.Shifts, err = loadShifts(ctx, tx, property, start, end); err != nil {
		return nil, err
	}
	if w.Leave, err = loadLeave(ctx, tx, property, start, end); err != nil {
		return nil, err
	}
	var snapshot []byte
	err = tx.QueryRow(ctx, `select published_at, shifts from schedule_week where property_id = $1 and week_start = $2`, property, start).Scan(&w.PublishedAt, &snapshot)
	switch {
	case err == nil:
		w.Published = true
		if err := json.Unmarshal(snapshot, &w.published); err != nil {
			return nil, err
		}
	case err != pgx.ErrNoRows:
		return nil, err
	}
	if err := loadNeed(ctx, tx, property, w); err != nil {
		return nil, err
	}
	w.compute()
	return w, nil
}

func loadPeople(ctx context.Context, tx pgx.Tx, property uuid.UUID) ([]Person, error) {
	rows, err := tx.Query(ctx, `select sp.user_id, u.name, sp.team, sp.kind, sp.label, sp.max_week_minutes, sp.free_days,
		  (select count(*) from housekeeping_task t where t.assigned_to = sp.user_id and t.property_id = sp.property_id and t.done_at is not null)
		from schedule_person sp join app_user u on u.id = sp.user_id
		where sp.property_id = $1 and exists (select 1 from membership m where m.user_id = sp.user_id and m.organization_id = sp.organization_id
		  and m.status = 'active' and (m.property_id is null or m.property_id = sp.property_id))
		order by sp.team = 'front_desk', sp.label <> '', u.name`, property)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Person, error) {
		var p Person
		err := r.Scan(&p.UserID, &p.Name, &p.Team, &p.Kind, &p.Label, &p.MaxWeekMinutes, &p.FreeDays, &p.pastCleans)
		return p, err
	})
}

func loadShifts(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to string) ([]Shift, error) {
	rows, err := tx.Query(ctx, `select id, user_id, day::text, start_minute, end_minute, team from schedule_shift
		where property_id = $1 and day between $2 and $3 order by day, start_minute, created_at, id`, property, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Shift, error) {
		var s Shift
		err := r.Scan(&s.ID, &s.UserID, &s.Day, &s.Start, &s.End, &s.Team)
		return s, err
	})
}

const leaveCols = `l.id, l.user_id, u.name, l.first_day::text, l.last_day::text, l.note, l.state, l.cover_user_id, coalesce(c.name, ''), l.decline_reason, l.created_at`

func scanLeave(r pgx.CollectableRow) (Leave, error) {
	var l Leave
	err := r.Scan(&l.ID, &l.UserID, &l.Name, &l.FirstDay, &l.LastDay, &l.Note, &l.State, &l.CoverID, &l.CoverName, &l.DeclineReason, &l.CreatedAt)
	return l, err
}

func loadLeave(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to string) ([]Leave, error) {
	rows, err := tx.Query(ctx, `select `+leaveCols+` from schedule_leave l join app_user u on u.id = l.user_id
		left join app_user c on c.id = l.cover_user_id
		where l.property_id = $1 and l.state <> 'declined' and l.first_day <= $3 and l.last_day >= $2 order by l.first_day`, property, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanLeave)
}

// loadNeed reads the need set by hand and the bookings that drive the worked-out need.
func loadNeed(ctx context.Context, tx pgx.Tx, property uuid.UUID, w *Week) error {
	for _, d := range w.Days {
		w.need[d] = map[string][]Block{}
	}
	rows, err := tx.Query(ctx, `select day::text, team, start_minute, end_minute, people from schedule_need
		where property_id = $1 and day between $2 and $3 order by start_minute`, property, w.Days[0], w.Days[6])
	if err != nil {
		return err
	}
	set := map[string]map[string]bool{}
	for rows.Next() {
		var d, team string
		var b Block
		if err := rows.Scan(&d, &team, &b.Start, &b.End, &b.People); err != nil {
			return err
		}
		w.need[d][team] = append(w.need[d][team], b)
		if set[d] == nil {
			set[d] = map[string]bool{}
		}
		set[d][team] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	var rooms int
	if err := tx.QueryRow(ctx, `select count(*) from room where property_id = $1`, property).Scan(&rooms); err != nil {
		return err
	}
	// shortcut: a room type with no cleaning time set counts 30 minutes, until housekeeping records real times.
	rows, err = tx.Query(ctx, `select d::date::text,
		  count(*) filter (where lower(rr.stay) = d),
		  count(*) filter (where upper(rr.stay) = d),
		  coalesce(sum(coalesce(cm.minutes, 30)) filter (where upper(rr.stay) = d), 0),
		  count(*) filter (where rr.stay @> d::date)
		from generate_series($2::date, $3::date, interval '1 day') d
		join reservation_room rr on rr.active and (lower(rr.stay) = d or upper(rr.stay) = d or rr.stay @> d::date)
		join reservation r on r.id = rr.reservation_id and r.property_id = $1 and r.status not in ('cancelled', 'no_show')
		left join schedule_clean_minutes cm on cm.room_type_id = rr.room_type_id
		group by d`, property, w.Days[0], w.Days[6])
	if err != nil {
		return err
	}
	for rows.Next() {
		var d string
		var l DayLoad
		var occupied int
		if err := rows.Scan(&d, &l.Arrivals, &l.Departures, &l.CleanMinutes, &occupied); err != nil {
			return err
		}
		if rooms > 0 {
			l.OccupancyPercent = occupied * 100 / rooms
		}
		w.Load[d] = l
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, d := range w.Days {
		l := w.Load[d]
		l.NeedSet = set[d][Housekeeping]
		w.Load[d] = l
		if !set[d][Housekeeping] {
			per := 30
			if l.Departures > 0 {
				per = l.CleanMinutes / l.Departures
			}
			w.need[d][Housekeeping] = HousekeepingNeed(l.Departures, l.Arrivals, per)
		}
		if !set[d][FrontDesk] {
			w.need[d][FrontDesk] = FrontDeskNeed()
		}
	}
	return nil
}

// asked is who has leave waiting on a decision that day.
func (w *Week) asked(d string) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	for _, l := range w.Leave {
		if l.State == "asked" && l.covers(d) {
			out[l.UserID] = true
		}
	}
	return out
}

func (w *Week) onLeave(user uuid.UUID, d string) bool {
	return slices.ContainsFunc(w.Leave, func(l Leave) bool { return l.UserID == user && l.covers(d) })
}

func (w *Week) person(id uuid.UUID) *Person {
	for i := range w.People {
		if w.People[i].UserID == id {
			return &w.People[i]
		}
	}
	return nil
}

func (w *Week) compute() {
	w.PlannedMinutes = 0
	for i := range w.People {
		w.People[i].WeekMinutes = 0
	}
	for _, s := range w.Shifts {
		if s.UserID == nil || w.asked(s.Day)[*s.UserID] {
			continue
		}
		w.PlannedMinutes += s.minutes()
		if p := w.person(*s.UserID); p != nil {
			p.WeekMinutes += s.minutes()
		}
	}
	for i := range w.People {
		p := &w.People[i]
		p.AtLimit = p.MaxWeekMinutes > 0 && p.WeekMinutes >= p.MaxWeekMinutes
	}
	w.Changed = w.Published && !slices.EqualFunc(w.published, w.Shifts, func(a, b Shift) bool {
		return a.ID == b.ID && a.Day == b.Day && a.Start == b.Start && a.End == b.End && a.Team == b.Team &&
			(a.UserID == nil) == (b.UserID == nil) && (a.UserID == nil || *a.UserID == *b.UserID)
	})
	w.Fixes = []Fix{}
	for _, d := range w.Days {
		w.Cover[d] = map[string]Cover{}
		asked := w.asked(d)
		for _, team := range []string{Housekeeping, FrontDesk} {
			shifts := w.dayShifts(d, team)
			c := CoverFor(w.need[d][team], shifts, asked)
			w.Cover[d][team] = c
			w.Fixes = append(w.Fixes, w.fixes(d, team, c, shifts, asked)...)
		}
	}
}

func (w *Week) dayShifts(d, team string) []Shift {
	out := []Shift{}
	for _, s := range w.Shifts {
		if s.Day == d && s.Team == team {
			out = append(out, s)
		}
	}
	return out
}

func (w *Week) fixes(d, team string, c Cover, shifts []Shift, asked map[uuid.UUID]bool) []Fix {
	out := []Fix{}
	switch c.Status {
	case "short":
		g := c.Short[0]
		f := Fix{Day: d, Team: team, Kind: "short", Start: g.Start, End: g.End, Minutes: (g.End - g.Start) * g.Missing}
		f.Suggestion = w.best(d, team, g.Start, g.End, nil)
		out = append(out, f)
	case "leave":
		for _, s := range shifts {
			if s.UserID == nil || !asked[*s.UserID] {
				continue
			}
			f := Fix{Day: d, Team: team, Kind: "leave", Start: s.Start, End: s.End, Minutes: s.minutes()}
			for _, l := range w.Leave {
				if l.UserID == *s.UserID && l.State == "asked" && l.covers(d) {
					f.LeaveID = &l.ID
				}
			}
			f.Suggestion = w.best(d, team, s.Start, s.End, s.UserID)
			out = append(out, f)
		}
	case "extra":
		if team != Housekeeping {
			break // the desk's manager overlaps by design; only housekeeping hours to spare are worth a fix
		}
		f := Fix{Day: d, Team: team, Kind: "extra", Minutes: c.ExtraMinutes}
		// Shorten the shift of whoever has the most hours that week.
		var pick *Shift
		most := -1
		for i, s := range shifts {
			if s.UserID == nil || s.minutes() <= c.ExtraMinutes {
				continue
			}
			if p := w.person(*s.UserID); p != nil && p.WeekMinutes >= most {
				pick, most = &shifts[i], p.WeekMinutes
			}
		}
		if pick != nil {
			name := ""
			if p := w.person(*pick.UserID); p != nil {
				name = p.Name
			}
			f.Start, f.End = pick.Start, pick.End-c.ExtraMinutes
			f.Suggestion = &Suggestion{UserID: *pick.UserID, Name: name, Start: pick.Start, End: pick.End - c.ExtraMinutes, ShiftID: &pick.ID}
		}
		out = append(out, f)
	}
	return out
}

// Candidates are the people who could work from start to end on a day: not on leave, not already at
// work then, and for a casual only on a day they are free.
func (w *Week) Candidates(d string, start, end int, except *uuid.UUID) []Candidate {
	out := []Candidate{}
	for _, p := range w.People {
		if except != nil && p.UserID == *except || w.onLeave(p.UserID, d) {
			continue
		}
		if p.Kind == "casual" && !slices.Contains(p.FreeDays, isoWeekday(d)) {
			continue
		}
		free, clash := true, false
		for _, s := range w.Shifts {
			if s.UserID != nil && *s.UserID == p.UserID && s.Day == d {
				free = false
				clash = clash || s.Start < end && start < s.End
			}
		}
		if clash {
			continue
		}
		out = append(out, Candidate{UserID: p.UserID, Name: p.Name, Team: p.Team, Kind: p.Kind, FreeThatDay: free,
			MinutesLeft: p.MaxWeekMinutes - p.WeekMinutes, PastCleans: p.pastCleans})
	}
	return out
}

func (w *Week) best(d, team string, start, end int, except *uuid.UUID) *Suggestion {
	ranked := Rank(w.Candidates(d, start, end, except), team, end-start)
	if len(ranked) == 0 || ranked[0].Team != team {
		return nil
	}
	c := ranked[0]
	return &Suggestion{UserID: c.UserID, Name: c.Name, Kind: c.Kind, Start: start, End: end}
}
