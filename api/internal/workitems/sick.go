package workitems

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// defaultWeekMinutes is the limit when a person has no schedule row: 48 hours a week.
const defaultWeekMinutes = 2880

type planOff struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	From string    `json:"from"`
}

type planLimit struct {
	Name  string `json:"name"`
	Hours int    `json:"hours"`
	Limit int    `json:"limit"`
}

// staffToday marks who is off sick today (and from when) and who already works the weekly limit,
// so the plan can leave them out of rooms, and says both on the plan.
func staffToday(ctx context.Context, tx pgx.Tx, property uuid.UUID, l *loaded, team []Member) ([]Member, []planOff, []planLimit, error) {
	off, limits := []planOff{}, []planLimit{}
	sick := map[uuid.UUID]int{}
	rows, err := tx.Query(ctx, `select s.user_id, u.name, s.from_minute from staff_sick s join app_user u on u.id = s.user_id where s.property_id = $1 and s.day = $2::date order by u.name`, property, l.today)
	if err != nil {
		return team, off, limits, err
	}
	for rows.Next() {
		var id uuid.UUID
		var name string
		var from int
		if err := rows.Scan(&id, &name, &from); err != nil {
			rows.Close()
			return team, off, limits, err
		}
		sick[id] = from
		off = append(off, planOff{ID: id, Name: name, From: fmt.Sprintf("%02d:%02d", from/60, from%60)})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return team, off, limits, err
	}
	worked := map[uuid.UUID][2]int{} // minutes scheduled this ISO week, the limit
	rows, err = tx.Query(ctx, `select s.user_id, sum(s.end_minute - s.start_minute)::int, coalesce(max(p.max_week_minutes), $3)
		from schedule_shift s left join schedule_person p on p.property_id = s.property_id and p.user_id = s.user_id
		where s.property_id = $1 and s.user_id is not null and s.day >= date_trunc('week', $2::date)::date and s.day < date_trunc('week', $2::date)::date + 7
		group by s.user_id`, property, l.today, defaultWeekMinutes)
	if err != nil {
		return team, off, limits, err
	}
	for rows.Next() {
		var id uuid.UUID
		var m, max int
		if err := rows.Scan(&id, &m, &max); err != nil {
			rows.Close()
			return team, off, limits, err
		}
		worked[id] = [2]int{m, max}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return team, off, limits, err
	}
	out := make([]Member, len(team))
	copy(out, team)
	for i, m := range out {
		if from, ok := sick[m.ID]; ok {
			at, err := time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %02d:%02d", l.today, from/60, from%60), l.loc)
			if err != nil {
				return team, off, limits, err
			}
			out[i].OffAt = &at
		}
		if w, ok := worked[m.ID]; ok && w[0] >= w[1] && m.Role == access.Housekeeping && m.Status == "on_shift" {
			out[i].AtLimit = true
			limits = append(limits, planLimit{Name: m.Name, Hours: w[0] / 60, Limit: w[1] / 60})
		}
	}
	return out, off, limits, nil
}

// setSick marks a housekeeper off sick for today, from a time of the hotel's day (empty = the whole day).
func (h *handler) setSick(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		UserID uuid.UUID `json:"userId"`
		From   string    `json:"from"`
	}
	if !httpx.Decode(w, r, &in) || in.UserID == uuid.Nil {
		bad(w, "Choose a person.")
		return
	}
	from := 0
	if in.From != "" {
		t, err := time.Parse("15:04", in.From)
		if err != nil {
			bad(w, "Give the time like 12:00.")
			return
		}
		from = t.Hour()*60 + t.Minute()
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		l, err := load(r.Context(), tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		var name string
		if err := tx.QueryRow(r.Context(), `select u.name from app_user u join membership m on m.user_id = u.id where u.id = $1 and m.role = 'housekeeping' and (m.property_id = $2 or m.property_id is null)`, in.UserID, a.PropertyID).Scan(&name); err != nil {
			return errNotFound
		}
		if _, err := tx.Exec(r.Context(), `insert into staff_sick (organization_id, property_id, user_id, day, from_minute, created_by, created_at) values ($1, $2, $3, $4::date, $5, $6, $7)
			on conflict (property_id, user_id, day) do update set from_minute = excluded.from_minute, created_by = excluded.created_by, created_at = excluded.created_at`,
			a.OrgID, a.PropertyID, in.UserID, l.today, from, a.UserID, h.Clock()); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "team.sick", TargetType: "user", TargetID: in.UserID, TargetLabel: name, After: map[string]string{"day": l.today, "from": fmt.Sprintf("%02d:%02d", from/60, from%60)}})
	})
	if err == errNotFound {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// clearSick takes the sick mark off for today.
func (h *handler) clearSick(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		l, err := load(r.Context(), tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `delete from staff_sick where property_id = $1 and user_id = $2 and day = $3::date`, a.PropertyID, id, l.today); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "team.sick_cleared", TargetType: "user", TargetID: id, After: map[string]string{"day": l.today}})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
