package reports

import (
	"encoding/csv"
	"fmt"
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

// Period is seven nights, from the first through the night before To. Money is in the smallest unit.
type Period struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	Sold      int     `json:"sold"`
	Available int     `json:"available"`
	Revenue   int64   `json:"revenue"`
	Occupancy float64 `json:"occupancy"` // percent of rooms sold, one decimal
	ADR       int64   `json:"adr"`       // room revenue per room sold
	RevPAR    int64   `json:"revpar"`    // room revenue per room available
}

// Night is one of the next 14 nights. Pickup counts room nights booked in the last 7 days, PickupBefore the 7 days before that.
type Night struct {
	Date         string `json:"date"`
	Booked       int    `json:"booked"`
	Pickup       int    `json:"pickup"`
	PickupBefore int    `json:"pickupBefore"`
}

// Weekly is the last 7 nights against the 7 before, and the pickup for the next 14 nights.
type Weekly struct {
	Currency     string  `json:"currency"`
	ThisWeek     Period  `json:"thisWeek"`
	LastWeek     Period  `json:"lastWeek"`
	Nights       []Night `json:"nights"`
	Pickup       int     `json:"pickup"`
	PickupBefore int     `json:"pickupBefore"`
}

// OccupancyPercent is the percent of rooms sold, one decimal. An overbooked night stops at 100.
func OccupancyPercent(sold, available int) float64 {
	return math.Round(float64(min(sold, available))*1000/float64(available)) / 10
}

func ratio(num, den int64) int64 {
	if den == 0 {
		return 0
	}
	return (num + den/2) / den
}

func window(r *http.Request, tx pgx.Tx, property uuid.UUID, from, to time.Time) (p Period, err error) {
	p.From, p.To = from.Format("2006-01-02"), to.Format("2006-01-02")
	err = tx.QueryRow(r.Context(), `
		select (select count(*) filter (where `+booking.SoldOnce+`) from reservation_night n join reservation_room rr on rr.id = n.reservation_room_id join reservation r on r.id = rr.reservation_id
		        where r.property_id = $1 and rr.active and r.status not in ('cancelled', 'no_show') and n.date >= $2 and n.date < $3),
		       (select coalesce(sum(n.price), 0) from reservation_night n join reservation_room rr on rr.id = n.reservation_room_id join reservation r on r.id = rr.reservation_id
		        where r.property_id = $1 and rr.active and r.status not in ('cancelled', 'no_show') and n.date >= $2 and n.date < $3),
		       (select coalesce(sum(i.total - i.blocked), 0) from inventory i join room_type t on t.id = i.room_type_id
		        where t.property_id = $1 and i.date >= $2 and i.date < $3)`, property, from, to).Scan(&p.Sold, &p.Revenue, &p.Available)
	if p.Available > 0 {
		p.Occupancy = OccupancyPercent(p.Sold, p.Available)
	}
	p.ADR, p.RevPAR = ratio(p.Revenue, int64(p.Sold)), ratio(p.Revenue, int64(p.Available))
	return
}

func (h *handler) weekly(r *http.Request) (out Weekly, status int, err error) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		return out, http.StatusBadRequest, fmt.Errorf("Choose a property.")
	}
	now := h.Clock()
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		today, cur, err := booking.HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, now)
		if err != nil {
			return err
		}
		out.Currency = cur
		if out.ThisWeek, err = window(r, tx, a.PropertyID, today.AddDate(0, 0, -7), today); err != nil {
			return err
		}
		if out.LastWeek, err = window(r, tx, a.PropertyID, today.AddDate(0, 0, -14), today.AddDate(0, 0, -7)); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `
			select to_char(g.d, 'YYYY-MM-DD'), count(n.date) filter (where `+booking.SoldOnce+`),
			       count(n.date) filter (where x.created_at > $2::timestamptz - interval '7 days' and `+booking.SoldOnce+`),
			       count(n.date) filter (where x.created_at <= $2::timestamptz - interval '7 days' and x.created_at > $2::timestamptz - interval '14 days' and `+booking.SoldOnce+`)
			from generate_series($3::date, $3::date + 13, interval '1 day') g(d)
			left join (reservation_night n join reservation_room rr on rr.id = n.reservation_room_id
			           join reservation x on x.id = rr.reservation_id and x.property_id = $1 and rr.active and x.status not in ('cancelled', 'no_show'))
			       on n.date = g.d::date
			group by g.d order by g.d`, a.PropertyID, now, today)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var n Night
			if err := rows.Scan(&n.Date, &n.Booked, &n.Pickup, &n.PickupBefore); err != nil {
				return err
			}
			out.Pickup, out.PickupBefore = out.Pickup+n.Pickup, out.PickupBefore+n.PickupBefore
			out.Nights = append(out.Nights, n)
		}
		return rows.Err()
	})
	if err != nil {
		return out, http.StatusInternalServerError, fmt.Errorf("Something went wrong.")
	}
	return out, http.StatusOK, nil
}

func (h *handler) weeklyJSON(w http.ResponseWriter, r *http.Request) {
	out, status, err := h.weekly(r)
	if err != nil {
		httpx.Error(w, status, "weekly", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) weeklyCSV(w http.ResponseWriter, r *http.Request) {
	out, status, err := h.weekly(r)
	if err != nil {
		httpx.Error(w, status, "weekly", err.Error())
		return
	}
	cur, a, b := out.Currency, out.ThisWeek, out.LastWeek
	rows := [][]string{
		{"measure", "this week", "last week"},
		{"occupancy %", fmt.Sprintf("%.1f", a.Occupancy), fmt.Sprintf("%.1f", b.Occupancy)},
		{"adr", amount(a.ADR, cur), amount(b.ADR, cur)},
		{"revpar", amount(a.RevPAR, cur), amount(b.RevPAR, cur)},
		{"pickup", fmt.Sprint(out.Pickup), fmt.Sprint(out.PickupBefore)},
	}
	for _, n := range out.Nights {
		rows = append(rows, []string{"pickup " + n.Date, fmt.Sprint(n.Pickup), fmt.Sprint(n.PickupBefore)})
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="weekly-numbers-`+a.To+`.csv"`)
	_ = csv.NewWriter(w).WriteAll(rows)
}
