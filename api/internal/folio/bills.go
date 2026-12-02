package folio

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/money"
)

var (
	errReadingMissing = errors.New("folio: a meter reading or price is missing")
	errManagerOnly    = errors.New("folio: only a manager sends a bill without a reading")
)

// issueBill sends a month's bill, building it first if needed. Sent again, it adds only the
// meter lines that were missing.
func (h *handler) issueBill(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		WithoutReading bool `json:"withoutReading"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	ctx, now := r.Context(), h.Clock()
	var notice *mail.Message
	err := db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var reservationID, folioID uuid.UUID
		if err := tx.QueryRow(ctx, `select p.reservation_id, p.folio_id from billing_period p join reservation r on r.id = p.reservation_id
			where p.id = $1 and r.property_id = $2`, id, a.PropertyID).Scan(&reservationID, &folioID); err != nil {
			return err
		}
		// Ensure brings the rent lines up to date and locks the folio.
		if _, _, err := Ensure(ctx, tx, a.OrgID, a.PropertyID, reservationID, now); err != nil {
			return err
		}
		if err := longstay.Draft(ctx, tx, id); err != nil {
			return err
		}
		var status string
		if err := tx.QueryRow(ctx, `select status from billing_period where id = $1`, id).Scan(&status); err != nil {
			return err
		}
		if status == "void" {
			return ErrNotFound
		}
		missing, err := longstay.PostMeterLines(ctx, tx, a.OrgID, id, now)
		if err != nil || status != "draft" {
			return err
		}
		if missing && !in.WithoutReading {
			return errReadingMissing
		}
		if missing && a.Role != access.Owner && a.Role != access.Manager {
			return errManagerOnly
		}
		if _, err := tx.Exec(ctx, `update billing_period set status = 'open', issued_at = $2 where id = $1`, id, now); err != nil {
			return err
		}
		if notice, err = h.billMail(ctx, tx, a.OrgID, reservationID, folioID, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "bill.issued", TargetType: "folio", TargetID: folioID,
			After: map[string]any{"billingPeriodId": id, "withoutReading": missing}})
	})
	switch {
	case errors.Is(err, errReadingMissing):
		httpx.Error(w, http.StatusConflict, "reading_missing", "A meter reading or its price is missing. A manager can send the bill without it.")
	case errors.Is(err, errManagerOnly):
		httpx.Error(w, http.StatusForbidden, "forbidden", "Only a manager or the owner can send a bill without a reading.")
	case !fail(w, err):
		if m := notice; m != nil && h.Mail != nil {
			h.Spawn(func() { _ = h.Mail.Send(context.Background(), *m) })
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// billMail tells the guest a bill is out: the amount, the due day, the reference and a link that lasts the stay.
// It is nil when the guest has no email address.
func (h *handler) billMail(ctx context.Context, tx pgx.Tx, orgID, reservationID, folioID, periodID uuid.UUID) (*mail.Message, error) {
	var to, hotel, slug, reference, currency string
	var due time.Time
	var total int64
	if err := tx.QueryRow(ctx, `select coalesce(g.email, ''), pr.name, coalesce(pr.slug, ''), p.reference, r.currency, p.due_on,
			coalesce((select sum(quantity * unit_price) from folio_line where billing_period_id = p.id), 0)::bigint
		from billing_period p join reservation r on r.id = p.reservation_id join guest g on g.id = r.guest_id join property pr on pr.id = r.property_id
		where p.id = $1`, periodID).Scan(&to, &hotel, &slug, &reference, &currency, &due, &total); err != nil || to == "" {
		return nil, err
	}
	owed, err := longstay.Owed(ctx, tx, folioID, &periodID)
	if err != nil {
		return nil, err
	}
	text := fmt.Sprintf("Your bill from %s.\nAmount to pay: %s\nDue: %s\nBank reference: %s\n",
		hotel, money.Format(max(min(owed, total), 0), currency), due.Format("2 Jan 2006"), reference)
	if slug != "" {
		secret, err := longstay.Link(ctx, tx, orgID, reservationID)
		if err != nil {
			return nil, err
		}
		text += "See your bills: " + strings.TrimRight(h.BaseURL, "/") + "/book/" + slug + "/manage?token=" + orgID.String() + "." + secret + "\n"
	}
	var logo uuid.UUID
	var logoURL string
	if err := tx.QueryRow(ctx, `select ph.id from property_photo ph join reservation r on r.property_id = ph.property_id where r.id = $1 and ph.kind = 'logo'`, reservationID).Scan(&logo); err == nil && slug != "" {
		logoURL = strings.TrimRight(h.BaseURL, "/") + "/api/public/" + slug + "/photos/" + logo.String()
	}
	return &mail.Message{To: to, Subject: "Your bill from " + hotel, Text: text, HTML: mail.HTMLBody(logoURL, hotel, text)}, nil
}

type billLine struct {
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
}

type billRow struct {
	ID            uuid.UUID  `json:"id"`
	ReservationID uuid.UUID  `json:"reservationId"`
	FolioID       uuid.UUID  `json:"folioId"`
	Guest         string     `json:"guest"`
	Room          string     `json:"room"`
	Seq           int        `json:"seq"`
	From          string     `json:"from"`
	DueOn         string     `json:"dueOn"`
	Status        string     `json:"status"` // draft, open, late or paid
	DaysLate      int        `json:"daysLate"`
	Total         int64      `json:"total"`
	Owed          int64      `json:"owed"`
	MetersMissing bool       `json:"metersMissing"`
	LateFee       int64      `json:"lateFee"` // zero once waived
	Waiver        string     `json:"waiver"`  // "pending" while a waiver waits
	Reference     string     `json:"reference"`
	Lines         []billLine `json:"lines"`
	// What the guest said about sending the money. It changes no status.
	GuestSentOn   string `json:"guestSentOn,omitempty"`
	GuestSentNote string `json:"guestSentNote,omitempty"`
	Cancelled     bool   `json:"cancelled,omitempty"` // all a cancelled stay owes, with no month or due day
}

// statements lists every built bill of the property: late first, then open, draft and paid.
// shortcut: no paging or date filter, add them when a hotel has hundreds of long stays.
func (h *handler) statements(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out struct {
		Currency string    `json:"currency"`
		Rows     []billRow `json:"rows"`
		Billed   struct {
			Amount int64 `json:"amount"`
			Count  int   `json:"count"`
		} `json:"billed"` // the bills sent this month
		Late     int64  `json:"late"`
		Deposits *int64 `json:"deposits"` // held, for the owner and managers
		CanWaive bool   `json:"canWaive"`
	}
	out.Rows = []billRow{}
	ctx := r.Context()
	err := db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var today time.Time
		if err := tx.QueryRow(ctx, `select currency, ($2::timestamptz at time zone time_zone)::date from property where id = $1`, a.PropertyID, h.Clock()).Scan(&out.Currency, &today); err != nil {
			return err
		}
		// A payment settles the oldest sent bill of its stay first.
		rows, err := tx.Query(ctx, `with money as (
				select f.reservation_id, coalesce(sum(p.amount - coalesce((select sum(amount) from refund where payment_id = p.id and status = 'done'), 0)), 0)::bigint as paid
				from folio f join payment p on p.folio_id = f.id and p.purpose = 'stay' where f.property_id = $1 group by f.reservation_id),
			bill as (
				select b.*, coalesce((select sum(quantity * unit_price) from folio_line where billing_period_id = b.id), 0)::bigint as total
				from billing_period b join reservation r on r.id = b.reservation_id where r.property_id = $1 and b.status in ('draft', 'open', 'issued')
				and (r.status not in ('cancelled', 'no_show') or b.status = 'issued'))
			select b.id, b.reservation_id, b.folio_id, g.name,
				coalesce((select rm.number from reservation_room rr join room rm on rm.id = rr.room_id where rr.reservation_id = r.id order by rr.active desc, lower(rr.stay) desc limit 1), ''),
				b.seq, lower(b.period)::text, b.due_on, b.status, b.total,
				greatest(0, least(b.total, sum(b.total) filter (where b.status <> 'draft') over (partition by b.reservation_id order by b.due_on, b.seq) - coalesce(m.paid, 0)))::bigint,
				b.meters_missing, coalesce(b.reference, ''), coalesce((b.issued_at at time zone pr.time_zone) >= date_trunc('month', $2::date), false),
				case when w.status = 'approved' then 0 else coalesce((select unit_price from folio_line where id = b.late_fee_line_id), 0) end,
				case when w.status = 'pending' then 'pending' else '' end,
				coalesce(b.guest_sent_on::text, ''), b.guest_sent_note
			from bill b join reservation r on r.id = b.reservation_id join guest g on g.id = r.guest_id join property pr on pr.id = r.property_id
				left join money m on m.reservation_id = r.id
			left join late_fee_waiver w on w.billing_period_id = b.id and w.status in ('pending', 'approved')
			order by b.due_on, g.name, b.seq`, a.PropertyID, today)
		if err != nil {
			return err
		}
		var x billRow
		var due time.Time
		var owed *int64
		var thisMonth bool
		if _, err := pgx.ForEachRow(rows, []any{&x.ID, &x.ReservationID, &x.FolioID, &x.Guest, &x.Room, &x.Seq, &x.From, &due, &x.Status, &x.Total, &owed, &x.MetersMissing, &x.Reference, &thisMonth, &x.LateFee, &x.Waiver, &x.GuestSentOn, &x.GuestSentNote}, func() error {
			x.DueOn, x.DaysLate, x.Owed = due.Format(day), 0, x.Total
			if x.Status != "draft" {
				x.Owed = *owed
				switch {
				case x.Owed <= 0:
					x.Status = "paid"
				case today.After(due):
					x.Status, x.DaysLate = "late", int(today.Sub(due).Hours()/24)
					out.Late += x.Owed
				default:
					x.Status = "open"
				}
				if thisMonth {
					out.Billed.Amount += x.Total
					out.Billed.Count++
				}
			}
			out.Rows = append(out.Rows, x)
			return nil
		}); err != nil {
			return err
		}
		// A cancel fee is on no monthly bill, so a cancelled stay that owes gets one row for all it owes.
		// shortcut: each cancelled long stay's bill is rebuilt on every load, post the fee at cancel time when a hotel has hundreds.
		rows, err = tx.Query(ctx, `select r.id, g.name, coalesce((select rm.number from reservation_room rr join room rm on rm.id = rr.room_id
				where rr.reservation_id = r.id order by rr.active desc, lower(rr.stay) desc limit 1), '')
			from long_stay l join reservation r on r.id = l.reservation_id join guest g on g.id = r.guest_id
			where r.property_id = $1 and r.status in ('cancelled', 'no_show') order by g.name`, a.PropertyID)
		if err != nil {
			return err
		}
		var called []billRow
		c := billRow{Status: "open", Cancelled: true}
		if _, err := pgx.ForEachRow(rows, []any{&c.ReservationID, &c.Guest, &c.Room}, func() error {
			called = append(called, c)
			return nil
		}); err != nil {
			return err
		}
		for _, c := range called {
			if c.FolioID, _, err = Ensure(ctx, tx, a.OrgID, a.PropertyID, c.ReservationID, h.Clock()); err != nil {
				return err
			}
			if c.Owed, err = longstay.Owed(ctx, tx, c.FolioID, nil); err != nil {
				return err
			}
			if c.Owed <= 0 {
				continue
			}
			c.ID, c.Total = c.FolioID, c.Owed
			out.Rows = slices.DeleteFunc(out.Rows, func(x billRow) bool {
				if x.ReservationID != c.ReservationID {
					return false
				}
				if x.Status == "late" {
					out.Late -= x.Owed
				}
				return true
			})
			out.Rows = append(out.Rows, c)
		}
		for i := range out.Rows {
			lines, err := tx.Query(ctx, `select description, quantity * unit_price from folio_line where billing_period_id = $1 order by auto desc, night nulls last, created_at, id`, out.Rows[i].ID)
			if err != nil {
				return err
			}
			if out.Rows[i].Lines, err = pgx.CollectRows(lines, pgx.RowToStructByPos[billLine]); err != nil {
				return err
			}
		}
		if out.CanWaive, err = mayWaive(ctx, tx, a.PropertyID, a.Role); err != nil {
			return err
		}
		if a.Role != access.Owner && a.Role != access.Manager {
			return nil
		}
		return tx.QueryRow(ctx, `select coalesce(sum(case when e.kind in ('hold', 'release') then e.amount else -e.amount end), 0)::bigint
			from deposit_entry e join reservation r on r.id = e.reservation_id left join refund f on f.id = e.refund_id
			where r.property_id = $1 and (f.id is null or f.status in ('done', 'pending'))`, a.PropertyID).Scan(&out.Deposits)
	})
	rank := map[string]int{"late": 0, "open": 1, "draft": 2, "paid": 3}
	slices.SortStableFunc(out.Rows, func(x, y billRow) int { return rank[x.Status] - rank[y.Status] })
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}
