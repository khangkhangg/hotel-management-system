package pricing

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type gridDay struct {
	Date    string `json:"date"`
	Price   *int64 `json:"price"`
	Sold    int    `json:"sold"`
	Total   int    `json:"total"`
	Closed  bool   `json:"closed"`
	MinStay int    `json:"minStay"`
}

type gridRow struct {
	RatePlanID   uuid.UUID `json:"ratePlanId"`
	RatePlanName string    `json:"ratePlanName"`
	RoomTypeID   uuid.UUID `json:"roomTypeId"`
	RoomType     string    `json:"roomType"`
	Floor        *int64    `json:"floor"`
	Ceiling      *int64    `json:"ceiling"`
	Lowest       *int64    `json:"lowest"` // the lowest price of the rate plan
	Days         []gridDay `json:"days"`
}

// grid gives each rate plan a row of nights: the price, and how many rooms of the type are sold.
func (h *handler) grid(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	from, e1 := time.Parse("2006-01-02", r.URL.Query().Get("from"))
	to, e2 := time.Parse("2006-01-02", r.URL.Query().Get("to"))
	if e1 != nil || e2 != nil || !to.After(from) || to.Sub(from) > 62*24*time.Hour {
		fail(w, errBad)
		return
	}
	out := []gridRow{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		limits, err := loadLimits(tx, r, a.PropertyID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select rp.id, rp.name, rp.room_type_id, t.name, rp.lowest_price, to_char(d, 'YYYY-MM-DD'), r.price,
			coalesce(i.sold + i.blocked, 0), coalesce(i.total, 0), coalesce(r.closed, false), coalesce(r.min_nights, 1)
			from rate_plan rp join room_type t on t.id = rp.room_type_id
			cross join generate_series($2::date, $3::date - 1, interval '1 day') d
			left join rate r on r.rate_plan_id = rp.id and r.date = d::date
			left join inventory i on i.room_type_id = rp.room_type_id and i.date = d::date
			where rp.property_id = $1 and not exists (select 1 from long_stay_plan l where l.rate_plan_id = rp.id) order by t.name, rp.name, d`, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var g gridRow
			var d gridDay
			if err := rows.Scan(&g.RatePlanID, &g.RatePlanName, &g.RoomTypeID, &g.RoomType, &g.Lowest, &d.Date, &d.Price, &d.Sold, &d.Total, &d.Closed, &d.MinStay); err != nil {
				return err
			}
			if n := len(out); n == 0 || out[n-1].RatePlanID != g.RatePlanID {
				if l, ok := limits[g.RoomTypeID]; ok {
					g.Floor, g.Ceiling = l.floor, l.ceiling
				}
				out = append(out, g)
			}
			out[len(out)-1].Days = append(out[len(out)-1].Days, d)
		}
		return rows.Err()
	})
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// seen is a night as the person saw it before typing.
type seen struct {
	Price   *int64 `json:"price"`
	Closed  bool   `json:"closed"`
	MinStay int    `json:"minStay"`
}

// changed is a save that lost to somebody else.
type changed struct {
	who string
	at  time.Time
}

func (*changed) Error() string { return "pricing: changed by someone else" }

func unchanged(ctx context.Context, tx pgx.Tx, property, plan uuid.UUID, date string, expected seen) error {
	now := seen{MinStay: 1}
	err := tx.QueryRow(ctx, `select price, closed, min_nights from rate where rate_plan_id = $1 and date = $2::date for update`, plan, date).Scan(&now.Price, &now.Closed, &now.MinStay)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if reflect.DeepEqual(now, expected) {
		return nil
	}
	// shortcut: a price changed by an approved suggestion or a job names nobody or an earlier editor, record the editor on the rate row when that matters
	c := &changed{}
	err = tx.QueryRow(ctx, `select coalesce(u.name, ''), a.occurred_at from audit_log a left join app_user u on u.id = a.actor_user_id
		where a.property_id = $1 and (
			a.action in ('price_grid.changed', 'price_suggestions.applied') and a.after @> jsonb_build_array(jsonb_build_object('ratePlanId', $2::text, 'date', $4::text))
			or a.action = 'rates.changed' and a.target_id = $3 and a.after->>'from' <= $4::text and a.after->>'to' > $4::text)
		order by a.seq desc limit 1`, property, plan.String(), plan, date).Scan(&c.who, &c.at)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return c
}

// putGrid sets prices for single nights, and opens or closes a night when a change says closed. Minimum stay and the other rules stay as they were.
func (h *handler) putGrid(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Override *override `json:"override"`
		Changes  []struct {
			RatePlanID uuid.UUID `json:"ratePlanId"`
			Date       string    `json:"date"`
			Price      int64     `json:"price"`
			Closed     *bool     `json:"closed"`
			MinStay    *int      `json:"minStay"`
			Expected   *seen     `json:"expected,omitempty"`
		} `json:"changes"`
	}
	if !read(w, r, &in) {
		return
	}
	if len(in.Changes) == 0 || len(in.Changes) > 400 {
		fail(w, errBad)
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		limits, err := loadLimits(tx, r, a.PropertyID)
		if err != nil {
			return err
		}
		// one grid save per hotel at a time, so two saves cannot both pass the check below
		if _, err := tx.Exec(r.Context(), `select pg_advisory_xact_lock(hashtextextended($1, 7303))`, a.PropertyID.String()); err != nil {
			return err
		}
		today, _, err := booking.HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		var past []string
		for _, c := range in.Changes {
			if d, e := time.Parse("2006-01-02", c.Date); e == nil && d.Before(today) {
				past = append(past, c.Date)
			}
		}
		if len(past) > 0 {
			return &refusal{http.StatusConflict, "past_night", pastMessage, map[string]any{"dates": past}}
		}
		var why *string
		var lim int64
		for _, c := range in.Changes {
			if _, e := time.Parse("2006-01-02", c.Date); e != nil || c.Price < 1 || c.Price > 1e11 || c.MinStay != nil && (*c.MinStay < 1 || *c.MinStay > 30) {
				return errBad
			}
			var rt uuid.UUID
			if err := tx.QueryRow(r.Context(), `select room_type_id from rate_plan where id = $1 and property_id = $2`, c.RatePlanID, a.PropertyID).Scan(&rt); err != nil {
				return err
			}
			l := limits[rt]
			if err := belowLowest(tx, r, c.RatePlanID, c.Price); err != nil {
				return err
			}
			reason, err := limitDecision(c.Price, l, in.Override, a.Role)
			if err != nil {
				return err
			}
			if reason != nil {
				why, lim = reason, c.Price
			}

			if c.Expected != nil {
				if err := unchanged(r.Context(), tx, a.PropertyID, c.RatePlanID, c.Date, *c.Expected); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(r.Context(), `insert into rate (rate_plan_id, date, organization_id, price, closed, min_nights, limit_override_reason) values ($1, $2, $3, $4, coalesce($5, false), coalesce($6, 1), $7)
				on conflict (rate_plan_id, date) do update set price = excluded.price, closed = coalesce($5, rate.closed), min_nights = coalesce($6, rate.min_nights), limit_override_reason = excluded.limit_override_reason`, c.RatePlanID, c.Date, a.OrgID, c.Price, c.Closed, c.MinStay, reason); err != nil {
				return err
			}
			// A price typed by hand is a decision: the night is not suggested again.
			if _, err := tx.Exec(r.Context(), `insert into price_review (organization_id, rate_plan_id, date, reviewed_at) values ($1, $2, $3, $4)
				on conflict (rate_plan_id, date) do update set reviewed_at = excluded.reviewed_at`, a.OrgID, c.RatePlanID, c.Date, h.Clock()); err != nil {
				return err
			}
			// an open suggestion for that night is decided by the same hand
			if _, err := tx.Exec(r.Context(), `update suggestion set state = 'expired' where property_id = $1 and kind = 'price' and state = 'open' and change->>'ratePlanId' = $2::text and change->>'date' = $3`, a.PropertyID, c.RatePlanID, c.Date); err != nil {
				return err
			}
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "price_grid.changed", TargetType: "property", TargetID: a.PropertyID, After: auditAfter(in.Changes, why, lim)})
	})
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
