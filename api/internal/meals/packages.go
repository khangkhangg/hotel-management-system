package meals

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

type part struct {
	DishID     *uuid.UUID `json:"dishId"`
	Name       string     `json:"name"` // an item's name, or the dish's in responses
	Cost       *int64     `json:"cost,omitempty"`
	Quantity   int        `json:"quantity"`
	Day        string     `json:"day"`
	Choice     int        `json:"choice"`
	IsDefault  bool       `json:"isDefault"`
	PriceShare int        `json:"priceShare"`
	VATPercent *int       `json:"vatPercent"`
}

type packageFields struct {
	Name        string     `json:"name"`
	Category    string     `json:"category"`
	PriceModel  string     `json:"priceModel"`
	Price       int64      `json:"price"`
	Active      bool       `json:"active"`
	MealSlot    string     `json:"mealSlot"`
	CutoffHours *int       `json:"cutoffHours"`
	NoticeHours *int       `json:"noticeHours"`
	StaffOwner  *uuid.UUID `json:"staffOwner"` // who sets an occasion up
	SetupNote   string     `json:"setupNote"`
	// guests ordering on their manage page wait for staff, and stop at the day's limit
	NeedsApproval bool        `json:"needsApproval"`
	DailyLimit    *int        `json:"dailyLimit"`
	Description   string      `json:"description"`
	Parts         []part      `json:"parts"`
	RoomTypeIDs   []uuid.UUID `json:"roomTypeIds"`
	RoomIDs       []uuid.UUID `json:"roomIds"`
}

type packageOut struct {
	ID       uuid.UUID `json:"id"`
	HasPhoto bool      `json:"hasPhoto"`
	Cost     *int64    `json:"cost,omitempty"`
	Margin   *int64    `json:"marginPct,omitempty"`
	packageFields
}

// PackageCost is what one sale costs today: every lone part, and the default of each "pick 1 of".
func PackageCost(ctx context.Context, tx pgx.Tx, property, extra uuid.UUID) (int64, error) {
	return packageCost(ctx, tx, property, extra, nil, 1)
}

// packageCost is the cost of `portions` of a package. chosen counts the dishes picked from each "pick 1 of"; nil takes the defaults.
func packageCost(ctx context.Context, tx pgx.Tx, property, extra uuid.UUID, chosen map[uuid.UUID]int, portions int) (int64, error) {
	return packageCostBy(ctx, tx, DishCost, property, extra, chosen, portions)
}

type dishCostOf func(ctx context.Context, tx pgx.Tx, property, dish uuid.UUID) (int64, error)

func packageCostBy(ctx context.Context, tx pgx.Tx, dishCost dishCostOf, property, extra uuid.UUID, chosen map[uuid.UUID]int, portions int) (int64, error) {
	rows, err := tx.Query(ctx, `select p.dish_id, coalesce(p.item_cost, 0), p.quantity, p.choice, p.is_default from package_part p join extra e on e.id = p.extra_id
		where p.extra_id = $1 and e.property_id = $2`, extra, property)
	if err != nil {
		return 0, err
	}
	type slot struct {
		Dish           *uuid.UUID
		Cost, Quantity int64
		Choice         int
		IsDefault      bool
	}
	slots, err := pgx.CollectRows(rows, pgx.RowToStructByPos[slot])
	if err != nil {
		return 0, err
	}
	var sum int64
	for _, s := range slots {
		count := portions
		if s.Choice > 0 {
			switch {
			case chosen != nil:
				count = 0
				if s.Dish != nil {
					count = chosen[*s.Dish]
				}
			case !s.IsDefault:
				count = 0
			}
		}
		if count == 0 {
			continue
		}
		if s.Dish != nil {
			if s.Cost, err = dishCost(ctx, tx, property, *s.Dish); err != nil {
				return 0, err
			}
		}
		sum += s.Cost * s.Quantity * int64(count)
	}
	return sum, nil
}

func (h *handler) mountPackages(mux *http.ServeMux) {
	// The desk reads packages to sell them. The kitchen never does, because they carry selling prices.
	view := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.OrdersView)(f))
	}
	setup := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.MealsSetup)(f))
	}
	mux.HandleFunc("/api/meals/packages", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: view(h.listPackages), http.MethodPost: setup(h.savePackage),
	}))
	mux.HandleFunc("/api/meals/packages/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: setup(h.savePackage)}))
	mux.HandleFunc("/api/meals/packages/{id}/photo", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: view(h.getPhoto("extra")), http.MethodPost: setup(h.putPhoto("extra")),
	}))
	mux.HandleFunc("/api/meals/plan-packages", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: setup(h.getPlanPackages), http.MethodPut: setup(h.putPlanPackages),
	}))
}

