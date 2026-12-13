// Package folio holds what a guest owes and has paid: lines, tax, payments recorded by hand, and refunds (spec 06).
package folio

import (
	"unicode/utf8"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
)

var (
	ErrNotFound       = errors.New("folio: not found")
	ErrBad            = errors.New("folio: bad input")
	ErrRefundTooLarge = errors.New("folio: a refund cannot exceed what is left of the payment")
	ErrAlreadyDecided = errors.New("folio: the refund was already decided")
	ErrNotYours       = errors.New("folio: only the person who asked can withdraw a refund request")
)

// DefaultFrontDeskRefundLimit is what a front desk user may refund without approval until the owner sets another amount.
const DefaultFrontDeskRefundLimit int64 = 5000

// MaxQuantity leaves room for a per-person-night extra on a stay of years.
const MaxQuantity = 100_000

type taxRule struct {
	name      string
	p100      int64 // the percent in hundredths, so 10 percent is 1000
	inclusive bool
}

// Ensure returns the reservation's folio, creating it if needed, with its automatic lines up to date.
func Ensure(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID uuid.UUID, now time.Time) (folioID uuid.UUID, currency string, err error) {
	if err = tx.QueryRow(ctx, `select currency from reservation where id = $1 and property_id = $2`, reservationID, propertyID).Scan(&currency); err != nil {
		return uuid.Nil, "", ErrNotFound
	}
	id := ids.New()
	if _, err = tx.Exec(ctx, `insert into folio (id, organization_id, property_id, reservation_id, currency, created_at) values ($1, $2, $3, $4, $5, $6) on conflict (reservation_id) do nothing`,
		id, orgID, propertyID, reservationID, currency, now); err != nil {
		return
	}
	if err = tx.QueryRow(ctx, `select id from folio where reservation_id = $1`, reservationID).Scan(&folioID); err != nil {
		return
	}
	return folioID, currency, sync(ctx, tx, orgID, propertyID, folioID, reservationID, now)
}

