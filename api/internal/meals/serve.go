package meals

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/httpx"
)

type servingDish struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Portions int       `json:"portions"`
	Served   int       `json:"served"`

	included, ordered int
}

// kitchenServing is what 1 room of a stay has at 1 meal, and whether it was ticked.
type kitchenServing struct {
	Stay      uuid.UUID        `json:"stay"`
	Room      string           `json:"room"`
	Status    string           `json:"status"` // waiting, served or no_show
	By        string           `json:"by"`
	Dishes    []*servingDish   `json:"dishes"`
	NotAsked  int              `json:"notAsked"`
	Allergies []kitchenAllergy `json:"allergies"`
}

type kitchenClosed struct {
	Kind     string    `json:"kind"`
	By       string    `json:"by"`
	At       time.Time `json:"at"`
	WalkIns  int       `json:"walkIns"`
	LeftOver *int      `json:"leftOver"`
}

// servingRows are the rooms with something to serve at a meal, in room order. Waiting orders are left out.
func servingRows(ctx context.Context, tx pgx.Tx, property uuid.UUID, date time.Time, slot string) ([]*kitchenServing, error) {
	all, err := portions(ctx, tx, property, date, date, nil)
	if err != nil {
		return nil, err
	}
	names, err := dishNames(ctx, tx, property)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(all, func(x, y portion) int { return strings.Compare(x.Room, y.Room) })
	out := []*kitchenServing{}
	for _, p := range all {
		if p.Slot != slot || p.Included+p.Ordered == 0 {
			continue
		}
		i := slices.IndexFunc(out, func(r *kitchenServing) bool { return r.Stay == p.Reservation && r.Room == p.Room })
		if i < 0 {
			i, out = len(out), append(out, &kitchenServing{Stay: p.Reservation, Room: p.Room, Status: "waiting", Dishes: []*servingDish{}, Allergies: []kitchenAllergy{}})
		}
		j := slices.IndexFunc(out[i].Dishes, func(d *servingDish) bool { return d.ID == p.Dish })
		if j < 0 {
			j, out[i].Dishes = len(out[i].Dishes), append(out[i].Dishes, &servingDish{ID: p.Dish, Name: names[p.Dish]})
		}
		d := out[i].Dishes[j]
		d.included, d.ordered, d.Portions = d.included+p.Included, d.ordered+p.Ordered, d.Portions+p.Included+p.Ordered
	}
	rows, err := tx.Query(ctx, `select s.reservation_id, s.room, s.dish_id, s.portions, s.no_show, u.name from meal_served s join app_user u on u.id = s.served_by
		where s.property_id = $1 and s.date = $2 and s.slot = $3`, property, date, slot)
	if err != nil {
		return nil, err
	}
	var stay, dish uuid.UUID
	var room, by string
	var n int
	var noShow bool
	_, err = pgx.ForEachRow(rows, []any{&stay, &room, &dish, &n, &noShow, &by}, func() error {
		for _, r := range out {
			if r.Stay != stay || r.Room != room {
				continue
			}
			r.Status, r.By = "served", by
			if noShow {
				r.Status = "no_show"
			}
			for _, d := range r.Dishes {
				if d.ID == dish {
					d.Served = n
				}
			}
		}
		return nil
	})
	for _, r := range out {
		slices.SortFunc(r.Dishes, func(x, y *servingDish) int { return cmp.Compare(x.Name, y.Name) })
	}
	return out, err
}

func closedMeal(ctx context.Context, tx pgx.Tx, property uuid.UUID, date time.Time, slot string) (*kitchenClosed, error) {
	rows, err := tx.Query(ctx, `select c.kind, u.name, c.closed_at, c.walk_ins, c.left_over from meal_close c join app_user u on u.id = c.closed_by
		where c.property_id = $1 and c.date = $2 and c.slot = $3`, property, date, slot)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[kitchenClosed])
	if err != nil || len(all) == 0 {
		return nil, err
	}
	return &all[0], nil
}

