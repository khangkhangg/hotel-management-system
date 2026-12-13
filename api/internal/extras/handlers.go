// Package extras is the catalog of what a hotel sells besides rooms, and selling one to a stay.
package extras

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/notify"
)

type handler struct{ httpx.Deps }

// Mount adds the catalog routes. Owners and managers edit it, and anyone
// who can edit a reservation sells from it.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	wrap := func(f http.HandlerFunc, ps ...access.Permission) http.HandlerFunc {
		return httpx.Wrap(access.RequireAny(d, ps...)(f))
	}
	sell := []access.Permission{access.ReservationsEdit, access.PaymentsTake}
	manage := access.ExtrasManage
	mux.HandleFunc("/api/extras", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  wrap(h.list, append([]access.Permission{manage}, sell...)...),
		http.MethodPost: wrap(h.create, manage)}))
	mux.HandleFunc("/api/extras/overview", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.overview, manage)}))
	mux.HandleFunc("/api/extras/packages", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  wrap(h.packages, append([]access.Permission{manage}, sell...)...),
		http.MethodPost: wrap(h.createPackage, manage)}))
	mux.HandleFunc("/api/extras/packages/{id}", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:   wrap(h.getPackage, manage),
		http.MethodPatch: wrap(h.patchPackage, manage)}))
	mux.HandleFunc("/api/extras/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPatch: wrap(h.patch, manage)}))
	mux.HandleFunc("/api/reservations/{id}/extras", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: wrap(h.sell, sell...)}))
	mux.HandleFunc("/api/reservations/{id}/package", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: wrap(h.sellPackage, sell...)}))
	h.mountServices(mux, wrap, manage)
}

type chanIn struct {
	ChannelID uuid.UUID `json:"channelId"`
	Price     *int64    `json:"price"`
	Sold      *bool     `json:"sold"`
}

func (c chanIn) valid() bool { return c.Price == nil || (*c.Price >= 1 && *c.Price <= 1e9) }

type extraIn struct {
	Name          string   `json:"name"`
	Kind          string   `json:"kind"`
	Unit          string   `json:"unit"`
	Price         int64    `json:"price"`
	Cost          int64    `json:"cost"`
	CostSet       bool     `json:"costSet"` // tells a real cost of 0 from no cost
	ChannelPrices []chanIn `json:"channelPrices"`
	Service
	NeedsArranging bool       `json:"needsArranging"` // the hotel arranges it once a guest has booked it
	MealSlot       string     `json:"mealSlot"`       // "" or breakfast, lunch, dinner: a booked extra counts as portions of its dish
	MealDishID     *uuid.UUID `json:"mealDishId"`
}

func (in *extraIn) valid() bool {
	if !mealSlotOK(in.MealSlot) {
		return false
	}
	for _, c := range in.ChannelPrices {
		if !c.valid() {
			return false
		}
	}
	in.Name = strings.TrimSpace(in.Name)
	return in.Name != "" && len(in.Name) <= 100 && (in.Price >= 1 || in.ByRequest && in.Price == 0) && in.Price <= 1e9 && in.Cost >= 0 && in.Cost <= 1e9 &&
		(in.Kind == "service" || in.Kind == "tour" || in.Kind == "product") &&
		in.Service.ok(in.Unit) &&
		(in.Unit == "each" || in.Unit == "per_night" || in.Unit == "per_person" || in.Unit == "per_person_night" || in.Unit == "per_month")
}

func notFound(w http.ResponseWriter) {
	httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
}

func internal(w http.ResponseWriter) {
	httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
}

func badRef(w http.ResponseWriter) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the sellers and extras and try again.")
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	// Only people who edit rates see switched-off extras, so staff selling never offers one.
	all := r.URL.Query().Get("all") == "1" && access.Can(a.Role, access.ExtrasManage)
	var out []Extra
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		out, e = ListFor(r.Context(), tx, a.PropertyID, r.URL.Query().Get("source"), all, access.Can(a.Role, access.ExtrasManage))
		return e
	})
	if err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

