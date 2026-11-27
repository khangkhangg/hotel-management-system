package promo

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/mail"
)

// Row is a code with what it earned. Extra nights are nights the hotel was quiet when the guest booked,
// so a night that was likely empty without the code. Gain is the price of those nights less every discount given.
type Row struct {
	Code
	ExtraNights int   `json:"extraNights"`
	Gain        int64 `json:"gain"`
}

// Preview is the effect of a code before it is saved, worked out from the quiet nights ahead.
type Preview struct {
	DiscountGiven int64 `json:"discountGiven"`
	ExtraLow      int   `json:"extraLow"`
	ExtraLikely   int   `json:"extraLikely"`
	ExtraHigh     int   `json:"extraHigh"`
	Gain          int64 `json:"gain"`
	WorstCase     int64 `json:"worstCase"`
	Guests        int   `json:"guests"`
	QuietShare    int   `json:"quietShare"` // percent of the room nights in the window that are empty
}

// Suggestion is a code to start or to pause. A start carries its preview, and a pause the numbers that justify it.
type Suggestion struct {
	Kind        string     `json:"kind"` // start or pause
	Code        string     `json:"code"`
	CodeID      *uuid.UUID `json:"codeId"`
	Used        int        `json:"used"`
	ExtraNights int        `json:"extraNights"`
	Gain        int64      `json:"gain"`
	Draft       *Code      `json:"draft"`
	Preview     *Preview   `json:"preview"`
}

// Suggest names the codes that cost more than they earn. A code needs 10 uses before it is judged.
func Suggest(rows []Row) []Suggestion {
	out := []Suggestion{}
	for _, r := range rows {
		if r.Active && r.Used >= 10 && r.Gain < 0 {
			id := r.ID
			out = append(out, Suggestion{Kind: "pause", Code: r.Code.Code, CodeID: &id, Used: r.Used, ExtraNights: r.ExtraNights, Gain: r.Gain})
		}
	}
	return out
}

// quietBelow is the occupancy, in percent, under which a night counts as quiet.
const quietBelow = 60

func stats(ctx context.Context, tx pgx.Tx, prop uuid.UUID, rows []Row) error {
	var total int
	if err := tx.QueryRow(ctx, `select count(*) from room where property_id = $1 and status <> 'out_of_order'`, prop).Scan(&total); err != nil {
		return err
	}
	byID := map[uuid.UUID]*Row{}
	for i := range rows {
		byID[rows[i].ID] = &rows[i]
	}
	q, err := tx.Query(ctx, `select u.promo_code_id, u.id, u.discount, n.price,
			(select count(*) from reservation_room o join reservation x on x.id = o.reservation_id
			  where x.property_id = $1 and o.active and x.status in ('pending', 'confirmed', 'checked_in', 'checked_out')
			    and o.reservation_id <> u.reservation_id and o.stay @> n.date)
		from promo_use u
		join reservation_room rr on rr.reservation_id = u.reservation_id and rr.active
		join reservation_night n on n.reservation_room_id = rr.id
		where u.property_id = $1 and u.returned_at is null and u.promo_code_id is not null`, prop)
	if err != nil {
		return err
	}
	defer q.Close()
	seen := map[uuid.UUID]bool{}
	for q.Next() {
		var code, use uuid.UUID
		var discount, price int64
		var occ int
		if err := q.Scan(&code, &use, &discount, &price, &occ); err != nil {
			return err
		}
		r := byID[code]
		if r == nil {
			continue
		}
		if !seen[use] {
			seen[use] = true
			r.Gain -= discount
		}
		if occ*100 < total*quietBelow {
			r.ExtraNights++
			r.Gain += price
		}
	}
	return q.Err()
}

func pastGuests(ctx context.Context, tx pgx.Tx, prop uuid.UUID) (n int, err error) {
	err = tx.QueryRow(ctx, `select count(distinct g.id) from guest g join reservation r on r.guest_id = g.id
		where r.property_id = $1 and r.status = 'checked_out' and g.accepts_offers and g.email is not null`, prop).Scan(&n)
	return n, err
}

// takeUp is the share of quiet room nights a code is expected to fill, in percent; low and high are 70 and 130 percent of it,
// and 6 in 10 of the nights that use a code are nights that would not have sold anyway.
// shortcut: fixed rates, replace with the hotel's own history once codes have been in use a few months.
const (
	takeUp     = 12
	trulyExtra = 60
)

func ratio(n, num, den int) int { return (n*num + den/2) / den }

