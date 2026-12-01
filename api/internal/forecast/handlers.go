package forecast

import (
	"context"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type handler struct{ httpx.Deps }

// Mount adds the report and forecast routes. Owner, manager and revenue may read them.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	for path, f := range map[string]http.HandlerFunc{"/api/reports/summary": h.summary, "/api/reports/trend": h.trend, "/api/forecast": h.forecast} {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{
			http.MethodGet: httpx.Wrap(access.RequireAny(d, access.ReportsRevenueView)(f)),
		}))
	}
}

const day = "2006-01-02"

// Numbers is what a stretch of nights earned. Money is in the smallest unit.
type Numbers struct {
	Revenue   int64   `json:"revenue"`
	Rooms     int64   `json:"rooms"`
	Extras    int64   `json:"extras"`
	Sold      int     `json:"sold"`
	Available int     `json:"available"`
	Occupancy float64 `json:"occupancy"` // percent, one decimal
	ADR       int64   `json:"adr"`       // room revenue for each room sold
	RevPAR    int64   `json:"revpar"`    // room revenue for each room on sale
}

func (n *Numbers) add(o Numbers) {
	n.Rooms += o.Rooms
	n.Extras += o.Extras
	n.Sold += o.Sold
	n.Available += o.Available
}

func (n Numbers) done() Numbers {
	n.Revenue = n.Rooms + n.Extras
	if n.Available > 0 {
		n.Occupancy = math.Round(float64(n.Sold)*1000/float64(n.Available)) / 10
		n.RevPAR = div(n.Rooms, int64(n.Available))
	}
	n.ADR = div(n.Rooms, int64(n.Sold))
	return n
}

func div(a, b int64) int64 {
	if b == 0 {
		return 0
	}
	return (a + b/2) / b
}

// dayNumbers gives the numbers of each night from..to (to is not included). Cancelled
// and no-show stays do not count. Extras count on the night they were charged for.
func dayNumbers(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time) (map[string]Numbers, error) {
	out := map[string]Numbers{}
	get := func(q string, put func(string, *Numbers, int64, int64)) error {
		rows, err := tx.Query(ctx, q, property, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d time.Time
			var a, b int64
			if err := rows.Scan(&d, &a, &b); err != nil {
				return err
			}
			k := d.Format(day)
			n := out[k]
			put(k, &n, a, b)
			out[k] = n
		}
		return rows.Err()
	}
	if err := get(`select n.date, count(*) filter (where `+booking.SoldOnce+`), coalesce(sum(n.price), 0)
		from reservation_night n join reservation_room rr on rr.id = n.reservation_room_id join reservation r on r.id = rr.reservation_id
		where r.property_id = $1 and rr.active and r.status not in ('cancelled', 'no_show') and n.date >= $2 and n.date < $3 group by n.date`,
		func(_ string, n *Numbers, sold, rev int64) { n.Sold = int(sold); n.Rooms = rev }); err != nil {
		return nil, err
	}
	if err := get(`select i.date, coalesce(sum(i.total - i.blocked), 0), 0
		from inventory i join room_type t on t.id = i.room_type_id where t.property_id = $1 and i.date >= $2 and i.date < $3 group by i.date`,
		func(_ string, n *Numbers, avail, _ int64) { n.Available = int(avail) }); err != nil {
		return nil, err
	}
	// Extra lines have no night, so they count on the hotel's day they were added.
	err := get(`select day, 0, coalesce(sum(amount), 0) from (
			select coalesce(l.night, (l.created_at at time zone p.time_zone)::date) as day, l.quantity * l.unit_price as amount
			from folio_line l join folio f on f.id = l.folio_id join property p on p.id = f.property_id
			where f.property_id = $1 and l.kind = 'extra') x
		where day >= $2 and day < $3 group by day`,
		func(_ string, n *Numbers, _, rev int64) { n.Extras = rev })
	return out, err
}

func sumDays(m map[string]Numbers, from, to time.Time) (n Numbers) {
	for d := from; d.Before(to); d = d.AddDate(0, 0, 1) {
		n.add(m[d.Format(day)])
	}
	return n.done()
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// periodFrom is the first day of the period that today is in.
func periodFrom(period string, today time.Time) (time.Time, bool) {
	switch period {
	case "day":
		return today, true
	case "week":
		return today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7)), true
	case "month":
		return monthStart(today), true
	case "quarter":
		return time.Date(today.Year(), (today.Month()-1)/3*3+1, 1, 0, 0, 0, 0, time.UTC), true
	case "year":
		return time.Date(today.Year(), 1, 1, 0, 0, 0, 0, time.UTC), true
	}
	return today, false
}

// compareRange is the stretch to compare with: the same number of days from the start of
// the period before, or the same dates a year earlier.
func compareRange(compare, period string, from, to time.Time) (time.Time, time.Time, bool) {
	switch compare {
	case "previous":
		prev := from.AddDate(0, 0, -1)
		if period != "day" {
			prev, _ = periodFrom(period, prev)
		}
		return prev, prev.AddDate(0, 0, int(to.Sub(from).Hours()/24)), true
	case "last_year":
		return from.AddDate(-1, 0, 0), to.AddDate(-1, 0, 0), true
	}
	return from, to, false
}

