package folio

import (
	"context"
	"errors"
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
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
)

var ErrDepositTooLarge = errors.New("folio: more than the deposit held or the bill")

// entry adds one row to the deposit ledger. Rows are never changed.
func entry(ctx context.Context, tx pgx.Tx, orgID, reservationID uuid.UUID, kind string, amount int64, paymentID uuid.UUID, refundID any, reason string, by uuid.UUID, now time.Time) error {
	_, err := tx.Exec(ctx, `insert into deposit_entry (id, organization_id, reservation_id, kind, amount, payment_id, refund_id, reason, by, created_at) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		ids.New(), orgID, reservationID, kind, amount, paymentID, refundID, reason, by, now)
	return err
}

// TakeDeposit records deposit money taken at the desk. It does not change what the guest owes.
func TakeDeposit(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID, by uuid.UUID, method string, amount int64, note string, now time.Time) (uuid.UUID, error) {
	folioID, _, err := Ensure(ctx, tx, orgID, propertyID, reservationID, now)
	if err != nil {
		return uuid.Nil, err
	}
	id, err := addPayment(ctx, tx, orgID, propertyID, folioID, by, "deposit", method, amount, note, now, 0)
	if err != nil {
		return uuid.Nil, err
	}
	return id, entry(ctx, tx, orgID, reservationID, "hold", amount, id, nil, "", by, now)
}

// ApplyDeposit pays part of the bill, rent or damage, from the deposit. No money moves.
func ApplyDeposit(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID, by uuid.UUID, amount int64, use, reason string, now time.Time) (uuid.UUID, error) {
	reason = strings.TrimSpace(reason)
	if amount < 1 || reason == "" || len(reason) > 500 {
		return uuid.Nil, ErrBad
	}
	// Ensure locks the folio row, so two applies cannot both spend the same money.
	folioID, _, err := Ensure(ctx, tx, orgID, propertyID, reservationID, now)
	if err != nil {
		return uuid.Nil, err
	}
	owed, _, err := Balance(ctx, tx, orgID, propertyID, reservationID, now)
	if err != nil {
		return uuid.Nil, err
	}
	held, err := longstay.Held(ctx, tx, reservationID)
	if err != nil {
		return uuid.Nil, err
	}
	if amount > min(held, owed) {
		return uuid.Nil, ErrDepositTooLarge
	}
	id := ids.New()
	if _, err := tx.Exec(ctx, `insert into payment (id, organization_id, folio_id, method, amount, note, taken_by, created_at) values ($1, $2, $3, 'deposit', $4, $5, $6, $7)`,
		id, orgID, folioID, amount, reason, by, now); err != nil {
		return uuid.Nil, err
	}
	if err := entry(ctx, tx, orgID, reservationID, "apply", amount, id, nil, reason, by, now); err != nil {
		return uuid.Nil, err
	}
	return id, audit.Record(ctx, tx, audit.Entry{Action: "deposit.applied", TargetType: "folio", TargetID: folioID, Reason: reason,
		After: map[string]any{"paymentId": id, "amount": amount, "use": use}})
}

// releaseDeposit takes applied deposit money back into the deposit, when the bill it paid has since
// shrunk. No money moves: giving it to the guest is a deposit refund, with the usual limits.
func releaseDeposit(ctx context.Context, tx pgx.Tx, orgID, reservationID, folioID, by uuid.UUID, amount int64, now time.Time) error {
	rows, err := tx.Query(ctx, `select p.id, p.amount - coalesce((select sum(r.amount) from refund r where r.payment_id = p.id and r.status = 'done'), 0)::bigint
		from payment p where p.folio_id = $1 and p.method = 'deposit' order by p.created_at desc, p.id`, folioID)
	if err != nil {
		return err
	}
	type part struct {
		ID   uuid.UUID
		Room int64
	}
	parts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[part])
	if err != nil {
		return err
	}
	const reason = "Credit returned to the deposit"
	left := amount
	for _, p := range parts {
		n := min(left, p.Room)
		if n < 1 {
			continue
		}
		id := ids.New()
		if _, err := tx.Exec(ctx, `insert into refund (id, organization_id, payment_id, amount, reason, status, requested_by, approved_by, created_at, decided_at, method)
			values ($1, $2, $3, $4, $5, 'done', $6, $6, $7, $7, 'deposit')`, id, orgID, p.ID, n, reason, by, now); err != nil {
			return err
		}
		if err := entry(ctx, tx, orgID, reservationID, "release", n, p.ID, id, reason, by, now); err != nil {
			return err
		}
		if err := refreshPayment(ctx, tx, p.ID); err != nil {
			return err
		}
		left -= n
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "deposit.released", TargetType: "folio", TargetID: folioID, After: map[string]any{"amount": amount}})
}

// RefundDeposit gives deposit money back through the refund flow, oldest payment first.
// The status is pending when any part waits for approval.
func RefundDeposit(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID, by uuid.UUID, role access.Role, amount int64, reason string, now time.Time, pay Pay) (string, error) {
	var folioID uuid.UUID
	if err := tx.QueryRow(ctx, `select id from folio where reservation_id = $1 and property_id = $2`, reservationID, propertyID).Scan(&folioID); errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	} else if err != nil {
		return "", err
	}
	held, err := longstay.Held(ctx, tx, reservationID)
	if err != nil {
		return "", err
	}
	if amount < 1 {
		return "", ErrBad
	}
	// Applied money the bill no longer needs can go back too. Balance locks the folio.
	owed, _, err := Balance(ctx, tx, orgID, propertyID, reservationID, now)
	if err != nil {
		return "", err
	}
	var applied int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(case kind when 'apply' then amount when 'release' then -amount else 0 end), 0)::bigint from deposit_entry where reservation_id = $1`, reservationID).Scan(&applied); err != nil {
		return "", err
	}
	back := max(0, min(applied, -owed))
	if amount > held+back {
		return "", ErrDepositTooLarge
	}
	if amount > held {
		if err := releaseDeposit(ctx, tx, orgID, reservationID, folioID, by, amount-held, now); err != nil {
			return "", err
		}
	}
	rows, err := tx.Query(ctx, `select p.id, p.amount - coalesce((select sum(r.amount) from refund r where r.payment_id = p.id and r.status in ('done', 'pending')), 0)::bigint
		from payment p where p.folio_id = $1 and p.purpose = 'deposit' order by p.created_at, p.id`, folioID)
	if err != nil {
		return "", err
	}
	type part struct {
		ID   uuid.UUID
		Room int64
	}
	parts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[part])
	if err != nil {
		return "", err
	}
	status := "done"
	for _, p := range parts {
		n := min(amount, p.Room)
		if n < 1 {
			continue
		}
		_, got, err := RefundVia(ctx, tx, orgID, propertyID, p.ID, by, role, n, reason, now, pay)
		if err != nil {
			return "", err
		}
		if got == "pending" {
			status = got
		}
		amount -= n
	}
	return status, nil
}

