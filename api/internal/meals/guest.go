package meals

// What a guest on the booking page may read and choose. Nothing here carries a cost or a margin.

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrChoice  = errors.New("meals: the dish choices or allergy answers do not fit this stay")
	ErrSoldOut = errors.New("meals: a dish of this offer is sold out")
)

type GuestDish struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Allergens []string  `json:"allergens"`
	Recorded  bool      `json:"allergensRecorded"`
	Default   bool      `json:"isDefault"`
}

// GuestChoice is 1 "pick 1 of" group: the guest picks Count times.
type GuestChoice struct {
	Count  int         `json:"count"`
	Dishes []GuestDish `json:"dishes"`
}

type GuestMeal struct {
	PackageID uuid.UUID     `json:"packageId"`
	Name      string        `json:"name"`
	Date      string        `json:"date"`
	From      string        `json:"from"`
	To        string        `json:"to"`
	PerPerson bool          `json:"perPerson"`
	Dishes    []GuestDish   `json:"dishes"`
	Items     []string      `json:"items"`
	Choices   []GuestChoice `json:"choices"`
}

type GuestOffer struct {
	ID          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Total       int64       `json:"total"`
	Meals       []GuestMeal `json:"meals"`
	Allergens   []string    `json:"allergens"` // what a guest may name
}

// GuestOffers are the offers a guest can still book for a stay. base is what the room alone costs the guest.
func GuestOffers(ctx context.Context, tx pgx.Tx, ratePlan uuid.UUID, stay OfferStay, base int64, now time.Time) ([]GuestOffer, error) {
	rules, err := Settings(ctx, tx, stay.Property)
	if err != nil || !rules.OnlineOffers {
		return nil, err
	}
	var zoneName string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, stay.Property).Scan(&zoneName); err != nil {
		return nil, err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	rows, err := tx.Query(ctx, `select o.id, o.name, o.description, o.price_model = 'person_night' from room_offer o join room_offer_plan p on p.offer_id = o.id
		where o.property_id = $1 and p.rate_plan_id = $2 and o.on_sale order by lower(o.name)`, stay.Property, ratePlan)
	if err != nil {
		return nil, err
	}
	type found struct {
		ID                uuid.UUID
		Name, Description string
		PerPerson         bool
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[found])
	if err != nil {
		return nil, err
	}
	out := []GuestOffer{}
	for _, o := range all {
		q, err := OfferQuote(ctx, tx, o.ID, stay)
		if errors.Is(err, ErrNotOffered) {
			continue
		} else if err != nil {
			return nil, err
		}
		items, err := offerItems(ctx, tx, o.ID)
		if err != nil {
			return nil, err
		}
		offer := GuestOffer{ID: o.ID, Name: o.Name, Description: o.Description, Total: base + q.Added, Meals: []GuestMeal{}, Allergens: rules.Allergens}
		open := true
		for _, item := range items {
			meals, ok, err := guestMeals(ctx, tx, item, stay, o.PerPerson, rules, now, zone)
			if err != nil {
				return nil, err
			}
			offer.Meals, open = append(offer.Meals, meals...), open && ok
		}
		if open {
			out = append(out, offer)
		}
	}
	return out, nil
}

