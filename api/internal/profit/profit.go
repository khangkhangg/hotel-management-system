// Package profit works out what a hotel keeps: revenue, less commission, staff, room,
// extras and fixed costs (spec Profit). Pay rates and costs are for the owner only.
package profit

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// Hours says how many minutes each person worked (clocked) or is planned to work, from
// the duty and schedule packages. NoHours answers zero until those exist.
type Hours interface {
	Minutes(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time, clocked bool) (map[uuid.UUID]int64, error)
}

type NoHours struct{}

func (NoHours) Minutes(context.Context, pgx.Tx, uuid.UUID, time.Time, time.Time, bool) (map[uuid.UUID]int64, error) {
	return nil, nil
}

type StaffRow struct {
	UserID  uuid.UUID `json:"userId"`
	Name    string    `json:"name"`
	Minutes int64     `json:"minutes"`
	Rate    int64     `json:"rate"`
	Amount  int64     `json:"amount"`
}

type FixedRow struct {
	Name    string `json:"name"`
	Monthly int64  `json:"monthly"`
	Amount  int64  `json:"amount"`
	Days    int    `json:"days"`
}

// Figures is the profit statement for one period. Staff, Gross and Profit mean nothing
// when HasStaff is false: no hours were known for the period.
type Figures struct {
	Revenue         int64      `json:"revenue"`
	Commission      int64      `json:"commission"`
	Discounts       int64      `json:"discounts"`
	Kept            int64      `json:"kept"`
	Staff           int64      `json:"staff"`
	RoomCosts       int64      `json:"roomCosts"`
	ExtrasCost      int64      `json:"extrasCost"`
	Gross           int64      `json:"gross"`
	Fixed           int64      `json:"fixed"`
	Profit          int64      `json:"profit"`
	HasStaff        bool       `json:"hasStaff"`
	OccupiedNights  int64      `json:"occupiedNights"`
	AvailableNights int64      `json:"availableNights"`
	StaffRows       []StaffRow `json:"staffRows,omitempty"`
	FixedRows       []FixedRow `json:"fixedRows,omitempty"`
	missing         []string
}

type Report struct {
	From     string   `json:"from"`
	To       string   `json:"to"`
	Estimate bool     `json:"estimate"`
	Missing  []string `json:"missing"`
	TargetBP int64    `json:"targetBp"`
	Current  Figures  `json:"current"`
	Last     *Figures `json:"last"`
	// cost per room sold and profit per available room night, in the smallest unit
	CostPerRoomSold   int64 `json:"costPerRoomSold"`
	ProfitPerRoomHave int64 `json:"profitPerRoomHave"`
}

type RoomCost struct {
	RoomTypeID uuid.UUID `json:"roomTypeId"`
	Name       string    `json:"name,omitempty"`
	Cost       int64     `json:"cost"`
}

type PayRate struct {
	UserID uuid.UUID `json:"userId"`
	Name   string    `json:"name,omitempty"`
	Rate   int64     `json:"rate"`
}

type FixedCost struct {
	Name    string `json:"name"`
	Monthly int64  `json:"monthly"`
}

type Setup struct {
	StaffTargetBP int64       `json:"staffTargetBp"`
	ExtrasCostBP  int64       `json:"extrasCostBp"`
	RoomCosts     []RoomCost  `json:"roomCosts"`
	PayRates      []PayRate   `json:"payRates"`
	FixedCosts    []FixedCost `json:"fixedCosts"`
}

type handler struct {
	httpx.Deps
	hours Hours
}

// Mount adds the routes. Only the owner may use them.
func Mount(hours Hours) httpx.Mount {
	return func(mux *http.ServeMux, d httpx.Deps) {
		h := &handler{d, hours}
		wrap := func(f http.HandlerFunc) http.HandlerFunc {
			return httpx.Wrap(access.Require(d, access.ProfitManage)(f))
		}
		mux.HandleFunc("/api/profit/setup", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.getSetup), http.MethodPut: wrap(h.putSetup)}))
		mux.HandleFunc("/api/profit/report", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.report)}))
		mux.HandleFunc("/api/profit/forecast", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.forecast)}))
	}
}