// sync rebuilds the automatic room and tax lines from the reservation's nights. Lines people added stay as they are.
func sync(ctx context.Context, tx pgx.Tx, orgID, propertyID, folioID, reservationID uuid.UUID, now time.Time) error {
	// Two screens asking at once would each delete nothing and each add the nights, so the second waits for the first.
	if _, err := tx.Exec(ctx, `select 1 from folio where id = $1 for update`, folioID); err != nil {
		return err
	}
	var status string
	var cancelledAt *time.Time
	if err := tx.QueryRow(ctx, `select status, cancelled_at from reservation where id = $1`, reservationID).Scan(&status, &cancelledAt); err != nil {
		return err
	}
	if status == "checked_out" {
		// What a guest owed at checkout does not change when a tax rule is added later.
		var built int
		if err := tx.QueryRow(ctx, `select count(*) from folio_line where folio_id = $1 and auto`, folioID).Scan(&built); err != nil {
			return err
		}
		if built > 0 {
			return nil
		}
	}
	drop := func() error {
		if _, err := tx.Exec(ctx, `delete from folio_line where folio_id = $1 and auto`, folioID); err != nil {
			return err
		}
		return syncExtraTax(ctx, tx, orgID, propertyID, folioID, reservationID, now)
	}
	if status == "cancelled" || status == "no_show" {
		long, _, err := loadLong(ctx, tx, propertyID, reservationID, nil)
		if err != nil {
			return err
		}
		if long == nil {
			if err := drop(); err != nil {
				return err
			}
		} else if err := cancelLong(ctx, tx, orgID, propertyID, folioID, reservationID, long, now); err != nil {
			return err
		}
		return penaltyLines(ctx, tx, orgID, folioID, reservationID, status, cancelledAt, now)
	}
	rules, inclusiveP100, err := taxRules(ctx, tx, propertyID, "all", "room")
	if err != nil {
		return err
	}

	long, longNights, err := loadLong(ctx, tx, propertyID, reservationID, rules)
	if err != nil {
		return err
	}
	if long != nil {
		if err := syncLong(ctx, tx, orgID, folioID, reservationID, long, longNights, now); err != nil {
			return err
		}
		return syncExtraTax(ctx, tx, orgID, propertyID, folioID, reservationID, now)
	}
	if err := drop(); err != nil {
		return err
	}

	nights, err := tx.Query(ctx,
		`select n.date, n.price, t.name from reservation_night n
		 join reservation_room rr on rr.id = n.reservation_room_id join room_type t on t.id = rr.room_type_id
		 where rr.reservation_id = $1 order by n.date, rr.id`, reservationID)
	if err != nil {
		return err
	}
	type night struct {
		date  time.Time
		price int64
		name  string
	}
	var list []night
	for nights.Next() {
		var n night
		if err := nights.Scan(&n.date, &n.price, &n.name); err != nil {
			nights.Close()
			return err
		}
		list = append(list, n)
	}
	nights.Close()
	if err := nights.Err(); err != nil {
		return err
	}
	var roomTotal int64
	for _, n := range list {
		included := int64(0)
		if inclusiveP100 > 0 {
			net := (n.price*10000*2 + (10000 + inclusiveP100)) / (2 * (10000 + inclusiveP100)) // price without tax, rounded
			included = n.price - net
		}
		if _, err := tx.Exec(ctx,
			`insert into folio_line (id, organization_id, folio_id, kind, description, unit_price, tax_included, auto, night, created_at) values ($1, $2, $3, 'room', $4, $5, $6, true, $7, $8)`,
			ids.New(), orgID, folioID, fmt.Sprintf("%s, night of %s", n.name, n.date.Format("2006-01-02")), n.price, included, n.date, now); err != nil {
			return err
		}
		roomTotal += n.price - included
	}
	for _, r := range rules {
		if r.inclusive || roomTotal == 0 {
			continue
		}
		amount := (roomTotal*r.p100*2 + 10000) / 20000 // rounded to the nearest unit
		if _, err := tx.Exec(ctx,
			`insert into folio_line (id, organization_id, folio_id, kind, description, unit_price, auto, created_at) values ($1, $2, $3, 'tax', $4, $5, true, $6)`,
			ids.New(), orgID, folioID, fmt.Sprintf("%s %s%%", r.name, trimPercent(r.p100)), amount, now); err != nil {
			return err
		}
	}
	return nil
}

func taxRules(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, appliesTo ...string) (rules []taxRule, inclusiveP100 int64, err error) {
	rows, err := tx.Query(ctx, `select name, (percent * 100)::bigint, inclusive from tax_rule where property_id = $1 and applies_to = any($2) order by name`, propertyID, appliesTo)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var r taxRule
		if err := rows.Scan(&r.name, &r.p100, &r.inclusive); err != nil {
			return nil, 0, err
		}
		if r.inclusive {
			inclusiveP100 += r.p100
		}
		rules = append(rules, r)
	}
	return rules, inclusiveP100, rows.Err()
}

type taxLine struct {
	text   string
	amount int64
}

// extraTaxes is what the tax rules for extras add on top of the stay's extra lines, and the percent already inside them.
// VoidableExtra picks the folio lines (alias l) that cancelling a booking takes off the bill: one-off extras sold
// from the catalog and not delivered. The cancel and its preview both use it, so they give the same figure.
const VoidableExtra = `l.kind = 'extra' and l.recurring_charge_id is null and l.billing_period_id is null and l.reverses is null
	and l.meal_order_id is null and l.quantity * l.unit_price > 0 and exists (select 1 from extra_sale es where es.folio_line_id = l.id)
	and not exists (select 1 from folio_line r where r.reverses = l.id)
	and not exists (select 1 from extra_sale s join service_request q on q.reservation_id = s.reservation_id and q.extra_id = s.extra_id and q.status = 'done' where s.folio_line_id = l.id)`