// guestMeals is 1 package of an offer on each date it is served. It is false when ordering has closed or a dish is sold out.
func guestMeals(ctx context.Context, tx pgx.Tx, item offerItem, stay OfferStay, perPerson bool, rules Rules, now time.Time, zone *time.Location) ([]GuestMeal, bool, error) {
	var name, category, slot string
	var cutoff, notice *int
	if err := tx.QueryRow(ctx, `select name, category, coalesce(nullif(meal_slot, ''), case when category in ('breakfast', 'lunch') then category else 'dinner' end),
		cutoff_hours, notice_hours from extra where id = $1`, item.PackageID).Scan(&name, &category, &slot, &cutoff, &notice); err != nil {
		return nil, false, err
	}
	rows, err := tx.Query(ctx, `select p.choice, p.quantity, p.is_default, coalesce(p.item_name, ''), p.dish_id, coalesce(d.name, ''), coalesce(d.allergens, '{}'),
		coalesce(d.allergens_recorded, false), coalesce(d.in_use, true) from package_part p left join dish d on d.id = p.dish_id where p.extra_id = $1 order by p.position`, item.PackageID)
	if err != nil {
		return nil, false, err
	}
	meal := GuestMeal{PackageID: item.PackageID, Name: name, PerPerson: perPerson, Dishes: []GuestDish{}, Items: []string{}, Choices: []GuestChoice{}}
	times := mealTimes(perPerson, slot, stay.Adults, stay.Children, rules)
	groups := map[int]int{} // "pick 1 of" number to its place in Choices
	open := true
	var choice, quantity int
	var def, recorded, inUse bool
	var itemName string
	var dish *uuid.UUID
	var d GuestDish
	if _, err := pgx.ForEachRow(rows, []any{&choice, &quantity, &def, &itemName, &dish, &d.Name, &d.Allergens, &recorded, &inUse}, func() error {
		if dish == nil {
			meal.Items = append(meal.Items, itemName)
			return nil
		}
		row := GuestDish{ID: *dish, Name: d.Name, Allergens: slices.Clone(d.Allergens), Recorded: recorded, Default: def}
		if choice == 0 {
			meal.Dishes, open = append(meal.Dishes, row), open && inUse
			return nil
		}
		i, ok := groups[choice]
		if !ok {
			i, groups[choice] = len(meal.Choices), len(meal.Choices)
			meal.Choices = append(meal.Choices, GuestChoice{Count: times, Dishes: []GuestDish{}})
		}
		if inUse {
			meal.Choices[i].Dishes = append(meal.Choices[i].Dishes, row)
		}
		return nil
	}); err != nil {
		return nil, false, err
	}
	open = open && !slices.ContainsFunc(meal.Choices, func(c GuestChoice) bool { return len(c.Dishes) == 0 })
	i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == slot })
	meal.From, meal.To = rules.Slots[i].From, rules.Slots[i].To
	if item.Time != "" {
		meal.From, meal.To = item.Time, ""
	}
	out := []GuestMeal{}
	for night := stay.From; night.Before(stay.To); night = night.AddDate(0, 0, 1) {
		date := served(night, slot)
		if isOccasion(category) {
			open = open && !insideNotice(now, date, meal.From, notice, zone)
		} else {
			open = open && now.Before(closes(date, rules.Slots[i], cutoff, zone))
		}
		meal.Date = date.Format(time.DateOnly)
		out = append(out, meal)
		if item.Day == "arrival" {
			break
		}
	}
	return out, open, nil
}

// mealTimes is how many servings of a package 1 room has on a date.
func mealTimes(perPerson bool, slot string, adults, children int, rules Rules) int {
	switch {
	case !perPerson:
		return 1
	case slot == "breakfast" && !rules.ChildrenBreakfast:
		return adults
	}
	return adults + children
}

// Pick is what a guest chose for a package on 1 date. Portions count servings of the package.
type Pick struct {
	PackageID uuid.UUID  `json:"packageId"`
	Date      string     `json:"date"`
	Dishes    []DishPick `json:"dishes"`
}

type pickKey struct {
	extra uuid.UUID
	date  string
}

