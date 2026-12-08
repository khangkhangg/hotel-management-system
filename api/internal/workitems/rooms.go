package workitems

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/access"
)

// cleanMinutes is the time a room takes until the cleaning times are learned from real tasks.
// shortcut: one flat figure for every room type, replace when tasks record a start time.
const cleanMinutes = 30

// defaultArrival is used when the guest gave no arrival time.
const defaultArrival = "14:00"

type roomJob struct {
	ID       uuid.UUID
	Number   string
	Type     string
	Arrival  time.Time
	First    bool
	Assigned *uuid.UUID
	GuestIn  bool // the guest who leaves today is still checked in
}

type roomPlan struct {
	Job     roomJob
	Cleaner *Member
	Ready   *time.Time
}

// plan puts the rooms in cleaning order and gives each to a housekeeper on shift: the one already assigned,
// else the one who finishes earliest. Without housekeepers there are no ready times.
func plan(jobs []roomJob, team []Member, now time.Time) []roomPlan {
	var cleaners []Member
	for _, m := range team {
		if m.Role == access.Housekeeping && m.Status == "on_shift" && (m.OffAt == nil || now.Before(*m.OffAt)) {
			cleaners = append(cleaners, m)
		}
	}
	// Someone who already works the weekly limit only gets rooms when nobody else is on.
	if rested := slices.DeleteFunc(slices.Clone(cleaners), func(m Member) bool { return m.AtLimit }); len(rested) > 0 {
		cleaners = rested
	}
	sort.SliceStable(jobs, func(a, b int) bool {
		x, y := jobs[a], jobs[b]
		switch {
		case x.First != y.First:
			return x.First
		case !x.Arrival.Equal(y.Arrival):
			return x.Arrival.Before(y.Arrival)
		}
		return x.Number < y.Number
	})
	free := make([]time.Time, len(cleaners))
	for i := range free {
		free[i] = now
	}
	out := make([]roomPlan, 0, len(jobs))
	for _, j := range jobs {
		p := roomPlan{Job: j}
		if len(cleaners) > 0 {
			c := slices.IndexFunc(cleaners, func(m Member) bool { return j.Assigned != nil && m.ID == *j.Assigned })
			if c < 0 {
				for i := range cleaners {
					// A cleaner who goes off sick at a set time only takes a room they can finish by then.
					fits := cleaners[i].OffAt == nil || !free[i].Add(cleanMinutes*time.Minute).After(*cleaners[i].OffAt)
					if fits && (c < 0 || free[i].Before(free[c])) {
						c = i
					}
				}
			}
			if c >= 0 {
				free[c] = free[c].Add(cleanMinutes * time.Minute)
				ready := free[c]
				p.Cleaner, p.Ready = &cleaners[c], &ready
			}
		}
		out = append(out, p)
	}
	return out
}

func (p roomPlan) late() int {
	if p.Ready == nil || !p.Ready.After(p.Job.Arrival) {
		return 0
	}
	return int(p.Ready.Sub(p.Job.Arrival) / time.Minute)
}

// roomJobs lists the dirty rooms with an open cleaning task today and a guest arriving today.
func roomJobs(ctx context.Context, tx pgx.Tx, property uuid.UUID, l *loaded) ([]roomJob, error) {
	rows, err := tx.Query(ctx, `
		select distinct on (rm.id) rm.id, rm.number, rt.name, coalesce(sr.arrival_time, ''), t.assigned_to,
			exists (select 1 from reservation_room g join reservation gv on gv.id = g.reservation_id where g.room_id = rm.id and g.active and gv.status = 'checked_in' and upper(g.stay) = $2::date)
		from reservation_room x
		join reservation rv on rv.id = x.reservation_id
		join room rm on rm.id = x.room_id
		join room_type rt on rt.id = rm.room_type_id
		join housekeeping_task t on t.room_id = rm.id and t.date = $2::date and t.status <> 'done' and t.kind <> 'meter_read'
		left join stay_registration sr on sr.reservation_id = rv.id
		where rm.property_id = $1 and x.active and rv.status in ('confirmed', 'pending') and lower(x.stay) = $2::date and not exists (select 1 from maintenance_ticket mt where mt.room_id = rm.id and mt.status <> 'done' and mt.blocks_from <= $2::date and mt.blocks_to > $2::date)
		order by rm.id, nullif(sr.arrival_time, '')`, property, l.today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []roomJob
	for rows.Next() {
		var j roomJob
		var at string
		if err := rows.Scan(&j.ID, &j.Number, &j.Type, &at, &j.Assigned, &j.GuestIn); err != nil {
			return nil, err
		}
		if _, err := time.Parse("15:04", at); err != nil {
			at = defaultArrival
		}
		j.Arrival, _ = time.ParseInLocation("2006-01-02 15:04", l.today+" "+at, l.loc)
		j.First = l.rooms[j.ID] > 0
		out = append(out, j)
	}
	return out, rows.Err()
}
