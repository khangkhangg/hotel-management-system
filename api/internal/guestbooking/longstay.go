package guestbooking

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/money"
)

type longLimits struct {
	MinNights int `json:"minNights"`
	MaxNights int `json:"maxNights"`
}

// onlineLongStay is nil unless the hotel turned long stay online booking on and takes bank transfers.
func onlineLongStay(ctx context.Context, tx pgx.Tx, prop uuid.UUID) (*longLimits, error) {
	rules, err := longstay.Rules(ctx, tx, prop)
	if err != nil || !rules.OnlineBooking {
		return nil, err
	}
	var transfer bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from payment_type where property_id = $1 and kind = 'bank_transfer' and enabled)`, prop).Scan(&transfer); err != nil || !transfer {
		return nil, err
	}
	return &longLimits{rules.MinNights, rules.MaxNights}, nil
}

func nightsOf(from, to string) int {
	a, e1 := time.Parse(time.DateOnly, from)
	b, e2 := time.Parse(time.DateOnly, to)
	if e1 != nil || e2 != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

type monthBill struct {
	From   string `json:"from"`
	To     string `json:"to"` // the last night
	DueOn  string `json:"dueOn"`
	Amount int64  `json:"amount"`
}

type namedPrice struct {
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

// monthly is what a guest is told about a long stay before and after booking it.
type monthly struct {
	Model             string       `json:"model"`
	Includes          string       `json:"includes"`
	Rent              int64        `json:"rent"`
	CleaningFee       int64        `json:"cleaningFee"`
	Deposit           int64        `json:"deposit"`
	Extras            []namedPrice `json:"extras"` // charged every month
	Today             int64        `json:"today"`  // the first bill and the deposit
	StayCost          int64        `json:"stayCost"`
	Periods           []monthBill  `json:"periods"`
	FreeCancelDays    int          `json:"freeCancelDays"`
	LateCancelCost    string       `json:"lateCancelCost"`
	NoticeDays        int          `json:"noticeDays"`
	GraceDays         int          `json:"graceDays"`
	LateFee           int64        `json:"lateFee"`
	LateFeePercent    int          `json:"lateFeePercent"`
	DepositReturnDays int          `json:"depositReturnDays"`
	Reference         string       `json:"reference,omitempty"`
	PayBy             string       `json:"payBy,omitempty"`
	holdDays          int
}

// monthlyOffer sends the first bill of a long stay just booked and reads back what the guest will pay, so the
// price page, which rolls the booking back, can never differ from the booking. It is nil for a nightly stay.
func monthlyOffer(ctx context.Context, tx pgx.Tx, org, prop, res uuid.UUID, now time.Time) (*monthly, error) {
	m := &monthly{Extras: []namedPrice{}, Periods: []monthBill{}}
	err := tx.QueryRow(ctx, `select model, includes, monthly_rent, cleaning_fee, deposit, free_cancel_days, late_cancel_cost, notice_days, grace_days,
			late_fee_flat, late_fee_percent from long_stay where reservation_id = $1`, res).
		Scan(&m.Model, &m.Includes, &m.Rent, &m.CleaningFee, &m.Deposit, &m.FreeCancelDays, &m.LateCancelCost, &m.NoticeDays, &m.GraceDays, &m.LateFee, &m.LateFeePercent)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	rules, err := longstay.Rules(ctx, tx, prop)
	if err != nil {
		return nil, err
	}
	m.DepositReturnDays, m.holdDays = rules.DepositReturnDays, rules.BankHoldDays

	var first uuid.UUID
	if err := tx.QueryRow(ctx, `select id from billing_period where reservation_id = $1 and status <> 'void' order by seq limit 1`, res).Scan(&first); err != nil {
		return nil, err
	}
	if err := longstay.Draft(ctx, tx, first); err != nil {
		return nil, err
	}
	if _, err := longstay.PostMeterLines(ctx, tx, org, first, now); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `update billing_period set status = 'open', issued_at = $2 where id = $1`, first, now); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `select reference from billing_period where id = $1`, first).Scan(&m.Reference); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, `select description, (quantity * unit_price)::bigint from recurring_charge where reservation_id = $1 order by description`, res)
	if err != nil {
		return nil, err
	}
	if m.Extras, err = pgx.CollectRows(rows, pgx.RowToStructByPos[namedPrice]); err != nil {
		return nil, err
	}
	var extras int64
	for _, x := range m.Extras {
		extras += x.Price
	}
	rows, err = tx.Query(ctx, `select lower(p.period)::text, (upper(p.period) - 1)::text, p.due_on::text,
			coalesce((select sum(quantity * unit_price) from folio_line where billing_period_id = p.id), 0)::bigint
		from billing_period p where p.reservation_id = $1 and p.status <> 'void' order by p.seq`, res)
	if err != nil {
		return nil, err
	}
	if m.Periods, err = pgx.CollectRows(rows, pgx.RowToStructByPos[monthBill]); err != nil {
		return nil, err
	}
	for i := range m.Periods {
		if i > 0 { // shortcut: later months add the extras without any tax on top, use the posted lines once they exist
			m.Periods[i].Amount += extras
		}
		m.StayCost += m.Periods[i].Amount
	}
	m.Today = m.Periods[0].Amount + m.Deposit
	return m, nil
}

// longHold is when an unpaid transfer gives the room back: the hotel's hold days, never past the day before
// move in. On the move in day nothing is released by itself, the front desk decides.
func longHold(ctx context.Context, tx pgx.Tx, prop, res uuid.UUID, days int, now time.Time) (hold *time.Time, payBy time.Time, err error) {
	var zone string
	var arrival time.Time
	if err := tx.QueryRow(ctx, `select p.time_zone, (select min(lower(stay)) from reservation_room where reservation_id = $2)
		from property p where p.id = $1`, prop, res).Scan(&zone, &arrival); err != nil {
		return nil, payBy, err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, payBy, err
	}
	endOf := func(y int, mo time.Month, d int) time.Time { return time.Date(y, mo, d, 23, 59, 59, 0, loc) }
	today := endOf(now.In(loc).Date())
	y, mo, d := arrival.Date()
	if arrives := endOf(y, mo, d); !arrives.After(today) {
		return nil, today, nil
	}
	until := now.AddDate(0, 0, days)
	if days == 0 {
		until = today
	}
	if last := endOf(y, mo, d-1); until.After(last) {
		until = last
	}
	return &until, until, nil
}

// mailLongStay states the amount and the reference in text, so the guest can pay without opening the link.
func (h *handler) mailLongStay(to string, made madeOut, link string) {
	m := made.Monthly
	text := fmt.Sprintf("Your booking code is %s.\nSend %s by %s.\nBank reference: %s\nSend the transfer to:\n%s\nSee your bills: %s\n",
		made.Code, money.Format(m.Today, made.Currency), m.PayBy, m.Reference, made.BankDetails, link)
	h.mailText(to, made.Code, text)
}

func (h *handler) mailText(to, code, text string) {
	if h.Mail != nil {
		h.Spawn(func() {
			_ = h.Mail.Send(context.Background(), mail.Message{To: to, Subject: "Your booking " + code, Text: text})
		})
	}
}

// longAgain is a long stay's confirmation sent again: the oldest unpaid bill and its reference, never the whole
// stay. It is "" for a nightly booking. withLink adds a whole stay link, only for the address on the booking.
func (h *handler) longAgain(ctx context.Context, tx pgx.Tx, org, prop, res uuid.UUID, withLink bool, now time.Time) (string, error) {
	var code, status, currency, slug, bank string
	var deposit int64
	err := tx.QueryRow(ctx, `select r.code, r.status, r.currency, coalesce(p.slug, ''),
			coalesce((select bank_details from payment_type where property_id = r.property_id and kind = 'bank_transfer'), ''), l.deposit
		from long_stay l join reservation r on r.id = l.reservation_id join property p on p.id = r.property_id where r.id = $1`, res).
		Scan(&code, &status, &currency, &slug, &bank, &deposit)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	folioID, _, err := folio.Ensure(ctx, tx, org, prop, res, now)
	if err != nil {
		return "", err
	}
	rows, err := tx.Query(ctx, `select p.id, p.reference, p.due_on, coalesce((select sum(quantity * unit_price) from folio_line where billing_period_id = p.id), 0)::bigint
		from billing_period p where p.reservation_id = $1 and p.status in ('open', 'issued') order by p.due_on, p.seq`, res)
	if err != nil {
		return "", err
	}
	type sent struct {
		ID        uuid.UUID
		Reference string
		Due       time.Time
		Total     int64
	}
	bills, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sent])
	if err != nil {
		return "", err
	}
	text := fmt.Sprintf("Your booking code is %s.\nStatus: %s.\n", code, status)
	pay := "Nothing to pay now.\n"
	for _, b := range bills {
		if status == "cancelled" || status == "no_show" {
			break
		}
		owed, err := longstay.Owed(ctx, tx, folioID, &b.ID)
		if err != nil {
			return "", err
		}
		if owed = min(owed, b.Total); owed <= 0 {
			continue
		}
		if status == "pending" { // the first transfer carries the deposit too
			held, err := longstay.Held(ctx, tx, res)
			if err != nil {
				return "", err
			}
			owed += max(deposit-held, 0)
		}
		pay = fmt.Sprintf("Amount to pay: %s\nDue: %s\nBank reference: %s\nSend the transfer to:\n%s\n",
			money.Format(owed, currency), b.Due.Format("2 Jan 2006"), b.Reference, bank)
		break
	}
	text += pay
	if withLink && slug != "" {
		secret, err := longstay.Link(ctx, tx, org, res)
		if err != nil {
			return "", err
		}
		text += "See your bills: " + h.BaseURL + "/book/" + slug + "/manage?token=" + org.String() + "." + secret + "\n"
	}
	return text, nil
}

// firstTransfer splits what a booking's bank transfer pays. A long stay pays its first month and its deposit,
// not the whole stay; a nightly booking pays what is due.
func firstTransfer(ctx context.Context, tx pgx.Tx, folioID, res uuid.UUID, due int64) (int64, int64, error) {
	var first uuid.UUID
	var deposit int64
	err := tx.QueryRow(ctx, `select p.id, l.deposit from long_stay l join billing_period p on p.reservation_id = l.reservation_id and p.status <> 'void'
		where l.reservation_id = $1 order by p.seq limit 1`, res).Scan(&first, &deposit)
	if errors.Is(err, pgx.ErrNoRows) {
		return due, 0, nil
	} else if err != nil {
		return 0, 0, err
	}
	if due, err = longstay.Owed(ctx, tx, folioID, &first); err != nil {
		return 0, 0, err
	}
	held, err := longstay.Held(ctx, tx, res)
	return due, max(deposit-held, 0), err
}