func bad(w http.ResponseWriter) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the dates and try again.")
}

func fail(w http.ResponseWriter) {
	httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
}

// scope is the signed-in owner and the property they work in.
func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

const day = "2006-01-02"

func date(s string) (time.Time, bool) {
	t, err := time.Parse(day, s)
	return t, err == nil
}

func (h *handler) getSetup(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	s := Setup{RoomCosts: []RoomCost{}, PayRates: []PayRate{}, FixedCosts: []FixedCost{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		// a property with no row yet has zero for both
		if err := tx.QueryRow(ctx, `select coalesce(max(staff_target_bp), 0), coalesce(max(extras_cost_bp), 0) from profit_setting where property_id = $1`, a.PropertyID).Scan(&s.StaffTargetBP, &s.ExtrasCostBP); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select rt.id, rt.name, coalesce(rc.cost, 0) from room_type rt
			left join profit_room_cost rc on rc.room_type_id = rt.id and rc.property_id = rt.property_id
			where rt.property_id = $1 order by rt.name`, a.PropertyID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var c RoomCost
			if err := rows.Scan(&c.RoomTypeID, &c.Name, &c.Cost); err != nil {
				rows.Close()
				return err
			}
			s.RoomCosts = append(s.RoomCosts, c)
		}
		rows.Close()
		if rows.Err() != nil {
			return rows.Err()
		}
		rows, err = tx.Query(ctx, `select distinct u.id, u.name, coalesce(pr.rate, 0) from membership m
			join app_user u on u.id = m.user_id
			left join profit_pay_rate pr on pr.user_id = u.id and pr.property_id = $1
			where m.status = 'active' and (m.property_id is null or m.property_id = $1) order by u.name, u.id`, a.PropertyID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var p PayRate
			if err := rows.Scan(&p.UserID, &p.Name, &p.Rate); err != nil {
				rows.Close()
				return err
			}
			s.PayRates = append(s.PayRates, p)
		}
		rows.Close()
		if rows.Err() != nil {
			return rows.Err()
		}
		rows, err = tx.Query(ctx, `select name, monthly from profit_fixed_cost where property_id = $1 order by name`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var f FixedCost
			if err := rows.Scan(&f.Name, &f.Monthly); err != nil {
				return err
			}
			s.FixedCosts = append(s.FixedCosts, f)
		}
		return rows.Err()
	})
	if err != nil {
		fail(w)
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

// putSetup replaces the whole setup. A pay rate of zero or less means no rate is set.
func (h *handler) putSetup(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var s Setup
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || s.StaffTargetBP < 0 || s.StaffTargetBP > 10000 || s.ExtrasCostBP < 0 || s.ExtrasCostBP > 10000 {
		bad(w)
		return
	}
	for _, c := range s.RoomCosts {
		if c.Cost < 0 {
			bad(w)
			return
		}
	}
	for _, f := range s.FixedCosts {
		if strings.TrimSpace(f.Name) == "" || f.Monthly < 0 {
			bad(w)
			return
		}
	}
	invalid := false
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		if _, err := tx.Exec(ctx, `insert into profit_setting (property_id, organization_id, staff_target_bp, extras_cost_bp) values ($1, $2, $3, $4)
			on conflict (property_id) do update set staff_target_bp = $3, extras_cost_bp = $4`, a.PropertyID, a.OrgID, s.StaffTargetBP, s.ExtrasCostBP); err != nil {
			return err
		}
		for _, t := range []string{"profit_room_cost", "profit_pay_rate", "profit_fixed_cost"} {
			if _, err := tx.Exec(ctx, `delete from `+t+` where property_id = $1`, a.PropertyID); err != nil {
				return err
			}
		}
		for _, c := range s.RoomCosts {
			if c.Cost == 0 {
				continue
			}
			tag, err := tx.Exec(ctx, `insert into profit_room_cost (property_id, room_type_id, organization_id, cost)
				select $1, id, $2, $4 from room_type where id = $3 and property_id = $1`, a.PropertyID, a.OrgID, c.RoomTypeID, c.Cost)
			if err != nil {
				return err
			}
			invalid = invalid || tag.RowsAffected() == 0
		}
		for _, p := range s.PayRates {
			if p.Rate <= 0 {
				continue
			}
			tag, err := tx.Exec(ctx, `insert into profit_pay_rate (property_id, user_id, organization_id, rate)
				select $1, $3, $2, $4 where exists (select 1 from membership where user_id = $3 and organization_id = $2)`, a.PropertyID, a.OrgID, p.UserID, p.Rate)
			if err != nil {
				return err
			}
			invalid = invalid || tag.RowsAffected() == 0
		}
		for _, f := range s.FixedCosts {
			if _, err := tx.Exec(ctx, `insert into profit_fixed_cost (id, property_id, organization_id, name, monthly) values ($1, $2, $3, $4, $5)`,
				ids.New(), a.PropertyID, a.OrgID, strings.TrimSpace(f.Name), f.Monthly); err != nil {
				return err
			}
		}
		if invalid {
			return pgx.ErrNoRows
		}
		// pay rates are private: the entry says that they changed, never what they are
		return audit.Record(ctx, tx, audit.Entry{Action: "profit.setup.changed", TargetType: "profit_setup", TargetID: a.PropertyID, TargetLabel: "Profit setup",
			After: map[string]int{"roomCosts": len(s.RoomCosts), "payRates": len(s.PayRates), "fixedCosts": len(s.FixedCosts)}})
	})
	if invalid {
		bad(w)
		return
	}
	if err != nil {
		fail(w)
		return
	}
	h.getSetup(w, r)
}

func (h *handler) report(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	from, ok1 := date(r.URL.Query().Get("from"))
	to, ok2 := date(r.URL.Query().Get("to"))
	if !ok1 || !ok2 || to.Before(from) || to.Sub(from) > 366*24*time.Hour {
		bad(w)
		return
	}
	var out Report
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		cur, err := h.figures(r.Context(), tx, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		last, err := h.figures(r.Context(), tx, a.PropertyID, from.AddDate(-1, 0, 0), to.AddDate(-1, 0, 0))
		if err != nil {
			return err
		}
		out = Report{From: from.Format(day), To: to.Format(day), Missing: cur.missing, Current: *cur}
		out.Estimate = len(cur.missing) > 0 || !to.Before(today(h.Clock()))
		if last.Revenue > 0 {
			out.Last = last
		}
		if cur.OccupiedNights > 0 {
			out.CostPerRoomSold = (cur.Staff + cur.RoomCosts + cur.ExtrasCost) / cur.OccupiedNights
		}
		if cur.AvailableNights > 0 {
			out.ProfitPerRoomHave = cur.Profit / cur.AvailableNights
		}
		return tx.QueryRow(r.Context(), `select coalesce(max(staff_target_bp), 0) from profit_setting where property_id = $1`, a.PropertyID).Scan(&out.TargetBP)
	})
	if err != nil {
		fail(w)
		return
	}
	if out.Missing == nil {
		out.Missing = []string{}
	}
	httpx.JSON(w, http.StatusOK, out)
}

type month struct {
	Month    string `json:"month"`
	Revenue  int64  `json:"revenue"`
	Profit   int64  `json:"profit"`
	Estimate bool   `json:"estimate"`
	HasStaff bool   `json:"hasStaff"`
}

// forecast gives one row per month, from the month that holds "from".
func (h *handler) forecast(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	from := today(h.Clock())
	if s := r.URL.Query().Get("from"); s != "" {
		var ok bool
		if from, ok = date(s); !ok {
			bad(w)
			return
		}
	}
	n := 6
	if s := r.URL.Query().Get("months"); s != "" {
		var err error
		if n, err = strconv.Atoi(s); err != nil || n < 1 || n > 24 {
			bad(w)
			return
		}
	}
	first := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
	out := []month{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		for i := 0; i < n; i++ {
			m := first.AddDate(0, i, 0)
			end := m.AddDate(0, 1, -1)
			f, err := h.figures(r.Context(), tx, a.PropertyID, m, end)
			if err != nil {
				return err
			}
			out = append(out, month{m.Format("2006-01"), f.Revenue, f.Profit, len(f.missing) > 0 || !end.Before(today(h.Clock())), f.HasStaff})
		}
		return nil
	})
	if err != nil {
		fail(w)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func today(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// figures works out the statement for the days from..to, both included.
func (h *handler) figures(ctx context.Context, tx pgx.Tx, p uuid.UUID, from, to time.Time) (*Figures, error) {
	f := &Figures{}
	days := int64(to.Sub(from)/(24*time.Hour)) + 1

	// room revenue and the seller's commission, night by night; a cancelled or missed stay earns nothing
	if err := tx.QueryRow(ctx, `select coalesce(sum(n.price), 0), count(*),
			coalesce(sum(n.price * coalesce((select max(sc.commission_bp) from sales_channel sc where sc.property_id = r.property_id and sc.name = r.source_channel), 0) / 10000), 0)
		from reservation_night n
		join reservation_room rr on rr.id = n.reservation_room_id and rr.active
		join reservation r on r.id = rr.reservation_id
		where r.property_id = $1 and r.status in ('confirmed', 'checked_in', 'checked_out') and n.date between $2 and $3`, p, from, to).Scan(&f.Revenue, &f.OccupiedNights, &f.Commission); err != nil {
		return nil, err
	}
	var extras, targetBP, extrasBP int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(l.quantity * l.unit_price), 0) from folio_line l join folio f on f.id = l.folio_id
		where f.property_id = $1 and l.kind = 'extra' and l.created_at::date between $2 and $3`, p, from, to).Scan(&extras); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `select coalesce(max(staff_target_bp), 0), coalesce(max(extras_cost_bp), 0) from profit_setting where property_id = $1`, p).Scan(&targetBP, &extrasBP); err != nil {
		return nil, err
	}
	f.Revenue += extras
	// promo money off, spread evenly over the nights of the stay like the revenue it reduces
	if err := tx.QueryRow(ctx, `select coalesce(sum(round(u.discount::numeric * s.inside / s.nights)), 0)::bigint
		from promo_use u join reservation r on r.id = u.reservation_id
		cross join lateral (select count(*) as nights, count(*) filter (where n.date between $2 and $3) as inside
			from reservation_room rr join reservation_night n on n.reservation_room_id = rr.id where rr.reservation_id = r.id and rr.active) s
		where r.property_id = $1 and r.status in ('confirmed', 'checked_in', 'checked_out') and s.inside > 0`, p, from, to).Scan(&f.Discounts); err != nil {
		return nil, err
	}
	f.Kept = f.Revenue - f.Commission - f.Discounts
	f.ExtrasCost = extras * extrasBP / 10000

	// room cost per occupied night, per room type; a type with nights and no cost is a missing input
	rows, err := tx.Query(ctx, `select rt.name, count(*), rc.cost from reservation_night n
		join reservation_room rr on rr.id = n.reservation_room_id and rr.active
		join reservation r on r.id = rr.reservation_id
		join room_type rt on rt.id = rr.room_type_id
		left join profit_room_cost rc on rc.room_type_id = rt.id and rc.property_id = r.property_id
		where r.property_id = $1 and r.status in ('confirmed', 'checked_in', 'checked_out') and n.date between $2 and $3
		group by rt.name, rc.cost order by rt.name`, p, from, to)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var name string
		var nights int64
		var cost *int64
		if err := rows.Scan(&name, &nights, &cost); err != nil {
			rows.Close()
			return nil, err
		}
		if cost == nil {
			f.missing = append(f.missing, "Room cost for "+name)
		} else {
			f.RoomCosts += nights * *cost
		}
	}
	rows.Close()
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	var rooms int64
	if err := tx.QueryRow(ctx, `select count(*) from room where property_id = $1`, p).Scan(&rooms); err != nil {
		return nil, err
	}
	f.AvailableNights = rooms * days

	// staff: clocked hours for days already gone, planned hours from today on
	if err := h.staff(ctx, tx, p, from, to, f); err != nil {
		return nil, err
	}

	// fixed costs: each month's cost is spread over the days of that month
	frows, err := tx.Query(ctx, `select name, monthly from profit_fixed_cost where property_id = $1 order by name`, p)
	if err != nil {
		return nil, err
	}
	for frows.Next() {
		fr := FixedRow{}
		if err := frows.Scan(&fr.Name, &fr.Monthly); err != nil {
			frows.Close()
			return nil, err
		}
		for d := from; !d.After(to); {
			monthEnd := time.Date(d.Year(), d.Month()+1, 0, 0, 0, 0, 0, time.UTC)
			end := monthEnd
			if end.After(to) {
				end = to
			}
			n := int(end.Sub(d)/(24*time.Hour)) + 1
			fr.Amount += fr.Monthly * int64(n) / int64(monthEnd.Day())
			fr.Days += n
			d = end.AddDate(0, 0, 1)
		}
		f.Fixed += fr.Amount
		f.FixedRows = append(f.FixedRows, fr)
	}
	frows.Close()
	if frows.Err() != nil {
		return nil, frows.Err()
	}
	if len(f.FixedRows) == 0 {
		f.missing = append(f.missing, "Fixed costs")
	}
	f.Gross = f.Kept - f.Staff - f.RoomCosts - f.ExtrasCost
	f.Profit = f.Gross - f.Fixed
	return f, nil
}

