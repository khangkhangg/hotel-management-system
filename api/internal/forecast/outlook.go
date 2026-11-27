package forecast

import (
	"context"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/httpx"
)

// Month is one row of "Next 3 months".
type Month struct {
	Month     string  `json:"month"` // first day
	Forecast  int64   `json:"forecast"`
	Low       int64   `json:"low"`
	High      int64   `json:"high"`
	Target    int64   `json:"target"`    // the frozen first forecast for the month
	LastYear  int64   `json:"lastYear"`  // 0 when the hotel has no data for it
	Booked    int64   `json:"booked"`    // room revenue already booked for the month
	BookedPct float64 `json:"bookedPct"` // booked as a percent of the forecast
	Pace      float64 `json:"pace"`      // percent booked now against the same point last year; 0 when unknown
	Occupancy float64 `json:"occupancy"` // expected percent of rooms sold
	Holiday   string  `json:"holiday,omitempty"`
}

type Holiday struct {
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Change is one thing the owner can do, with what it should add over the 3 months.
type Change struct {
	Title  string `json:"title"`
	Kind   string `json:"kind"`
	Effect int64  `json:"effect"`
	Href   string `json:"href"`
}

type Outlook struct {
	Currency string    `json:"currency"`
	Enough   bool      `json:"enough"` // false with under 3 months of history: no forecast
	Months   []Month   `json:"months"`
	Accuracy Result    `json:"accuracy"`
	Holidays []Holiday `json:"holidays"`
	Changes  []Change  `json:"changes"`
}

// shortcut: a country comes from the time zone, for the few countries with a holiday list; replace with a property country when setup asks for one.
var zoneCountry = map[string]string{"Asia/Ho_Chi_Minh": "VN", "Asia/Saigon": "VN", "Asia/Bangkok": "TH", "Asia/Jakarta": "ID", "Asia/Manila": "PH"}

var where = map[string]string{"price": "/prices/suggestions", "promo": "/prices/promo-codes", "extra": "/extras", "reply": "/inbox"}

func (h *handler) forecast(w http.ResponseWriter, r *http.Request) {
	h.reportTx(w, r, func(tx pgx.Tx, a access.Actor, today time.Time, cur string) error {
		ctx := r.Context()
		this := monthStart(today)
		m, err := dayNumbers(ctx, tx, a.PropertyID, this.AddDate(-2, 0, 0), this)
		if err != nil {
			return err
		}
		var pts []Point
		for s := this.AddDate(-2, 0, 0); s.Before(this); s = s.AddDate(0, 1, 0) {
			pts = append(pts, Point{From: s.Format(day), Numbers: sumDays(m, s, s.AddDate(0, 1, 0))})
		}
		hist := monthlyRevenue(pts)
		out := Outlook{Currency: cur, Enough: len(hist) >= minHistory, Months: []Month{}, Holidays: []Holiday{}, Changes: []Change{}}
		out.Accuracy = Backtest(hist, 12)

		var zone string
		if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, a.PropertyID).Scan(&zone); err != nil {
			return err
		}
		hols, err := holidays(ctx, tx, zoneCountry[zone], this.AddDate(-1, 0, 0), this.AddDate(0, 5, 0))
		if err != nil {
			return err
		}
		for _, hd := range hols {
			if hd.To >= today.Format(day) {
				out.Holidays = append(out.Holidays, hd)
			}
		}
		if out.Enough {
			for i := 0; i < 3; i++ {
				mo := this.AddDate(0, i+1, 0)
				row, err := h.month(ctx, tx, a.PropertyID, hist, i+2, mo, today, hols, out.Accuracy.Error, m)
				if err != nil {
					return err
				}
				out.Months = append(out.Months, row)
			}
		}
		if out.Changes, err = changes(ctx, tx, a.PropertyID, h.Clock()); err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	})
}

