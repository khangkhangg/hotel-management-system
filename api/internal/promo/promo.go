// Package promo holds the promo codes a hotel gives out for stays booked on its own booking page. A code
// takes a percent or a fixed amount off the room price, and the discount is posted to the guest's folio as
// an adjustment. A code can be tied to a seller, limited to past guests, capped per month, and starts and ends on dates.
package promo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// ErrInvalid means the code does not work for this stay: it is unknown, switched off, used up, not yet
// started or over, capped for the month, meant for someone else, or the stay does not fit it.
var ErrInvalid = errors.New("promo: the code does not work for this stay")

// errSeller means a seller code names no seller of this hotel.
var errSeller = errors.New("promo: unknown seller")

var codeShape = regexp.MustCompile(`^[A-Z0-9_-]{3,20}$`)

// Discount is what a code takes off a room price. A percent is rounded to the nearest minor unit, and an amount
// takes more than the price never.
func Discount(kind string, value, total int64) int64 {
	if kind == "percent" {
		return (total*value + 50) / 100
	}
	return min(value, total)
}

// Apply checks the code against the stay, counts one use, records it and posts the discount to the
// reservation's folio. It runs in the booking's transaction, so a booking that fails gives the use back.
// Codes are not case sensitive. source is where the guest came from (the booking page's utm source).
func Apply(ctx context.Context, tx pgx.Tx, org, prop, reservation uuid.UUID, code string, total int64, nights int, arrival time.Time, now time.Time, source string) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	var (
		id                        uuid.UUID
		kind, audience            string
		value                     int64
		minNights, used, weekdays int
		maxUses, monthlyCap       *int
		from, to, starts, expires *time.Time
		active                    bool
		channel                   *uuid.UUID
	)
	err := tx.QueryRow(ctx, `select id, kind, value, min_nights, arrive_from, arrive_to, max_uses, used, active, audience, channel_id, weekdays, starts_on, expires_on, monthly_cap
		from promo_code where property_id = $1 and code = $2 for update`, prop, code).
		Scan(&id, &kind, &value, &minNights, &from, &to, &maxUses, &used, &active, &audience, &channel, &weekdays, &starts, &expires, &monthlyCap)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	today := now.UTC().Truncate(24 * time.Hour)
	day := arrival.UTC().Truncate(24 * time.Hour)
	if !active || nights < minNights || (maxUses != nil && used >= *maxUses) ||
		(from != nil && day.Before(*from)) || (to != nil && day.After(*to)) ||
		(starts != nil && today.Before(*starts)) || (expires != nil && today.After(*expires)) {
		return ErrInvalid
	}
	for i := 0; weekdays != 0 && i < max(nights, 1); i++ {
		if weekdays&(1<<((int(day.AddDate(0, 0, i).Weekday())+6)%7)) == 0 {
			return ErrInvalid
		}
	}
	switch audience {
	case "seller":
		var name string
		if channel == nil || tx.QueryRow(ctx, `select name from sales_channel where id = $1`, *channel).Scan(&name) != nil || !strings.EqualFold(strings.TrimSpace(source), name) {
			return ErrInvalid
		}
	case "past_guests":
		var past bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from reservation r where r.id <> $1 and r.status = 'checked_out'
			and r.guest_id = (select guest_id from reservation where id = $1))`, reservation).Scan(&past); err != nil {
			return err
		}
		if !past {
			return ErrInvalid
		}
	}
	if monthlyCap != nil {
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from promo_use where promo_code_id = $1 and returned_at is null
			and used_at >= date_trunc('month', $2::timestamptz) and used_at < date_trunc('month', $2::timestamptz) + interval '1 month'`, id, now).Scan(&n); err != nil {
			return err
		}
		if n >= *monthlyCap {
			return ErrInvalid
		}
	}
	if _, err := tx.Exec(ctx, `update promo_code set used = used + 1 where id = $1`, id); err != nil {
		return err
	}
	off := Discount(kind, value, total)
	// The lowest price of a rate plan holds for a code too: it never takes a night under it.
	var floor int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(coalesce(rp.lowest_price, 0) * (upper(rr.stay) - lower(rr.stay))), 0)::bigint
		from reservation_room rr join rate_plan rp on rp.id = rr.rate_plan_id where rr.reservation_id = $1 and rr.active`, reservation).Scan(&floor); err != nil {
		return err
	}
	off = min(off, max(total-floor, 0))
	if off <= 0 {
		return nil
	}
	f, _, err := folio.Ensure(ctx, tx, org, prop, reservation, now)
	if err != nil {
		return err
	}
	if _, err := folio.AddLine(ctx, tx, org, prop, f, uuid.Nil, "adjustment", "Promo "+code, 1, -off, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update reservation set promo_code = $2 where id = $1`, reservation, code); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `insert into promo_use (id, organization_id, property_id, promo_code_id, code, reservation_id, discount, source, used_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, ids.New(), org, prop, id, code, reservation, off, strings.TrimSpace(source), now)
	return err
}

// Return gives back the use of a code when its booking is cancelled, if the code says so.
func Return(ctx context.Context, tx pgx.Tx, reservation uuid.UUID, now time.Time) error {
	_, err := tx.Exec(ctx, `with r as (update promo_use u set returned_at = $2 from promo_code c
			where u.reservation_id = $1 and u.returned_at is null and c.id = u.promo_code_id and c.return_on_cancel returning c.id)
		update promo_code set used = greatest(used - 1, 0) where id in (select id from r)`, reservation, now)
	return err
}

// Code is one promo code as staff see it.
type Code struct {
	ID             uuid.UUID  `json:"id"`
	Code           string     `json:"code"`
	Kind           string     `json:"kind"` // percent or amount
	Value          int64      `json:"value"`
	MinNights      int        `json:"minNights"`
	ArriveFrom     string     `json:"arriveFrom"`
	ArriveTo       string     `json:"arriveTo"`
	MaxUses        *int       `json:"maxUses"`
	Used           int        `json:"used"`
	Active         bool       `json:"active"`
	Audience       string     `json:"audience"` // anyone, past_guests or seller
	ChannelID      *uuid.UUID `json:"channelId"`
	Weekdays       int        `json:"weekdays"` // bit 0 is Monday to bit 6 Sunday; 0 means every day
	StartsOn       string     `json:"startsOn"`
	ExpiresOn      string     `json:"expiresOn"`
	MonthlyCap     *int       `json:"monthlyCap"`
	ReturnOnCancel bool       `json:"returnOnCancel"`
	Status         string     `json:"status"` // active, paused, scheduled or ended; set on reads
}

func (c Code) valid() bool {
	date := func(s string) bool {
		if s == "" {
			return true
		}
		_, err := time.Parse("2006-01-02", s)
		return err == nil
	}
	return codeShape.MatchString(c.Code) && (c.Kind == "percent" && c.Value >= 1 && c.Value <= 100 || c.Kind == "amount" && c.Value >= 1 && c.Value <= 1e9) &&
		c.MinNights >= 1 && c.MinNights <= 365 && date(c.ArriveFrom) && date(c.ArriveTo) && (c.ArriveFrom == "" || c.ArriveTo == "" || c.ArriveFrom <= c.ArriveTo) &&
		(c.MaxUses == nil || *c.MaxUses >= 1) && (c.Audience == "anyone" || c.Audience == "past_guests" || c.Audience == "seller") &&
		(c.Audience == "seller") == (c.ChannelID != nil) && c.Weekdays >= 0 && c.Weekdays <= 127 &&
		date(c.StartsOn) && date(c.ExpiresOn) && (c.StartsOn == "" || c.ExpiresOn == "" || c.StartsOn <= c.ExpiresOn) &&
		(c.MonthlyCap == nil || *c.MonthlyCap >= 1)
}

// status says where the code stands on the day: paused by hand, scheduled for later, ended (over or used up) or active.
func (c Code) status(today string) string {
	switch {
	case !c.Active:
		return "paused"
	case c.StartsOn != "" && today < c.StartsOn:
		return "scheduled"
	case c.ExpiresOn != "" && today > c.ExpiresOn, c.MaxUses != nil && c.Used >= *c.MaxUses:
		return "ended"
	}
	return "active"
}

type handler struct {
	httpx.Deps
}

// Mount adds the routes. People who set rates manage the codes.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	wrap := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(d, access.RatesEdit)(f))
	}
	mux.HandleFunc("/api/promo-codes", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.list), http.MethodPost: wrap(h.create)}))
	mux.HandleFunc("/api/promo-codes/board", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.board)}))
	mux.HandleFunc("/api/promo-codes/preview", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: wrap(h.preview)}))
	mux.HandleFunc("/api/promo-codes/{id}/send", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: wrap(h.send)}))
	mux.HandleFunc("/api/promo-codes/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: wrap(h.put), http.MethodDelete: wrap(h.remove)}))
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

func fail(w http.ResponseWriter, err error) bool {
	var pg *pgconn.PgError
	switch {
	case err == nil:
		return false
	case errors.Is(err, errSeller):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose one of your sellers.")
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.As(err, &pg) && pg.Code == "23505":
		httpx.Error(w, http.StatusConflict, "duplicate", "That code already exists.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
	return true
}

func nullDate(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func read(w http.ResponseWriter, r *http.Request) (Code, bool) {
	var raw struct {
		Code
		ReturnOnCancel *bool `json:"returnOnCancel"` // left out means yes
	}
	d := json.NewDecoder(io.LimitReader(r.Body, 4<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(&raw); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the code and try again.")
		return Code{}, false
	}
	in := raw.Code
	in.ReturnOnCancel = raw.ReturnOnCancel == nil || *raw.ReturnOnCancel
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	if in.MinNights == 0 {
		in.MinNights = 1
	}
	if in.Audience == "" {
		in.Audience = "anyone"
	}
	if !in.valid() {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the code and try again.")
		return in, false
	}
	return in, true
}

// checkSeller makes sure a seller code names a seller of this property.
func checkSeller(ctx context.Context, tx pgx.Tx, prop uuid.UUID, c Code) error {
	if c.ChannelID == nil {
		return nil
	}
	var n int
	if err := tx.QueryRow(ctx, `select count(*) from sales_channel where id = $1 and property_id = $2`, *c.ChannelID, prop).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return errSeller
	}
	return nil
}

const columns = `id, code, kind, value, min_nights, coalesce(to_char(arrive_from, 'YYYY-MM-DD'), ''), coalesce(to_char(arrive_to, 'YYYY-MM-DD'), ''),
	max_uses, used, active, audience, channel_id, weekdays, coalesce(to_char(starts_on, 'YYYY-MM-DD'), ''), coalesce(to_char(expires_on, 'YYYY-MM-DD'), ''), monthly_cap, return_on_cancel`

func (c *Code) scan(rows pgx.Rows) error {
	return rows.Scan(&c.ID, &c.Code, &c.Kind, &c.Value, &c.MinNights, &c.ArriveFrom, &c.ArriveTo, &c.MaxUses, &c.Used, &c.Active,
		&c.Audience, &c.ChannelID, &c.Weekdays, &c.StartsOn, &c.ExpiresOn, &c.MonthlyCap, &c.ReturnOnCancel)
}

func codes(ctx context.Context, tx pgx.Tx, prop uuid.UUID, today string) ([]Code, error) {
	rows, err := tx.Query(ctx, `select `+columns+` from promo_code where property_id = $1 order by created_at, id`, prop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Code{}
	for rows.Next() {
		var c Code
		if err := c.scan(rows); err != nil {
			return nil, err
		}
		c.Status = c.status(today)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out []Code
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		out, e = codes(r.Context(), tx, a.PropertyID, h.Clock().UTC().Format("2006-01-02"))
		return e
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

const writeCols = `property_id, code, kind, value, min_nights, arrive_from, arrive_to, max_uses, active, audience, channel_id, weekdays, starts_on, expires_on, monthly_cap, return_on_cancel`

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	in, ok := read(w, r)
	if !ok {
		return
	}
	in.ID, in.Used = ids.New(), 0
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := checkSeller(r.Context(), tx, a.PropertyID, in); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into promo_code (id, organization_id, `+writeCols+`)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
			in.ID, a.OrgID, a.PropertyID, in.Code, in.Kind, in.Value, in.MinNights, nullDate(in.ArriveFrom), nullDate(in.ArriveTo), in.MaxUses, in.Active,
			in.Audience, in.ChannelID, in.Weekdays, nullDate(in.StartsOn), nullDate(in.ExpiresOn), in.MonthlyCap, in.ReturnOnCancel); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "promo_code.created", TargetType: "promo_code", TargetID: in.ID, TargetLabel: in.Code, After: in})
	})
	if fail(w, err) {
		return
	}
	in.Status = in.status(h.Clock().UTC().Format("2006-01-02"))
	httpx.JSON(w, http.StatusCreated, in)
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	in, ok := read(w, r)
	if !ok {
		return
	}
	in.ID = id
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := checkSeller(r.Context(), tx, a.PropertyID, in); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `update promo_code set code = $3, kind = $4, value = $5, min_nights = $6, arrive_from = $7, arrive_to = $8, max_uses = $9, active = $10,
			audience = $11, channel_id = $12, weekdays = $13, starts_on = $14, expires_on = $15, monthly_cap = $16, return_on_cancel = $17
			where id = $1 and property_id = $2`, id, a.PropertyID, in.Code, in.Kind, in.Value, in.MinNights, nullDate(in.ArriveFrom), nullDate(in.ArriveTo), in.MaxUses, in.Active,
			in.Audience, in.ChannelID, in.Weekdays, nullDate(in.StartsOn), nullDate(in.ExpiresOn), in.MonthlyCap, in.ReturnOnCancel)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "promo_code.changed", TargetType: "promo_code", TargetID: id, TargetLabel: in.Code, After: in})
	})
	if fail(w, err) {
		return
	}
	in.Status = in.status(h.Clock().UTC().Format("2006-01-02"))
	httpx.JSON(w, http.StatusOK, in)
}

func (h *handler) remove(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `delete from promo_code where id = $1 and property_id = $2`, id, a.PropertyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "promo_code.removed", TargetType: "promo_code", TargetID: id})
	})
	if fail(w, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
