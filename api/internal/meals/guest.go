package meals

// What a guest on the booking page may read and choose. Nothing here carries a cost or a margin.

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/messaging"
	"hotelpms/api/internal/notify"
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
func GuestOffers(ctx context.Context, tx pgx.Tx, ratePlan uuid.UUID, stay OfferStay, base int64, lang string, now time.Time) ([]GuestOffer, error) {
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
			meals, ok, err := guestMeals(ctx, tx, item, stay, o.PerPerson, rules, lang, now, zone)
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
func guestMeals(ctx context.Context, tx pgx.Tx, item offerItem, stay OfferStay, perPerson bool, rules Rules, lang string, now time.Time, zone *time.Location) ([]GuestMeal, bool, error) {
	var name, category, slot string
	var cutoff, notice *int
	if err := tx.QueryRow(ctx, `select name, category, coalesce(nullif(meal_slot, ''), case when category in ('breakfast', 'lunch') then category else 'dinner' end),
		cutoff_hours, notice_hours from extra where id = $1`, item.PackageID).Scan(&name, &category, &slot, &cutoff, &notice); err != nil {
		return nil, false, err
	}
	rows, err := tx.Query(ctx, `select p.choice, p.quantity, p.is_default, coalesce(p.item_name, ''), p.dish_id, coalesce(d.names->>$2, d.name, ''), coalesce(d.allergens, '{}'),
		coalesce(d.allergens_recorded, false), coalesce(d.in_use, true) from package_part p left join dish d on d.id = p.dish_id where p.extra_id = $1 order by p.position`, item.PackageID, lang)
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

// Ordering during the stay: a guest reads and changes only the stay their manage link opens.

// PlacedMeal is 1 order of a package for 1 date, as the guest reads it.
type PlacedMeal struct {
	ID        uuid.UUID     `json:"id"`
	Date      string        `json:"date"`
	Slot      string        `json:"slot"`
	Name      string        `json:"name"`
	Dishes    []orderedDish `json:"dishes"`
	Amount    int64         `json:"amount"`
	Status    string        `json:"status"` // ordered, served, requested, declined or cancelled
	CanCancel bool          `json:"canCancel"`
}

type IncludedMeal struct {
	Date   string        `json:"date"`
	Slot   string        `json:"slot"`
	Dishes []orderedDish `json:"dishes"`
}

type MenuDay struct {
	Date  string `json:"date"`
	State string `json:"state"` // open, closed or sold_out
}

type MenuItem struct {
	PackageID     uuid.UUID     `json:"packageId"`
	Name          string        `json:"name"`
	Description   string        `json:"description"`
	Price         int64         `json:"price"`
	PerPerson     bool          `json:"perPerson"`
	NeedsApproval bool          `json:"needsApproval"`
	Slot          string        `json:"slot"`
	From          string        `json:"from"`
	To            string        `json:"to"`
	Dishes        []GuestDish   `json:"dishes"`  // served with every portion
	Choices       [][]GuestDish `json:"choices"` // pick 1 of each
	Items         []string      `json:"items"`
	Days          []MenuDay     `json:"days"`
}

type GuestMeals struct {
	On       bool           `json:"on"`
	Currency string         `json:"currency"`
	Included []IncludedMeal `json:"included"`
	Orders   []PlacedMeal   `json:"orders"`
	Menu     []MenuItem     `json:"menu"`
}

// guestStay is what ordering needs to know about a stay.
type guestStay struct {
	property, reservation uuid.UUID
	status, source, code  string
	currency              string
	from, to              time.Time
	rules                 Rules
	zone                  *time.Location
}

func loadGuestStay(ctx context.Context, tx pgx.Tx, property, reservation uuid.UUID) (s guestStay, err error) {
	s.property, s.reservation = property, reservation
	var zoneName string
	if err = tx.QueryRow(ctx, `select r.status, r.source_channel, r.code, r.currency, p.time_zone,
			(select min(lower(stay)) from reservation_room where reservation_id = r.id), (select max(upper(stay)) from reservation_room where reservation_id = r.id)
		from reservation r join property p on p.id = r.property_id where r.id = $1 and r.property_id = $2`, reservation, property).
		Scan(&s.status, &s.source, &s.code, &s.currency, &zoneName, &s.from, &s.to); err != nil {
		return s, err
	}
	if s.zone, err = time.LoadLocation(zoneName); err != nil {
		s.zone = time.UTC
	}
	s.rules, err = Settings(ctx, tx, property)
	return s, err
}

func (s guestStay) takesOrders() bool {
	return s.rules.OnlineOrders && slices.Contains([]string{"pending", "confirmed", "checked_in"}, s.status)
}

// open reports whether a guest can still order, or cancel, a meal of a date.
func (s guestStay) open(now, date time.Time, slot string, cutoff, notice *int) bool {
	i := slices.IndexFunc(s.rules.Slots, func(x Slot) bool { return x.Slot == slot })
	return i >= 0 && now.Before(closes(date, s.rules.Slots[i], cutoff, s.zone)) && !insideNotice(now, date, s.rules.Slots[i].From, notice, s.zone)
}

// soldOn counts the portions of a package ordered for a date in the given states.
func soldOn(ctx context.Context, tx pgx.Tx, extra uuid.UUID, date time.Time, states ...string) (n int, err error) {
	// 1 sale of a package has a row for each dish, so its portions are what its choices add up to
	err = tx.QueryRow(ctx, `select coalesce(sum(n), 0)::int from (
			select max(per) as n from (
				select o.reservation_id, o.idempotency_key, o.created_at, coalesce(p.choice, 0) as choice,
					sum(o.portions / coalesce(p.quantity, 1)) as per
				from meal_order o left join package_part p on p.extra_id = o.extra_id and p.dish_id = o.dish_id
				where o.extra_id = $1 and o.date = $2 and o.status = any($3) and not o.included
				group by o.reservation_id, o.idempotency_key, o.created_at, coalesce(p.choice, 0), case when coalesce(p.choice, 0) = 0 then o.dish_id end
			) x group by reservation_id, idempotency_key, created_at
		) y`, extra, date, states).Scan(&n)
	return n, err
}

// menu is what the stay can order: priced packages sold per order or per person, for its rooms.
func menu(ctx context.Context, tx pgx.Tx, s guestStay, lang string, now time.Time) ([]MenuItem, error) {
	type found struct {
		ID                             uuid.UUID
		Name, Description, Model, Slot string
		Category                       string
		Cutoff, Notice, Limit          *int
		NeedsApproval                  bool
	}
	rows, err := tx.Query(ctx, `select e.id, e.name, e.description, e.price_model,
			coalesce(nullif(e.meal_slot, ''), case when e.category in ('breakfast', 'lunch') then e.category else 'dinner' end),
			e.category, e.cutoff_hours, e.notice_hours, e.daily_limit, e.needs_approval
		from extra e where e.property_id = $1 and e.active and e.category <> '' and e.price_model in ('order', 'person_night') and e.price > 0
			and (not exists (select 1 from extra_scope where extra_id = e.id) or exists (select 1 from extra_scope x join reservation_room rr on rr.reservation_id = $2
				and (x.room_type_id = rr.room_type_id or x.room_id = rr.room_id) where x.extra_id = e.id))
		order by lower(e.name)`, s.property, s.reservation)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[found])
	if err != nil {
		return nil, err
	}
	out := []MenuItem{}
	for _, f := range all {
		price, err := extras.Resolve(ctx, tx, s.property, f.ID, s.source)
		if err != nil {
			return nil, err
		}
		m := MenuItem{PackageID: f.ID, Name: f.Name, Description: f.Description, Price: price.Price, PerPerson: f.Model == "person_night", NeedsApproval: f.NeedsApproval,
			Slot: f.Slot, Dishes: []GuestDish{}, Choices: [][]GuestDish{}, Items: []string{}, Days: []MenuDay{}}
		if i := slices.IndexFunc(s.rules.Slots, func(x Slot) bool { return x.Slot == f.Slot }); i >= 0 {
			m.From, m.To = s.rules.Slots[i].From, s.rules.Slots[i].To
		}
		// the same reading of the parts as the booking page, with the offer's date rules left out
		meals, _, err := guestMeals(ctx, tx, offerItem{PackageID: f.ID, Day: "arrival"}, OfferStay{Property: s.property, From: s.from, To: s.to, Adults: 1}, false, s.rules, lang, now, s.zone)
		if err != nil {
			return nil, err
		}
		if len(meals) == 0 {
			continue
		}
		var gone bool // a fixed dish or a whole choice is not in use, so the package cannot be served
		if err := tx.QueryRow(ctx, `select exists (select 1 from package_part p join dish d on d.id = p.dish_id where p.extra_id = $1 and not d.in_use and p.choice = 0)`, f.ID).Scan(&gone); err != nil {
			return nil, err
		}
		if gone || slices.ContainsFunc(meals[0].Choices, func(c GuestChoice) bool { return len(c.Dishes) == 0 }) {
			continue
		}
		m.Dishes, m.Items = meals[0].Dishes, meals[0].Items
		for _, c := range meals[0].Choices {
			m.Choices = append(m.Choices, c.Dishes)
		}
		for night := s.from; night.Before(s.to); night = night.AddDate(0, 0, 1) {
			date := served(night, f.Slot)
			day := MenuDay{Date: date.Format(time.DateOnly), State: "open"}
			if !s.open(now, date, f.Slot, f.Cutoff, f.Notice) {
				day.State = "closed"
			} else if f.Limit != nil {
				sold, err := soldOn(ctx, tx, f.ID, date, "ordered", "served", "waiting")
				if err != nil {
					return nil, err
				}
				if sold >= *f.Limit {
					day.State = "sold_out"
				}
			}
			m.Days = append(m.Days, day)
		}
		out = append(out, m)
	}
	return out, nil
}

// placed are the orders of the stay that are not part of what it includes. Rows of 1 sale share an id.
func placed(ctx context.Context, tx pgx.Tx, s guestStay, lang string, now time.Time) ([]PlacedMeal, error) {
	type row struct {
		ID, Extra                       uuid.UUID
		Key, Source, Status, Slot, Name string
		Date                            time.Time
		Dish                            string
		Portions                        int
		Cutoff, Notice                  *int
		Asked, Declined                 bool
		Lines                           []uuid.UUID
		Held                            int64
	}
	rows, err := tx.Query(ctx, `select o.id, o.extra_id, o.idempotency_key, o.source, o.status, o.slot, e.name, o.date, coalesce(d.names->>$2, d.name, ''), o.portions,
			e.cutoff_hours, e.notice_hours, o.ask is not null, o.declined, o.folio_line_ids, o.held_amount
		from meal_order o join extra e on e.id = o.extra_id left join dish d on d.id = o.dish_id
		where o.reservation_id = $1 and not o.included order by o.date, o.created_at, o.id`, s.reservation, lang)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return nil, err
	}
	out := []PlacedMeal{}
	at := map[string]int{}
	lines := [][]uuid.UUID{}
	for _, r := range all {
		status := r.Status
		switch {
		case r.Declined:
			status = "declined"
		case r.Status == "waiting" && r.Asked:
			status = "requested"
		}
		group := r.Date.Format(time.DateOnly) + r.Extra.String() + r.Source + r.Key + status
		if r.Key == "" {
			group = r.ID.String()
		}
		i, ok := at[group]
		if !ok {
			i, at[group] = len(out), len(out)
			out = append(out, PlacedMeal{ID: r.ID, Date: r.Date.Format(time.DateOnly), Slot: r.Slot, Name: r.Name, Dishes: []orderedDish{}, Status: status,
				CanCancel: r.Source == "guest" && (status == "ordered" || status == "requested") && s.takesOrders() && s.open(now, r.Date, r.Slot, r.Cutoff, r.Notice)})
			lines = append(lines, nil)
		}
		if r.Dish != "" {
			out[i].Dishes = append(out[i].Dishes, orderedDish{r.Dish, r.Portions})
		}
		if status == "requested" {
			out[i].Amount += r.Held
		}
		lines[i] = append(lines[i], r.Lines...)
	}
	for i := range out {
		var billed int64
		if err := tx.QueryRow(ctx, `select coalesce(sum(quantity * unit_price), 0)::bigint from folio_line where id = any($1) or reverses = any($1)`, lines[i]).Scan(&billed); err != nil {
			return nil, err
		}
		out[i].Amount += billed
	}
	return out, nil
}

