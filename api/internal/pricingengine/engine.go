package pricingengine

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/pricing"
	"hotelpms/api/internal/suggest"
)

const horizon = 30 // nights ahead

type nightKey struct {
	roomType uuid.UUID
	date     string
}

type cand struct {
	plan, roomType     uuid.UUID
	planName, roomName string
	date               time.Time
	price              int64
	total, taken       int
	floor, ceiling     *int64
	lowest             *int64
}

// Run writes open price suggestions for the next 30 nights of one property and returns how
// many it wrote. Older open suggestions from earlier runs are expired first, so a night has at
// most one. Nights a person changed or decided on in the last 7 days are left alone.
func Run(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, now time.Time) (int, error) {
	today, currency, err := booking.HotelToday(ctx, tx, org, property, now)
	if err != nil {
		return 0, err
	}
	loc, err := booking.HotelZone(ctx, tx, property)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `update suggestion set state = 'expired' where property_id = $1 and kind = 'price' and state = 'open' and change ? 'ratePlanId'`, property); err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `
select rp.id, rp.name, rt.id, rt.name, d::date, r.price, i.total, i.sold + i.blocked, l.floor_price, l.ceiling_price, rp.lowest_price
from rate_plan rp
join room_type rt on rt.id = rp.room_type_id
cross join generate_series($2::date, $2::date + $4::int, '1 day') d
join rate r on r.rate_plan_id = rp.id and r.date = d::date and not r.closed
join inventory i on i.room_type_id = rt.id and i.date = d::date
left join price_limit l on l.room_type_id = rt.id
where rp.property_id = $1 and i.total > 0
  and not exists (select 1 from price_review v where v.rate_plan_id = rp.id and v.date = d::date and v.reviewed_at > $3::timestamptz - interval '7 days')
  and not exists (select 1 from suggestion s where s.property_id = $1 and s.kind = 'price' and s.state in ('approved', 'rejected', 'undone')
        and s.change->>'ratePlanId' = rp.id::text and s.change->>'date' = to_char(d, 'YYYY-MM-DD') and s.decided_at > $3::timestamptz - interval '7 days')
order by d, rt.name, rp.name`, property, today, now, horizon-1)
	if err != nil {
		return 0, err
	}
	var cands []cand
	plans := map[uuid.UUID]int{}
	for rows.Next() {
		var c cand
		if err := rows.Scan(&c.plan, &c.planName, &c.roomType, &c.roomName, &c.date, &c.price, &c.total, &c.taken, &c.floor, &c.ceiling, &c.lowest); err != nil {
			rows.Close()
			return 0, err
		}
		cands = append(cands, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	pr, err := tx.Query(ctx, `select room_type_id, count(*) from rate_plan where property_id = $1 group by 1`, property)
	if err != nil {
		return 0, err
	}
	for pr.Next() {
		var id uuid.UUID
		var n int
		if err := pr.Scan(&id, &n); err != nil {
			pr.Close()
			return 0, err
		}
		plans[id] = n
	}
	pr.Close()

	// bookings made for each night: in the last 7 days, and in the 3 weeks before that
	pick := map[nightKey][2]float64{}
	pk, err := tx.Query(ctx, `
select rr.room_type_id, to_char(d, 'YYYY-MM-DD'),
  count(*) filter (where r.created_at > $3::timestamptz - interval '7 days'),
  count(*) filter (where r.created_at <= $3::timestamptz - interval '7 days' and r.created_at > $3::timestamptz - interval '28 days')
from reservation_room rr
join reservation r on r.id = rr.reservation_id
cross join generate_series($2::date, $2::date + $4::int, '1 day') d
where r.property_id = $1 and rr.active and r.status <> 'cancelled' and rr.stay @> d::date
group by 1, 2`, property, today, now, horizon-1)
	if err != nil {
		return 0, err
	}
	for pk.Next() {
		var k nightKey
		var recent, older int
		if err := pk.Scan(&k.roomType, &k.date, &recent, &older); err != nil {
			pk.Close()
			return 0, err
		}
		pick[k] = [2]float64{float64(recent), float64(older) / 3}
	}
	pk.Close()

	// nights in the last 4 weeks that sold out
	sold := map[nightKey]bool{}
	so, err := tx.Query(ctx, `select i.room_type_id, to_char(i.date, 'YYYY-MM-DD') from inventory i join room_type t on t.id = i.room_type_id
where t.property_id = $1 and i.date >= $2::date - 28 and i.date < $2::date and i.total > 0 and i.sold + i.blocked >= i.total`, property, today)
	if err != nil {
		return 0, err
	}
	for so.Next() {
		var k nightKey
		if err := so.Scan(&k.roomType, &k.date); err != nil {
			so.Close()
			return 0, err
		}
		sold[k] = true
	}
	so.Close()

	rivals := map[string][]int64{}
	cr, err := tx.Query(ctx, `select to_char(date, 'YYYY-MM-DD'), price from competitor_rate where property_id = $1 and date >= $2::date and date < $2::date + $3::int`, property, today, horizon)
	if err != nil {
		return 0, err
	}
	for cr.Next() {
		var d string
		var p int64
		if err := cr.Scan(&d, &p); err != nil {
			cr.Close()
			return 0, err
		}
		rivals[d] = append(rivals[d], p)
	}
	cr.Close()

	type season struct {
		name     string
		from, to time.Time
		percent  int64
	}
	var seasons []season
	sr, err := tx.Query(ctx, `select name, starts_on, ends_on, percent from pricing_season where property_id = $1 and ends_on >= $2::date order by percent desc`, property, today)
	if err != nil {
		return 0, err
	}
	for sr.Next() {
		var s season
		if err := sr.Scan(&s.name, &s.from, &s.to, &s.percent); err != nil {
			sr.Close()
			return 0, err
		}
		seasons = append(seasons, s)
	}
	sr.Close()

	written := 0
	for _, c := range cands {
		ds := c.date.Format("2006-01-02")
		in := Input{Current: c.price, Total: c.total, Taken: c.taken, DaysAhead: int(c.date.Sub(today).Hours() / 24),
			Weekday: c.date.Weekday().String(), Floor: c.floor, Ceiling: c.ceiling, Lowest: c.lowest, Currency: currency}
		if v, ok := pick[nightKey{c.roomType, ds}]; ok {
			in.Recent, in.Usual = v[0], v[1]
		}
		for i, back := 0, c.date; i < 4; i++ {
			for back = back.AddDate(0, 0, -7); !back.Before(today); back = back.AddDate(0, 0, -7) {
			}
			if sold[nightKey{c.roomType, back.Format("2006-01-02")}] {
				in.SoldOut++
			}
		}
		if m, ok := pricing.Median(rivals[ds]); ok {
			in.Rival = &m
		}
		for _, s := range seasons {
			if !c.date.Before(s.from) && !c.date.After(s.to) {
				p := s.percent
				in.Season, in.SeasonName = &p, s.name
				break
			}
		}
		res, ok := Decide(in)
		if !ok {
			continue
		}
		title := c.roomName
		if plans[c.roomType] > 1 {
			title += " (" + c.planName + ")"
		}
		title += ", " + c.date.Format("2006-01-02")
		expires := nightExpires(c.date, loc, now)
		change := map[string]any{"ratePlanId": c.plan, "date": ds, "from": c.price, "to": res.Price, "wanted": res.Wanted, "parts": res.Parts, "limit": res.Limit, "left": c.total - c.taken}
		if _, err := suggest.Add(ctx, tx, org, suggest.Input{PropertyID: property, Kind: "price", Target: c.roomName + " " + ds, Title: title, Change: change,
			Reason: res.Reasons, ExpectedEffect: res.Effect, Risk: res.Risk, Confidence: res.Confidence, ExpiresAt: expires}); err != nil {
			return 0, err
		}
		written++
	}
	if _, err := tx.Exec(ctx, `insert into pricing_engine_run (id, organization_id, property_id, ran_at, written) values ($1, $2, $3, $4, $5)`, uuid.New(), org, property, now, written); err != nil {
		return 0, err
	}
	return written, nil
}

// RunAll runs the engine for every property that has not run in the last 20 hours.
func RunAll(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	type pair struct{ org, property uuid.UUID }
	var pairs []pair
	if err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select organization_id, property_id from all_properties()`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p pair
			if err := rows.Scan(&p.org, &p.property); err != nil {
				return err
			}
			pairs = append(pairs, p)
		}
		return rows.Err()
	}); err != nil {
		return err
	}
	for _, p := range pairs {
		err := db.WithOrg(ctx, pool, p.org, func(tx pgx.Tx) error {
			var n int
			if err := tx.QueryRow(ctx, `select count(*) from pricing_engine_run where property_id = $1 and ran_at > $2::timestamptz - interval '20 hours'`, p.property, now).Scan(&n); err != nil || n > 0 {
				return err
			}
			_, err := Run(ctx, tx, p.org, p.property, now)
			return err
		})
		if err != nil {
			log.Printf("pricing engine, property %s: %v", p.property, err)
		}
	}
	return nil
}

// RunSweeper runs the engine for every property each interval until the context ends.
func RunSweeper(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("pricing engine")
			if err := RunAll(ctx, pool, time.Now()); err != nil {
				log.Printf("pricing engine: %v", err)
			}
		}
	}
}

// nightExpires is when a suggestion for a night stops being offered: the hotel's own midnight after the night, and never later than 36 hours from now.
func nightExpires(night time.Time, loc *time.Location, now time.Time) time.Time {
	end := time.Date(night.Year(), night.Month(), night.Day()+1, 0, 0, 0, 0, loc)
	if lim := now.Add(36 * time.Hour); lim.Before(end) {
		return lim
	}
	return end
}