// listPackages takes ?room= or ?roomType= to leave out what is not sold there.
func (h *handler) listPackages(w http.ResponseWriter, r *http.Request) {
	var room, roomType *uuid.UUID
	for name, to := range map[string]**uuid.UUID{"room": &room, "roomType": &roomType} {
		if s := r.URL.Query().Get(name); s != "" {
			id, err := uuid.Parse(s)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, "bad_request", "That room cannot be read.")
				return
			}
			*to = &id
		}
	}
	out := []*packageOut{}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		costs := access.Can(a.Role, access.MealsSetup)
		rows, err := tx.Query(ctx, `select e.id, e.name, e.category, e.price_model, e.price, e.active, e.meal_slot, e.cutoff_hours, e.notice_hours, e.description, e.staff_owner, e.setup_note, e.needs_approval, e.daily_limit, e.photo is not null,
			array(select room_type_id from extra_scope where extra_id = e.id and room_type_id is not null),
			array(select room_id from extra_scope where extra_id = e.id and room_id is not null)
			from extra e where e.property_id = $1 and e.category <> ''
			and (($2::uuid is null and $3::uuid is null) or not exists (select 1 from extra_scope where extra_id = e.id)
				or exists (select 1 from extra_scope s where s.extra_id = e.id and (s.room_id = $2 or s.room_type_id = coalesce($3, (select room_type_id from room where id = $2)))))
			order by lower(e.name)`, a.PropertyID, room, roomType)
		if err != nil {
			return err
		}
		var p packageOut
		if _, err = pgx.ForEachRow(rows, []any{&p.ID, &p.Name, &p.Category, &p.PriceModel, &p.Price, &p.Active, &p.MealSlot, &p.CutoffHours, &p.NoticeHours, &p.Description, &p.StaffOwner, &p.SetupNote, &p.NeedsApproval, &p.DailyLimit, &p.HasPhoto, &p.RoomTypeIDs, &p.RoomIDs}, func() error {
			row := p
			out = append(out, &row)
			return nil
		}); err != nil {
			return err
		}
		for _, p := range out {
			rows, err := tx.Query(ctx, `select p.dish_id, coalesce(d.name, p.item_name), p.item_cost, p.quantity, p.day, p.choice, p.is_default, p.price_share, p.vat_percent
				from package_part p left join dish d on d.id = p.dish_id where p.extra_id = $1 order by p.position`, p.ID)
			if err != nil {
				return err
			}
			if p.Parts, err = pgx.CollectRows(rows, pgx.RowToStructByPos[part]); err != nil {
				return err
			}
			for i := range p.Parts {
				line := &p.Parts[i]
				if !costs {
					line.Cost = nil
				} else if line.DishID != nil {
					cost, err := DishCost(ctx, tx, a.PropertyID, *line.DishID)
					if err == nil {
						line.Cost = &cost
					} else if !errors.Is(err, ErrNoPrice) {
						return err
					}
				}
			}
			if !costs {
				continue
			}
			cost, err := PackageCost(ctx, tx, a.PropertyID, p.ID)
			if errors.Is(err, ErrNoPrice) {
				continue
			}
			if err != nil {
				return err
			}
			p.Cost = &cost
			if p.Price > 0 {
				margin := (p.Price - cost) * 100 / p.Price
				p.Margin = &margin
			}
		}
		return nil
	}, func() { httpx.JSON(w, http.StatusOK, out) })
}