func extraTaxes(ctx context.Context, tx pgx.Tx, propertyID, reservationID uuid.UUID, afterVoid bool) (onTop []taxLine, inclusiveP100 int64, err error) {
	rules, inclusiveP100, err := taxRules(ctx, tx, propertyID, "extra")
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(l.quantity * l.unit_price), 0)::bigint from folio_line l join folio f on f.id = l.folio_id
		where f.reservation_id = $1 and l.kind = 'extra' and (not $2 or not (`+VoidableExtra+`))`, reservationID, afterVoid).Scan(&total); err != nil {
		return nil, 0, err
	}
	net := (total*10000*2 + (10000 + inclusiveP100)) / (2 * (10000 + inclusiveP100))
	for _, r := range rules {
		if amount := (net*r.p100*2 + 10000) / 20000; !r.inclusive && amount != 0 {
			onTop = append(onTop, taxLine{fmt.Sprintf("%s %s%%", r.name, trimPercent(r.p100)), amount})
		}
	}
	return onTop, inclusiveP100, nil
}

// syncExtraTax writes those taxes. The caller has just dropped the automatic lines.
func syncExtraTax(ctx context.Context, tx pgx.Tx, orgID, propertyID, folioID, reservationID uuid.UUID, now time.Time) error {
	onTop, inclusiveP100, err := extraTaxes(ctx, tx, propertyID, reservationID, false)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update folio_line set tax_included = greatest(0, quantity * unit_price - round(quantity * unit_price * 10000.0 / (10000 + $2::bigint))::bigint)
		where folio_id = $1 and kind = 'extra'`, folioID, inclusiveP100); err != nil {
		return err
	}
	for _, l := range onTop {
		if _, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, kind, description, unit_price, auto, created_at) values ($1, $2, $3, 'tax', $4, $5, true, $6)`,
			ids.New(), orgID, folioID, l.text, l.amount, now); err != nil {
			return err
		}
	}
	return nil
}

func trimPercent(p100 int64) string {
	s := fmt.Sprintf("%d.%02d", p100/100, p100%100)
	return strings.TrimSuffix(strings.TrimSuffix(s, "0"), ".0")
}

// AddLine adds an extra charge or an adjustment (which may be a discount) to a folio.
func AddLine(ctx context.Context, tx pgx.Tx, orgID, propertyID, folioID, by uuid.UUID, kind, description string, quantity int, unitPrice int64, now time.Time) (uuid.UUID, error) {
	description = strings.TrimSpace(description)
	if (kind != "extra" && kind != "adjustment") || description == "" || len(description) > 200 || quantity < 1 || quantity > MaxQuantity || unitPrice == 0 || unitPrice > 1e11 || unitPrice < -1e11 || (kind == "extra" && unitPrice < 0) {
		return uuid.Nil, ErrBad
	}
	var reservationID uuid.UUID
	if err := tx.QueryRow(ctx, `select reservation_id from folio where id = $1 and property_id = $2`, folioID, propertyID).Scan(&reservationID); err != nil {
		return uuid.Nil, ErrNotFound
	}
	id := ids.New()
	var poster any = by
	if by == uuid.Nil { // a guest booking on the website has no user
		poster = nil
	}
	if _, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, kind, description, quantity, unit_price, posted_by, created_at) values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		id, orgID, folioID, kind, description, quantity, unitPrice, poster, now); err != nil {
		return uuid.Nil, err
	}
	if kind == "extra" {
		// shortcut: sync skips a checked-out folio, so an extra posted after checkout is untaxed; revisit if late charges are common.
		if err := sync(ctx, tx, orgID, propertyID, folioID, reservationID, now); err != nil {
			return uuid.Nil, err
		}
	}
	entry := audit.Entry{Action: "folio.line_added", TargetType: "folio", TargetID: folioID, TargetLabel: description,
		After: map[string]any{"kind": kind, "quantity": quantity, "unitPrice": unitPrice}}
	if by == uuid.Nil {
		return id, audit.RecordSystem(ctx, tx, orgID, "website", entry)
	}
	return id, audit.Record(ctx, tx, entry)
}

var methods = map[string]bool{"cash": true, "card_terminal": true, "bank_transfer": true, "other": true}

// AddPayment records money taken by hand at the desk.
func AddPayment(ctx context.Context, tx pgx.Tx, orgID, propertyID, folioID, by uuid.UUID, method string, amount int64, note string, now time.Time) (uuid.UUID, error) {
	return addPayment(ctx, tx, orgID, propertyID, folioID, by, "stay", method, amount, note, now, 0)
}

func addPayment(ctx context.Context, tx pgx.Tx, orgID, propertyID, folioID, by uuid.UUID, purpose, method string, amount int64, note string, now time.Time, credit int64) (uuid.UUID, error) {
	if !methods[method] || amount < 1 || utf8.RuneCountInString(note) > 500 {
		return uuid.Nil, ErrBad
	}
	var code string // the activity line names the booking
	if err := tx.QueryRow(ctx, `select coalesce((select code from reservation where id = folio.reservation_id), '') from folio where id = $1 and property_id = $2`, folioID, propertyID).Scan(&code); err != nil {
		return uuid.Nil, ErrNotFound
	}
	if closed, err := dayClosed(ctx, tx, propertyID, now); err != nil {
		return uuid.Nil, err
	} else if closed {
		return uuid.Nil, ErrDayClosed
	}
	id := ids.New()
	if _, err := tx.Exec(ctx, `insert into payment(id, organization_id, folio_id, method, amount, note, taken_by, created_at, purpose) values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		id, orgID, folioID, method, amount, strings.TrimSpace(note), by, now, purpose); err != nil {
		return uuid.Nil, err
	}
	if method == "bank_transfer" {
		if _, err := tx.Exec(ctx, `update expected_transfer set status = 'matched', payment_id = $1 where status = 'waiting' and reservation_id = (select reservation_id from folio where id = $2) and position(upper(reference) in upper($3)) > 0`, id, folioID, note); err != nil {
			return uuid.Nil, err
		}
	}
	after := map[string]any{"paymentId": id, "method": method, "amount": amount, "purpose": purpose}
	if credit > 0 {
		after["credit"] = credit
	}
	return id, audit.Record(ctx, tx, audit.Entry{Action: "payment.recorded", TargetType: "folio", TargetID: folioID, TargetLabel: code, After: after})
}