func (h *handler) mountServe(mux *http.ServeMux) {
	route := func(method, path string, p access.Permission, f http.HandlerFunc) {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{method: httpx.Wrap(access.Require(h.Deps, p)(f))}))
	}
	// every role that may view the kitchen may tick a room, because the desk and the kitchen both serve
	route(http.MethodPost, "/api/meals/serve", access.KitchenView, h.serve)
	route(http.MethodPost, "/api/meals/no-show", access.KitchenView, h.noShow)
	route(http.MethodPost, "/api/meals/undo", access.KitchenView, h.undo)
	route(http.MethodPost, "/api/meals/close", access.KitchenClose, h.closeMeal)
	route(http.MethodGet, "/api/meals/history", access.KitchenView, h.history)
}

type mealKey struct {
	Date string `json:"date"`
	Slot string `json:"slot"`
}

// started reads the date and meal time, and refuses a meal of a later day.
func (h *handler) started(ctx context.Context, tx pgx.Tx, property uuid.UUID, k mealKey) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, k.Date)
	if err != nil || !slices.Contains(slotOrder, k.Slot) {
		return date, bad("Choose a date and a meal time.")
	}
	var today time.Time
	if err := tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date from property where id = $1`, property, h.Clock()).Scan(&today); err != nil {
		return date, err
	}
	if date.After(today) {
		return date, bad("This meal has not started yet.")
	}
	return date, nil
}

type tickInput struct {
	mealKey
	Stay   uuid.UUID `json:"stay"`
	Room   *string   `json:"room"` // nil is every room of the stay
	Dishes []struct {
		DishID   uuid.UUID `json:"dishId"`
		Portions int       `json:"portions"`
	} `json:"dishes"` // empty is everything booked
}

func (h *handler) serve(w http.ResponseWriter, r *http.Request)  { h.mark(w, r, false) }
func (h *handler) noShow(w http.ResponseWriter, r *http.Request) { h.mark(w, r, true) }

func (h *handler) mark(w http.ResponseWriter, r *http.Request, noShow bool) {
	var in tickInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		date, err := h.started(ctx, tx, a.PropertyID, in.mealKey)
		if err != nil {
			return err
		}
		all, err := servingRows(ctx, tx, a.PropertyID, date, in.Slot)
		if err != nil {
			return err
		}
		rooms := slices.DeleteFunc(all, func(s *kitchenServing) bool { return s.Stay != in.Stay || in.Room != nil && s.Room != *in.Room })
		if len(rooms) == 0 {
			return bad("Nothing is booked for this room at this meal.")
		}
		part := map[uuid.UUID]int{}
		if !noShow && len(in.Dishes) > 0 {
			total := 0
			for _, d := range in.Dishes {
				i := slices.IndexFunc(rooms[0].Dishes, func(x *servingDish) bool { return x.ID == d.DishID })
				if len(rooms) > 1 || i < 0 || d.Portions < 0 || d.Portions > rooms[0].Dishes[i].Portions {
					return bad("Served cannot be more than what is booked for the room.")
				}
				part[d.DishID], total = d.Portions, total+d.Portions
			}
			if total == 0 {
				return bad("Nothing served. Use No-show instead.")
			}
		}
		by := rooms[0].By
		rooms = slices.DeleteFunc(rooms, func(s *kitchenServing) bool { return s.Status != "waiting" })
		if len(rooms) == 0 {
			return refusal{http.StatusConflict, "already_marked", by + " already marked this room. Undo it first to change it."}
		}
		var served []uuid.UUID
		for _, room := range rooms {
			for _, d := range room.Dishes {
				n := d.Portions
				switch {
				case noShow:
					n = 0
				case len(part) > 0:
					n = part[d.ID]
				}
				tag, err := tx.Exec(ctx, `insert into meal_served (organization_id, property_id, reservation_id, date, slot, room, dish_id, portions, no_show, served_by, served_at)
					values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) on conflict do nothing`, a.OrgID, a.PropertyID, room.Stay, date, in.Slot, room.Room, d.ID, n, noShow, a.UserID, h.Clock())
				if err != nil {
					return err
				}
				if tag.RowsAffected() == 0 {
					return refusal{http.StatusConflict, "already_marked", "Someone else just marked this room. Load the meal again."}
				}
				if n > 0 {
					served = append(served, d.ID)
				}
			}
		}
		_, err = tx.Exec(ctx, `update meal_order set status = 'served' where property_id = $1 and reservation_id = $2 and date = $3 and slot = $4
			and dish_id = any($5) and status = 'ordered'`, a.PropertyID, in.Stay, date, in.Slot, served)
		return err
	}, func() { w.WriteHeader(http.StatusNoContent) })
}

func (h *handler) undo(w http.ResponseWriter, r *http.Request) {
	var in tickInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		date, err := h.started(ctx, tx, a.PropertyID, in.mealKey)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from meal_served where property_id = $1 and reservation_id = $2 and date = $3 and slot = $4 and ($5::text is null or room = $5)`,
			a.PropertyID, in.Stay, date, in.Slot, in.Room); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update meal_order o set status = 'ordered' where property_id = $1 and reservation_id = $2 and date = $3 and slot = $4 and status = 'served'
			and not exists (select 1 from meal_served s where s.reservation_id = o.reservation_id and s.date = o.date and s.slot = o.slot and s.dish_id = o.dish_id and s.portions > 0)`,
			a.PropertyID, in.Stay, date, in.Slot)
		return err
	}, func() { w.WriteHeader(http.StatusNoContent) })
}

// closeMeal records what went out for a whole meal. It changes no bill and no room's tick.
func (h *handler) closeMeal(w http.ResponseWriter, r *http.Request) {
	var in struct {
		mealKey
		Kind     string `json:"kind"`
		WalkIns  int    `json:"walkIns"`
		LeftOver *int   `json:"leftOver"`
		Dishes   []struct {
			DishID uuid.UUID `json:"dishId"`
			Served int       `json:"served"`
		} `json:"dishes"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		date, err := h.started(ctx, tx, a.PropertyID, in.mealKey)
		if err != nil {
			return err
		}
		outOfRange := func(n int) bool { return n < 0 || n > 100000 }
		if in.Kind != "counted" && in.Kind != "as_booked" || outOfRange(in.WalkIns) || in.LeftOver != nil && outOfRange(*in.LeftOver) {
			return bad("Check the numbers and try again.")
		}
		rooms, err := servingRows(ctx, tx, a.PropertyID, date, in.Slot)
		if err != nil {
			return err
		}
		booked := map[uuid.UUID][2]int{}
		for _, room := range rooms {
			for _, d := range room.Dishes {
				booked[d.ID] = [2]int{booked[d.ID][0] + d.included, booked[d.ID][1] + d.ordered}
			}
		}
		served := map[uuid.UUID]int{}
		if in.Kind == "as_booked" {
			for dish, n := range booked {
				served[dish] = n[0] + n[1]
			}
		} else {
			for _, d := range in.Dishes {
				if _, ok := booked[d.DishID]; !ok || outOfRange(d.Served) {
					return bad("The counts changed. Load the meal again.")
				}
				served[d.DishID] = d.Served
			}
			if len(served) != len(booked) {
				return bad("Enter how many were served for every dish.")
			}
		}
		tag, err := tx.Exec(ctx, `insert into meal_close (organization_id, property_id, date, slot, kind, walk_ins, left_over, closed_by, closed_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9) on conflict do nothing`, a.OrgID, a.PropertyID, date, in.Slot, in.Kind, in.WalkIns, in.LeftOver, a.UserID, h.Clock())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var name, at string
			if err := tx.QueryRow(ctx, `select u.name, to_char(c.closed_at at time zone p.time_zone, 'HH24:MI') from meal_close c join app_user u on u.id = c.closed_by
				join property p on p.id = c.property_id where c.property_id = $1 and c.date = $2 and c.slot = $3`, a.PropertyID, date, in.Slot).Scan(&name, &at); err != nil {
				return err
			}
			return refusal{http.StatusConflict, "already_closed", name + " closed this meal at " + at + "."}
		}
		for dish, n := range served {
			if _, err := tx.Exec(ctx, `insert into meal_close_dish (organization_id, property_id, date, slot, dish_id, included, ordered, served) values ($1, $2, $3, $4, $5, $6, $7, $8)`,
				a.OrgID, a.PropertyID, date, in.Slot, dish, booked[dish][0], booked[dish][1], n); err != nil {
				return err
			}
		}
		return nil
	}, func() { w.WriteHeader(http.StatusNoContent) })
}