func (in *packageFields) check() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.PriceModel == "included" {
		in.Price = 0
	}
	outside := func(n *int, max int) bool { return n != nil && (*n < 0 || *n > max) }
	switch {
	case in.Name == "" || len(in.Name) > 100:
		return bad("Give the package a name.")
	case !slices.Contains([]string{"breakfast", "in_room", "dining", "lunch", "birthday", "anniversary", "other"}, in.Category),
		!slices.Contains([]string{"included", "person_night", "order", "stay"}, in.PriceModel),
		!slices.Contains([]string{"", "breakfast", "lunch", "dinner"}, in.MealSlot),
		outside(in.CutoffHours, 168), outside(in.NoticeHours, 720), in.DailyLimit != nil && (*in.DailyLimit < 1 || *in.DailyLimit > 10000), len(in.Description) > 1000, len(in.SetupNote) > 500:
		return bad("One of the values cannot be used.")
	case in.PriceModel != "included" && (in.Price < 1 || in.Price > 1_000_000_000):
		return bad("Give a price above 0.")
	case len(in.Parts) < 1 || len(in.Parts) > 30:
		return bad("Add at least one dish or item.")
	}
	share, defaults := 0, map[int]int{}
	for i := range in.Parts {
		p := &in.Parts[i]
		p.Name = strings.TrimSpace(p.Name)
		if p.DishID == nil && (p.Name == "" || len(p.Name) > 100 || p.Cost == nil || *p.Cost < 0 || *p.Cost > 1_000_000_000) {
			return bad("Give each item a name and a cost.")
		}
		if p.Quantity < 1 || p.Quantity > 1000 || p.Choice < 0 || p.PriceShare < 0 || p.PriceShare > 100 || outside(p.VATPercent, 100) ||
			!slices.Contains([]string{"arrival", "every", "chosen"}, p.Day) {
			return bad("One of the parts cannot be used.")
		}
		p.IsDefault = p.IsDefault && p.Choice > 0
		if p.Choice > 0 {
			if _, seen := defaults[p.Choice]; !seen {
				defaults[p.Choice] = 0
			}
			if p.IsDefault {
				defaults[p.Choice]++
			}
		}
		if p.Choice == 0 || p.IsDefault {
			share += p.PriceShare
		}
	}
	for _, n := range defaults {
		if n != 1 {
			return bad("Choose one default in each pick 1 of.")
		}
	}
	if share != 100 {
		return bad("The price shares must add up to 100.")
	}
	return nil
}

// savePackage adds a package (POST) or replaces one (PUT).
func (h *handler) savePackage(w http.ResponseWriter, r *http.Request) {
	var in packageFields
	if !httpx.Decode(w, r, &in) {
		return
	}
	adding := r.Method == http.MethodPost
	id := ids.New()
	waits := false
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		ctx := r.Context()
		if !adding {
			if id, err = uuid.Parse(r.PathValue("id")); err != nil {
				return pgx.ErrNoRows
			}
		}
		if err := in.check(); err != nil {
			return err
		}
		waits, err = keepMargin(ctx, tx, a, h.Clock(), gated{target: id, adding: adding, name: in.Name, kind: "package", body: &in,
			margin: func(tx pgx.Tx) (margin, error) { return packageMargin(ctx, tx, a.PropertyID, id) },
			write: func(tx pgx.Tx, offSale bool) error {
				v := in
				v.Active = v.Active && !offSale
				return h.writePackage(ctx, tx, a, id, adding, &v)
			}})
		return err
	}, func() { saved(w, id, adding, waits) })
}

