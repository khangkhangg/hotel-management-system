package meals

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/notify"
)

// Conflict is an ordered dish that a person's allergy rules out, or that nobody has checked.
type Conflict struct {
	Person     int      `json:"person"`
	Date       string   `json:"date"`
	Slot       string   `json:"slot"`
	DishID     string   `json:"dishId"`
	DishName   string   `json:"dishName"`
	Allergens  []string `json:"allergens"`
	Unrecorded bool     `json:"unrecorded"`
}

// Conflicts compares the stay's allergies with the recipes as they are now, so a recipe change is checked again.
// It cannot tell who eats which dish, so every allergy is compared with every dish.
func Conflicts(ctx context.Context, tx pgx.Tx, reservation uuid.UUID) ([]Conflict, error) {
	rows, err := tx.Query(ctx, `select distinct d.person, o.date::text, o.slot, x.id::text, x.name,
			array(select a from unnest(d.allergens) a where a = any(x.allergens) order by a), not x.allergens_recorded
		from reservation_diet d
		join meal_order o on o.reservation_id = d.reservation_id and o.status in ('ordered', 'waiting')
		join dish x on x.id = o.dish_id
		where d.reservation_id = $1 and d.status = 'allergens' and (not x.allergens_recorded or x.allergens && d.allergens)
		order by 2, 1, 5, 3`, reservation)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Conflict])
}

type dietOut struct {
	Person      int        `json:"person"`
	Status      string     `json:"status"`
	Allergens   []string   `json:"allergens"`
	ConfirmedBy string     `json:"confirmedBy"`
	ConfirmedAt *time.Time `json:"confirmedAt"`
}

// dietOf lists every person of the stay, asked or not.
func dietOf(ctx context.Context, tx pgx.Tx, reservation uuid.UUID) ([]dietOut, error) {
	rows, err := tx.Query(ctx, `select n, coalesce(d.status, 'not_asked'), coalesce(d.allergens, '{}'), coalesce(u.name, ''), d.confirmed_at
		from generate_series(1, (select coalesce(sum(adults + children), 0)::int from reservation_room where reservation_id = $1)) n
		left join reservation_diet d on d.reservation_id = $1 and d.person = n
		left join app_user u on u.id = d.confirmed_by order by n`, reservation)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[dietOut])
}

func (h *handler) mountDiet(mux *http.ServeMux) {
	mux.HandleFunc("/api/reservations/{id}/diet", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPut: httpx.Wrap(access.Require(h.Deps, access.OrdersEdit)(http.HandlerFunc(h.putDiet))),
	}))
}

type dietPerson struct {
	Person    int      `json:"person"`
	Status    string   `json:"status"`
	Allergens []string `json:"allergens"`
}

func (h *handler) putDiet(w http.ResponseWriter, r *http.Request) {
	var in struct {
		People []dietPerson `json:"people"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			return pgx.ErrNoRows
		}
		var stayCode string
		if err := tx.QueryRow(ctx, `select code from reservation where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&stayCode); err != nil {
			return err
		}
		before, err := dietOf(ctx, tx, id)
		if err != nil {
			return err
		}
		added, people := false, []int{}
		for _, p := range in.People {
			if p.Person < 1 || p.Person > len(before) || !slices.Contains([]string{"not_asked", "none", "allergens"}, p.Status) ||
				(p.Status == "allergens") != (len(p.Allergens) > 0) || slices.ContainsFunc(p.Allergens, func(s string) bool { return !code.MatchString(s) }) {
				return bad("Choose the person, the answer and the allergens from the list.")
			}
			if p.Allergens == nil {
				p.Allergens = []string{}
			}
			had := before[p.Person-1].Allergens
			added = added || slices.ContainsFunc(p.Allergens, func(s string) bool { return !slices.Contains(had, s) })
			people = append(people, p.Person)
			if _, err := tx.Exec(ctx, `insert into reservation_diet (organization_id, reservation_id, person, status, allergens, confirmed_by, confirmed_at)
				values ($1, $2, $3, $4, $5, $6, $7) on conflict (reservation_id, person) do update
				set status = excluded.status, allergens = excluded.allergens, confirmed_by = excluded.confirmed_by, confirmed_at = excluded.confirmed_at`,
				a.OrgID, id, p.Person, p.Status, p.Allergens, a.UserID, h.Clock()); err != nil {
				return err
			}
		}
		if added {
			if err := h.warnLate(ctx, tx, a, id, stayCode); err != nil {
				return err
			}
		}
		// The log and the alert never carry the allergy, because forgetting the guest cannot erase them.
		return audit.Record(ctx, tx, audit.Entry{Action: "meal_diet.saved", TargetType: "reservation", TargetID: id, TargetLabel: stayCode,
			After: map[string]any{"people": people}})
	}, func() { w.WriteHeader(http.StatusNoContent) })
}

// warnLate tells the desk when a meal that can no longer be changed in time is still to be eaten.
func (h *handler) warnLate(ctx context.Context, tx pgx.Tx, a access.Actor, reservation uuid.UUID, stayCode string) error {
	late, err := lateForAMeal(ctx, tx, a.PropertyID, reservation, h.Clock())
	if err != nil || !late {
		return err
	}
	return notify.Send(ctx, tx, notify.Input{OrgID: a.OrgID, PropertyID: a.PropertyID, ToRole: access.FrontDesk, Level: notify.ActionNeeded,
		Key: "diet:" + reservation.String(), Title: "Allergy added late", Body: "Booking " + stayCode + ": check the meals before they are served.",
		ActionURL: "/calendar?reservation=" + reservation.String(), Now: h.Clock()})
}

// lateForAMeal reports a meal of the stay whose ordering has closed and that has not ended yet.
func lateForAMeal(ctx context.Context, tx pgx.Tx, property, reservation uuid.UUID, now time.Time) (bool, error) {
	var zoneName string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, property).Scan(&zoneName); err != nil {
		return false, err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	rules, err := Settings(ctx, tx, property)
	if err != nil {
		return false, err
	}
	type meal struct {
		Date   time.Time
		Slot   string
		Cutoff *int
	}
	rows, err := tx.Query(ctx, `select o.date, o.slot, e.cutoff_hours from meal_order o join extra e on e.id = o.extra_id
		where o.reservation_id = $1 and o.status in ('ordered', 'waiting')`, reservation)
	if err != nil {
		return false, err
	}
	meals, err := pgx.CollectRows(rows, pgx.RowToStructByPos[meal])
	if err != nil {
		return false, err
	}
	for _, m := range meals {
		i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == m.Slot })
		if i < 0 {
			continue
		}
		end, _ := time.Parse("15:04", rules.Slots[i].To)
		ends := time.Date(m.Date.Year(), m.Date.Month(), m.Date.Day(), end.Hour(), end.Minute(), 0, 0, zone)
		if !now.Before(closes(m.Date, rules.Slots[i], m.Cutoff, zone)) && now.Before(ends) {
			return true, nil
		}
	}
	return false, nil
}