// saveErr answers a failed write: a name already used, or a seller or room plan that is not this hotel's.
func saveErr(w http.ResponseWriter, err error) {
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &pg) && pg.Code == "23505":
		httpx.Error(w, http.StatusConflict, "name_taken", "That name is already used.")
	case errors.As(err, &pg) && (pg.Code == "23503" || pg.Code == "23514"):
		badRef(w)
	case errors.Is(err, pgx.ErrNoRows):
		notFound(w)
	default:
		internal(w)
	}
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in extraIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !in.valid() {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a name, a type, a unit and a price above zero.")
		return
	}
	id := ids.New()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into extra (id, organization_id, property_id, name, kind, unit, price, cost, created_at, description, needs_approval, needs_slot, notice_hours, open_from, open_to, daily_limit, needs_arranging, meal_slot, meal_dish_id, cost_set) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, nullif($14, '')::time, nullif($15, '')::time, nullif($16, 0), $17, $18, $19, $20)`,
			id, a.OrgID, a.PropertyID, in.Name, in.Kind, in.Unit, in.Price, in.Cost, h.Clock(), in.Description, in.ByRequest, in.NeedsSlot, in.LeadHours, in.OpenFrom, in.OpenTo, in.MaxPerDay, in.NeedsArranging, in.MealSlot, in.MealDishID, in.CostSet); err != nil {
			return err
		}
		if err := saveChannelPrices(r.Context(), tx, a.OrgID, a.PropertyID, id, in.ChannelPrices); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "extra.created", TargetType: "extra", TargetID: id, TargetLabel: in.Name, After: in})
	})
	if err != nil {
		saveErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// patch changes the price, the cost, a seller's price or an extra on or off. A field left out keeps its value.
func (h *handler) patch(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var in struct {
		Price          *int64   `json:"price"`
		Cost           *int64   `json:"cost"`
		CostSet        *bool    `json:"costSet"`
		Active         *bool    `json:"active"`
		ChannelPrices  []chanIn `json:"channelPrices"`
		Name           *string  `json:"name"`
		Description    *string  `json:"description"`
		NeedsSlot      *bool    `json:"needsSlot"`
		NeedsArranging *bool    `json:"needsArranging"`
		MealSlot       *string  `json:"mealSlot"`
		MealDishID     *string  `json:"mealDishId"` // "" takes the dish off
		LeadHours      *int     `json:"leadHours"`
		OpenFrom       *string  `json:"openFrom"` // "" clears the hour
		OpenTo         *string  `json:"openTo"`
		MaxPerDay      *int     `json:"maxPerDay"` // 0 clears the limit
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	// The database refuses a free price on anything but a service by request.
	bad := (in.MealSlot != nil && !mealSlotOK(*in.MealSlot)) || (in.MealDishID != nil && *in.MealDishID != "" && uuid.Validate(*in.MealDishID) != nil) || (in.Price != nil && (*in.Price < 0 || *in.Price > 1e9)) || !patchOK(in.Description, in.LeadHours, in.OpenFrom, in.OpenTo, in.MaxPerDay)
	bad = bad || (in.Name != nil && (strings.TrimSpace(*in.Name) == "" || len(*in.Name) > 100))
	bad = bad || (in.Cost != nil && (*in.Cost < 0 || *in.Cost > 1e9))
	for _, c := range in.ChannelPrices {
		bad = bad || !c.valid()
	}
	if bad {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "The price must be above zero.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update extra set price = coalesce($3, price), cost = coalesce($4, cost), cost_set = coalesce($16, cost_set), active = coalesce($5, active),
			   name = coalesce(nullif(btrim($6), ''), name), description = coalesce($7, description), needs_slot = coalesce($8, needs_slot), needs_arranging = coalesce($13, needs_arranging), meal_slot = coalesce($14, meal_slot), meal_dish_id = case when $15::text is null then meal_dish_id else nullif($15::text, '')::uuid end, notice_hours = coalesce($9, notice_hours),
			   open_from = case when $10::text is null then open_from else nullif($10, '')::time end, open_to = case when $11::text is null then open_to else nullif($11, '')::time end,
			   daily_limit = case when $12::int is null then daily_limit else nullif($12, 0) end
			 where id = $1 and property_id = $2`,
			id, a.PropertyID, in.Price, in.Cost, in.Active, in.Name, in.Description, in.NeedsSlot, in.LeadHours, in.OpenFrom, in.OpenTo, in.MaxPerDay, in.NeedsArranging, in.MealSlot, in.MealDishID, in.CostSet)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		if err := saveChannelPrices(r.Context(), tx, a.OrgID, a.PropertyID, id, in.ChannelPrices); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "extra.changed", TargetType: "extra", TargetID: id, After: in})
	})
	if err != nil {
		saveErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id})
}

