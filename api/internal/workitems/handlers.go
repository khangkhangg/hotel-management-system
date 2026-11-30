package workitems

import (
	"errors"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/notify"
)

var errNotFound = errors.New("workitems: not found")
var errTaken = errors.New("workitems: taken")
var errPastTarget = errors.New("workitems: past target")

// Mount adds the Team Now routes.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	view, assign := access.TeamView, access.TeamAssign
	mux.HandleFunc("/api/team/now", httpx.Wrap(access.Require(d, view)(http.HandlerFunc(h.now))))
	mux.HandleFunc("/api/team/plan", httpx.Wrap(access.Require(d, view)(http.HandlerFunc(h.plan))))
	mux.HandleFunc("/api/team/plan/apply", httpx.Wrap(access.Require(d, assign)(http.HandlerFunc(h.applyPlan))))
	mux.HandleFunc("/api/team/sick", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: httpx.Wrap(access.Require(d, assign)(http.HandlerFunc(h.setSick)))}))
	mux.HandleFunc("/api/team/sick/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodDelete: httpx.Wrap(access.Require(d, assign)(http.HandlerFunc(h.clearSick)))}))
	mux.HandleFunc("/api/team/items/{kind}/{id}/{action}", httpx.Wrap(access.Require(d, view)(http.HandlerFunc(h.act))))
	mux.HandleFunc("/api/team/rooms/{id}/order", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  httpx.Wrap(access.Require(d, assign)(http.HandlerFunc(h.previewOrder))),
		http.MethodPost: httpx.Wrap(access.Require(d, assign)(http.HandlerFunc(h.setOrder))),
	}))
}

type handler struct{ httpx.Deps }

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

// visible keeps what the person may see: owners and managers everything, front desk only its own queue and no money.
func visible(a access.Actor, items []Item) []Item {
	var out []Item
	for _, it := range items {
		if a.Role != access.Owner && a.Role != access.Manager {
			if it.Role != access.FrontDesk {
				continue
			}
			it.Money = nil
		}
		if it.Kind == "alert" && it.Detail == "owner" && a.Role != access.Owner {
			continue
		}
		if it.Kind != "refund" { // an alert's detail is only a routing mark; a refund's is the reason, for the panel
			it.Detail = ""
		}
		out = append(out, it)
	}
	return out
}

type group struct {
	Role         access.Role `json:"role"`
	Items        []Item      `json:"items"`
	NobodyOnDuty bool        `json:"nobodyOnDuty"`
}

type roomJSON struct {
	RoomID      uuid.UUID `json:"roomId"`
	Number      string    `json:"number"`
	Type        string    `json:"type"`
	Arrival     string    `json:"arrival"`
	ReadyBy     *string   `json:"readyBy"`
	LateMinutes int       `json:"lateMinutes"`
	Cleaner     string    `json:"cleaner"`
	First       bool      `json:"first"`
}

func clock(t time.Time, loc *time.Location) string { return t.In(loc).Format("15:04") }