// readPicks checks the choices against the meals copied for the room. cooked replaces the dishes of an occasion,
// and included are the choices to record for the meals counted from the booking.
func readPicks(ctx context.Context, tx pgx.Tx, s Sale) (cooked map[pickKey][]orderLine, included []OrderInput, err error) {
	if len(s.Picks) == 0 {
		return nil, nil, nil
	}
	rules, err := Settings(ctx, tx, s.Property)
	if err != nil {
		return nil, nil, err
	}
	cooked = map[pickKey][]orderLine{}
	seen := map[pickKey]bool{}
	for _, pick := range s.Picks {
		rows, err := tx.Query(ctx, `select dish_id, quantity, choice, slot, day, per_person, ordered from reservation_meal
			where reservation_room_id = $1 and extra_id = $2 and source = 'offer' and dish_id is not null order by item, position`, s.Room, pick.PackageID)
		if err != nil {
			return nil, nil, err
		}
		type part struct {
			Dish               uuid.UUID
			Quantity, Choice   int
			Slot, Day          string
			PerPerson, Ordered bool
		}
		parts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[part])
		if err != nil {
			return nil, nil, err
		}
		key := pickKey{pick.PackageID, pick.Date}
		if len(parts) == 0 || seen[key] {
			return nil, nil, ErrChoice
		}
		seen[key] = true
		first := parts[0]
		onDate := false
		for night := s.Stay.From; night.Before(s.Stay.To); night = night.AddDate(0, 0, 1) {
			onDate = onDate || served(night, first.Slot).Format(time.DateOnly) == pick.Date
			if first.Day == "arrival" {
				break
			}
		}
		times := mealTimes(first.PerPerson, first.Slot, s.Stay.Adults, s.Stay.Children, rules)
		left := map[int]int{}
		lines := []orderLine{}
		for _, p := range parts {
			if p.Choice > 0 {
				left[p.Choice] = times
			} else {
				lines = append(lines, orderLine{&p.Dish, p.Quantity * times})
			}
		}
		if !onDate || len(left) == 0 {
			return nil, nil, ErrChoice
		}
		for _, d := range pick.Dishes {
			i := slices.IndexFunc(parts, func(p part) bool { return p.Choice > 0 && p.Dish == d.DishID })
			if i < 0 || d.Portions < 1 || d.Portions > left[parts[i].Choice] {
				return nil, nil, ErrChoice
			}
			left[parts[i].Choice] -= d.Portions
			lines = append(lines, orderLine{&d.DishID, parts[i].Quantity * d.Portions})
		}
		for _, n := range left {
			if n != 0 {
				return nil, nil, ErrChoice
			}
		}
		if first.Ordered {
			cooked[key] = lines
			continue
		}
		source := "staff"
		if s.By == uuid.Nil {
			source = "guest"
		}
		included = append(included, OrderInput{Org: s.Org, Property: s.Property, Reservation: s.Reservation, PackageID: pick.PackageID, Slot: first.Slot,
			Dates: []string{pick.Date}, Portions: times, Dishes: pick.Dishes, Included: true, Source: source, By: s.By, Now: s.Now})
	}
	return cooked, included, nil
}

// GuestSoldOut is ErrSoldOut when a dish the stay would get from its offer is not in use.
func GuestSoldOut(ctx context.Context, tx pgx.Tx, property, reservation uuid.UUID) error {
	// shortcut: no stay is outside these years
	all, err := portions(ctx, tx, property, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC), &reservation)
	if err != nil {
		return err
	}
	dishes, extras := []uuid.UUID{}, []uuid.UUID{}
	for _, p := range all {
		if p.Included+p.Ordered+p.Waiting > 0 {
			dishes, extras = append(dishes, p.Dish), append(extras, p.Extra)
		}
	}
	var out bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from unnest($1::uuid[], $2::uuid[]) m(dish, extra) join dish d on d.id = m.dish
		where not d.in_use and m.extra in (select extra_id from reservation_meal where reservation_id = $3 and source = 'offer'))`, dishes, extras, reservation).Scan(&out); err != nil {
		return err
	}
	if out {
		return ErrSoldOut
	}
	return nil
}

// GuestDiet is what 1 person says they cannot eat. No allergens means "No allergies".
type GuestDiet struct {
	Person    int      `json:"person"`
	Allergens []string `json:"allergens"`
}

// SaveGuestDiet keeps the answers a guest gave while booking. The caller has checked their consent.
func SaveGuestDiet(ctx context.Context, tx pgx.Tx, org, property, reservation uuid.UUID, people []GuestDiet, consentText, consentLang string, now time.Time) error {
	rules, err := Settings(ctx, tx, property)
	if err != nil {
		return err
	}
	var guests int
	if err := tx.QueryRow(ctx, `select sum(adults + children)::int from reservation_room where reservation_id = $1`, reservation).Scan(&guests); err != nil {
		return err
	}
	seen := map[int]bool{}
	for _, p := range people {
		if p.Person < 1 || p.Person > guests || seen[p.Person] || slices.ContainsFunc(p.Allergens, func(code string) bool { return !slices.Contains(rules.Allergens, code) }) {
			return ErrChoice
		}
		seen[p.Person] = true
		status, allergens := "none", []string{}
		if len(p.Allergens) > 0 {
			status, allergens = "allergens", p.Allergens
		}
		// confirmed_by stays null: the guest answered, not staff
		if _, err := tx.Exec(ctx, `insert into reservation_diet (organization_id, reservation_id, person, status, allergens, confirmed_at, consent_at, consent_text, consent_lang) values ($1, $2, $3, $4, $5, $6, $6, $7, $8)`,
			org, reservation, p.Person, status, allergens, now, consentText, consentLang); err != nil {
			return err
		}
	}
	return nil
}