// sell posts the extra to the stay's folio. The unit scales the quantity: nights and guests come from the stay.
func (h *handler) sell(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	res, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var in struct {
		ExtraID  uuid.UUID `json:"extraId"`
		Quantity int       `json:"quantity"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Quantity < 1 || in.Quantity > 100 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose how many, from 1 to 100.")
		return
	}
	var lineID uuid.UUID
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		lineID, e = Add(r.Context(), tx, a.OrgID, a.PropertyID, res, in.ExtraID, in.Quantity, a.UserID, h.Clock())
		return e
	})
	switch {
	case errors.Is(err, folio.ErrBad):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "That extra cannot be added to this stay in that amount.")
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, folio.ErrNotFound):
		notFound(w)
	case err != nil:
		internal(w)
	default:
		httpx.JSON(w, http.StatusCreated, map[string]any{"id": lineID})
	}
}

// stay is what an extra needs to know about a reservation: where it came from, and how big it is.
type stay struct {
	source                 string
	nights, guests, gNight int
}

// loadStay is pgx.ErrNoRows for a missing or closed stay, or one with no rooms.
func loadStay(ctx context.Context, tx pgx.Tx, prop, reservation uuid.UUID) (s stay, err error) {
	var status string
	if err = tx.QueryRow(ctx, `select status, source_channel from reservation where id = $1 and property_id = $2`, reservation, prop).Scan(&status, &s.source); err != nil {
		return s, err
	}
	if status != "pending" && status != "confirmed" && status != "checked_in" { // a closed stay takes no new charges
		return s, folio.ErrBad
	}
	err = tx.QueryRow(ctx, `select coalesce(max(upper(stay) - lower(stay)), 0), coalesce(sum(adults + children), 0), coalesce(sum((adults + children) * (upper(stay) - lower(stay))), 0)
		from reservation_room x join reservation r on r.id = x.reservation_id where r.id = $1 and r.property_id = $2`, reservation, prop).Scan(&s.nights, &s.guests, &s.gNight)
	if err == nil && s.nights == 0 {
		err = pgx.ErrNoRows
	}
	return s, err
}

func (s stay) scale(unit string, quantity int) int {
	switch unit {
	case "per_night":
		return quantity * s.nights
	case "per_person":
		return quantity * s.guests
	case "per_person_night":
		return quantity * s.gNight
	}
	return quantity
}

// Add posts an extra to a stay's folio at the price its seller pays now, and keeps the cost and commission
// of the sale. A missing, switched-off or foreign extra, or a stay with no rooms, is pgx.ErrNoRows; an extra
// not sold through the stay's seller is folio.ErrBad. A guest booking has no user, so by may be uuid.Nil.
func Add(ctx context.Context, tx pgx.Tx, org, prop, reservation, extra uuid.UUID, quantity int, by uuid.UUID, now time.Time) (uuid.UUID, error) {
	s, err := loadStay(ctx, tx, prop, reservation)
	if err != nil {
		return uuid.Nil, err
	}
	p, err := Resolve(ctx, tx, prop, extra, s.source)
	if err != nil {
		return uuid.Nil, err
	}
	if !p.Sold || p.Price == 0 { // a free service is asked for, never put on the bill
		return uuid.Nil, folio.ErrBad
	}
	// A monthly extra goes on each bill of a long stay, and only the desk may start one.
	if p.Unit == "per_month" {
		if by == uuid.Nil || quantity < 1 || quantity > 1000 {
			return uuid.Nil, folio.ErrBad
		}
		id, err := longstay.AddCharge(ctx, tx, org, prop, reservation, longstay.Charge{ExtraID: &extra, Description: p.Name,
			Quantity: quantity, Price: p.Price, Cost: p.Cost, CommissionBP: p.CommissionBP}, now)
		if errors.Is(err, pgx.ErrNoRows) {
			err = folio.ErrBad
		}
		return id, err
	}
	asked := quantity
	quantity = s.scale(p.Unit, quantity)
	if quantity > folio.MaxQuantity {
		return uuid.Nil, folio.ErrBad
	}
	line, err := post(ctx, tx, org, prop, reservation, by, now, sale{extra: extra, source: s.source, bp: p.CommissionBP, name: p.Name, quantity: quantity, unit: p.Price, amount: p.Price * int64(quantity), cost: new(p.Cost * int64(quantity))})
	if err != nil {
		return line, err
	}
	return line, followUp(ctx, tx, org, prop, reservation, extra, asked, quantity, line, now)
}

// followUp is what a sold extra sets going besides the bill line: an extra that is a meal counts as booked
// portions for the kitchen, and one the hotel must arrange becomes a request for the desk.
func followUp(ctx context.Context, tx pgx.Tx, org, prop, reservation, extra uuid.UUID, asked, billed int, line uuid.UUID, now time.Time) error {
	var slot, unit, name, code string
	var dish *uuid.UUID
	var arrange bool
	if err := tx.QueryRow(ctx, `select e.meal_slot, e.meal_dish_id, e.needs_arranging, e.unit, e.name, r.code from extra e, reservation r where e.id = $1 and r.id = $2`,
		extra, reservation).Scan(&slot, &dish, &arrange, &unit, &name, &code); err != nil {
		return err
	}
	if dish != nil && slot != "" {
		if _, err := tx.Exec(ctx, `insert into reservation_meal (organization_id, property_id, reservation_id, reservation_room_id, source, item, extra_id, position, dish_id, quantity, choice, is_default, slot, day, per_person, ordered)
			select $1, $2, $3, rr.id, 'extra', (select coalesce(max(item), 0) + 1 from reservation_meal where reservation_room_id = rr.id and source = 'extra'), $4, 0, $5, $6, 0, true, $7, 'every', $8, false
			from reservation_room rr where rr.reservation_id = $3 and rr.active`, org, prop, reservation, extra, dish, asked, slot, strings.HasPrefix(unit, "per_person")); err != nil {
			return err
		}
	}
	if !arrange {
		return nil
	}
	id := ids.New()
	if _, err := tx.Exec(ctx, `insert into service_request (id, organization_id, property_id, reservation_id, extra_id, people, created_at, folio_line_id) values ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, org, prop, reservation, extra, min(max(billed, 1), 50), now, line); err != nil {
		return err
	}
	return notify.Send(ctx, tx, notify.Input{OrgID: org, PropertyID: prop, ToRole: access.FrontDesk, Level: notify.ActionNeeded,
		Key: "service-request:" + id.String(), Title: "A guest booked " + name + " on booking " + code + " and it needs arranging", ActionURL: "/inbox/services", Now: now})
}

