package extras

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// SourceRevenue is what extras earned from stays that came through one source, between from (included) and to (excluded).
// The sources unit reads it.
type SourceRevenue struct {
	Source     string `json:"source"`
	Revenue    int64  `json:"revenue"`
	Cost       *int64 `json:"cost"` // nil while any sale's cost is unknown
	Commission int64  `json:"commission"`
}

// RevenueBySource sums the sales made in the period by where the stay came from, biggest first.
func RevenueBySource(ctx context.Context, tx pgx.Tx, prop uuid.UUID, from, to time.Time) ([]SourceRevenue, error) {
	rows, err := tx.Query(ctx, `select source, sum(amount), case when count(cost) = count(*) then sum(cost)::bigint end, sum(commission) from extra_sale
		where property_id = $1 and sold_at >= $2 and sold_at < $3 group by source order by sum(amount) desc, source`, prop, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SourceRevenue{}
	for rows.Next() {
		var s SourceRevenue
		if err := rows.Scan(&s.Source, &s.Revenue, &s.Cost, &s.Commission); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type sourceOut struct {
	SourceRevenue
	Stays     int `json:"stays"`
	WithExtra int `json:"staysWithExtras"`
	RatePct   int `json:"ratePct"`
}

type extraSold struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Sold    int       `json:"sold"`
	Revenue int64     `json:"revenue"`
	Cost    *int64    `json:"cost"`
	Kept    *int64    `json:"kept"`
	// share of revenue kept after cost, in whole percent
	MarginPct *int64 `json:"marginPct"`
}

type suggestion struct {
	ExtraID    uuid.UUID `json:"extraId"`
	ExtraName  string    `json:"extraName"`
	Source     string    `json:"source"`
	RatePct    int       `json:"ratePct"`
	BestSource string    `json:"bestSource"`
	BestPct    int       `json:"bestRatePct"`
	Gain       int64     `json:"gain"`
}

type overviewOut struct {
	From            string       `json:"from"`
	To              string       `json:"to"`
	Revenue         int64        `json:"revenue"`
	Cost            *int64       `json:"cost"`
	Commission      int64        `json:"commission"`
	Kept            *int64       `json:"kept"`
	KeptPct         *int64       `json:"keptPct"`
	SharePct        int64        `json:"sharePct"`
	LastYearRevenue int64        `json:"lastYearRevenue"`
	Extras          []extraSold  `json:"extras"`
	Sources         []sourceOut  `json:"sources"`
	Suggestions     []suggestion `json:"suggestions"`
}

func pct(n, d int64) int64 {
	if d <= 0 {
		return 0
	}
	return div(n*100, d)
}

// overview answers the Extras screen: what extras earned, what was kept, how it compares with last year,
// which sources buy them, and what to offer where. Money figures are for owners and managers only.
func (h *handler) overview(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	to, e1 := time.Parse("2006-01-02", r.URL.Query().Get("to"))
	if e1 != nil {
		n := h.Clock()
		to = time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
	}
	from, e2 := time.Parse("2006-01-02", r.URL.Query().Get("from"))
	if e2 != nil || from.After(to) {
		from = to.AddDate(0, 0, -89)
	}
	end := to.AddDate(0, 0, 1)
	o := overviewOut{From: from.Format("2006-01-02"), To: to.Format("2006-01-02"), Extras: []extraSold{}, Sources: []sourceOut{}, Suggestions: []suggestion{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		bySource, err := RevenueBySource(ctx, tx, a.PropertyID, from, end)
		if err != nil {
			return err
		}
		stays := map[string][2]int{}
		rows, err := tx.Query(ctx, `select r.source_channel, count(*), count(*) filter (where exists (select 1 from extra_sale s where s.reservation_id = r.id))
			from reservation r where r.property_id = $1 and r.created_at >= $2 and r.created_at < $3 and r.status <> 'cancelled' group by 1`, a.PropertyID, from, end)
		if err != nil {
			return err
		}
		for rows.Next() {
			var s string
			var n, k int
			if err := rows.Scan(&s, &n, &k); err != nil {
				rows.Close()
				return err
			}
			stays[s] = [2]int{n, k}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		seen := map[string]bool{}
		var cost int64
		known := true
		for _, s := range bySource {
			o.Revenue, o.Commission = o.Revenue+s.Revenue, o.Commission+s.Commission
			if s.Cost == nil {
				known = false
			} else {
				cost += *s.Cost
			}
			c := stays[s.Source]
			o.Sources = append(o.Sources, sourceOut{SourceRevenue: s, Stays: c[0], WithExtra: c[1], RatePct: int(pct(int64(c[1]), int64(c[0])))})
			seen[s.Source] = true
		}
		for s, c := range stays {
			if !seen[s] {
				o.Sources = append(o.Sources, sourceOut{SourceRevenue: SourceRevenue{Source: s, Cost: new(int64(0))}, Stays: c[0], WithExtra: c[1], RatePct: int(pct(int64(c[1]), int64(c[0])))})
			}
		}
		sort.SliceStable(o.Sources, func(i, j int) bool {
			if o.Sources[i].Revenue != o.Sources[j].Revenue {
				return o.Sources[i].Revenue > o.Sources[j].Revenue
			}
			return o.Sources[i].Source < o.Sources[j].Source
		})
		if known {
			kept := o.Revenue - cost - o.Commission
			o.Cost, o.Kept, o.KeptPct = &cost, &kept, new(pct(kept, o.Revenue))
		}

		xs, err := tx.Query(ctx, `select e.id, e.name, sum(s.quantity), sum(s.amount), case when count(s.cost) = count(*) then sum(s.cost)::bigint end, sum(s.commission) from extra_sale s join extra e on e.id = s.extra_id
			where s.property_id = $1 and s.sold_at >= $2 and s.sold_at < $3 group by e.id, e.name order by sum(s.amount) desc, e.name`, a.PropertyID, from, end)
		if err != nil {
			return err
		}
		for xs.Next() {
			var x extraSold
			var com int64
			if err := xs.Scan(&x.ID, &x.Name, &x.Sold, &x.Revenue, &x.Cost, &com); err != nil {
				xs.Close()
				return err
			}
			if x.Cost != nil {
				x.Kept = new(x.Revenue - *x.Cost - com)
				x.MarginPct = new(pct(x.Revenue-*x.Cost, x.Revenue))
			}
			o.Extras = append(o.Extras, x)
		}
		xs.Close()
		if err := xs.Err(); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select coalesce(sum(amount), 0) from extra_sale where property_id = $1 and sold_at >= $2 and sold_at < $3`,
			a.PropertyID, from.AddDate(-1, 0, 0), end.AddDate(-1, 0, 0)).Scan(&o.LastYearRevenue); err != nil {
			return err
		}
		// shortcut: all revenue is every folio line posted in the period, room lines included; replace with the reports package total
		var all int64
		if err := tx.QueryRow(ctx, `select coalesce(sum(l.quantity * l.unit_price), 0) from folio_line l join folio f on f.id = l.folio_id
			join reservation r on r.id = f.reservation_id where r.property_id = $1 and l.created_at >= $2 and l.created_at < $3`, a.PropertyID, from, end).Scan(&all); err != nil {
			return err
		}
		o.SharePct = pct(o.Revenue, all)
		o.Suggestions = suggest(o)
		return nil
	})
	if err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, o)
}

// suggest points each weaker source at the best seller's rate, with the extra that earns most per sale.
// shortcut: gain is stays times the rate gap times the average kept per sale; replace with a fitted model when there is a year of data.
func suggest(o overviewOut) []suggestion {
	out := []suggestion{}
	var best *sourceOut
	for i := range o.Sources {
		s := &o.Sources[i]
		if s.Stays >= 1 && (best == nil || s.RatePct > best.RatePct) {
			best = s
		}
	}
	var top *extraSold // only extras with a known cost can be compared
	for _, x := range o.Extras {
		if x.Kept != nil && (top == nil || x.Sold > 0 && *x.Kept/int64(x.Sold) > *top.Kept/int64(max(top.Sold, 1))) {
			top = &x
		}
	}
	if top == nil {
		return out
	}
	perSale := *top.Kept / int64(max(top.Sold, 1))
	for _, s := range o.Sources {
		if best == nil || s.Source == best.Source || s.Stays < 1 || s.RatePct >= best.RatePct {
			continue
		}
		out = append(out, suggestion{ExtraID: top.ID, ExtraName: top.Name, Source: s.Source, RatePct: s.RatePct, BestSource: best.Source, BestPct: best.RatePct,
			Gain: div(int64(s.Stays)*int64(best.RatePct-s.RatePct)*perSale, 100)})
	}
	return out
}
