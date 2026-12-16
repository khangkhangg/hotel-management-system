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

// The kitchen's own structs: rooms and guest numbers only, never names, contacts, money or typed text.
type kitchenRoom struct {
	Room     string `json:"room"`
	Included int    `json:"included"`
	Ordered  int    `json:"ordered"`
	Waiting  int    `json:"waiting"`
}

type kitchenDish struct {
	ID                uuid.UUID     `json:"id"`
	Name              string        `json:"name"`
	Allergens         []string      `json:"allergens"`
	AllergensRecorded bool          `json:"allergensRecorded"`
	Included          int           `json:"included"`
	Ordered           int           `json:"ordered"`
	Waiting           int           `json:"waiting"`
	Rooms             []kitchenRoom `json:"rooms"`
}

type kitchenClash struct {
	Dish      string   `json:"dish"`
	Allergens []string `json:"allergens"`
}

type kitchenAllergy struct {
	Room       string         `json:"room"`
	Guest      int            `json:"guest"`
	Allergens  []string       `json:"allergens"`
	Has        []string       `json:"has"`
	Conflicts  []kitchenClash `json:"conflicts"`
	Unrecorded []string       `json:"unrecorded"`
	Changed    bool           `json:"changed"`
	stay       uuid.UUID
}

type kitchenUnasked struct {
	Room   string `json:"room"`
	Guests int    `json:"guests"`
}

type kitchenChange struct {
	At       time.Time `json:"at"`
	Room     string    `json:"room"`
	Dish     string    `json:"dish"`
	Portions int       `json:"portions"`
}

type kitchenNext struct {
	Date     string `json:"date"`
	Slot     string `json:"slot"`
	Portions int    `json:"portions"`
	Weeks    int    `json:"weeks,omitempty"` // for usual walk-ins: the weeks they are averaged over
}

type kitchenMeal struct {
	Date      string            `json:"date"`
	Slot      string            `json:"slot"`
	From      string            `json:"from"`
	To        string            `json:"to"`
	AsOf      time.Time         `json:"asOf"`
	Total     int               `json:"total"`
	Included  int               `json:"included"`
	Ordered   int               `json:"ordered"`
	Waiting   int               `json:"waiting"`
	Dishes    []*kitchenDish    `json:"dishes"`
	Allergies []kitchenAllergy  `json:"allergies"`
	NotAsked  []kitchenUnasked  `json:"notAsked"`
	Asked     int               `json:"asked"`
	Changes   []kitchenChange   `json:"changes"`
	Next      *kitchenNext      `json:"next"`
	Serving   []*kitchenServing `json:"serving"`
	Closed    *kitchenClosed    `json:"closed"`
}

type kitchenBooked struct {
	Date     string `json:"date"`
	Slot     string `json:"slot"`
	Dish     string `json:"dish"`
	Portions int    `json:"portions"`
	// Expected is what to cook: ordered portions in full, plus the included ones times the show-up rate.
	Expected int `json:"expected"`
	// LittleData marks a figure that differs from the booked portions without counted meals behind it.
	LittleData bool `json:"littleData,omitempty"`
	dish       uuid.UUID
	included   int
}

func (h *handler) mountKitchen(mux *http.ServeMux) {
	mux.HandleFunc("/api/meals/kitchen", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: httpx.Wrap(access.Require(h.Deps, access.KitchenView)(http.HandlerFunc(h.getKitchen))),
	}))
}