func (h *handler) staff(ctx context.Context, tx pgx.Tx, p uuid.UUID, from, to time.Time, f *Figures) error {
	now := today(h.Clock())
	minutes := map[uuid.UUID]int64{}
	add := func(a, b time.Time, clocked bool) error {
		if a.After(b) {
			return nil
		}
		m, err := h.hours.Minutes(ctx, tx, p, a, b, clocked)
		for u, n := range m {
			minutes[u] += n
		}
		return err
	}
	if err := add(from, minDate(to, now.AddDate(0, 0, -1)), true); err != nil {
		return err
	}
	if err := add(maxDate(from, now), to, false); err != nil {
		return err
	}
	rates := map[uuid.UUID]int64{}
	rrows, err := tx.Query(ctx, `select user_id, rate from profit_pay_rate where property_id = $1`, p)
	if err != nil {
		return err
	}
	for rrows.Next() {
		var u uuid.UUID
		var r int64
		if err := rrows.Scan(&u, &r); err != nil {
			rrows.Close()
			return err
		}
		rates[u] = r
	}
	rrows.Close()
	if rrows.Err() != nil {
		return rrows.Err()
	}
	for u, n := range minutes {
		if n <= 0 {
			continue
		}
		f.HasStaff = true
		var name string
		if err := tx.QueryRow(ctx, `select coalesce(max(u.name), '') from app_user u join membership m on m.user_id = u.id where u.id = $1`, u).Scan(&name); err != nil {
			return err
		}
		row := StaffRow{UserID: u, Name: name, Minutes: n, Rate: rates[u], Amount: n * rates[u] / 60}
		if row.Rate == 0 {
			f.missing = append(f.missing, "Pay rate for "+name)
		}
		f.Staff += row.Amount
		f.StaffRows = append(f.StaffRows, row)
	}
	sort.Slice(f.StaffRows, func(i, j int) bool { return f.StaffRows[i].Name < f.StaffRows[j].Name })
	sort.Strings(f.missing)
	if !f.HasStaff {
		f.missing = append(f.missing, "Staff hours")
	}
	return nil
}

func minDate(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func maxDate(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