func (h *handler) now(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	now := h.Clock()
	var out struct {
		AsOf         time.Time      `json:"asOf"`
		Waiting      int            `json:"waiting"`
		PastTarget   int            `json:"pastTarget"`
		OnShift      int            `json:"onShift"`
		Scheduled    int            `json:"scheduled"`
		Groups       []group        `json:"groups"`
		Hidden       []string       `json:"hidden"`
		Rooms        []roomJSON     `json:"rooms"`
		Housekeepers []string       `json:"housekeepers"`
		Today        []Member       `json:"today"`
		Off          []string       `json:"off"`
		Office       []string       `json:"office"`
		Roles        map[string]int `json:"roles"`
	}
	out.AsOf, out.Groups, out.Rooms, out.Housekeepers, out.Today, out.Off, out.Office = now, []group{}, []roomJSON{}, []string{}, []Member{}, []string{}, []string{}
	out.Roles = map[string]int{}
	out.Hidden = []string{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		l, err := load(r.Context(), tx, a.PropertyID, now)
		if err != nil {
			return err
		}
		out.Hidden = append(out.Hidden, l.hidden...)
		team, err := roster.Today(r.Context(), tx, a.OrgID, a.PropertyID, now)
		if err != nil {
			return err
		}
		load := openLoad(l.items)
		items := visible(a, l.items)
		byRole := map[access.Role]*group{}
		for i := range items {
			it := &items[i]
			if it.Owner == nil {
				it.Suggested = suggest(*it, team, load)
				out.Waiting++
				out.Roles[string(it.Role)]++
				if it.PastTarget {
					out.PastTarget++
				}
			}
			g := byRole[it.Role]
			if g == nil {
				g = &group{Role: it.Role, Items: []Item{}, NobodyOnDuty: !slices.ContainsFunc(team, func(m Member) bool { return m.Role == it.Role && m.Status == "on_shift" })}
				byRole[it.Role] = g
			}
			g.Items = append(g.Items, *it)
		}
		for _, g := range byRole {
			out.Groups = append(out.Groups, *g)
		}
		order := func(r access.Role) int { return slices.Index([]access.Role{access.Manager, access.FrontDesk}, r) }
		sort.Slice(out.Groups, func(x, y int) bool {
			ox, oy := order(out.Groups[x].Role), order(out.Groups[y].Role)
			if ox < 0 {
				ox = 99
			}
			if oy < 0 {
				oy = 99
			}
			if ox != oy {
				return ox < oy
			}
			return out.Groups[x].Role < out.Groups[y].Role
		})

		for _, m := range team {
			switch m.Status {
			case "on_shift":
				out.OnShift++
				out.Scheduled++
				out.Today = append(out.Today, m)
				if m.Role == access.Housekeeping {
					out.Housekeepers = append(out.Housekeepers, m.Name)
				}
			case "starts":
				out.Scheduled++
				out.Today = append(out.Today, m)
			case "off":
				out.Off = append(out.Off, m.Name)
			case "office":
				out.Office = append(out.Office, m.Name)
			}
		}
		if a.Role != access.Owner && a.Role != access.Manager {
			return nil
		}
		jobs, err := roomJobs(r.Context(), tx, a.PropertyID, l)
		if err != nil {
			return err
		}
		for _, p := range plan(jobs, team, now) {
			if p.Ready != nil && p.late() == 0 {
				continue
			}
			rj := roomJSON{RoomID: p.Job.ID, Number: p.Job.Number, Type: p.Job.Type, Arrival: clock(p.Job.Arrival, l.loc), LateMinutes: p.late(), First: p.Job.First}
			if p.Ready != nil {
				s := clock(*p.Ready, l.loc)
				rj.ReadyBy, rj.Cleaner = &s, p.Cleaner.Name
			}
			out.Rooms = append(out.Rooms, rj)
		}
		return nil
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// closeReasons are the reasons a person can give for closing an item without a reply.
var closeReasons = []string{"phone", "in_person", "not_needed", "spam"}

func (h *handler) act(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	kind, action := r.PathValue("kind"), r.PathValue("action")
	id, err := uuid.Parse(r.PathValue("id"))
	if !slices.Contains(Kinds, kind) || err != nil || !slices.Contains([]string{"claim", "release", "assign", "take-over", "snooze", "close"}, action) {
		bad(w, "Check the item and the action.")
		return
	}
	if (action == "assign" || action == "take-over") && !access.Can(a.Role, access.TeamAssign) {
		httpx.Error(w, http.StatusForbidden, "forbidden", "Only an owner or manager can give an item to someone else.")
		return
	}
	var in struct {
		UserID  uuid.UUID `json:"userId"`
		Minutes int       `json:"minutes"`
		Reason  string    `json:"reason"`
		Note    string    `json:"note"`
		Draft   string    `json:"draft"`
	}
	if action == "assign" && (!httpx.Decode(w, r, &in) || in.UserID == uuid.Nil) {
		if in.UserID == uuid.Nil {
			bad(w, "Choose who gets the item.")
		}
		return
	}
	if len([]rune(in.Note)) > 300 || len([]rune(in.Draft)) > 2000 {
		bad(w, "Keep the message under 300 characters and the draft under 2000.")
		return
	}
	if action == "snooze" || action == "close" {
		if !httpx.Decode(w, r, &in) {
			return
		}
		if action == "snooze" && in.Minutes != 30 && in.Minutes != 60 || action == "close" && !slices.Contains(closeReasons, in.Reason) {
			bad(w, "Choose how long to snooze, or why to close.")
			return
		}
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		l, err := load(r.Context(), tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		var it *Item
		for _, x := range visible(a, l.items) {
			if x.Kind == kind && x.ID == id.String() {
				it = &x
			}
		}
		if it == nil {
			return errNotFound
		}
		var before *uuid.UUID
		if it.Owner != nil {
			before = &it.Owner.ID
		}
		var after *uuid.UUID
		switch action {
		case "claim":
			if before != nil && *before != a.UserID {
				return errTaken
			}
			after = &a.UserID
		case "release":
			if before != nil && *before != a.UserID && !access.Can(a.Role, access.TeamAssign) {
				return errTaken
			}
		case "assign":
			var n int
			if err := tx.QueryRow(r.Context(), `select count(*) from membership where organization_id = $1 and user_id = $2 and (property_id = $3 or property_id is null) and role <> 'kitchen'`,
				a.OrgID, in.UserID, a.PropertyID).Scan(&n); err != nil {
				return err
			}
			if n == 0 {
				return errNotFound
			}
			after = &in.UserID
		case "take-over":
			after = &a.UserID
		case "snooze", "close":
			if before != nil && *before != a.UserID && !access.Can(a.Role, access.TeamAssign) {
				return errTaken
			}
			now := h.Clock()
			var until, closed *time.Time
			if action == "snooze" {
				if it.PastTarget {
					return errPastTarget
				}
				u := now.Add(time.Duration(in.Minutes) * time.Minute)
				if it.Due != nil && it.Due.Before(u) {
					u = *it.Due // it comes back before its target, never after
				}
				until = &u
			} else {
				closed = &now
			}
			// a snooze keeps an earlier close, a close ends any snooze
			if _, err := tx.Exec(r.Context(), `
				insert into work_item_state (organization_id, property_id, kind, subject_id, snoozed_until, closed_at, updated_at)
				values ($1, $2, $3, $4, $5, $6, $7)
				on conflict (property_id, kind, subject_id) do update set snoozed_until = excluded.snoozed_until,
					closed_at = coalesce(excluded.closed_at, work_item_state.closed_at), updated_at = excluded.updated_at`,
				a.OrgID, a.PropertyID, kind, id, until, closed, now); err != nil {
				return err
			}
			return audit.Record(r.Context(), tx, audit.Entry{Action: "team." + action, TargetType: "work_item", TargetID: id,
				TargetLabel: kind + " " + it.Subject,
				After:       map[string]any{"reason": in.Reason, "minutes": in.Minutes}})
		}
		// The database decides: a claim only lands while nobody else holds the item, so two people clicking at once cannot both win.
		tag, err := tx.Exec(r.Context(), `
			insert into work_item_state (organization_id, property_id, kind, subject_id, owner_id, claimed_at, updated_at)
			values ($1, $2, $3, $4, $5, case when $5::uuid is null then null else $6::timestamptz end, $6)
			on conflict (property_id, kind, subject_id) do update set owner_id = excluded.owner_id, claimed_at = excluded.claimed_at, updated_at = excluded.updated_at
			where $7::boolean = false or work_item_state.owner_id is null or work_item_state.owner_id = excluded.owner_id`,
			a.OrgID, a.PropertyID, kind, id, after, h.Clock(), action == "claim")
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errTaken
		}
		if action == "assign" {
			var giver string
			if _, err := tx.Exec(r.Context(), `update work_item_state set give_note = $4, draft = $5 where property_id = $1 and kind = $2 and subject_id = $3`,
				a.PropertyID, kind, id, in.Note, in.Draft); err != nil {
				return err
			}
			if err := tx.QueryRow(r.Context(), `select name from app_user where id = $1`, a.UserID).Scan(&giver); err != nil {
				return err
			}
			if err := notify.Send(r.Context(), tx, notify.Input{OrgID: a.OrgID, PropertyID: a.PropertyID, ToUser: &in.UserID, Level: notify.ActionNeeded,
				Key: "workitem:" + kind + "/" + id.String() + ":give", Title: giver + " gave you an item", Body: strings.TrimSpace(it.Subject + ". " + in.Note), ActionURL: "/inbox"}); err != nil {
				return err
			}
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "team." + strings.ReplaceAll(action, "-", "_"),
			TargetType: "work_item", TargetID: id, TargetLabel: kind + " " + it.Subject,
			Before: map[string]any{"owner": before}, After: map[string]any{"owner": after}})
	})
	switch {
	case errors.Is(err, errNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.Is(err, errPastTarget):
		httpx.Error(w, http.StatusConflict, "past_target", "This item is past its target, so it cannot be snoozed.")
	case errors.Is(err, errTaken):
		httpx.Error(w, http.StatusConflict, "taken", "Someone else already has this item.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

// orderAt works out the cleaning plan for the property, with one room forced first or not.
func (h *handler) orderPlans(r *http.Request, a access.Actor, room uuid.UUID, first *bool) (before, after []roomPlan, l *loaded, err error) {
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		now := h.Clock()
		if l, err = load(r.Context(), tx, a.PropertyID, now); err != nil {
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
		if !slices.ContainsFunc(jobs, func(j roomJob) bool { return j.ID == room }) {
			return errNotFound
		}
		before = plan(slices.Clone(jobs), team, now)
		if first != nil {
			for i := range jobs {
				if jobs[i].ID == room {
					jobs[i].First = *first
				}
			}
			after = plan(jobs, team, now)
		}
		return nil
	})
	return
}

func (h *handler) previewOrder(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	room, err := uuid.Parse(r.PathValue("id"))
	if !ok || err != nil {
		if ok {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		}
		return
	}
	yes := true
	before, after, l, err := h.orderPlans(r, a, room, &yes)
	if errors.Is(err, errNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	} else if err != nil {
		httpx.InternalError(w, err)
		return
	}
	type back struct {
		Number  string `json:"number"`
		Minutes int    `json:"minutes"`
	}
	out := struct {
		Number    string  `json:"number"`
		ReadyBy   *string `json:"readyBy"`
		MovesBack []back  `json:"movesBack"`
	}{MovesBack: []back{}}
	was := map[uuid.UUID]roomPlan{}
	for _, p := range before {
		was[p.Job.ID] = p
	}
	for _, p := range after {
		if p.Job.ID == room {
			out.Number = p.Job.Number
			if p.Ready != nil {
				s := clock(*p.Ready, l.loc)
				out.ReadyBy = &s
			}
		} else if old := was[p.Job.ID]; p.Ready != nil && old.Ready != nil && p.Ready.After(*old.Ready) {
			out.MovesBack = append(out.MovesBack, back{p.Job.Number, int(p.Ready.Sub(*old.Ready) / time.Minute)})
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) setOrder(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	room, err := uuid.Parse(r.PathValue("id"))
	if !ok || err != nil {
		if ok {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		}
		return
	}
	var in struct {
		First bool `json:"first"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var number string
		if err := tx.QueryRow(r.Context(), `select number from room where id = $1 and property_id = $2`, room, a.PropertyID).Scan(&number); err != nil {
			return errNotFound
		}
		if _, err := tx.Exec(r.Context(), `
			insert into room_order (organization_id, property_id, room_id, first, updated_at) values ($1, $2, $3, $4, $5)
			on conflict (property_id, room_id) do update set first = excluded.first, updated_at = excluded.updated_at`,
			a.OrgID, a.PropertyID, room, in.First, h.Clock()); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "team.room_order", TargetType: "room", TargetID: room, TargetLabel: number, After: map[string]any{"first": in.First}})
	})
	switch {
	case errors.Is(err, errNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}