// depositUses reads from the long stay rules what the role may spend a held deposit on.
func depositUses(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, role access.Role) ([]string, error) {
	rules, err := longstay.Rules(ctx, tx, propertyID)
	if err != nil {
		return nil, err
	}
	uses := []string{}
	if slices.Contains(rules.DepositUseRoles, role) {
		uses = append(uses, "bill")
	}
	if slices.Contains(rules.DepositDamageRoles, role) {
		uses = append(uses, "damage")
	}
	return uses, nil
}

type depositOut struct {
	Due      int64    `json:"due"`  // asked for by the terms of the stay
	Held     int64    `json:"held"` // still with the hotel, the waiting refunds included
	Waiting  int64    `json:"waiting"`
	Applied  int64    `json:"applied"`
	Back     int64    `json:"back"` // applied money the bill no longer needs, which can be refunded
	Returned int64    `json:"returned"`
	Uses     []string `json:"uses"` // what this person may spend it on
}

func depositView(ctx context.Context, tx pgx.Tx, reservationID uuid.UUID) (d depositOut, err error) {
	err = tx.QueryRow(ctx, `select l.deposit,
		coalesce(sum(case e.kind when 'hold' then e.amount when 'release' then e.amount when 'apply' then -e.amount else case when r.status = 'done' then -e.amount else 0 end end), 0)::bigint,
		coalesce(sum(e.amount) filter (where r.status = 'pending'), 0)::bigint,
		coalesce(sum(case e.kind when 'apply' then e.amount when 'release' then -e.amount end), 0)::bigint,
		coalesce(sum(e.amount) filter (where e.kind = 'refund' and r.status = 'done'), 0)::bigint
		from long_stay l left join deposit_entry e on e.reservation_id = l.reservation_id left join refund r on r.id = e.refund_id
		where l.reservation_id = $1 group by l.deposit`, reservationID).Scan(&d.Due, &d.Held, &d.Waiting, &d.Applied, &d.Returned)
	return d, err
}

func (h *handler) takeDeposit(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	res, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Method string
		Amount int64
		Note   string
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var id uuid.UUID
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		id, e = TakeDeposit(r.Context(), tx, a.OrgID, a.PropertyID, res, a.UserID, in.Method, in.Amount, in.Note, h.Clock())
		return e
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *handler) applyDeposit(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	res, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Amount int64
		Reason string
		Use    string // "bill" (the default) or "damage"
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Use == "" {
		in.Use = "bill"
	}
	if in.Use != "bill" && in.Use != "damage" {
		bad(w, "Say whether the deposit pays the bill or damage.")
		return
	}
	var id uuid.UUID
	var allowed bool
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		uses, err := depositUses(r.Context(), tx, a.PropertyID, a.Role)
		if allowed = slices.Contains(uses, in.Use); err != nil || !allowed {
			return err
		}
		id, err = ApplyDeposit(r.Context(), tx, a.OrgID, a.PropertyID, res, a.UserID, in.Amount, in.Use, in.Reason, h.Clock())
		return err
	})
	if err == nil && !allowed {
		httpx.Error(w, http.StatusForbidden, "forbidden", "You do not have permission to do that.")
		return
	}
	if !fail(w, err) {
		httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *handler) refundDeposit(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	res, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Amount int64
		Reason string
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var status string
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		status, e = RefundDeposit(r.Context(), tx, a.OrgID, a.PropertyID, res, a.UserID, a.Role, in.Amount, in.Reason, h.Clock(), h.pay())
		return e
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusCreated, map[string]any{"status": status})
	}
}

// DepositShare is the part of a total, in the currency's smallest unit, that a guest sends now at percent (1 to 100). 0 percent gives 0, meaning the whole bill.
func DepositShare(total int64, percent int) int64 { return (total*int64(percent) + 50) / 100 }