func holidays(ctx context.Context, tx pgx.Tx, country string, from, to time.Time) ([]Holiday, error) {
	rows, err := tx.Query(ctx, `select name, starts_on, ends_on from holiday where country = $1 and ends_on >= $2 and starts_on < $3 order by starts_on`, country, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Holiday
	for rows.Next() {
		var n string
		var s, e time.Time
		if err := rows.Scan(&n, &s, &e); err != nil {
			return nil, err
		}
		out = append(out, Holiday{n, s.Format(day), e.Format(day)})
	}
	return out, rows.Err()
}

// holidayIn names the holiday that overlaps the month, or "".
func holidayIn(hols []Holiday, mo time.Time) string {
	s, e := mo.Format(day), mo.AddDate(0, 1, -1).Format(day)
	for _, h := range hols {
		if h.From <= e && h.To >= s {
			return h.Name
		}
	}
	return ""
}

// month forecasts one month. h is how many months it is after the last month of history,
// which ends the month before this one, so next month is 2.
func (h *handler) month(ctx context.Context, tx pgx.Tx, property uuid.UUID, hist []int64, ahead int, mo, today time.Time, hols []Holiday, miss float64, actual map[string]Numbers) (Month, error) {
	var booked int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(n.price), 0)
		from reservation_night n join reservation_room rr on rr.id = n.reservation_room_id join reservation r on r.id = rr.reservation_id
		where r.property_id = $1 and rr.active and r.status not in ('cancelled', 'no_show') and n.date >= $2 and n.date < $3`,
		property, mo, mo.AddDate(0, 1, 0)).Scan(&booked); err != nil {
		return Month{}, err
	}
	// what had been booked a year ago, at this point of the year, for the same month
	var bookedThen int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(n.price), 0)
		from reservation_night n join reservation_room rr on rr.id = n.reservation_room_id join reservation r on r.id = rr.reservation_id
		where r.property_id = $1 and rr.active and r.status not in ('cancelled', 'no_show') and n.date >= $2 and n.date < $3 and r.created_at <= $4`,
		property, mo.AddDate(-1, 0, 0), mo.AddDate(-1, 1, 0), h.Clock().AddDate(-1, 0, 0)).Scan(&bookedThen); err != nil {
		return Month{}, err
	}
	pace := 0.0
	if bookedThen > 0 {
		pace = float64(booked) / float64(bookedThen)
	}
	shift, name := 0, holidayIn(hols, mo)
	if lyName := holidayIn(hols, mo.AddDate(-1, 0, 0)); name != "" && lyName == "" {
		shift = 1
	} else if name == "" && lyName != "" {
		shift = -1
	}
	amount, _ := Predict(hist, ahead, pace, shift)
	low, high := Range(amount, miss)
	last := sumDays(actual, mo.AddDate(-1, 0, 0), mo.AddDate(-1, 1, 0))
	row := Month{Month: mo.Format(day), Forecast: amount, Low: low, High: high, LastYear: last.Revenue, Booked: booked, Holiday: name}
	if amount > 0 {
		row.BookedPct = round1(float64(booked) * 100 / float64(amount))
	}
	if pace > 0 {
		row.Pace = round1((pace - 1) * 100)
	}
	if last.Revenue > 0 {
		row.Occupancy = round1(math.Min(100, last.Occupancy*float64(amount)/float64(last.Revenue)))
	}
	// the first forecast of a month is kept as the target and never overwritten
	err := tx.QueryRow(ctx, `insert into forecast_month as f (organization_id, property_id, month, first_amount, first_made_on, last_amount, last_low, last_high)
		values (nullif(current_setting('app.org_id', true), '')::uuid, $1, $2, $3, $4, $3, $5, $6)
		on conflict (property_id, month) do update set last_amount = $3, last_low = $5, last_high = $6, updated_at = now()
		returning f.first_amount`, property, mo, amount, today, low, high).Scan(&row.Target)
	return row, err
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// changes lists the open suggestions with the money each should add.
func changes(ctx context.Context, tx pgx.Tx, property uuid.UUID, now time.Time) ([]Change, error) {
	rows, err := tx.Query(ctx, `select title, kind, expected_effect from suggestion
		where property_id = $1 and state = 'open' and expires_at > $2 and expected_effect > 0 order by expected_effect desc limit 8`, property, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Change{}
	for rows.Next() {
		var c Change
		if err := rows.Scan(&c.Title, &c.Kind, &c.Effect); err != nil {
			return nil, err
		}
		c.Href = where[c.Kind]
		out = append(out, c)
	}
	return out, rows.Err()
}