// RefundLimit is how much the role may refund without approval at the property.
func RefundLimit(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, role access.Role) (int64, error) {
	if access.Can(role, access.RefundsApprove) {
		return 1<<62 - 1, nil
	}
	var amount int64
	err := tx.QueryRow(ctx, `select amount from refund_limit where property_id = $1 and role = $2`, propertyID, string(role)).Scan(&amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultFrontDeskRefundLimit, nil
	}
	return amount, err
}

// Refund asks to give money back on a payment. It is done at once when the person may approve it or it is within
// their limit; otherwise it waits for a manager or owner. A waiting refund already holds its share of the payment.
func Refund(ctx context.Context, tx pgx.Tx, orgID, propertyID, paymentID, by uuid.UUID, role access.Role, amount int64, reason string, now time.Time) (id uuid.UUID, status string, err error) {
	return RefundVia(ctx, tx, orgID, propertyID, paymentID, by, role, amount, reason, now, nil)
}

// Pay sends a refund to the card provider. The key makes a repeat of the same request safe.
type Pay func(ctx context.Context, providerRef string, amount int64, key string) error

// ErrProviderRefused means the card provider did not give the money back, so nothing was recorded.
var ErrProviderRefused = errors.New("folio: the card provider did not refund")

// payOut sends the money back through the provider when the payment was made by card. Other payments need nothing.
func payOut(ctx context.Context, tx pgx.Tx, paymentID uuid.UUID, amount int64, key string, pay Pay) error {
	var ref *string
	if err := tx.QueryRow(ctx, `select provider_ref from payment where id = $1`, paymentID).Scan(&ref); err != nil {
		return err
	}
	if ref == nil {
		return nil
	}
	if pay == nil {
		return ErrProviderRefused
	}
	if err := pay(ctx, *ref, amount, key); err != nil {
		return fmt.Errorf("%w: %v", ErrProviderRefused, err)
	}
	return nil
}