// ReadGuestMeals is what the manage page shows. A hotel that has not turned ordering on shows nothing.
func ReadGuestMeals(ctx context.Context, tx pgx.Tx, property, reservation uuid.UUID, lang string, now time.Time) (GuestMeals, error) {
	out := GuestMeals{Included: []IncludedMeal{}, Orders: []PlacedMeal{}, Menu: []MenuItem{}}
	s, err := loadGuestStay(ctx, tx, property, reservation)
	if err != nil || !s.rules.OnlineOrders {
		return out, err
	}
	out.On, out.Currency = true, s.currency
	all, err := portions(ctx, tx, property, s.from, s.to, &reservation)
	if err != nil {
		return out, err
	}
	slices.SortStableFunc(all, func(a, b portion) int {
		return cmp.Or(a.Date.Compare(b.Date), slices.Index(slotOrder, a.Slot)-slices.Index(slotOrder, b.Slot))
	})
	for _, p := range all {
		if p.Included == 0 {
			continue
		}
		var name string
		if err := tx.QueryRow(ctx, `select coalesce(names->>$2, name) from dish where id = $1`, p.Dish, lang).Scan(&name); err != nil {
			return out, err
		}
		date := p.Date.Format(time.DateOnly)
		if n := len(out.Included); n == 0 || out.Included[n-1].Date != date || out.Included[n-1].Slot != p.Slot {
			out.Included = append(out.Included, IncludedMeal{Date: date, Slot: p.Slot, Dishes: []orderedDish{}})
		}
		last := &out.Included[len(out.Included)-1]
		last.Dishes = append(last.Dishes, orderedDish{name, p.Included})
	}
	if out.Orders, err = placed(ctx, tx, s, lang, now); err != nil {
		return out, err
	}
	if s.takesOrders() {
		out.Menu, err = menu(ctx, tx, s, lang, now)
	}
	return out, err
}

