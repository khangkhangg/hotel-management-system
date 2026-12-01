package meals

import (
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
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/rooms"
)

// ErrNotOffered means the offer is off sale, or does not cover the stay's room type, dates or number of nights.
var ErrNotOffered = errors.New("meals: the offer is not sold for this stay")

type OfferStay struct {
	Property, RoomType uuid.UUID
	From, To           time.Time
	Adults, Children   int
}

// Quote is what a stay on an offer costs the guest. Cost and margin are nil while an ingredient has no price.
type Quote struct {
	Room, Added, Total      int64
	Cost, Margin, MarginPct *int64 // margin is on the added price only
}

type offerItem struct {
	PackageID uuid.UUID `json:"packageId"`
	Day       string    `json:"day"`
	Time      string    `json:"time"`
}

// offerCost is what the offer's packages cost for these nights and guests.
func offerCost(ctx context.Context, tx pgx.Tx, property uuid.UUID, items []offerItem, nights, guests int) (*int64, error) {
	var sum int64
	for _, item := range items {
		cost, err := PackageCost(ctx, tx, property, item.PackageID)
		if errors.Is(err, ErrNoPrice) {
			return nil, nil
		} else if err != nil {
			return nil, err
		}
		if item.Day == "every" {
			cost *= int64(nights)
		}
		sum += cost * int64(guests)
	}
	return &sum, nil
}

func (q *Quote) setCost(cost *int64) {
	if q.Cost = cost; cost != nil && q.Added > 0 {
		margin := q.Added - *cost
		pct := margin * 100 / q.Added
		q.Margin, q.MarginPct = &margin, &pct
	}
}

func offerItems(ctx context.Context, tx pgx.Tx, offer uuid.UUID) ([]offerItem, error) {
	rows, err := tx.Query(ctx, `select extra_id, day, coalesce(to_char(at_time, 'HH24:MI'), '') from room_offer_item where offer_id = $1 order by position`, offer)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[offerItem])
}

// OfferQuote prices a stay: the base plan's nights plus the added price.
// A missing offer, room type or base rate is ErrNotOffered.
func OfferQuote(ctx context.Context, tx pgx.Tx, offer uuid.UUID, stay OfferStay) (q Quote, err error) {
	var plan uuid.UUID
	var model string
	var added int64
	nights := int(stay.To.Sub(stay.From).Hours() / 24)
	err = tx.QueryRow(ctx, `select p.rate_plan_id, o.price_model, o.added_price from room_offer o join room_offer_plan p on p.offer_id = o.id
		where o.id = $1 and o.property_id = $2 and p.room_type_id = $3 and o.on_sale and o.min_nights <= $4
		and (o.sale_from is null or o.sale_from <= $5) and (o.sale_to is null or o.sale_to >= $5)`,
		offer, stay.Property, stay.RoomType, nights, stay.From).Scan(&plan, &model, &added)
	if errors.Is(err, pgx.ErrNoRows) {
		return q, ErrNotOffered
	} else if err != nil {
		return q, err
	}
	if _, q.Room, err = rooms.Price(ctx, tx, plan, stay.From, stay.To, stay.Adults, stay.Children); errors.Is(err, rooms.ErrNoRate) {
		return q, ErrNotOffered
	} else if err != nil {
		return q, err
	}
	guests := 1
	if q.Added = added; model == "person_night" {
		guests = stay.Adults + stay.Children
		q.Added = added * int64(guests*nights)
	}
	q.Total = q.Room + q.Added
	items, err := offerItems(ctx, tx, offer)
	if err != nil {
		return q, err
	}
	cost, err := offerCost(ctx, tx, stay.Property, items, nights, guests)
	q.setCost(cost)
	return q, err
}

type offerFields struct {
	Name        string      `json:"name"`
	RatePlanIDs []uuid.UUID `json:"ratePlanIds"`
	AddedPrice  int64       `json:"addedPrice"`
	PriceModel  string      `json:"priceModel"`
	SaleFrom    string      `json:"saleFrom"`
	SaleTo      string      `json:"saleTo"`
	MinNights   int         `json:"minNights"`
	OnSale      bool        `json:"onSale"`
	Description string      `json:"description"`
	Items       []offerItem `json:"items"`
}

type offerOut struct {
	ID        uuid.UUID `json:"id"`
	HasPhoto  bool      `json:"hasPhoto"`
	Cost      *int64    `json:"cost,omitempty"`
	Margin    *int64    `json:"margin,omitempty"`
	MarginPct *int64    `json:"marginPct,omitempty"`
	offerFields
}