// RefundVia is Refund for a server that has a card provider. A refund that is done at once goes to the provider first.
func RefundVia(ctx context.Context, tx pgx.Tx, orgID, propertyID, paymentID, by uuid.UUID, role access.Role, amount int64, reason string, now time.Time, pay Pay) (id uuid.UUID, status string, err error) {
	reason = strings.TrimSpace(reason)
	if amount < 1 || reason == "" || utf8.RuneCountInString(reason) > 500 {
		return uuid.Nil, "", ErrBad
	}
	// Lock the payment first and count its refunds in a second statement. In one statement the count would use the
	// snapshot taken before the lock, and two refunds sent at once would not see each other.
	var paid, taken int64
	var method, purpose string
	var folioID, reservationID uuid.UUID
	if err = tx.QueryRow(ctx, `select p.amount, p.method, p.purpose, f.id, f.reservation_id from payment p join folio f on f.id = p.folio_id where p.id = $1 and f.property_id = $2 for update of p`, paymentID, propertyID).
		Scan(&paid, &method, &purpose, &folioID, &reservationID); err != nil {
		return uuid.Nil, "", ErrNotFound
	}
	// An applied deposit moved no money, so there is none to give back.
	if method == "deposit" {
		return uuid.Nil, "", ErrBad
	}
	if err = tx.QueryRow(ctx, `select coalesce(sum(amount), 0) from refund where payment_id = $1 and status in ('done', 'pending')`, paymentID).Scan(&taken); err != nil {
		return uuid.Nil, "", err
	}
	room, given := paid-taken, taken
	if purpose == "deposit" {
		if _, err = tx.Exec(ctx, `select 1 from folio where id = $1 for update`, folioID); err != nil {
			return uuid.Nil, "", err
		}
		held, err := longstay.Held(ctx, tx, reservationID)
		if err != nil {
			return uuid.Nil, "", err
		}
		room = min(room, held)
		// The limit covers the whole deposit, so several deposit payments do not get around it.
		if err = tx.QueryRow(ctx, `select coalesce(sum(r.amount), 0) from refund r join payment p on p.id = r.payment_id where p.folio_id = $1 and p.purpose = 'deposit' and r.status in ('done', 'pending')`, folioID).Scan(&given); err != nil {
			return uuid.Nil, "", err
		}
	}
	if amount > room {
		return uuid.Nil, "", ErrRefundTooLarge
	}
	limit, err := RefundLimit(ctx, tx, propertyID, role)
	if err != nil {
		return uuid.Nil, "", err
	}
	status = "pending"
	// The limit covers what this payment has already given back, so splitting a refund does not get around it.
	if given+amount <= limit {
		status = "done"
	}
	id = ids.New()
	if status == "done" {
		if err = payOut(ctx, tx, paymentID, amount, fmt.Sprintf("refund-%s-%d-%d", paymentID, taken, amount), pay); err != nil {
			return uuid.Nil, "", err
		}
	}
	var decided *time.Time
	var approver *uuid.UUID
	if status == "done" {
		decided, approver = &now, &by
	}
	if _, err = tx.Exec(ctx, `insert into refund (id, organization_id, payment_id, amount, reason, status, requested_by, approved_by, created_at, decided_at, method) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, (select method from payment where id = $3))`,
		id, orgID, paymentID, amount, reason, status, by, approver, now, decided); err != nil {
		return uuid.Nil, "", err
	}
	if purpose == "deposit" {
		if err = entry(ctx, tx, orgID, reservationID, "refund", amount, paymentID, id, reason, by, now); err != nil {
			return uuid.Nil, "", err
		}
	}
	if status == "done" {
		if err = refreshPayment(ctx, tx, paymentID); err != nil {
			return uuid.Nil, "", err
		}
	}
	return id, status, audit.Record(ctx, tx, audit.Entry{Action: "refund." + status, TargetType: "payment", TargetID: paymentID, Reason: reason,
		After: map[string]any{"refundId": id, "amount": amount, "status": status}})
}