// GuestAsk is what a guest sends to order. Key stays the same when the same tap is sent again.
type GuestAsk struct {
	PackageID uuid.UUID   `json:"packageId"`
	Date      string      `json:"date"`
	Quantity  int         `json:"quantity"`
	DishIDs   []uuid.UUID `json:"dishIds"` // 1 for each "pick 1 of", for every portion
	Key       string      `json:"key"`
}

var (
	errNotOrdering = refusal{http.StatusConflict, "cannot_order", "Ordering is not open. Ask reception."}
	errClosed      = refusal{http.StatusConflict, "ordering_closed", "Ordering closed. Ask reception."}
	errNotOnMenu   = refusal{http.StatusBadRequest, "bad_request", "Check the meal, the date and the dishes, then try again."}
)

// GuestOrder records a guest's order. requested is true when staff have to accept it first.
func GuestOrder(ctx context.Context, tx pgx.Tx, org, property, reservation uuid.UUID, in GuestAsk, now time.Time) (requested bool, err error) {
	// The lock makes a second tap wait, then find the first one's order.
	if _, err := tx.Exec(ctx, `select 1 from reservation where id = $1 for update`, reservation); err != nil {
		return false, err
	}
	s, err := loadGuestStay(ctx, tx, property, reservation)
	if err != nil {
		return false, err
	}
	if !s.takesOrders() {
		return false, errNotOrdering
	}
	if in.Key == "" || len(in.Key) > 80 || in.Quantity < 1 || in.Quantity > 10 {
		return false, errNotOnMenu
	}
	key := "guest:" + in.Key
	err = tx.QueryRow(ctx, `select ask is not null from meal_order where reservation_id = $1 and idempotency_key = $2 limit 1`, reservation, key).Scan(&requested)
	if !errors.Is(err, pgx.ErrNoRows) {
		return requested, err
	}
	items, err := menu(ctx, tx, s, "", now)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(items, func(m MenuItem) bool { return m.PackageID == in.PackageID })
	if i < 0 || len(in.DishIDs) != len(items[i].Choices) {
		return false, errNotOnMenu
	}
	m := items[i]
	d := slices.IndexFunc(m.Days, func(x MenuDay) bool { return x.Date == in.Date })
	switch {
	case d < 0:
		return false, errNotOnMenu
	case m.Days[d].State == "closed":
		return false, errClosed
	}
	dishes := []DishPick{}
	for n, id := range in.DishIDs {
		if !slices.ContainsFunc(m.Choices[n], func(x GuestDish) bool { return x.ID == id }) {
			return false, errNotOnMenu
		}
		dishes = append(dishes, DishPick{DishID: id, Portions: in.Quantity})
	}
	_, err = Order(ctx, tx, OrderInput{Org: org, Property: property, Reservation: reservation, PackageID: in.PackageID, Slot: m.Slot, Dates: []string{in.Date},
		Portions: in.Quantity, Dishes: dishes, Key: key, Source: "guest", Now: now})
	return m.NeedsApproval, err
}

