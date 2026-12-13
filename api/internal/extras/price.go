package extras

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ChannelPrice is what one seller pays for an extra. A nil price means the base price; not sold hides the extra there.
type ChannelPrice struct {
	ChannelID uuid.UUID `json:"channelId"`
	Name      string    `json:"channelName"`
	Price     *int64    `json:"price"`
	Sold      bool      `json:"sold"`
}

// Extra is one catalog row. Cost and margin are filled only for people who may see them.
type Extra struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Unit      string    `json:"unit"`
	Price     int64     `json:"price"`
	Active    bool      `json:"active"`
	Cost      *int64    `json:"cost,omitempty"`
	CostSet   bool      `json:"costSet,omitempty"`
	MarginPct *int64    `json:"marginPct,omitempty"`
	Service
	NeedsArranging bool           `json:"needsArranging"`
	MealSlot       string         `json:"mealSlot"`
	MealDish       *uuid.UUID     `json:"mealDishId"`
	HasPhoto       bool           `json:"hasPhoto"`
	Prices         []ChannelPrice `json:"prices"`
}

// channelFor finds the seller a stay's source belongs to: by name, and the hotel's own page by the direct seller.
// It is a name match because a reservation keeps its source as text. A source with no seller has no row and pays the base price.
func channelFor(ctx context.Context, tx pgx.Tx, prop uuid.UUID, source string) (id uuid.UUID, bp int64, found bool, err error) {
	if source == "" {
		return
	}
	err = tx.QueryRow(ctx, `select id, commission_bp from sales_channel
		where property_id = $1 and active and (lower(name) = lower($2) or ($2 = 'website' and kind = 'direct'))
		order by (lower(name) = lower($2)) desc, created_at limit 1`, prop, source).Scan(&id, &bp)
	if err == pgx.ErrNoRows {
		return id, 0, false, nil
	}
	return id, bp, err == nil, err
}

// ListFor is the one place that answers what an extra costs a guest. The desk, the guest booking page and the
// catalog all read it. With a source, the price is the seller's price and extras not sold there are left out.
func ListFor(ctx context.Context, tx pgx.Tx, prop uuid.UUID, source string, inactive, withCost bool) ([]Extra, error) {
	rows, err := tx.Query(ctx, `select id, name, kind, unit, price, cost, cost_set, active, description, needs_approval and category = '', needs_slot, coalesce(notice_hours, 0), coalesce(to_char(open_from, 'HH24:MI'), ''), coalesce(to_char(open_to, 'HH24:MI'), ''), coalesce(daily_limit, 0), photo is not null, needs_arranging, meal_slot, meal_dish_id from extra where property_id = $1 and (active or $2)
		and not exists (select 1 from package_part where extra_id = extra.id) order by name`, prop, inactive)
	if err != nil {
		return nil, err
	}
	out := []Extra{}
	byID := map[uuid.UUID]int{}
	for rows.Next() {
		var e Extra
		var cost int64
		var costSet bool
		if err := rows.Scan(&e.ID, &e.Name, &e.Kind, &e.Unit, &e.Price, &cost, &costSet, &e.Active, &e.Description, &e.ByRequest, &e.NeedsSlot, &e.LeadHours, &e.OpenFrom, &e.OpenTo, &e.MaxPerDay, &e.HasPhoto, &e.NeedsArranging, &e.MealSlot, &e.MealDish); err != nil {
			rows.Close()
			return nil, err
		}
		if withCost {
			m := int64(0)
			if e.Price > 0 {
				m = (e.Price - cost) * 100 / e.Price
			}
			e.Cost, e.CostSet, e.MarginPct = &cost, costSet, &m
		}
		e.Prices = []ChannelPrice{}
		byID[e.ID] = len(out)
		out = append(out, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ch, _, found, err := channelFor(ctx, tx, prop, source)
	if err != nil {
		return nil, err
	}
	ps, err := tx.Query(ctx, `select p.extra_id, p.sales_channel_id, c.name, p.price, p.sold from extra_channel_price p join sales_channel c on c.id = p.sales_channel_id where p.property_id = $1 order by c.name`, prop)
	if err != nil {
		return nil, err
	}
	defer ps.Close()
	hidden := map[uuid.UUID]bool{}
	for ps.Next() {
		var x uuid.UUID
		var cp ChannelPrice
		if err := ps.Scan(&x, &cp.ChannelID, &cp.Name, &cp.Price, &cp.Sold); err != nil {
			return nil, err
		}
		i, ok := byID[x]
		if !ok {
			continue
		}
		out[i].Prices = append(out[i].Prices, cp)
		if found && cp.ChannelID == ch {
			hidden[x] = !cp.Sold
			if cp.Price != nil {
				out[i].Price = *cp.Price
			}
		}
	}
	if err := ps.Err(); err != nil {
		return nil, err
	}
	kept := out[:0]
	for _, e := range out {
		if !hidden[e.ID] {
			kept = append(kept, e)
		}
	}
	return kept, nil
}

// Priced is one extra as a seller would be charged for it now.
type Priced struct {
	Name, Unit   string
	Price, Cost  int64
	CommissionBP int64
	Sold         bool
}

// Resolve prices one extra for a stay's source. A missing or switched-off extra is pgx.ErrNoRows.
func Resolve(ctx context.Context, tx pgx.Tx, prop, extra uuid.UUID, source string) (p Priced, err error) {
	if err = tx.QueryRow(ctx, `select name, unit, price, cost from extra where id = $1 and property_id = $2 and active`, extra, prop).Scan(&p.Name, &p.Unit, &p.Price, &p.Cost); err != nil {
		return p, err
	}
	p.Sold = true
	ch, bp, found, err := channelFor(ctx, tx, prop, source)
	if err != nil || !found {
		return p, err
	}
	p.CommissionBP = bp
	var price *int64
	var sold bool
	err = tx.QueryRow(ctx, `select price, sold from extra_channel_price where extra_id = $1 and sales_channel_id = $2`, extra, ch).Scan(&price, &sold)
	if err == pgx.ErrNoRows {
		return p, nil
	}
	if err == nil {
		p.Sold = sold
		if price != nil {
			p.Price = *price
		}
	}
	return p, err
}

// saveChannelPrices writes the seller prices given. A seller with no price that is still sold goes back to the base: its row is removed.
func saveChannelPrices(ctx context.Context, tx pgx.Tx, org, prop, extra uuid.UUID, in []chanIn) error {
	for _, c := range in {
		var err error
		if c.Price == nil && (c.Sold == nil || *c.Sold) {
			_, err = tx.Exec(ctx, `delete from extra_channel_price where extra_id = $1 and sales_channel_id = $2 and property_id = $3`, extra, c.ChannelID, prop)
		} else {
			_, err = tx.Exec(ctx, `insert into extra_channel_price (extra_id, sales_channel_id, organization_id, property_id, price, sold) values ($1, $2, $3, $4, $5, coalesce($6, true))
				on conflict (extra_id, sales_channel_id) do update set price = $5, sold = coalesce($6, true)`, extra, c.ChannelID, org, prop, c.Price, c.Sold)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
