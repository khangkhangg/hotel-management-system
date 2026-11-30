package longstay

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/messaging"
)

const sweeperJob = "longstay"

// Owed is what must still be paid before a month, or with no month the other charges, can be
// invoiced. Money covers every charge outside the monthly bills first, so a payment taken for an
// extra never counts for a month. On a short stay this is the folio balance.
func Owed(ctx context.Context, tx pgx.Tx, folioID uuid.UUID, month *uuid.UUID) (owed int64, err error) {
	err = tx.QueryRow(ctx, `select
		coalesce((select sum(l.quantity * l.unit_price) from folio_line l left join billing_period b on b.id = l.billing_period_id
		          where l.folio_id = $1 and (l.billing_period_id is null or b.status in ('open', 'issued')
		          and ($2::uuid is null or (b.due_on, b.seq) <= (select due_on, seq from billing_period where id = $2)))), 0)
		- coalesce((select sum(amount) from payment where folio_id = $1 and purpose = 'stay'), 0)
		+ coalesce((select sum(r.amount) from refund r join payment p on p.id = r.payment_id where p.folio_id = $1 and p.purpose = 'stay' and r.status = 'done'), 0)`,
		folioID, month).Scan(&owed)
	return owed, err
}

// A bill is chased only while it is sent, not paid in full, and its stay was not called off.
const chased = ` from billing_period p join reservation r on r.id = p.reservation_id
	where r.property_id = $1 and r.status in ('confirmed', 'checked_in', 'checked_out') and p.status = 'open'`

// postLateFee puts the late fee of one month on its bill as its own line.
func postLateFee(ctx context.Context, tx pgx.Tx, orgID, periodID uuid.UUID, now time.Time) error {
	var folioID, reservationID uuid.UUID
	if err := tx.QueryRow(ctx, `select f.id, p.reservation_id from billing_period p join folio f on f.id = p.folio_id where p.id = $1 for update of f`, periodID).
		Scan(&folioID, &reservationID); err != nil {
		return err
	}
	var flat, percent, total int64
	var posted bool
	if err := tx.QueryRow(ctx, `select l.late_fee_flat, l.late_fee_percent, p.late_fee_line_id is not null,
		coalesce((select sum(quantity * unit_price) from folio_line where billing_period_id = p.id), 0)::bigint
		from billing_period p join long_stay l on l.reservation_id = p.reservation_id where p.id = $1`, periodID).Scan(&flat, &percent, &posted, &total); err != nil {
		return err
	}
	owed, err := Owed(ctx, tx, folioID, &periodID)
	if err != nil {
		return err
	}
	unpaid := min(owed, total)
	fee := flat + (unpaid*percent+50)/100
	if posted || unpaid <= 0 || fee <= 0 {
		return nil
	}
	line := ids.New()
	if _, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, billing_period_id, kind, description, unit_price, created_at)
		values ($1, $2, $3, $4, 'adjustment', 'Late fee', $5, $6)`, line, orgID, folioID, periodID, fee, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update billing_period set late_fee_line_id = $2 where id = $1`, periodID, line); err != nil {
		return err
	}
	return audit.RecordSystem(ctx, tx, orgID, sweeperJob, audit.Entry{Action: "late_fee.posted", TargetType: "reservation", TargetID: reservationID,
		After: map[string]any{"billingPeriodId": periodID, "amount": fee}})
}

// remind sends the guest one message about an unpaid bill and marks the month, so it goes once.
// shortcut: no on/off switch, add one to Setup > Messages when a hotel wants to send its own.
func remind(ctx context.Context, tx pgx.Tx, orgID, propertyID, periodID uuid.UUID, mark, opening string, now time.Time) error {
	var folioID, reservationID uuid.UUID
	var guest, reference string
	var due time.Time
	if err := tx.QueryRow(ctx, `select p.folio_id, p.reservation_id, g.name, coalesce(p.reference, ''), p.due_on from billing_period p
		join reservation r on r.id = p.reservation_id join guest g on g.id = r.guest_id where p.id = $1`, periodID).Scan(&folioID, &reservationID, &guest, &reference, &due); err != nil {
		return err
	}
	if owed, err := Owed(ctx, tx, folioID, &periodID); err != nil || owed <= 0 {
		return err
	}
	if _, err := tx.Exec(ctx, `update billing_period set `+mark+` = $2 where id = $1`, periodID, now); err != nil {
		return err
	}
	text := opening + " " + due.Format("Jan 2") + ". Bank reference " + reference + "."
	if _, err := tx.Exec(ctx, `insert into guest_message (id, organization_id, property_id, reservation_id, sender, body, created_at) values ($1, $2, $3, $4, 'staff', $5, $6)`,
		ids.New(), orgID, propertyID, reservationID, text, now); err != nil {
		return err
	}
	return messaging.Log(ctx, tx, orgID, propertyID, reservationID, guest, "payment_reminder", "chat", "sent", now)
}