// Decide approves or rejects a waiting refund. Only people with refund approval rights call it.
func Decide(ctx context.Context, tx pgx.Tx, propertyID, refundID, by uuid.UUID, approve bool, now time.Time) error {
	return DecideVia(ctx, tx, propertyID, refundID, by, approve, "", now, nil)
}

// DecideVia is Decide for a server that has a card provider. An approved card refund goes to the provider first,
// and if the provider refuses it stays waiting.
func DecideVia(ctx context.Context, tx pgx.Tx, propertyID, refundID, by uuid.UUID, approve bool, reason string, now time.Time, pay Pay) error {
	var status string
	var paymentID uuid.UUID
	var amount int64
	if err := tx.QueryRow(ctx,
		`select r.status, r.payment_id, r.amount from refund r join payment p on p.id = r.payment_id join folio f on f.id = p.folio_id
		 where r.id = $1 and f.property_id = $2 for update of r`, refundID, propertyID).Scan(&status, &paymentID, &amount); err != nil {
		return ErrNotFound
	}
	if status != "pending" {
		return ErrAlreadyDecided
	}
	if approve {
		if err := payOut(ctx, tx, paymentID, amount, "refund-"+refundID.String(), pay); err != nil {
			return err
		}
	}
	next := "rejected"
	if approve {
		next = "done"
	}
	if _, err := tx.Exec(ctx, `update refund set status = $2, approved_by = $3, decided_at = $4, decided_reason = $5 where id = $1`, refundID, next, by, now, reason); err != nil {
		return err
	}
	if err := closeRefundAlert(ctx, tx, refundID, by, now); err != nil {
		return err
	}
	if approve {
		if err := refreshPayment(ctx, tx, paymentID); err != nil {
			return err
		}
	}
	action := "refund.rejected"
	if approve {
		action = "refund.approved"
	}
	return audit.Record(ctx, tx, audit.Entry{Action: action, TargetType: "payment", TargetID: paymentID, Reason: reason, After: map[string]any{"refundId": refundID, "amount": amount}})
}

// Withdraw takes back a refund request that is still waiting. Only the person who asked can, and a refund that
// was decided (money moved or refused) cannot be taken back. The request is closed as withdrawn, so its share is free again.
func Withdraw(ctx context.Context, tx pgx.Tx, propertyID, refundID, by uuid.UUID, now time.Time) error {
	var status string
	var paymentID uuid.UUID
	var amount int64
	var requester *uuid.UUID
	if err := tx.QueryRow(ctx,
		`select r.status, r.payment_id, r.amount, r.requested_by from refund r join payment p on p.id = r.payment_id join folio f on f.id = p.folio_id
		 where r.id = $1 and f.property_id = $2 for update of r`, refundID, propertyID).Scan(&status, &paymentID, &amount, &requester); err != nil {
		return ErrNotFound
	}
	if status != "pending" {
		return ErrAlreadyDecided
	}
	if requester == nil || *requester != by {
		return ErrNotYours
	}
	if _, err := tx.Exec(ctx, `update refund set status = 'withdrawn', decided_at = $2 where id = $1`, refundID, now); err != nil {
		return err
	}
	if err := closeRefundAlert(ctx, tx, refundID, by, now); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "refund.withdrawn", TargetType: "payment", TargetID: paymentID, After: map[string]any{"refundId": refundID, "amount": amount}})
}

// RefreshPayment recomputes a payment's status from its refunds.
func RefreshPayment(ctx context.Context, tx pgx.Tx, paymentID uuid.UUID) error {
	return refreshPayment(ctx, tx, paymentID)
}