// saved answers a package or room offer save. 202 means the change waits for the owner.
func saved(w http.ResponseWriter, id uuid.UUID, adding, waits bool) {
	switch {
	case waits:
		httpx.JSON(w, http.StatusAccepted, map[string]any{"id": id, "waiting": true})
	case adding:
		httpx.JSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func packageMargin(ctx context.Context, tx pgx.Tx, property, extra uuid.UUID) (m margin, err error) {
	var model string
	if err = tx.QueryRow(ctx, `select price, active, price_model from extra where id = $1 and property_id = $2`, extra, property).Scan(&m.price, &m.onSale, &model); err != nil {
		return m, err
	}
	m.cost, err = packageCostBy(ctx, tx, marginDishCost, property, extra, nil, 1)
	if errors.Is(err, ErrNoPrice) {
		return m, nil
	}
	m.checked = model != "included" && m.price > 0
	return m, err
}

// writePackage saves a checked package.
func (h *handler) writePackage(ctx context.Context, tx pgx.Tx, a access.Actor, id uuid.UUID, adding bool, in *packageFields) error {
	if in.StaffOwner != nil {
		if ok, err := worksTheDesk(ctx, tx, a.PropertyID, *in.StaffOwner); err != nil {
			return err
		} else if !ok {
			return bad("Choose a staff owner from the front desk, a manager or the owner.")
		}
	}
	unit := "each"
	if in.PriceModel == "person_night" {
		unit = "per_person_night"
	}
	var err error
	if adding {
		_, err = tx.Exec(ctx, `insert into extra (id, organization_id, property_id, name, kind, unit, price, category, price_model, created_at)
				values ($1, $2, $3, $4, 'service', $5, $6, $7, $8, $9)`, id, a.OrgID, a.PropertyID, in.Name, unit, in.Price, in.Category, in.PriceModel, h.Clock())
	}
	if err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `update extra set name = $3, unit = $4, price = $5, category = $6, price_model = $7, active = $8, meal_slot = $9,
			cutoff_hours = $10, notice_hours = $11, description = $12, staff_owner = $13, setup_note = $14,
			needs_approval = $15, daily_limit = $16 where id = $1 and property_id = $2 and category <> '' returning id`,
		id, a.PropertyID, in.Name, unit, in.Price, in.Category, in.PriceModel, in.Active, in.MealSlot, in.CutoffHours, in.NoticeHours, in.Description, in.StaffOwner, strings.TrimSpace(in.SetupNote), in.NeedsApproval, in.DailyLimit).Scan(&id); err != nil {
		return err
	}
	for _, table := range []string{"package_part", "extra_scope"} {
		if _, err := tx.Exec(ctx, `delete from `+table+` where extra_id = $1`, id); err != nil {
			return err
		}
	}
	for i, p := range in.Parts {
		var item *string
		cost := p.Cost
		if p.DishID == nil {
			item = &p.Name
		} else {
			cost = nil
			var one int
			if err := tx.QueryRow(ctx, `select 1 from dish where id = $1 and property_id = $2`, p.DishID, a.PropertyID).Scan(&one); errors.Is(err, pgx.ErrNoRows) {
				return bad("That dish is not in this hotel.")
			} else if err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `insert into package_part (organization_id, extra_id, position, dish_id, item_name, item_cost, quantity, day, choice, is_default, price_share, vat_percent)
				values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`, a.OrgID, id, i, p.DishID, item, cost, p.Quantity, p.Day, p.Choice, p.IsDefault, p.PriceShare, p.VATPercent); err != nil {
			return err
		}
	}
	for _, scope := range []struct {
		column, table string
		ids           []uuid.UUID
	}{{"room_type_id", "room_type", in.RoomTypeIDs}, {"room_id", "room", in.RoomIDs}} {
		for _, chosen := range scope.ids {
			tag, err := tx.Exec(ctx, `insert into extra_scope (organization_id, extra_id, `+scope.column+`)
					select $1, $2, id from `+scope.table+` where id = $3 and property_id = $4`, a.OrgID, id, chosen, a.PropertyID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return bad("That room is not in this hotel.")
			}
		}
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "package.saved", TargetType: "extra", TargetID: id, TargetLabel: in.Name, After: in})
}

type planLink struct {
	MealPlan  string    `json:"mealPlan"`
	PackageID uuid.UUID `json:"packageId"`
	DishID    uuid.UUID `json:"dishId"`
}

// mealPlans are the meal plan names this property's rate plans use.
func mealPlans(ctx context.Context, tx pgx.Tx, property uuid.UUID) ([]string, error) {
	rows, err := tx.Query(ctx, `select distinct meal_plan from rate_plan where property_id = $1 and meal_plan not in ('', 'none') order by 1`, property)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (h *handler) getPlanPackages(w http.ResponseWriter, r *http.Request) {
	var res struct {
		Plans []string   `json:"plans"`
		Links []planLink `json:"links"`
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		if res.Plans, err = mealPlans(r.Context(), tx, a.PropertyID); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select meal_plan, extra_id, dish_id from meal_plan_package where property_id = $1 order by meal_plan`, a.PropertyID)
		if err != nil {
			return err
		}
		res.Links, err = pgx.CollectRows(rows, pgx.RowToStructByPos[planLink])
		return err
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

// putPlanPackages replaces every link of the property.
func (h *handler) putPlanPackages(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Links []planLink `json:"links"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		plans, err := mealPlans(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from meal_plan_package where property_id = $1`, a.PropertyID); err != nil {
			return err
		}
		for _, l := range in.Links {
			if !slices.Contains(plans, l.MealPlan) {
				return bad("No rate plan has that meal plan.")
			}
			tag, err := tx.Exec(ctx, `insert into meal_plan_package (organization_id, property_id, meal_plan, extra_id, dish_id)
				select $1, $2, $3, p.extra_id, p.dish_id from package_part p join extra e on e.id = p.extra_id
				where p.extra_id = $4 and p.dish_id = $5 and e.property_id = $2 limit 1`, a.OrgID, a.PropertyID, l.MealPlan, l.PackageID, l.DishID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return bad("Choose a default dish from the package.")
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "meal_plan_packages.changed", TargetType: "property", TargetID: a.PropertyID, After: in})
	}, func() { w.WriteHeader(http.StatusNoContent) })
}