// estimate works out the preview for a code over the quiet room nights ahead (60 days at most).
func estimate(ctx context.Context, tx pgx.Tx, prop uuid.UUID, c Code, now time.Time) (Preview, error) {
	from := now.UTC().Truncate(24 * time.Hour).AddDate(0, 0, 1)
	to := from.AddDate(0, 0, 45)
	if c.ArriveFrom != "" {
		if d, _ := time.Parse("2006-01-02", c.ArriveFrom); d.After(from) {
			from = d
		}
	}
	if c.ArriveTo != "" {
		if d, _ := time.Parse("2006-01-02", c.ArriveTo); d.Before(to) || c.ArriveFrom != "" {
			to = d
		}
	}
	if to.Sub(from) > 60*24*time.Hour {
		to = from.AddDate(0, 0, 60)
	}
	var p Preview
	rows, err := tx.Query(ctx, `select d::date, (select count(*) from room where property_id = $1 and status <> 'out_of_order'),
			(select count(*) from reservation_room rr join reservation r on r.id = rr.reservation_id
			  where r.property_id = $1 and rr.active and r.status in ('pending', 'confirmed', 'checked_in') and rr.stay @> d::date)
		from generate_series($2::date, $3::date, '1 day') d`, prop, from, to)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	var empty, all int
	for rows.Next() {
		var d time.Time
		var total, occ int
		if err := rows.Scan(&d, &total, &occ); err != nil {
			return p, err
		}
		if c.Weekdays != 0 && c.Weekdays&(1<<((int(d.Weekday())+6)%7)) == 0 {
			continue
		}
		all += total
		empty += max(total-occ, 0)
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	if all > 0 {
		p.QuietShare = ratio(empty, 100, all)
	}
	var adr int64
	if err := tx.QueryRow(ctx, `select coalesce(avg(r.price), 0)::bigint from rate r join rate_plan p on p.id = r.rate_plan_id
		where p.property_id = $1 and r.date between $2::date and $3::date`, prop, from, to).Scan(&adr); err != nil {
		return p, err
	}
	p.ExtraLikely = ratio(empty, takeUp, 100)
	p.ExtraLow = ratio(empty, takeUp*7, 1000)
	p.ExtraHigh = ratio(empty, takeUp*13, 1000)
	per := Discount(c.Kind, c.Value, adr)
	p.DiscountGiven = int64(ratio(p.ExtraLikely, 100, trulyExtra)) * per
	p.Gain = int64(p.ExtraLikely)*adr - p.DiscountGiven
	p.WorstCase = int64(p.ExtraLow)*adr - int64(ratio(p.ExtraLow, 100, 100-trulyExtra))*per
	p.Guests, err = pastGuests(ctx, tx, prop)
	return p, err
}

func (h *handler) board(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := struct {
		Codes       []Row        `json:"codes"`
		Suggestions []Suggestion `json:"suggestions"`
		PastGuests  int          `json:"pastGuests"`
	}{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		now := h.Clock()
		cs, err := codes(r.Context(), tx, a.PropertyID, now.UTC().Format("2006-01-02"))
		if err != nil {
			return err
		}
		out.Codes = make([]Row, len(cs))
		for i, c := range cs {
			out.Codes[i] = Row{Code: c}
		}
		if err := stats(r.Context(), tx, a.PropertyID, out.Codes); err != nil {
			return err
		}
		out.Suggestions = Suggest(out.Codes)
		if out.PastGuests, err = pastGuests(r.Context(), tx, a.PropertyID); err != nil {
			return err
		}
		// A quiet midweek with no code that covers it is worth a suggestion.
		draft := Code{Code: "MIDWEEK10", Kind: "percent", Value: 10, MinNights: 1, Audience: "anyone", Weekdays: 15, Active: true, ReturnOnCancel: true,
			ArriveFrom: now.UTC().AddDate(0, 0, 1).Format("2006-01-02"), ArriveTo: now.UTC().AddDate(0, 0, 46).Format("2006-01-02")}
		covered := false
		for _, c := range cs {
			covered = covered || (c.Weekdays != 0 && c.Status == "active")
		}
		if p, err := estimate(r.Context(), tx, a.PropertyID, draft, now); err != nil {
			return err
		} else if !covered && p.QuietShare >= 40 && p.ExtraLikely > 0 {
			out.Suggestions = append(out.Suggestions, Suggestion{Kind: "start", Code: draft.Code, Draft: &draft, Preview: &p})
		}
		return nil
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) preview(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	in, ok := read(w, r)
	if !ok {
		return
	}
	var out Preview
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		out, e = estimate(r.Context(), tx, a.PropertyID, in, h.Clock())
		return e
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// send mails the code to the past guests who agreed to offers.
func (h *handler) send(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	var to []string
	var c Code
	var hotel string
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select `+columns+` from promo_code where id = $1 and property_id = $2`, id, a.PropertyID)
		if err != nil {
			return err
		}
		if !rows.Next() {
			rows.Close()
			return pgx.ErrNoRows
		}
		err = c.scan(rows)
		rows.Close()
		if err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `select name from property where id = $1`, a.PropertyID).Scan(&hotel); err != nil {
			return err
		}
		g, err := tx.Query(r.Context(), `select distinct g.email from guest g join reservation r on r.guest_id = g.id
			where r.property_id = $1 and r.status = 'checked_out' and g.accepts_offers and g.email is not null`, a.PropertyID)
		if err != nil {
			return err
		}
		defer g.Close()
		for g.Next() {
			var e string
			if err := g.Scan(&e); err != nil {
				return err
			}
			to = append(to, e)
		}
		if err := g.Err(); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "promo_code.sent", TargetType: "promo_code", TargetID: id, TargetLabel: c.Code, After: map[string]int{"guests": len(to)}})
	})
	if fail(w, err) {
		return
	}
	what := fmt.Sprintf("%d percent off", c.Value)
	if c.Kind == "amount" {
		what = fmt.Sprintf("%d off", c.Value)
	}
	for _, e := range to {
		_ = h.Mail.Send(r.Context(), mail.Message{To: e, Subject: "A thank-you offer from " + hotel,
			Text: "Thank you for staying with " + hotel + ".\n\nBook on our own page with the code " + c.Code + " and get " + what + "."})
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"sent": len(to)})
}