type historyDish struct {
	Name     string `json:"name"`
	Included int    `json:"included"`
	Ordered  int    `json:"ordered"`
	Served   int    `json:"served"`
}

type historyClose struct {
	mealKey
	kitchenClosed
	Booked  int           `json:"booked"`
	Served  int           `json:"served"`
	Dishes  []historyDish `json:"dishes"`
	NoShows []string      `json:"noShows"` // room numbers
}

// history is the closed meals from one date to another, newest first.
func (h *handler) history(w http.ResponseWriter, r *http.Request) {
	var closes []*historyClose
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		closes, err = closedMeals(r.Context(), tx, a.PropertyID, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		return err
	}, func() { httpx.JSON(w, http.StatusOK, map[string]any{"closes": closes}) })
}

func closedMeals(ctx context.Context, tx pgx.Tx, property uuid.UUID, fromText, toText string) ([]*historyClose, error) {
	from, errFrom := time.Parse(time.DateOnly, fromText)
	to, errTo := time.Parse(time.DateOnly, toText)
	if errFrom != nil || errTo != nil || to.Before(from) || to.Sub(from) > 30*24*time.Hour {
		return nil, bad("Choose up to 31 days.")
	}
	rows, err := tx.Query(ctx, `select c.date::text, c.slot, c.kind, u.name, c.closed_at, c.walk_ins, c.left_over,
			array(select distinct s.room from meal_served s where s.property_id = c.property_id and s.date = c.date and s.slot = c.slot and s.no_show order by 1)
		from meal_close c join app_user u on u.id = c.closed_by where c.property_id = $1 and c.date between $2 and $3
		order by c.date desc, array_position(array['dinner', 'lunch', 'breakfast'], c.slot)`, property, from, to)
	if err != nil {
		return nil, err
	}
	closes := []*historyClose{}
	var c historyClose
	if _, err := pgx.ForEachRow(rows, []any{&c.Date, &c.Slot, &c.Kind, &c.By, &c.At, &c.WalkIns, &c.LeftOver, &c.NoShows}, func() error {
		row := c
		row.Dishes = []historyDish{}
		closes = append(closes, &row)
		return nil
	}); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `select c.date::text, c.slot, d.name, c.included, c.ordered, c.served from meal_close_dish c join dish d on d.id = c.dish_id
		where c.property_id = $1 and c.date between $2 and $3 order by d.name`, property, from, to)
	if err != nil {
		return nil, err
	}
	var key mealKey
	var d historyDish
	_, err = pgx.ForEachRow(rows, []any{&key.Date, &key.Slot, &d.Name, &d.Included, &d.Ordered, &d.Served}, func() error {
		for _, c := range closes {
			if c.mealKey == key {
				c.Dishes, c.Booked, c.Served = append(c.Dishes, d), c.Booked+d.Included+d.Ordered, c.Served+d.Served
			}
		}
		return nil
	})
	return closes, err
}