// getKitchen answers 1 meal, or with from and to the portions booked on each date of a range.
func (h *handler) getKitchen(w http.ResponseWriter, r *http.Request) {
	var res any
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		q := r.URL.Query()
		if q.Has("from") || q.Has("to") {
			res, err = booked(r.Context(), tx, a.PropertyID, q.Get("from"), q.Get("to"))
			return err
		}
		res, err = h.meal(r.Context(), tx, a, q.Get("date"), q.Get("slot"), q.Get("since"))
		return err
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

func booked(ctx context.Context, tx pgx.Tx, property uuid.UUID, fromText, toText string) (any, error) {
	from, errFrom := time.Parse(time.DateOnly, fromText)
	to, errTo := time.Parse(time.DateOnly, toText)
	if errFrom != nil || errTo != nil || to.Before(from) || to.Sub(from) > 30*24*time.Hour {
		return nil, bad("Choose up to 31 days.")
	}
	rules, err := Settings(ctx, tx, property)
	if err != nil {
		return nil, err
	}
	showUp, err := newShowUp(ctx, tx, property, from, rules)
	if err != nil {
		return nil, err
	}
	counts, err := Counts(ctx, tx, property, from, to)
	if err != nil {
		return nil, err
	}
	days := []kitchenBooked{}
	for _, c := range counts { // sorted by date, meal time and dish, 1 row for each room
		row := kitchenBooked{c.Date, c.Slot, c.Dish, c.Included + c.Ordered, c.Ordered, false, c.DishID, c.Included}
		if n := len(days) - 1; n >= 0 && days[n].Date == row.Date && days[n].Slot == row.Slot && days[n].Dish == row.Dish {
			days[n].Portions += row.Portions
			days[n].Expected += row.Expected
			days[n].included += row.included
		} else {
			days = append(days, row)
		}
	}
	for i := range days {
		days[i].Expected += showUp.apply(days[i])
		days[i].LittleData = days[i].Expected != days[i].Portions && showUp.counted(days[i]) == nil
	}
	walkIns := []kitchenNext{} // one line per meal that has booked portions, only when the hotel asks for them
	for _, d := range days {
		if n, weeks := showUp.usualWalkIns(d.Date, d.Slot); showUp.asked && weeks > 0 && (n > 0 || weeks < minWeeks) && !slices.ContainsFunc(walkIns, func(w kitchenNext) bool { return w.Date == d.Date && w.Slot == d.Slot }) {
			walkIns = append(walkIns, kitchenNext{Date: d.Date, Slot: d.Slot, Portions: n, Weeks: weeks})
		}
	}
	return map[string]any{"days": days, "walkIns": walkIns}, nil
}

// upcoming is the first meal that has not ended yet, in hotel time.
func upcoming(ctx context.Context, tx pgx.Tx, property uuid.UUID, slots []Slot, now time.Time) (time.Time, string, error) {
	// booking.HotelToday cannot be used here, because booking imports this package.
	var today time.Time
	var clock string
	if err := tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date, to_char($2::timestamptz at time zone time_zone, 'HH24:MI')
		from property where id = $1`, property, now).Scan(&today, &clock); err != nil {
		return today, "", err
	}
	for _, name := range slotOrder {
		if i := slices.IndexFunc(slots, func(s Slot) bool { return s.Slot == name }); i >= 0 && clock < slots[i].To {
			return today, name, nil
		}
	}
	return today.AddDate(0, 0, 1), slotOrder[0], nil
}

func (h *handler) meal(ctx context.Context, tx pgx.Tx, a access.Actor, dateText, slot, sinceText string) (*kitchenMeal, error) {
	rules, err := Settings(ctx, tx, a.PropertyID)
	if err != nil {
		return nil, err
	}
	date, next, err := upcoming(ctx, tx, a.PropertyID, rules.Slots, h.Clock())
	if err != nil {
		return nil, err
	}
	if dateText != "" && dateText != date.Format(time.DateOnly) {
		if date, err = time.Parse(time.DateOnly, dateText); err != nil {
			return nil, bad("Choose a date.")
		}
		next = slotOrder[0]
	}
	if slot == "" {
		slot = next
	}
	if !slices.Contains(slotOrder, slot) {
		return nil, bad("Meals are breakfast, lunch and dinner.")
	}
	var since time.Time
	if sinceText != "" {
		if since, err = time.Parse(time.RFC3339, sinceText); err != nil {
			return nil, bad("Give the time of the last look.")
		}
	}
	res := &kitchenMeal{Date: date.Format(time.DateOnly), Slot: slot, AsOf: h.Clock(), Dishes: []*kitchenDish{},
		Allergies: []kitchenAllergy{}, NotAsked: []kitchenUnasked{}, Changes: []kitchenChange{}}
	if i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == slot }); i >= 0 {
		res.From, res.To = rules.Slots[i].From, rules.Slots[i].To
	}

	all, err := portions(ctx, tx, a.PropertyID, date, date, nil)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(p portion) bool { return p.Slot != slot || p.Included+p.Ordered+p.Waiting == 0 })
	slices.SortStableFunc(all, func(x, y portion) int { return strings.Compare(x.Room, y.Room) })

	dishes := map[uuid.UUID]*kitchenDish{}
	rows, err := tx.Query(ctx, `select id, name, allergens, allergens_recorded from dish where property_id = $1`, a.PropertyID)
	if err != nil {
		return nil, err
	}
	var id uuid.UUID
	var name string
	var allergens []string
	var recorded bool
	if _, err := pgx.ForEachRow(rows, []any{&id, &name, &allergens, &recorded}, func() error {
		dishes[id] = &kitchenDish{ID: id, Name: name, Allergens: append([]string{}, allergens...), AllergensRecorded: recorded, Rooms: []kitchenRoom{}}
		return nil
	}); err != nil {
		return nil, err
	}

	stays := []uuid.UUID{} // stays with a portion to cook, in room order
	stayRooms, stayDishes := map[uuid.UUID][]string{}, map[uuid.UUID][]string{}
	for _, p := range all {
		dish := dishes[p.Dish]
		if len(dish.Rooms) == 0 {
			res.Dishes = append(res.Dishes, dish)
		}
		if n := len(dish.Rooms); n == 0 || dish.Rooms[n-1].Room != p.Room {
			dish.Rooms = append(dish.Rooms, kitchenRoom{Room: p.Room})
		}
		room := &dish.Rooms[len(dish.Rooms)-1]
		room.Included, room.Ordered, room.Waiting = room.Included+p.Included, room.Ordered+p.Ordered, room.Waiting+p.Waiting
		dish.Included, dish.Ordered, dish.Waiting = dish.Included+p.Included, dish.Ordered+p.Ordered, dish.Waiting+p.Waiting
		res.Included, res.Ordered, res.Waiting = res.Included+p.Included, res.Ordered+p.Ordered, res.Waiting+p.Waiting
		if p.Included+p.Ordered == 0 {
			continue
		}
		if !slices.Contains(stays, p.Reservation) {
			stays = append(stays, p.Reservation)
		}
		if !slices.Contains(stayRooms[p.Reservation], p.Room) {
			stayRooms[p.Reservation] = append(stayRooms[p.Reservation], p.Room)
		}
		if !slices.Contains(stayDishes[p.Reservation], dish.Name) {
			stayDishes[p.Reservation] = append(stayDishes[p.Reservation], dish.Name)
		}
	}
	res.Total = res.Included + res.Ordered
	slices.SortFunc(res.Dishes, func(x, y *kitchenDish) int {
		return cmp.Or(y.Included+y.Ordered-x.Included-x.Ordered, strings.Compare(x.Name, y.Name))
	})

	for _, stay := range stays {
		room := strings.Join(stayRooms[stay], ", ")
		people, err := dietOf(ctx, tx, stay)
		if err != nil {
			return nil, err
		}
		var conflicts []Conflict
		if slices.ContainsFunc(people, func(p dietOut) bool { return p.Status == "allergens" }) {
			if conflicts, err = Conflicts(ctx, tx, stay); err != nil {
				return nil, err
			}
		}
		unasked := 0
		for _, p := range people {
			if p.Status == "not_asked" {
				unasked++
				continue
			}
			res.Asked++
			if p.Status == "none" {
				continue
			}
			entry := kitchenAllergy{Room: room, Guest: p.Person, Allergens: p.Allergens, Has: []string{}, Conflicts: []kitchenClash{},
				Unrecorded: []string{}, stay: stay, Changed: !since.IsZero() && p.ConfirmedAt.After(since)}
			for _, name := range stayDishes[stay] {
				i := slices.IndexFunc(conflicts, func(c Conflict) bool {
					return c.Person == p.Person && c.Date == res.Date && c.Slot == slot && c.DishName == name
				})
				switch {
				case i < 0:
					entry.Has = append(entry.Has, name)
				case conflicts[i].Unrecorded:
					entry.Unrecorded = append(entry.Unrecorded, name)
				default:
					entry.Conflicts = append(entry.Conflicts, kitchenClash{name, conflicts[i].Allergens})
				}
			}
			res.Allergies = append(res.Allergies, entry)
		}
		if n := len(res.NotAsked); unasked > 0 && n > 0 && res.NotAsked[n-1].Room == room {
			res.NotAsked[n-1].Guests += unasked
		} else if unasked > 0 {
			res.NotAsked = append(res.NotAsked, kitchenUnasked{room, unasked})
		}
	}

	if res.Serving, err = servingRows(ctx, tx, a.PropertyID, date, slot); err != nil {
		return nil, err
	}
	for _, row := range res.Serving {
		people, err := dietOf(ctx, tx, row.Stay)
		if err != nil {
			return nil, err
		}
		for _, p := range people {
			if p.Status == "not_asked" {
				row.NotAsked++
			}
		}
		for _, allergy := range res.Allergies {
			if allergy.stay == row.Stay {
				row.Allergies = append(row.Allergies, allergy)
			}
		}
	}
	if res.Closed, err = closedMeal(ctx, tx, a.PropertyID, date, slot); err != nil {
		return nil, err
	}
	if !since.IsZero() {
		// shortcut: cancelled and moved meals are not listed, add them when Task 13 records when they changed.
		rows, err := tx.Query(ctx, `select o.created_at, coalesce((select min(x.number) from reservation_room rr join room x on x.id = rr.room_id
				where rr.reservation_id = o.reservation_id and rr.active), ''), d.name, o.portions
			from meal_order o join dish d on d.id = o.dish_id join reservation r on r.id = o.reservation_id and r.status not in ('cancelled', 'no_show')
			where o.property_id = $1 and o.date = $2 and o.slot = $3 and o.created_at > $4 and o.status not in ('cancelled', 'waiting')
			order by o.created_at, 2, 3`, a.PropertyID, date, slot, since)
		if err != nil {
			return nil, err
		}
		if res.Changes, err = pgx.CollectRows(rows, pgx.RowToStructByPos[kitchenChange]); err != nil {
			return nil, err
		}
	}

	if res.Total == 0 {
		counts, err := Counts(ctx, tx, a.PropertyID, date, date.AddDate(0, 0, 7))
		if err != nil {
			return nil, err
		}
		for _, c := range counts {
			if c.Date == res.Date && slices.Index(slotOrder, c.Slot) <= slices.Index(slotOrder, slot) {
				continue
			}
			if res.Next == nil {
				res.Next = &kitchenNext{Date: c.Date, Slot: c.Slot}
			}
			if c.Date == res.Next.Date && c.Slot == res.Next.Slot {
				res.Next.Portions += c.Included + c.Ordered
			}
		}
	}
	return res, nil
}