// GuestCancel takes a guest's own order off the kitchen and the bill. An order of another stay is pgx.ErrNoRows.
func GuestCancel(ctx context.Context, tx pgx.Tx, org, property, reservation, order uuid.UUID, now time.Time) error {
	if _, err := tx.Exec(ctx, `select 1 from reservation where id = $1 for update`, reservation); err != nil {
		return err
	}
	s, err := loadGuestStay(ctx, tx, property, reservation)
	if err != nil {
		return err
	}
	var extra uuid.UUID
	var date time.Time
	var slot, key, status, name string
	var cutoff, notice *int
	if err := tx.QueryRow(ctx, `select o.extra_id, o.date, o.slot, o.idempotency_key, o.status, e.name, e.cutoff_hours, e.notice_hours
		from meal_order o join extra e on e.id = o.extra_id where o.id = $1 and o.reservation_id = $2 and o.source = 'guest' and not o.included`, order, reservation).
		Scan(&extra, &date, &slot, &key, &status, &name, &cutoff, &notice); err != nil {
		return err
	}
	if status == "cancelled" {
		return nil
	}
	if !s.takesOrders() || status == "served" || !s.open(now, date, slot, cutoff, notice) {
		return errClosed
	}
	rows, err := tx.Query(ctx, `update meal_order set status = 'cancelled', held_amount = 0 where reservation_id = $1 and extra_id = $2 and date = $3 and idempotency_key = $4
		and source = 'guest' and not included and status in ('ordered', 'waiting') returning id`, reservation, extra, date, key)
	if err != nil {
		return err
	}
	cancelled, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	charges, err := chargesOf(ctx, tx, reservation)
	if err != nil {
		return err
	}
	for _, c := range charges {
		if amount := c.Share - c.Back; amount > 0 && slices.Contains(cancelled, c.Order) {
			// by stay, so what a guest cancels does not use up a staff member's refund limit
			if err := folio.Reverse(ctx, tx, c.Line, &c.Order, amount, true, uuid.Nil, now); err != nil {
				return err
			}
		}
	}
	return audit.RecordSystem(ctx, tx, org, "website", audit.Entry{Action: "meal.cancelled", TargetType: "reservation", TargetID: reservation, TargetLabel: name})
}

