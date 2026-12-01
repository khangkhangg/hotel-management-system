package extras

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

type itemIn struct {
	ExtraID  uuid.UUID `json:"extraId"`
	Quantity int       `json:"quantity"`
}

type packageIn struct {
	Name       string     `json:"name"`
	ChannelID  *uuid.UUID `json:"channelId"`
	RatePlanID *uuid.UUID `json:"ratePlanId"`
	Nights     int        `json:"nights"`
	RoomPrice  int64      `json:"roomPrice"`
	GuestPrice int64      `json:"guestPrice"`
	Active     *bool      `json:"active"`
	Items      []itemIn   `json:"items"`
}

func (in *packageIn) valid() bool {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 100 || in.Nights < 1 || in.Nights > 365 || in.RoomPrice < 0 || in.GuestPrice < in.RoomPrice || in.GuestPrice < 1 || in.GuestPrice > 1e10 || len(in.Items) < 1 || len(in.Items) > 20 {
		return false
	}
	seen := map[uuid.UUID]bool{}
	for _, it := range in.Items {
		if it.Quantity < 1 || it.Quantity > 100 || seen[it.ExtraID] {
			return false
		}
		seen[it.ExtraID] = true
	}
	return true
}

// Part is one included extra: its share of the package price, and what it costs the hotel.
type Part struct {
	ExtraID  uuid.UUID `json:"extraId"`
	Name     string    `json:"name"`
	Quantity int       `json:"quantity"`
	Price    int64     `json:"price"`
	Cost     int64     `json:"cost"`
}

// Effect is what the hotel keeps from a package, next to selling the same things one by one.
type Effect struct {
	Commission int64 `json:"commission"`
	Cost       int64 `json:"cost"`
	Kept       int64 `json:"kept"`
	Without    int64 `json:"without"`
}

// Package is a room stay plus extras sold to a seller at one price.
type Package struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	ChannelID   *uuid.UUID `json:"channelId"`
	ChannelName string     `json:"channelName"`
	RatePlanID  *uuid.UUID `json:"ratePlanId"`
	Nights      int        `json:"nights"`
	RoomPrice   int64      `json:"roomPrice"`
	GuestPrice  int64      `json:"guestPrice"`
	Active      bool       `json:"active"`
	Items       []itemIn   `json:"items"`
	Parts       []Part     `json:"parts,omitempty"`
	Effect      *Effect    `json:"effect,omitempty"`
}