type sale struct {
	extra, pkg      uuid.UUID
	source, name    string
	bp              int64
	quantity        int
	unit, amount    int64
	cost            *int64 // nil while unknown
	description     string
	singleLineTotal bool // package part: one line holding the whole share
}

// post adds the folio line and the sale record that goes with it.
func post(ctx context.Context, tx pgx.Tx, org, prop, reservation, by uuid.UUID, now time.Time, s sale) (uuid.UUID, error) {
	folioID, _, err := folio.Ensure(ctx, tx, org, prop, reservation, now)
	if err != nil {
		return uuid.Nil, err
	}
	desc, qty, unit := s.name, s.quantity, s.unit
	if s.singleLineTotal {
		desc, qty, unit = s.description, 1, s.amount
	}
	line, err := folio.AddLine(ctx, tx, org, prop, folioID, by, "extra", desc, qty, unit, now)
	if err != nil {
		return uuid.Nil, err
	}
	var pkg *uuid.UUID
	if s.pkg != uuid.Nil {
		pkg = &s.pkg
	}
	_, err = tx.Exec(ctx, `insert into extra_sale (folio_line_id, organization_id, property_id, reservation_id, extra_id, package_id, source, quantity, amount, cost, commission, sold_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		line, org, prop, reservation, s.extra, pkg, s.source, s.quantity, s.amount, s.cost, div(s.amount*s.bp, 10000), now)
	return line, err
}

// div rounds n/d to the nearest whole unit, halves up.
func div(n, d int64) int64 { return (n + d/2) / d }

// Sale is 1 bill line of a package that has already been priced.
type Sale struct {
	Description  string
	Quantity     int
	Unit         int64
	Cost         *int64 // nil while an ingredient has no price
	CommissionBP int64
	VATPercent   int // copied onto the line, so a later change of rate leaves it
}

// AddSale posts a package's line to a stay's folio and records the sale, the same way Add does for a plain extra.
// by is uuid.Nil for a guest. A closed stay is folio.ErrBad.
func AddSale(ctx context.Context, tx pgx.Tx, org, prop, reservation, extra, by uuid.UUID, now time.Time, in Sale) (uuid.UUID, error) {
	s, err := loadStay(ctx, tx, prop, reservation)
	if err != nil {
		return uuid.Nil, err
	}
	line, err := post(ctx, tx, org, prop, reservation, by, now, sale{extra: extra, source: s.source, bp: in.CommissionBP, name: in.Description,
		quantity: in.Quantity, unit: in.Unit, amount: in.Unit * int64(in.Quantity), cost: in.Cost})
	if err != nil {
		return uuid.Nil, err
	}
	_, err = tx.Exec(ctx, `update folio_line set vat_percent = $2 where id = $1`, line, in.VATPercent)
	return line, err
}

func mealSlotOK(s string) bool { return s == "" || s == "breakfast" || s == "lunch" || s == "dinner" }