// WriteGuestError answers a guest's refused order or cancel. It reports false for a fault of ours.
func WriteGuestError(w http.ResponseWriter, err error) bool {
	var refused refusal
	switch {
	case errors.Is(err, ErrSoldOut):
		httpx.Error(w, http.StatusConflict, "sold_out", "Sold out for that day. Choose another.")
	case errors.As(err, new(NoticeError)):
		httpx.Error(w, errClosed.status, errClosed.code, errClosed.message)
	case errors.As(err, &refused):
		if refused.code == "late" {
			refused = errClosed
		}
		httpx.Error(w, refused.status, refused.code, refused.message)
	default:
		return false
	}
	return true
}

// tellRequest puts a guest's request in front of whoever may answer it. It carries no guest name.
func tellRequest(ctx context.Context, tx pgx.Tx, in OrderInput, name string) error {
	rules, err := Settings(ctx, tx, in.Property)
	if err != nil {
		return err
	}
	roles := []access.Role{access.Manager}
	if rules.DeskAcceptsRequests {
		roles = append(roles, access.FrontDesk)
	}
	var code string
	if err := tx.QueryRow(ctx, `select code from reservation where id = $1`, in.Reservation).Scan(&code); err != nil {
		return err
	}
	for _, role := range roles {
		if err := notify.Send(ctx, tx, notify.Input{OrgID: in.Org, PropertyID: in.Property, ToRole: role, Level: notify.ActionNeeded,
			Key: "mealask:" + in.Reservation.String() + in.Key, Title: "A guest asked for a meal: " + name,
			Body: "Booking " + code + ": accept or decline it.", ActionURL: "/meals/orders", Now: in.Now}); err != nil {
			return err
		}
	}
	return nil
}

