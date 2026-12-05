package workitems

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type planRoom struct {
	RoomID      uuid.UUID `json:"roomId"`
	Number      string    `json:"number"`
	Arrival     string    `json:"arrival"`
	ReadyBy     string    `json:"readyBy"`
	LateMinutes int       `json:"lateMinutes"`
	GuestIn     bool      `json:"guestIn"`
}

type planLane struct {
	ID       uuid.UUID  `json:"id"`
	Name     string     `json:"name"`
	Minutes  int        `json:"minutes"`
	Finishes string     `json:"finishes"`
	Rooms    []planRoom `json:"rooms"`
}

// dayPlan builds today's cleaning plan for the property: each cleaner's rooms in order, and the rooms nobody can clean.
func (h *handler) dayPlan(r *http.Request, a access.Actor, give bool) (out struct {
	AsOf      string      `json:"asOf"`
	Applied   bool        `json:"applied"`
	Cleaners  int         `json:"cleaners"` // housekeepers on shift, so an empty plan can say why
	Lanes     []planLane  `json:"lanes"`
	NoCleaner []planRoom  `json:"noCleaner"`
	Off       []planOff   `json:"off"`
	AtLimit   []planLimit `json:"atLimit"`
}, given []string, err error) {
	out.Lanes, out.NoCleaner = []planLane{}, []planRoom{}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		now := h.Clock()
		l, err := load(r.Context(), tx, a.PropertyID, now)
		if err != nil {
			return err
		}
		team, err := roster.Today(r.Context(), tx, a.OrgID, a.PropertyID, now)
		if err != nil {
			return err
		}
		jobs, err := roomJobs(r.Context(), tx, a.PropertyID, l)
		if err != nil {
			return err
		}
		for _, m := range team {
			if m.Role == access.Housekeeping && m.Status == "on_shift" {
				out.Cleaners++
			}
		}
		var off []planOff
		var limits []planLimit
		if team, off, limits, err = staffToday(r.Context(), tx, a.PropertyID, l, team); err != nil {
			return err
		}
		out.Off, out.AtLimit = off, limits
		out.AsOf = clock(now, l.loc)
		out.Applied = len(jobs) > 0
		lane := map[uuid.UUID]int{}
		for _, p := range plan(jobs, team, now) {
			pr := planRoom{RoomID: p.Job.ID, Number: p.Job.Number, Arrival: clock(p.Job.Arrival, l.loc), LateMinutes: p.late(), GuestIn: p.Job.GuestIn}
			if p.Cleaner == nil {
				out.Applied = false
				out.NoCleaner = append(out.NoCleaner, pr)
				continue
			}
			if p.Job.Assigned == nil {
				out.Applied = false
				if give {
					if _, err := tx.Exec(r.Context(), `update housekeeping_task set assigned_to = $3 where room_id = $1 and date = $2 and status <> 'done' and kind <> 'meter_read' and assigned_to is null`, p.Job.ID, l.today, p.Cleaner.ID); err != nil {
						return err
					}
					given = append(given, p.Cleaner.Name)
				}
			}
			pr.ReadyBy = clock(*p.Ready, l.loc)
			i, ok := lane[p.Cleaner.ID]
			if !ok {
				i = len(out.Lanes)
				lane[p.Cleaner.ID] = i
				out.Lanes = append(out.Lanes, planLane{ID: p.Cleaner.ID, Name: p.Cleaner.Name, Rooms: []planRoom{}})
			}
			out.Lanes[i].Rooms = append(out.Lanes[i].Rooms, pr)
			out.Lanes[i].Minutes += cleanMinutes
			out.Lanes[i].Finishes = pr.ReadyBy
		}
		if give && len(given) > 0 {
			return audit.Record(r.Context(), tx, audit.Entry{Action: "team.plan_applied", TargetType: "property", TargetID: a.PropertyID, TargetLabel: "Today's plan", After: map[string]any{"rooms": len(given)}})
		}
		return nil
	})
	return
}

func (h *handler) plan(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out, _, err := h.dayPlan(r, a, false)
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) applyPlan(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	_, given, err := h.dayPlan(r, a, true)
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"given": len(given)})
}