// loadPackage reads one package. Parts and effect are filled when full is set (owners and managers).
func loadPackage(ctx context.Context, tx pgx.Tx, prop, id uuid.UUID, full bool) (Package, error) {
	p := Package{Items: []itemIn{}}
	var bp int64
	var channelName *string
	err := tx.QueryRow(ctx, `select k.id, k.name, k.sales_channel_id, c.name, coalesce(c.commission_bp, 0), k.rate_plan_id, k.nights, k.room_price, k.guest_price, k.active
		from extra_package k left join sales_channel c on c.id = k.sales_channel_id where k.id = $1 and k.property_id = $2`, id, prop).
		Scan(&p.ID, &p.Name, &p.ChannelID, &channelName, &bp, &p.RatePlanID, &p.Nights, &p.RoomPrice, &p.GuestPrice, &p.Active)
	if err != nil {
		return p, err
	}
	if channelName != nil {
		p.ChannelName = *channelName
	}
	rows, err := tx.Query(ctx, `select i.extra_id, i.quantity, e.name, e.price, e.cost from extra_package_item i join extra e on e.id = i.extra_id where i.package_id = $1 order by e.name`, id)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	var basis []int64 // standard price of each part, to split the extras share
	for rows.Next() {
		var it itemIn
		var name string
		var price, cost int64
		if err := rows.Scan(&it.ExtraID, &it.Quantity, &name, &price, &cost); err != nil {
			return p, err
		}
		p.Items = append(p.Items, it)
		p.Parts = append(p.Parts, Part{ExtraID: it.ExtraID, Name: name, Quantity: it.Quantity, Cost: cost * int64(it.Quantity)})
		basis = append(basis, price*int64(it.Quantity))
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	// The extras share of the guest price goes to the parts by their standard price; the last part takes the rounding.
	share, total, left := p.GuestPrice-p.RoomPrice, int64(0), p.GuestPrice-p.RoomPrice
	for _, b := range basis {
		total += b
	}
	for i := range p.Parts {
		if i == len(p.Parts)-1 || total == 0 {
			p.Parts[i].Price = left
		} else {
			p.Parts[i].Price = share * basis[i] / total
		}
		left -= p.Parts[i].Price
	}
	if !full {
		p.Parts = nil
		return p, nil
	}
	var cost, apart int64
	for i, pt := range p.Parts {
		cost += pt.Cost
		apart += basis[i]
	}
	commission := div(p.GuestPrice*bp, 10000)
	without := p.RoomPrice + apart
	p.Effect = &Effect{Commission: commission, Cost: cost, Kept: p.GuestPrice - commission - cost, Without: without - div(without*bp, 10000) - cost}
	return p, nil
}

func (h *handler) packages(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	full := access.Can(a.Role, access.ExtrasManage)
	out := []Package{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select id from extra_package where property_id = $1 and (active or $2) order by name`, a.PropertyID, full)
		if err != nil {
			return err
		}
		var list []uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			list = append(list, id)
		}
		rows.Close()
		for _, id := range list {
			p, err := loadPackage(r.Context(), tx, a.PropertyID, id, full)
			if err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	if err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) getPackage(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var p Package
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		p, e = loadPackage(r.Context(), tx, a.PropertyID, id, true)
		return e
	})
	if err != nil {
		saveErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (h *handler) createPackage(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in packageIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !in.valid() {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a name, the nights, a guest price that covers the room, and at least one extra.")
		return
	}
	id := ids.New()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into extra_package (id, organization_id, property_id, name, sales_channel_id, rate_plan_id, nights, room_price, guest_price)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, id, a.OrgID, a.PropertyID, in.Name, in.ChannelID, in.RatePlanID, in.Nights, in.RoomPrice, in.GuestPrice); err != nil {
			return err
		}
		if err := saveItems(r.Context(), tx, a.OrgID, a.PropertyID, id, in.Items); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "extra.package_created", TargetType: "extra_package", TargetID: id, TargetLabel: in.Name, After: in})
	})
	if err != nil {
		saveErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// saveItems replaces the parts of a package. An extra from another hotel is not found, so the insert fails.
func saveItems(ctx context.Context, tx pgx.Tx, org, prop, pkg uuid.UUID, items []itemIn) error {
	if _, err := tx.Exec(ctx, `delete from extra_package_item where package_id = $1`, pkg); err != nil {
		return err
	}
	for _, it := range items {
		tag, err := tx.Exec(ctx, `insert into extra_package_item (package_id, extra_id, organization_id, quantity) select $1, id, $3, $4 from extra where id = $2 and property_id = $5`, pkg, it.ExtraID, org, it.Quantity, prop)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
	}
	return nil
}

// patchPackage changes a package or switches it off. Packages already sold keep their folio lines.
func (h *handler) patchPackage(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var in packageIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !in.valid() {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a name, the nights, a guest price that covers the room, and at least one extra.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update extra_package set name = $3, sales_channel_id = $4, rate_plan_id = $5, nights = $6, room_price = $7, guest_price = $8, active = coalesce($9, active)
			where id = $1 and property_id = $2`, id, a.PropertyID, in.Name, in.ChannelID, in.RatePlanID, in.Nights, in.RoomPrice, in.GuestPrice, in.Active)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		if err := saveItems(r.Context(), tx, a.OrgID, a.PropertyID, id, in.Items); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "extra.package_changed", TargetType: "extra_package", TargetID: id, TargetLabel: in.Name, After: in})
	})
	if err != nil {
		saveErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id})
}

// sellPackage posts each part of the package to the folio, so the guest sees one price and the folio shows the parts.
func (h *handler) sellPackage(w http.ResponseWriter, r *http.Request) {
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
		PackageID uuid.UUID `json:"packageId"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		s, err := loadStay(ctx, tx, a.PropertyID, res)
		if err != nil {
			return err
		}
		p, err := loadPackage(ctx, tx, a.PropertyID, in.PackageID, true)
		if err != nil {
			return err
		}
		if !p.Active {
			return pgx.ErrNoRows
		}
		_, bp, _, err := channelFor(ctx, tx, a.PropertyID, s.source)
		if err != nil {
			return err
		}
		for _, pt := range p.Parts {
			desc := p.Name + ": " + pt.Name
			if _, err := post(ctx, tx, a.OrgID, a.PropertyID, res, a.UserID, h.Clock(), sale{extra: pt.ExtraID, pkg: p.ID, source: s.source, bp: bp, quantity: pt.Quantity, amount: pt.Price, cost: new(pt.Cost), description: desc, singleLineTotal: true}); err != nil {
				return err
			}
		}
		return nil
	})
	switch {
	case errors.Is(err, folio.ErrBad):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "That package cannot be added to this stay.")
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, folio.ErrNotFound):
		notFound(w)
	case err != nil:
		internal(w)
	default:
		httpx.JSON(w, http.StatusCreated, map[string]any{"id": in.PackageID})
	}
}
