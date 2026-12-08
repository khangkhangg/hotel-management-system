package folio

import (
	"unicode/utf8"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// ErrDayClosed means the hotel day was closed at the desk, so only a manager can reopen it.
var ErrDayClosed = errors.New("folio: the day is closed")

// hotelDay is the calendar day at the hotel (as a UTC midnight) and the hotel's time of day, for an instant.
func hotelDay(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, now time.Time) (day time.Time, clock string, loc *time.Location, err error) {
	var zone string
	if err = tx.QueryRow(ctx, `select time_zone from property where id = $1`, propertyID).Scan(&zone); err != nil {
		return
	}
	if loc, err = time.LoadLocation(zone); err != nil {
		loc, err = time.UTC, nil
	}
	n := now.In(loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC), n.Format("15:04"), loc, nil
}

func dayClosed(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, now time.Time) (bool, error) {
	day, _, _, err := hotelDay(ctx, tx, propertyID, now)
	if err != nil {
		return false, err
	}
	var closed bool
	err = tx.QueryRow(ctx, `select exists (select 1 from day_close where property_id = $1 and day = $2)`, propertyID, day).Scan(&closed)
	return closed, err
}

// LateCheckOut says whether leaving at this moment is after the cut-off, and what that costs.
type LateCheckOut struct {
	Late     bool   `json:"late"`
	Fee      int64  `json:"fee"`
	Cutoff   string `json:"cutoff"`
	Currency string `json:"currency"`
	Waived   bool   `json:"waived"` // a manager waived the fee for this booking
}

// LateCheckOutFee is late when the guest leaves after the cut-off on the departure day, or on a later day.
func LateCheckOutFee(ctx context.Context, tx pgx.Tx, propertyID, reservationID uuid.UUID, now time.Time) (v LateCheckOut, err error) {
	var dep *time.Time
	if err = tx.QueryRow(ctx, `select to_char(p.checkout_cutoff, 'HH24:MI'), p.late_checkout_fee, p.currency, r.late_fee_waived_reason is not null,
		(select max(upper(rr.stay)) from reservation_room rr where rr.reservation_id = r.id and rr.active)
		from reservation r join property p on p.id = r.property_id where r.id = $1 and r.property_id = $2`,
		reservationID, propertyID).Scan(&v.Cutoff, &v.Fee, &v.Currency, &v.Waived, &dep); err != nil {
		return v, ErrNotFound
	}
	day, clock, _, err := hotelDay(ctx, tx, propertyID, now)
	if err != nil || dep == nil {
		return v, err
	}
	v.Late = v.Fee > 0 && !v.Waived && (day.After(*dep) || day.Equal(*dep) && clock > v.Cutoff)
	if !v.Late {
		v.Fee = 0
	}
	return v, nil
}

// ChargeLateCheckOut puts the late fee on the folio. Call it before the stay is marked checked out.
func ChargeLateCheckOut(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID uuid.UUID, now time.Time) error {
	v, err := LateCheckOutFee(ctx, tx, propertyID, reservationID, now)
	if err != nil || !v.Late {
		return err
	}
	folioID, _, err := Ensure(ctx, tx, orgID, propertyID, reservationID, now)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, kind, description, unit_price, created_at) values ($1, $2, $3, 'extra', $4, $5, $6)`,
		ids.New(), orgID, folioID, "Late check-out fee (after "+v.Cutoff+")", v.Fee, now)
	if err != nil {
		return err
	}
	// Checkout freezes the folio, so the fee's tax is written now.
	return sync(ctx, tx, orgID, propertyID, folioID, reservationID, now)
}

// CancelPreview is what cancelling now would cost or give back, worked out the way the folio will.
type CancelPreview struct {
	Free     bool   `json:"free"`
	What     string `json:"what"`
	Fee      int64  `json:"fee"`
	Paid     int64  `json:"paid"`
	Owed     int64  `json:"owed"`
	Refund   int64  `json:"refund"`
	Currency string `json:"currency"`
}

func CancelPreviewFor(ctx context.Context, tx pgx.Tx, propertyID, reservationID uuid.UUID, now time.Time) (v CancelPreview, err error) {
	if err = tx.QueryRow(ctx, `select p.currency from property p join reservation r on r.property_id = p.id where r.id = $1 and p.id = $2`, reservationID, propertyID).Scan(&v.Currency); err != nil {
		return v, ErrNotFound
	}
	if v.Fee, v.What, err = cancelFee(ctx, tx, reservationID, "cancelled", &now, now); err != nil {
		return
	}
	var manual int64 // extras and adjustments people added by hand stay on a cancelled folio
	if err = tx.QueryRow(ctx, `select
		coalesce((select sum(l.quantity * l.unit_price) from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = $1 and not l.auto and l.recurring_charge_id is null and not (`+VoidableExtra+`)), 0),
		coalesce((select sum(p.amount) from payment p join folio f on f.id = p.folio_id where f.reservation_id = $1 and p.purpose = 'stay'), 0)
		- coalesce((select sum(r.amount) from refund r join payment p on p.id = r.payment_id join folio f on f.id = p.folio_id where f.reservation_id = $1 and p.purpose = 'stay' and r.status = 'done'), 0)`,
		reservationID).Scan(&manual, &v.Paid); err != nil {
		return
	}
	taxes, _, err := extraTaxes(ctx, tx, propertyID, reservationID, true)
	if err != nil {
		return
	}
	for _, l := range taxes {
		manual += l.amount
	}
	v.Free = v.Fee == 0
	due := v.Fee + manual
	v.Owed, v.Refund = max(due-v.Paid, 0), max(v.Paid-due, 0)
	return
}

func (h *handler) lateCheckOutPreview(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var v LateCheckOut
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		v, e = LateCheckOutFee(r.Context(), tx, a.PropertyID, id, h.Clock())
		return
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, v)
	}
}

func (h *handler) cancelPreview(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var v CancelPreview
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		v, e = CancelPreviewFor(r.Context(), tx, a.PropertyID, id, h.Clock())
		return
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, v)
	}
}

type methodTotal struct {
	Method   string `json:"method"`
	Taken    int64  `json:"taken"`
	Refunded int64  `json:"refunded"`
	Amount   int64  `json:"amount"`
}

type personTotal struct {
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
	Count  int    `json:"count"`
}

type closeRow struct {
	ClosedAt time.Time `json:"closedAt"`
	ClosedBy string    `json:"closedBy"`
	Expected int64     `json:"expected"`
	Counted  int64     `json:"counted"`
	Note     string    `json:"note"`
}

type endOfDay struct {
	Day            string `json:"day"`
	Currency       string `json:"currency"`
	Total          int64  `json:"total"`
	ExpectedCash   int64  `json:"expectedCash"`
	Float          int64  `json:"float"`
	PaymentCount   int    `json:"paymentCount"`
	PendingRefunds int    `json:"pendingRefunds"`
	// A deposit is money held, not money taken, so it has its own figures.
	DepositsTaken    int64         `json:"depositsTaken"`
	DepositsReturned int64         `json:"depositsReturned"`
	ByMethod         []methodTotal `json:"byMethod"`
	ByPerson         []personTotal `json:"byPerson"`
	Close            *closeRow     `json:"close"`
}

var methodOrder = []string{"cash", "card_terminal", "bank_transfer", "other"}

// dayTotals adds up one hotel day: money taken by method and by person, less refunds paid out that day.
func dayTotals(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, day time.Time) (v endOfDay, err error) {
	_, _, loc, err := hotelDay(ctx, tx, propertyID, day)
	if err != nil {
		return
	}
	from := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, 1)
	v = endOfDay{Day: day.Format("2006-01-02"), ByMethod: []methodTotal{}, ByPerson: []personTotal{}}
	if err = tx.QueryRow(ctx, `select currency, cash_float from property where id = $1`, propertyID).Scan(&v.Currency, &v.Float); err != nil {
		return
	}
	byMethod := map[string]*methodTotal{}
	row := func(m string) *methodTotal {
		if byMethod[m] == nil {
			byMethod[m] = &methodTotal{Method: m}
		}
		return byMethod[m]
	}
	var cashDeposits int64 // in the drawer, though not money taken
	rows, err := tx.Query(ctx, `select p.method, p.amount, coalesce(u.name, ''), p.purpose from payment p join folio f on f.id = p.folio_id
		left join app_user u on u.id = p.taken_by where f.property_id = $1 and p.created_at >= $2 and p.created_at < $3 and p.method <> 'deposit' order by p.created_at`, propertyID, from, to)
	if err != nil {
		return
	}
	people, order := map[string]*personTotal{}, []string{}
	for rows.Next() {
		var m, who, purpose string
		var amount int64
		if err = rows.Scan(&m, &amount, &who, &purpose); err != nil {
			rows.Close()
			return
		}
		if purpose == "deposit" {
			v.DepositsTaken += amount
			if m == "cash" {
				cashDeposits += amount
			}
			continue
		}
		row(m).Taken += amount
		if people[who] == nil {
			people[who] = &personTotal{Name: who}
			order = append(order, who)
		}
		people[who].Amount += amount
		people[who].Count++
		v.PaymentCount++
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return
	}
	rows, err = tx.Query(ctx, `select p.method, sum(r.amount), coalesce(u.name, ''), p.purpose from refund r join payment p on p.id = r.payment_id join folio f on f.id = p.folio_id left join app_user u on u.id = p.taken_by
		where f.property_id = $1 and p.method <> 'deposit' and r.status = 'done' and r.decided_at >= $2 and r.decided_at < $3 group by p.method, u.name, p.purpose`, propertyID, from, to)
	if err != nil {
		return
	}
	for rows.Next() {
		var m, who, purpose string
		var amount int64
		if err = rows.Scan(&m, &amount, &who, &purpose); err != nil {
			rows.Close()
			return
		}
		if purpose == "deposit" {
			v.DepositsReturned += amount
			if m == "cash" {
				cashDeposits -= amount
			}
			continue
		}
		row(m).Refunded += amount
		if people[who] != nil {
			people[who].Amount -= amount
		}
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return
	}
	for _, m := range methodOrder {
		if t := byMethod[m]; t != nil {
			t.Amount = t.Taken - t.Refunded
			v.Total += t.Amount
			v.ByMethod = append(v.ByMethod, *t)
			if m == "cash" {
				v.ExpectedCash = t.Amount + v.Float
			}
		}
	}
	if cashDeposits != 0 {
		v.ExpectedCash = v.Float + cashDeposits
		if t := byMethod["cash"]; t != nil {
			v.ExpectedCash += t.Taken - t.Refunded
		}
	}
	for _, who := range order {
		v.ByPerson = append(v.ByPerson, *people[who])
	}
	if err = tx.QueryRow(ctx, `select count(*) from refund r join payment p on p.id = r.payment_id join folio f on f.id = p.folio_id where f.property_id = $1 and r.status = 'pending'`, propertyID).Scan(&v.PendingRefunds); err != nil {
		return
	}
	var c closeRow
	err = tx.QueryRow(ctx, `select d.closed_at, coalesce(u.name, ''), d.expected_cash, d.counted_cash, d.note from day_close d left join app_user u on u.id = d.closed_by
		where d.property_id = $1 and d.day = $2`, propertyID, day).Scan(&c.ClosedAt, &c.ClosedBy, &c.Expected, &c.Counted, &c.Note)
	if err == nil {
		v.Close = &c
	} else if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return
}

func parseDay(s string) (time.Time, error) { return time.Parse("2006-01-02", s) }

func (h *handler) endOfDay(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var v endOfDay
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		day, _, _, e := hotelDay(r.Context(), tx, a.PropertyID, h.Clock())
		if e != nil {
			return e
		}
		if q := r.URL.Query().Get("day"); q != "" {
			if day, e = parseDay(q); e != nil {
				return ErrBad
			}
		}
		v, e = dayTotals(r.Context(), tx, a.PropertyID, day)
		return e
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, v)
	}
}

func (h *handler) closeDay(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Day     string
		Counted int64
		Note    string
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	day, e := parseDay(in.Day)
	if e != nil || in.Counted < 0 || utf8.RuneCountInString(in.Note) > 500 {
		bad(w, "Check the day and the counted cash.")
		return
	}
	var short, taken bool
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		now := h.Clock()
		if t, _, _, e := hotelDay(r.Context(), tx, a.PropertyID, now); e != nil || day.After(t) {
			short = e == nil
			return e
		}
		v, e := dayTotals(r.Context(), tx, a.PropertyID, day)
		if e != nil {
			return e
		}
		if in.Counted != v.ExpectedCash && in.Note == "" {
			short = true
			return nil
		}
		tag, e := tx.Exec(r.Context(), `insert into day_close (property_id, organization_id, day, expected_cash, counted_cash, note, closed_by, closed_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8) on conflict do nothing`, a.PropertyID, a.OrgID, day, v.ExpectedCash, in.Counted, in.Note, a.UserID, now)
		if e != nil {
			return e
		}
		if taken = tag.RowsAffected() == 0; taken {
			return nil
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "day.closed", TargetType: "property", TargetID: a.PropertyID, TargetLabel: in.Day,
			After: map[string]any{"expected": v.ExpectedCash, "counted": in.Counted}, Reason: in.Note})
	})
	switch {
	case err != nil:
		fail(w, err)
	case taken:
		httpx.Error(w, http.StatusConflict, "already_closed", "That day is already closed.")
	case short:
		bad(w, "The counted cash is not the expected cash, or the day is not over yet. Write a note about the difference.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) reopenDay(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct{ Day, Reason string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Reason == "" || utf8.RuneCountInString(in.Reason) > 500 {
		bad(w, "Say why the day is reopened, in 500 characters or fewer.")
		return
	}
	day, e := parseDay(in.Day)
	if e != nil {
		bad(w, "Check the day.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, e := tx.Exec(r.Context(), `delete from day_close where property_id = $1 and day = $2`, a.PropertyID, day)
		if e != nil {
			return e
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "day.reopened", TargetType: "property", TargetID: a.PropertyID, TargetLabel: in.Day, Reason: in.Reason})
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

type shiftRow struct {
	Day       string `json:"day"`
	Shift     string `json:"shift"`
	Opening   int64  `json:"opening"`
	Expected  int64  `json:"expected"`
	Counted   int64  `json:"counted"`
	Note      string `json:"note"`
	CountedBy string `json:"countedBy"`
}

// shiftCount saves a blind count. The expected figure is the last count (or the float) plus the cash
// taken since it, and it is returned only now, with the saved row.
func (h *handler) shiftCount(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Day, Shift, Note string
		Counted          int64
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	day, err := parseDay(in.Day)
	if err != nil || in.Counted < 0 || utf8.RuneCountInString(in.Note) > 500 || len(in.Shift) != 5 {
		bad(w, "Check the day, the shift and the counted cash.")
		return
	}
	var out shiftRow
	var short, taken bool
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if e := tx.QueryRow(r.Context(), `select exists (select 1 from shift_count where property_id = $1 and day = $2 and shift = $3)`, a.PropertyID, day, in.Shift).Scan(&taken); e != nil || taken {
			return e
		}
		v, e := dayTotals(r.Context(), tx, a.PropertyID, day)
		if e != nil {
			return e
		}
		net := v.ExpectedCash - v.Float
		opening, prevNet := v.Float, int64(0)
		e = tx.QueryRow(r.Context(), `select counted, cash_net from shift_count where property_id = $1 and day = $2 order by counted_at desc, shift desc limit 1`, a.PropertyID, day).Scan(&opening, &prevNet)
		if e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		out = shiftRow{Day: in.Day, Shift: in.Shift, Opening: opening, Expected: opening + net - prevNet, Counted: in.Counted, Note: in.Note}
		if out.Counted != out.Expected && in.Note == "" {
			short = true
			return nil
		}
		tag, e := tx.Exec(r.Context(), `insert into shift_count (id, organization_id, property_id, day, shift, opening, expected, counted, cash_net, note, counted_by, counted_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) on conflict do nothing`, ids.New(), a.OrgID, a.PropertyID, day, in.Shift, out.Opening, out.Expected, in.Counted, net, in.Note, a.UserID, h.Clock())
		if e != nil {
			return e
		}
		taken = tag.RowsAffected() == 0
		if taken {
			return nil
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "shift.counted", TargetType: "property", TargetID: a.PropertyID, TargetLabel: in.Day + " " + in.Shift,
			After: map[string]any{"expected": out.Expected, "counted": in.Counted}, Reason: in.Note})
	})
	switch {
	case err != nil:
		fail(w, err)
	case taken:
		httpx.Error(w, http.StatusConflict, "already_counted", "That shift was already counted.")
	case short:
		bad(w, "The counted cash is not the expected cash. Write a note about the difference.")
	default:
		httpx.JSON(w, http.StatusCreated, out)
	}
}

// shiftCounts lists the saved counts of the last 14 days, newest first.
func (h *handler) shiftCounts(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []shiftRow{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select to_char(s.day, 'YYYY-MM-DD'), s.shift, s.opening, s.expected, s.counted, s.note, coalesce(u.name, '')
			from shift_count s left join app_user u on u.id = s.counted_by
			where s.property_id = $1 and s.day >= ($2::timestamptz at time zone (select time_zone from property where id = $1))::date - 14 order by s.day desc, s.shift desc`, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x shiftRow
			if err := rows.Scan(&x.Day, &x.Shift, &x.Opening, &x.Expected, &x.Counted, &x.Note, &x.CountedBy); err != nil {
				return err
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}