func refreshPayment(ctx context.Context, tx pgx.Tx, paymentID uuid.UUID) error {
	_, err := tx.Exec(ctx,
		`update payment p set status = case
		   when coalesce((select sum(amount) from refund where payment_id = p.id and status = 'done'), 0) = 0 then 'paid'
		   when coalesce((select sum(amount) from refund where payment_id = p.id and status = 'done'), 0) >= p.amount then 'refunded'
		   else 'partly_refunded' end where p.id = $1`, paymentID)
	return err
}

// Balance is what the guest still owes on a reservation: lines minus payments plus refunds that are done.
func Balance(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID uuid.UUID, now time.Time) (balance int64, currency string, err error) {
	id, currency, err := Ensure(ctx, tx, orgID, propertyID, reservationID, now)
	if err != nil {
		return 0, "", err
	}
	balance, err = balanceOf(ctx, tx, id)
	return balance, currency, err
}

// DueNow is the folio balance and the part of it the guest owes today. A long stay owes its other charges and the
// sent bills that have reached their due day, until the day it leaves, when it owes everything.
func DueNow(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID uuid.UUID, now time.Time) (balance, due int64, currency string, err error) {
	if balance, currency, err = Balance(ctx, tx, orgID, propertyID, reservationID, now); err != nil {
		return
	}
	day, _, _, err := hotelDay(ctx, tx, propertyID, now)
	if err != nil {
		return
	}
	err = tx.QueryRow(ctx, `select
		coalesce((select sum(l.quantity * l.unit_price) from folio_line l left join billing_period b on b.id = l.billing_period_id
		   where l.folio_id = f.id and (l.billing_period_id is null or b.status in ('open', 'issued') and b.due_on <= $2)), 0)
		- coalesce((select sum(amount) from payment where folio_id = f.id and purpose = 'stay'), 0)
		+ coalesce((select sum(r.amount) from refund r join payment p on p.id = r.payment_id where p.folio_id = f.id and p.purpose = 'stay' and r.status = 'done'), 0)
		from folio f join long_stay s on s.reservation_id = f.reservation_id
		where f.reservation_id = $1 and (select max(upper(stay)) from reservation_room where reservation_id = $1 and active) > $2`, reservationID, day).Scan(&due)
	if errors.Is(err, pgx.ErrNoRows) {
		return balance, balance, currency, nil
	}
	return balance, max(0, min(due, balance)), currency, err
}

func balanceOf(ctx context.Context, tx pgx.Tx, folioID uuid.UUID) (balance int64, err error) {
	err = tx.QueryRow(ctx,
		`select coalesce((select sum(quantity * unit_price) from folio_line where folio_id = $1), 0)
		      - coalesce((select sum(amount) from payment where folio_id = $1 and purpose = 'stay'), 0)
		      + coalesce((select sum(r.amount) from refund r join payment p on p.id = r.payment_id where p.folio_id = $1 and p.purpose = 'stay' and r.status = 'done'), 0)`, folioID).Scan(&balance)
	return balance, err
}