// answerRequest accepts or declines a guest's request, then emails the guest.
func (h *handler) answerRequest(accept bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Reason string `json:"reason"`
		}
		if !httpx.Decode(w, r, &in) {
			return
		}
		in.Reason = strings.TrimSpace(in.Reason)
		var message mail.Message
		h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
			ctx := r.Context()
			id, err := uuid.Parse(r.PathValue("id"))
			if err != nil {
				return pgx.ErrNoRows
			}
			if len(in.Reason) > 500 || !accept && in.Reason == "" {
				return bad("Give a reason to decline it.")
			}
			// The stay is locked first, as every change to its meals and bill does.
			if _, err := tx.Exec(ctx, `select 1 from reservation where id = (select reservation_id from meal_order where id = $1) for update`, id); err != nil {
				return err
			}
			var reservation, extra uuid.UUID
			var date time.Time
			var key, status, name, email string
			var ask *heldOrder
			if err := tx.QueryRow(ctx, `select o.reservation_id, o.extra_id, o.date, o.idempotency_key, o.status, o.ask, e.name, coalesce(g.email, '')
				from meal_order o join extra e on e.id = o.extra_id join reservation res on res.id = o.reservation_id join guest g on g.id = res.guest_id
				where o.id = $1 and o.property_id = $2`, id, a.PropertyID).Scan(&reservation, &extra, &date, &key, &status, &ask, &name, &email); err != nil {
				return err
			}
			// after the lookup, so an address with no order behind it is a 404 for every role
			rules, err := Settings(ctx, tx, a.PropertyID)
			if err != nil {
				return err
			}
			if a.Role != access.Owner && a.Role != access.Manager && !rules.DeskAcceptsRequests {
				return refusal{http.StatusForbidden, "forbidden", "A manager answers guest requests."}
			}
			if ask == nil || status != "waiting" {
				return refusal{http.StatusConflict, "changed", "This request was already answered. Load the list again."}
			}
			word := "declined"
			if accept {
				word = "accepted"
				var limit *int
				if err := tx.QueryRow(ctx, `select daily_limit from extra where id = $1 for no key update`, extra).Scan(&limit); err != nil {
					return err
				}
				if limit != nil && in.Reason == "" {
					sold, err := soldOn(ctx, tx, extra, date, "ordered", "served")
					if err != nil {
						return err
					}
					if sold+ask.Portions > *limit {
						return refusal{http.StatusConflict, "sold_out", "The daily limit is reached. Give a reason to override it."}
					}
				}
				if err := chargeHeld(ctx, tx, a, nil, *ask, h.Clock()); err != nil {
					return err
				}
			} else if _, err := tx.Exec(ctx, `update meal_order set status = 'cancelled', declined = true, held_amount = 0
				where reservation_id = $1 and extra_id = $2 and date = $3 and idempotency_key = $4 and status = 'waiting'`, reservation, extra, date, key); err != nil {
				return err
			}
			if email != "" {
				locale, err := messaging.GuestLocale(ctx, tx, reservation)
				if err != nil {
					return err
				}
				day := date.Format("2006-01-02")
				if locale == "en" {
					day = date.Format("Jan 2")
				}
				subject, text := messaging.Note(locale, "meal_"+word, map[string]string{"name": name, "date": day})
				message = mail.Message{To: email, Subject: subject, Text: text}
			}
			return audit.Record(ctx, tx, audit.Entry{Action: "meal.request_" + word, TargetType: "reservation", TargetID: reservation, TargetLabel: name, Reason: in.Reason})
		}, func() {
			if message.To != "" && h.Mail != nil {
				// the answer stays when the mail fails, and the guest reads it on the manage page
				h.Spawn(func() { _ = h.Mail.Send(context.Background(), message) })
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
}

// openRequests are the guest requests nobody has answered, for meals from today on.
func openRequests(ctx context.Context, tx pgx.Tx, property uuid.UUID, today time.Time, canAnswer bool) ([]need, error) {
	rows, err := tx.Query(ctx, `select (array_agg(o.id order by o.id))[1], o.reservation_id, o.extra_id, o.date, o.slot, e.name, g.name,
			coalesce((select min(x.number) from reservation_room rr join room x on x.id = rr.room_id where rr.reservation_id = o.reservation_id and rr.active), ''),
			max((o.ask->>'portions')::int), sum(o.held_amount)::bigint, e.daily_limit
		from meal_order o join extra e on e.id = o.extra_id join reservation r on r.id = o.reservation_id join guest g on g.id = r.guest_id
		where o.property_id = $1 and o.status = 'waiting' and o.ask is not null and o.date >= $2
		group by o.reservation_id, o.extra_id, o.date, o.slot, o.idempotency_key, e.name, e.daily_limit, g.name
		order by o.date, min(o.created_at)`, property, today)
	if err != nil {
		return nil, err
	}
	type asked struct {
		ID, Reservation, Extra  uuid.UUID
		Date                    time.Time
		Slot, Name, Guest, Room string
		Portions                int
		Amount                  int64
		Limit                   *int
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[asked])
	if err != nil {
		return nil, err
	}
	out := []need{}
	for _, q := range all {
		n := need{Kind: "request", ReservationID: q.Reservation, Room: q.Room, Guest: q.Guest, Date: q.Date.Format(time.DateOnly), Slot: q.Slot, Dish: q.Name,
			Count: q.Portions, Amount: q.Amount, OrderID: &q.ID, CanAnswer: canAnswer}
		if q.Limit != nil {
			sold, err := soldOn(ctx, tx, q.Extra, q.Date, "ordered", "served")
			if err != nil {
				return nil, err
			}
			n.SoldOut = sold+q.Portions > *q.Limit
		}
		out = append(out, n)
	}
	return out, nil
}