// planOut is a rate plan an offer can be based on, with today's price for the editor's example night.
type planOut struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	RoomTypeID     uuid.UUID `json:"roomTypeId"`
	RoomType       string    `json:"roomType"`
	Price          *int64    `json:"price"`
	FreeCancelDays *int      `json:"freeCancelDays"`
	Penalty        string    `json:"penalty"`
}

func (h *handler) mountOffers(mux *http.ServeMux) {
	view := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.OrdersView)(f))
	}
	setup := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.MealsSetup)(f))
	}
	mux.HandleFunc("/api/meals/offers", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: view(h.listOffers), http.MethodPost: setup(h.saveOffer),
	}))
	mux.HandleFunc("/api/meals/offers/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: setup(h.saveOffer)}))
	mux.HandleFunc("/api/meals/offers/{id}/photo", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: view(h.getPhoto("room_offer")), http.MethodPost: setup(h.putPhoto("room_offer")),
	}))
}

func (h *handler) listOffers(w http.ResponseWriter, r *http.Request) {
	var res struct {
		Offers []*offerOut `json:"offers"`
		Plans  []planOut   `json:"plans"`
	}
	res.Offers = []*offerOut{}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		rows, err := tx.Query(ctx, `select o.id, o.name, o.added_price, o.price_model, coalesce(o.sale_from::text, ''), coalesce(o.sale_to::text, ''),
			o.min_nights, o.on_sale, o.description, o.photo is not null,
			array(select rate_plan_id from room_offer_plan where offer_id = o.id order by room_type_id)
			from room_offer o where o.property_id = $1 order by lower(o.name)`, a.PropertyID)
		if err != nil {
			return err
		}
		var o offerOut
		if _, err = pgx.ForEachRow(rows, []any{&o.ID, &o.Name, &o.AddedPrice, &o.PriceModel, &o.SaleFrom, &o.SaleTo, &o.MinNights, &o.OnSale, &o.Description, &o.HasPhoto, &o.RatePlanIDs}, func() error {
			row := o
			res.Offers = append(res.Offers, &row)
			return nil
		}); err != nil {
			return err
		}
		for _, o := range res.Offers {
			if o.Items, err = offerItems(ctx, tx, o.ID); err != nil {
				return err
			}
			if !access.Can(a.Role, access.MealsSetup) {
				continue
			}
			// The list's margin is for 1 person night, or for 1 stay of the minimum nights.
			q, nights := Quote{Added: o.AddedPrice}, o.MinNights
			if o.PriceModel == "person_night" {
				nights = 1
			}
			cost, err := offerCost(ctx, tx, a.PropertyID, o.Items, nights, 1)
			if err != nil {
				return err
			}
			q.setCost(cost)
			o.Cost, o.Margin, o.MarginPct = q.Cost, q.Margin, q.MarginPct
		}
		var today time.Time // not booking.HotelToday, because booking imports this package
		err = tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date from property where id = $1`, a.PropertyID, h.Clock()).Scan(&today)
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `select p.id, p.name, t.id, t.name, (select price from rate where rate_plan_id = p.id and date = $2),
			p.free_cancel_until_days, p.late_cancel_penalty from rate_plan p join room_type t on t.id = p.room_type_id
			where p.property_id = $1 and not exists (select 1 from long_stay_plan l where l.rate_plan_id = p.id) order by p.name, t.name`, a.PropertyID, today)
		if err != nil {
			return err
		}
		res.Plans, err = pgx.CollectRows(rows, pgx.RowToStructByPos[planOut])
		return err
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

func (in *offerFields) check() error {
	in.Name = strings.TrimSpace(in.Name)
	for _, d := range []string{in.SaleFrom, in.SaleTo} {
		if _, err := time.Parse("2006-01-02", d); d != "" && err != nil {
			return bad("Give the sale dates as dates.")
		}
	}
	switch {
	case in.Name == "" || len(in.Name) > 100:
		return bad("Give the offer a name.")
	case in.AddedPrice < 1 || in.AddedPrice > 1_000_000_000:
		return bad("Give an added price above 0.")
	case !slices.Contains([]string{"person_night", "stay"}, in.PriceModel) || in.MinNights < 1 || in.MinNights > 365 || len(in.Description) > 1000:
		return bad("One of the values cannot be used.")
	case in.SaleFrom != "" && in.SaleTo != "" && in.SaleTo < in.SaleFrom:
		return bad("The sale ends before it starts.")
	case len(in.RatePlanIDs) < 1:
		return bad("Choose a base rate plan and at least 1 room type.")
	case len(in.Items) < 1 || len(in.Items) > 20:
		return bad("Add at least 1 package.")
	}
	for _, item := range in.Items {
		if _, err := time.Parse("15:04", item.Time); (item.Time != "" && err != nil) || !slices.Contains([]string{"arrival", "every"}, item.Day) {
			return bad("One of the packages cannot be used.")
		}
	}
	return nil
}

// saveOffer adds a room offer (POST) or replaces one (PUT).
func (h *handler) saveOffer(w http.ResponseWriter, r *http.Request) {
	var in offerFields
	if !httpx.Decode(w, r, &in) {
		return
	}
	adding := r.Method == http.MethodPost
	id := ids.New()
	waits := false
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		err := in.check()
		if err != nil {
			return err
		}
		if !adding {
			if id, err = uuid.Parse(r.PathValue("id")); err != nil {
				return pgx.ErrNoRows
			}
		}
		waits, err = keepMargin(ctx, tx, a, h.Clock(), gated{target: id, adding: adding, name: in.Name, kind: "offer", body: &in,
			margin: func(tx pgx.Tx) (margin, error) { return offerMargin(ctx, tx, a.PropertyID, id) },
			write: func(tx pgx.Tx, offSale bool) error {
				v := in
				v.OnSale = v.OnSale && !offSale
				return h.writeOffer(ctx, tx, a, id, adding, &v)
			}})
		return err
	}, func() { saved(w, id, adding, waits) })
}

// offerMargin is the added price against the cost, for 1 person night or for 1 stay of the minimum nights, as the list shows it.
func offerMargin(ctx context.Context, tx pgx.Tx, property, offer uuid.UUID) (m margin, err error) {
	var model string
	var nights int
	if err = tx.QueryRow(ctx, `select added_price, on_sale, price_model, min_nights from room_offer where id = $1 and property_id = $2`, offer, property).
		Scan(&m.price, &m.onSale, &model, &nights); err != nil {
		return m, err
	}
	if model == "person_night" {
		nights = 1
	}
	items, err := offerItems(ctx, tx, offer)
	if err != nil {
		return m, err
	}
	for _, item := range items {
		cost, err := packageCostBy(ctx, tx, marginDishCost, property, item.PackageID, nil, 1)
		if errors.Is(err, ErrNoPrice) {
			return m, nil
		} else if err != nil {
			return m, err
		}
		if item.Day == "every" {
			cost *= int64(nights)
		}
		m.cost += cost
	}
	m.checked = m.price > 0
	return m, nil
}

// writeOffer saves a checked room offer.
func (h *handler) writeOffer(ctx context.Context, tx pgx.Tx, a access.Actor, id uuid.UUID, adding bool, in *offerFields) error {
	var err error
	args := []any{id, a.PropertyID, in.Name, in.AddedPrice, in.PriceModel, in.SaleFrom, in.SaleTo, in.MinNights, in.OnSale, in.Description}
	if adding {
		_, err = tx.Exec(ctx, `insert into room_offer (id, property_id, name, added_price, price_model, sale_from, sale_to, min_nights, on_sale, description, organization_id, created_at)
				values ($1, $2, $3, $4, $5, nullif($6, '')::date, nullif($7, '')::date, $8, $9, $10, $11, $12)`, append(args, a.OrgID, h.Clock())...)
	} else {
		err = tx.QueryRow(ctx, `update room_offer set name = $3, added_price = $4, price_model = $5, sale_from = nullif($6, '')::date, sale_to = nullif($7, '')::date,
				min_nights = $8, on_sale = $9, description = $10 where id = $1 and property_id = $2 returning id`, args...).Scan(&id)
	}
	if err != nil {
		return err
	}
	for _, table := range []string{"room_offer_plan", "room_offer_item"} {
		if _, err := tx.Exec(ctx, `delete from `+table+` where offer_id = $1`, id); err != nil {
			return err
		}
	}
	for _, plan := range in.RatePlanIDs {
		tag, err := tx.Exec(ctx, `insert into room_offer_plan (organization_id, offer_id, room_type_id, rate_plan_id)
				select $1, $2, room_type_id, id from rate_plan p where id = $3 and property_id = $4 and not exists (select 1 from long_stay_plan l where l.rate_plan_id = p.id)
				on conflict do nothing`, a.OrgID, id, plan, a.PropertyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return bad("Choose 1 base rate plan of this hotel for each room type.")
		}
	}
	for i, item := range in.Items {
		tag, err := tx.Exec(ctx, `insert into room_offer_item (organization_id, offer_id, position, extra_id, day, at_time)
				select $1, $2, $3, id, $5, nullif($6, '')::time from extra where id = $4 and property_id = $7 and category <> ''`,
			a.OrgID, id, i, item.PackageID, item.Day, item.Time, a.PropertyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return bad("That package is not in this hotel.")
		}
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "room_offer.saved", TargetType: "room_offer", TargetID: id, TargetLabel: in.Name, After: in})
}