// penaltyLines gives a cancelled or no-show booking the fee its rate plan asks for, and nothing else. A cancellation
// before the plan's free-cancellation deadline costs nothing; a no-show and a non-refundable plan always count as late.
func cancelFee(ctx context.Context, tx pgx.Tx, reservationID uuid.UUID, status string, cancelledAt *time.Time, now time.Time) (int64, string, error) {
	what := "Late cancellation fee"
	if status == "no_show" {
		what = "No-show fee"
	}
	when := now
	if cancelledAt != nil {
		when = *cancelledAt
	}
	if status == "cancelled" {
		// shortcut: known site names only, read the sales channel's kind when a hotel adds its own booking site
		var site bool
		if err := tx.QueryRow(ctx, `select lower(regexp_replace(source_channel, '[^a-zA-Z0-9]+', '_', 'g')) in ('booking_com', 'agoda', 'expedia', 'google')
			from reservation where id = $1`, reservationID).Scan(&site); err != nil || site {
			return 0, "", err
		}
	}
	// A long stay follows the cancel terms it was booked on: free until some days before move in.
	var long int64
	err := tx.QueryRow(ctx, `select case when $2 = 'cancelled' and r.hold_until <= $3 then 0 -- an unpaid hold that ran out owes no fee
		when $2 = 'no_show' or ($3::timestamptz at time zone p.time_zone)::date > lower(rr.stay) - l.free_cancel_days then
		  (select coalesce(sum(n.price), 0) from reservation_night n where n.reservation_room_id = rr.id
		   and (l.late_cancel_cost = 'whole_stay' or l.late_cancel_cost = 'first_month' and n.date < lower(rr.stay) + 30))
		  else 0 end::bigint
		from long_stay l join reservation r on r.id = l.reservation_id join property p on p.id = r.property_id
		join reservation_room rr on rr.reservation_id = r.id where l.reservation_id = $1 order by rr.active desc, rr.id limit 1`, reservationID, status, when).Scan(&long)
	if err == nil && long > 0 {
		return long, what, nil
	} else if err == nil {
		return 0, "", nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return 0, "", err
	}
	rows, err := tx.Query(ctx,
		`select p.late_cancel_penalty, coalesce(p.late_cancel_percent, 0), p.free_cancel_until_days, coalesce(to_char(p.free_cancel_until_time, 'HH24:MI'), '00:00'), lower(rr.stay),
		        coalesce((select price from reservation_night where reservation_room_id = rr.id order by date limit 1), 0),
		        coalesce((select sum(price) from reservation_night where reservation_room_id = rr.id), 0)
		 from reservation_room rr join rate_plan p on p.id = rr.rate_plan_id where rr.reservation_id = $1 order by rr.id`, reservationID)
	if err != nil {
		return 0, "", err
	}
	type fee struct {
		penalty       string
		percent       int64
		days          *int
		at            string
		arrival       time.Time
		first, nights int64
	}
	var fees []fee
	for rows.Next() {
		var f fee
		if err := rows.Scan(&f.penalty, &f.percent, &f.days, &f.at, &f.arrival, &f.first, &f.nights); err != nil {
			rows.Close()
			return 0, "", err
		}
		fees = append(fees, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, "", err
	}
	var total int64
	for _, f := range fees {
		late := status == "no_show" || f.days == nil
		if !late {
			clock, _ := time.Parse("15:04", f.at)
			deadline := f.arrival.AddDate(0, 0, -*f.days).Add(time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute)
			late = when.After(deadline)
		}
		if !late {
			continue
		}
		switch f.penalty {
		case "first_night":
			total += f.first
		case "percent":
			total += (f.nights*f.percent*2 + 100) / 200
		case "full":
			total += f.nights
		}
	}
	if total == 0 {
		return 0, "", nil
	}
	return total, what, nil
}

// penaltyLines writes the cancellation or no-show fee onto the folio as one automatic adjustment.
func penaltyLines(ctx context.Context, tx pgx.Tx, orgID, folioID, reservationID uuid.UUID, status string, cancelledAt *time.Time, now time.Time) error {
	total, what, err := cancelFee(ctx, tx, reservationID, status, cancelledAt, now)
	if err != nil || total == 0 {
		return err
	}
	_, err = tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, kind, description, unit_price, auto, created_at) values ($1, $2, $3, 'adjustment', $4, $5, true, $6)`,
		ids.New(), orgID, folioID, what, total, now)
	return err
}

// closeRefundAlert ends the "refund waiting" alert now, so the team page does not wait for the next alert check.
func closeRefundAlert(ctx context.Context, tx pgx.Tx, refundID, by uuid.UUID, now time.Time) error {
	_, err := tx.Exec(ctx, `update alert set status = 'closed', close_reason = 'resolved', closed_by = $2, closed_at = $3, snoozed_until = null
		where check_kind = 'refund_waiting' and subject_id = $1 and status in ('open', 'snoozed')`, refundID, by, now)
	return err
}
