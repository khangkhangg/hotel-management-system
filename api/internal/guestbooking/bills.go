package guestbooking

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/notify"
)

// mountBills adds the guest side of a long stay. Each route works on the one stay its link names.
func (h *handler) mountBills(mux *http.ServeMux) {
	mux.HandleFunc("/api/manage/{token}/bills", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.withToken(h.guestBills)}))
	mux.HandleFunc("/api/manage/{token}/bills/{id}/sent", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.withToken(h.saidSent)}))
	mux.HandleFunc("/api/manage/{token}/notice", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.withToken(h.guestNotice)}))
}

type guestLine struct {
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
}

type guestBill struct {
	ID            uuid.UUID   `json:"id"`
	From          string      `json:"from"`
	To            string      `json:"to"` // the last night
	DueOn         string      `json:"dueOn"`
	Status        string      `json:"status"` // open, late or paid
	DaysLate      int         `json:"daysLate"`
	Total         int64       `json:"total"`
	Owed          int64       `json:"owed"`
	Reference     string      `json:"reference"`
	MetersMissing bool        `json:"metersMissing"`
	SentOn        string      `json:"sentOn,omitempty"` // when the guest said the money was sent
	LateFee       int64       `json:"lateFee,omitempty"`
	LateFeeFrom   string      `json:"lateFeeFrom,omitempty"` // set while the fee is still to come
	Lines         []guestLine `json:"lines"`
}

type guestDeposit struct {
	Held       int64  `json:"held"`
	Taken      int64  `json:"taken"`
	Applied    int64  `json:"applied"`
	Returned   int64  `json:"returned"`
	ReturnDays int    `json:"returnDays"`
	RefundBy   string `json:"refundBy,omitempty"`
}

type guestCancel struct {
	Keep int64 `json:"keep"`
	Back int64 `json:"back"`
	Owe  int64 `json:"owe"`
}

type guestStayNotice struct {
	Days    int    `json:"days"`
	MoveOut string `json:"moveOut,omitempty"` // set once notice was given
}

// stayOf locks nothing and answers 404 for a booking that is not billed by the month.
func (h *handler) stayOf(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) (status, source string, err error) {
	err = tx.QueryRow(r.Context(), `select status, source_channel from reservation where id = $1 and exists (select 1 from long_stay where reservation_id = $1)`, a.res).
		Scan(&status, &source)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "This booking has no monthly bills.")
		return "", "", errRollbackPreview
	}
	return status, source, err
}