type Summary struct {
	Currency    string   `json:"currency"`
	Period      string   `json:"period"`
	From        string   `json:"from"`
	To          string   `json:"to"` // the last day, included
	CompareFrom string   `json:"compareFrom,omitempty"`
	CompareTo   string   `json:"compareTo,omitempty"`
	Now         Numbers  `json:"now"`
	Before      *Numbers `json:"before,omitempty"`
}

// reportTx runs f for the signed-in hotel with its today and currency.
func (h *handler) reportTx(w http.ResponseWriter, r *http.Request, f func(tx pgx.Tx, a access.Actor, today time.Time, cur string) error) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "no_property", "Choose a property.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		today, cur, err := booking.HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		return f(tx, a, today, cur)
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
}

func (h *handler) summary(w http.ResponseWriter, r *http.Request) {
	period, compare := r.URL.Query().Get("period"), r.URL.Query().Get("compare")
	h.reportTx(w, r, func(tx pgx.Tx, a access.Actor, today time.Time, cur string) error {
		from, ok := periodFrom(period, today)
		if !ok {
			httpx.Error(w, http.StatusBadRequest, "bad_request", "Period is day, week, month, quarter or year.")
			return nil
		}
		to := today.AddDate(0, 0, 1)
		out := Summary{Currency: cur, Period: period, From: from.Format(day), To: today.Format(day)}
		cf, ct, hasCompare := compareRange(compare, period, from, to)
		lo := from
		if hasCompare {
			lo = cf
		}
		m, err := dayNumbers(r.Context(), tx, a.PropertyID, lo, to)
		if err != nil {
			return err
		}
		out.Now = sumDays(m, from, to)
		if hasCompare {
			b := sumDays(m, cf, ct)
			out.Before = &b
			out.CompareFrom, out.CompareTo = cf.Format(day), ct.AddDate(0, 0, -1).Format(day)
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	})
}

// Point is one step of the trend chart.
type Point struct {
	From string `json:"from"`
	Days int    `json:"days"` // fewer than the full step for the step that is still going
	Numbers
}

type Trend struct {
	Currency string  `json:"currency"`
	Step     string  `json:"step"`
	Points   []Point `json:"points"`
	LastYear []Point `json:"lastYear,omitempty"` // day step only: the same days a year earlier
	Expected int64   `json:"expected,omitempty"` // month step: what the current month should end at
}

func (h *handler) trend(w http.ResponseWriter, r *http.Request) {
	step, period := r.URL.Query().Get("step"), r.URL.Query().Get("period")
	h.reportTx(w, r, func(tx pgx.Tx, a access.Actor, today time.Time, cur string) error {
		out := Trend{Currency: cur, Step: step}
		end := today.AddDate(0, 0, 1)
		var starts []time.Time // each step's first day, oldest first; the last one is going on now
		switch step {
		case "month":
			for i := 12; i >= 0; i-- {
				starts = append(starts, monthStart(today).AddDate(0, -i, 0))
			}
		case "week":
			mon, _ := periodFrom("week", today)
			for i := 7; i >= 0; i-- {
				starts = append(starts, mon.AddDate(0, 0, -7*i))
			}
		case "day":
			from, ok := periodFrom(period, today)
			if !ok {
				from, _ = periodFrom("month", today)
			}
			for d := from; d.Before(end); d = d.AddDate(0, 0, 1) {
				starts = append(starts, d)
			}
		default:
			httpx.Error(w, http.StatusBadRequest, "bad_request", "Step is month, week or day.")
			return nil
		}
		next := func(s time.Time) time.Time {
			switch step {
			case "month":
				return s.AddDate(0, 1, 0)
			case "week":
				return s.AddDate(0, 0, 7)
			}
			return s.AddDate(0, 0, 1)
		}
		lo := starts[0]
		if step == "day" {
			lo = lo.AddDate(-1, 0, 0)
		}
		m, err := dayNumbers(r.Context(), tx, a.PropertyID, lo, end)
		if err != nil {
			return err
		}
		for _, s := range starts {
			e := next(s)
			if e.After(end) {
				e = end
			}
			p := Point{From: s.Format(day), Days: int(e.Sub(s).Hours() / 24), Numbers: sumDays(m, s, e)}
			out.Points = append(out.Points, p)
			if step == "day" {
				ly := s.AddDate(-1, 0, 0)
				out.LastYear = append(out.LastYear, Point{From: ly.Format(day), Days: 1, Numbers: sumDays(m, ly, ly.AddDate(0, 0, 1))})
			}
		}
		if step == "month" {
			out.Expected = h.expectedThisMonth(out.Points, today)
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	})
}

// expectedThisMonth is the forecast for the month that is still going, from the months before it.
func (h *handler) expectedThisMonth(points []Point, today time.Time) int64 {
	hist := monthlyRevenue(points[:len(points)-1])
	got, ok := Predict(hist, 1, 0, 0)
	if !ok {
		return 0
	}
	return got
}

// monthlyRevenue is the revenue of each month, from the first month that earned anything.
func monthlyRevenue(points []Point) []int64 {
	var out []int64
	for _, p := range points {
		if p.Revenue > 0 || len(out) > 0 {
			out = append(out, p.Revenue)
		}
	}
	return out
}