// guestBills is what the guest owes and why, the deposit, and what cancelling or notice would mean. It changes
// nothing: the whole request is rolled back, because reading the cancel cost cancels inside it.
func (h *handler) guestBills(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	ctx, now := r.Context(), h.Clock()
	status, source, err := h.stayOf(w, r, tx, a)
	if err != nil {
		return err
	}
	out := struct {
		Currency    string           `json:"currency"`
		Room        string           `json:"room,omitempty"` // only after move in
		BankDetails string           `json:"bankDetails"`
		Bills       []guestBill      `json:"bills"`
		Upcoming    int              `json:"upcoming"` // months not billed yet
		Deposit     guestDeposit     `json:"deposit"`
		Cancel      *guestCancel     `json:"cancel,omitempty"`
		Notice      *guestStayNotice `json:"notice,omitempty"`
	}{Bills: []guestBill{}}
	today, currency, err := booking.HotelToday(ctx, tx, a.org, a.prop, now)
	if err != nil {
		return err
	}
	out.Currency = currency
	var flat, percent, grace, days int64
	var movedOut string
	var departure time.Time
	if err := tx.QueryRow(ctx, `select l.late_fee_flat, l.late_fee_percent, l.grace_days, l.notice_days, coalesce(l.ends_on::text, ''),
			(select max(upper(stay)) from reservation_room where reservation_id = l.reservation_id),
			coalesce((select bank_details from payment_type where property_id = $2 and kind = 'bank_transfer'), '')
		from long_stay l where l.reservation_id = $1`, a.res, a.prop).Scan(&flat, &percent, &grace, &days, &movedOut, &departure, &out.BankDetails); err != nil {
		return err
	}
	if status == "checked_in" || status == "checked_out" {
		if err := tx.QueryRow(ctx, `select coalesce((select rm.number from reservation_room rr join room rm on rm.id = rr.room_id
			where rr.reservation_id = $1 order by rr.active desc, lower(rr.stay) desc limit 1), '')`, a.res).Scan(&out.Room); err != nil {
			return err
		}
	}
	folioID, _, err := folio.Ensure(ctx, tx, a.org, a.prop, a.res, now)
	if err != nil {
		return err
	}
	if status != "cancelled" && status != "no_show" {
		if err := h.sentBills(ctx, tx, a, folioID, status, today, flat, percent, grace, &out.Bills); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select count(*) from billing_period where reservation_id = $1 and status in ('upcoming', 'draft')`, a.res).Scan(&out.Upcoming); err != nil {
			return err
		}
	}

	d := &out.Deposit
	if err := tx.QueryRow(ctx, `select coalesce(sum(e.amount) filter (where e.kind = 'hold'), 0)::bigint,
			coalesce(sum(case e.kind when 'apply' then e.amount when 'release' then -e.amount else 0 end), 0)::bigint,
			coalesce(sum(e.amount) filter (where e.kind = 'refund' and f.status = 'done'), 0)::bigint
		from deposit_entry e left join refund f on f.id = e.refund_id where e.reservation_id = $1`, a.res).Scan(&d.Taken, &d.Applied, &d.Returned); err != nil {
		return err
	}
	if d.Held, err = longstay.Held(ctx, tx, a.res); err != nil {
		return err
	}
	rules, err := longstay.Rules(ctx, tx, a.prop)
	if err != nil {
		return err
	}
	d.ReturnDays = rules.DepositReturnDays
	if status == "checked_out" {
		d.RefundBy = departure.AddDate(0, 0, d.ReturnDays).Format(time.DateOnly)
	}

	if ownSale(source) && status == "checked_in" {
		out.Notice = &guestStayNotice{Days: int(days), MoveOut: movedOut}
	}
	if ownSale(source) && (status == "pending" || status == "confirmed") {
		var paid int64
		if err := tx.QueryRow(ctx, `select coalesce(sum(amount), 0) - coalesce((select sum(f.amount) from refund f join payment p on p.id = f.payment_id
				where p.folio_id = $1 and p.purpose = 'stay' and f.status = 'done'), 0) from payment where folio_id = $1 and purpose = 'stay'`, folioID).Scan(&paid); err != nil {
			return err
		}
		if err := booking.Cancel(ctx, tx, a.org, a.prop, a.res, now); err != nil {
			return err
		}
		balance, _, err := folio.Balance(ctx, tx, a.org, a.prop, a.res, now)
		if err != nil {
			return err
		}
		c := &guestCancel{Back: max(-balance, 0) + d.Held, Owe: max(balance, 0)}
		c.Keep = paid + d.Held - c.Back
		out.Cancel = c
	}
	httpx.JSON(w, http.StatusOK, out)
	return errRollbackPreview
}

// sentBills reads the months the hotel has sent. A month still being drafted is not the guest's to see.
func (h *handler) sentBills(ctx context.Context, tx pgx.Tx, a booked, folioID uuid.UUID, status string, today time.Time, flat, percent, grace int64, into *[]guestBill) error {
	rows, err := tx.Query(ctx, `select p.id, lower(p.period)::text, (upper(p.period) - 1)::text, p.due_on, coalesce(p.reference, ''), p.meters_missing,
			coalesce(p.guest_sent_on::text, ''), p.late_fee_line_id is null,
			greatest(p.due_on, coalesce((p.issued_at at time zone pr.time_zone)::date, p.due_on)),
			coalesce((select sum(quantity * unit_price) from folio_line where billing_period_id = p.id), 0)::bigint
		from billing_period p join reservation r on r.id = p.reservation_id join property pr on pr.id = r.property_id
		where p.reservation_id = $1 and p.status in ('open', 'issued') order by p.due_on, p.seq`, a.res)
	if err != nil {
		return err
	}
	var b guestBill
	var due, chargedFrom time.Time
	var noFee bool
	var dues, froms []time.Time
	var unposted []bool
	if _, err := pgx.ForEachRow(rows, []any{&b.ID, &b.From, &b.To, &due, &b.Reference, &b.MetersMissing, &b.SentOn, &noFee, &chargedFrom, &b.Total}, func() error {
		b.DueOn = due.Format(time.DateOnly)
		*into = append(*into, b)
		dues, froms, unposted = append(dues, due), append(froms, chargedFrom), append(unposted, noFee)
		return nil
	}); err != nil {
		return err
	}
	for i := range *into {
		x := &(*into)[i]
		owed, err := longstay.Owed(ctx, tx, folioID, &x.ID)
		if err != nil {
			return err
		}
		x.Owed = max(min(owed, x.Total), 0)
		switch {
		case x.Owed == 0:
			x.Status = "paid"
		case today.After(dues[i]):
			x.Status, x.DaysLate = "late", int(today.Sub(dues[i]).Hours()/24)
		default:
			x.Status = "open"
		}
		// The same sum and day the sweeper charges by. A booking not yet confirmed is not charged a late fee.
		if fee := flat + (x.Owed*percent+50)/100; x.Owed > 0 && unposted[i] && fee > 0 && status != "pending" {
			x.LateFee, x.LateFeeFrom = fee, froms[i].AddDate(0, 0, int(max(grace, 1))).Format(time.DateOnly)
		}
		lines, err := tx.Query(ctx, `select description, (quantity * unit_price)::bigint from folio_line where billing_period_id = $1 order by created_at, id`, x.ID)
		if err != nil {
			return err
		}
		if x.Lines, err = pgx.CollectRows(lines, pgx.RowToStructByPos[guestLine]); err != nil {
			return err
		}
	}
	return nil
}

// saidSent records that the guest sent the money. The bill stays open until the hotel sees it arrive.
func (h *handler) saidSent(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var in struct{ Note string }
	if !readJSON(w, r, &in) {
		return errRollbackPreview
	}
	if in.Note = strings.TrimSpace(in.Note); utf8.RuneCountInString(in.Note) > 200 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Keep the note under 200 characters.")
		return errRollbackPreview
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		id = uuid.Nil
	}
	today, _, err := booking.HotelToday(r.Context(), tx, a.org, a.prop, h.Clock())
	if err != nil {
		return err
	}
	tag, err := tx.Exec(r.Context(), `update billing_period set guest_sent_on = $3, guest_sent_note = $4 where id = $1 and reservation_id = $2 and status in ('open', 'issued')`,
		id, a.res, today, in.Note)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no such bill on this booking.")
		return errRollbackPreview
	}
	w.WriteHeader(http.StatusNoContent)
	return audit.RecordSystem(r.Context(), tx, a.org, "guest-site", audit.Entry{Action: "bill.guest_sent", TargetType: "reservation", TargetID: a.res, TargetLabel: a.code,
		After: map[string]any{"billingPeriodId": id, "note": in.Note}})
}

// guestNotice shows what leaving earlier costs, and takes the notice. Only the hotel can take it back.
func (h *handler) guestNotice(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var in struct {
		MoveOut string `json:"moveOut"`
		Preview bool   `json:"preview"`
	}
	if !readJSON(w, r, &in) {
		return errRollbackPreview
	}
	ctx, now := r.Context(), h.Clock()
	_, source, err := h.stayOf(w, r, tx, a)
	if err != nil {
		return err
	}
	refuse := func(code, message string) error {
		httpx.Error(w, http.StatusConflict, code, message)
		return errRollbackPreview
	}
	if !ownSale(source) {
		return refuse("other_site", "Change this on the site you booked with.")
	}
	var given bool
	if err := tx.QueryRow(ctx, `select ends_on is not null from long_stay where reservation_id = $1`, a.res).Scan(&given); err != nil {
		return err
	}
	if given {
		return refuse("already_given", "You have given notice already. Ask the hotel to change it.")
	}
	n, err := booking.GiveNotice(ctx, tx, a.org, a.prop, a.res, in.MoveOut, in.Preview, now)
	var refused booking.NoticeRefusal
	switch {
	case errors.As(err, &refused):
		return refuse(refused.Code, refused.Message)
	case errors.Is(err, booking.ErrBad):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a day before the stay ends.")
		return errRollbackPreview
	case err != nil:
		return err
	}
	out := struct {
		booking.Notice
		LastNight         string `json:"lastNight"`
		DepositHeld       int64  `json:"depositHeld"`
		DepositReturnDays int    `json:"depositReturnDays"`
	}{Notice: n}
	moveOut, err := time.Parse(time.DateOnly, n.MoveOut)
	if err != nil {
		return err
	}
	out.LastNight = moveOut.AddDate(0, 0, -1).Format(time.DateOnly)
	if out.DepositHeld, err = longstay.Held(ctx, tx, a.res); err != nil {
		return err
	}
	rules, err := longstay.Rules(ctx, tx, a.prop)
	if err != nil {
		return err
	}
	out.DepositReturnDays = rules.DepositReturnDays
	if in.Preview {
		httpx.JSON(w, http.StatusOK, out)
		return errRollbackPreview
	}
	if err := notify.Send(ctx, tx, notify.Input{OrgID: a.org, PropertyID: a.prop, ToRole: access.FrontDesk, Level: notify.ActionNeeded,
		Key: "guest-notice:" + a.res.String(), Title: "A guest gave notice on booking " + a.code, ActionURL: "/inbox", Now: now}); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}
