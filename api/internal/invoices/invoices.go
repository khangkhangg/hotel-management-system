// Package invoices issues tax invoices from a settled folio (spec 06). The legal invoice is made
// by an e-invoice provider; this package keeps the hotel's record of it and numbers it.
package invoices

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/ids"
)

var (
	ErrNotFound        = errors.New("invoices: not found")
	ErrSellerMissing   = errors.New("invoices: the seller details are not filled in")
	ErrNotSettled      = errors.New("invoices: the folio is not paid in full")
	ErrMonthNotSettled = errors.New("invoices: the month is not sent and paid in full")
	ErrAlreadyInvoiced = errors.New("invoices: the folio already has an active invoice")
	ErrAlreadyVoided   = errors.New("invoices: the invoice is already voided")
	ErrAlreadyFixed    = errors.New("invoices: the invoice was already fixed or voided")
	ErrNeedsNumber     = errors.New("invoices: the invoice number from the provider is missing")
	ErrProvider        = errors.New("invoices: the provider refused")
	ErrPending         = errors.New("invoices: the provider is still making the invoice")
)

type Line struct {
	Description string `json:"description"`
	Quantity    int    `json:"quantity"`
	Amount      int64  `json:"amount"` // with VAT
	Net         int64  `json:"net"`
	VAT         int64  `json:"vat"`
	VATPercent  int    `json:"vatPercent"` // the rate this line was issued at, 0 on lines issued before periods existed
}

// vatPeriod is a run of nights, both ends included, with its own VAT rate (the owner sets them in Setup).
type vatPeriod struct {
	from, to time.Time
	percent  int
}

func vatPeriods(ctx context.Context, tx pgx.Tx, prop uuid.UUID) ([]vatPeriod, error) {
	rows, err := tx.Query(ctx, `select from_date, to_date, percent from vat_period where property_id = $1`, prop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []vatPeriod
	for rows.Next() {
		var p vatPeriod
		if err := rows.Scan(&p.from, &p.to, &p.percent); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type Seller struct {
	LegalName string `json:"legalName"`
	TaxCode   string `json:"taxCode"`
	Address   string `json:"address"`
}

type Invoice struct {
	ID             uuid.UUID  `json:"id"`
	Number         int        `json:"number"`
	Status         string     `json:"status"`
	FolioID        uuid.UUID  `json:"folioId"`
	BillingPeriodID *uuid.UUID `json:"billingPeriodId,omitempty"` // the month of a long stay
	ReservationID  uuid.UUID  `json:"reservationId"`
	Code           string     `json:"code"`
	GuestName      string     `json:"guestName"`
	BuyerName      string     `json:"buyerName"`
	BuyerTaxCode   string     `json:"buyerTaxCode"`
	BuyerAddress   string     `json:"buyerAddress"`
	Seller         Seller     `json:"seller"`
	VATPercent     int        `json:"vatPercent"`
	Currency       string     `json:"currency"`
	Lines          []Line     `json:"lines"`
	Net            int64      `json:"net"`
	VAT            int64      `json:"vat"`
	Total          int64      `json:"total"`
	ExternalNumber string     `json:"externalNumber"`
	ExternalSeries string     `json:"externalSeries"`
	VoidReason     string     `json:"voidReason"`
	RefusedReason  string     `json:"refusedReason"` // what the provider answered, on a refused attempt
	ReplacedBy     int        `json:"replacedBy"`    // number of the invoice that fixed this one, 0 if none
	IssuedBy       string     `json:"issuedBy"`
	IssuedAt       time.Time  `json:"issuedAt"`
	VoidedAt       *time.Time `json:"voidedAt"`
}

// Provider makes the legal invoice. Manual, SePay and Custom are built (see providers.go); the admin
// chooses one per property.
type Provider interface {
	// Issue returns the provider's number and series for the invoice.
	Issue(ctx context.Context, inv Invoice) (Receipt, error)
	Void(ctx context.Context, inv Invoice, reason string) error
}

// Manual is for staff who issue the legal invoice in the provider's own portal and type its
// number and series into the record.
// Receipt is what the provider gives back: the legal number and series.
type Receipt struct{ Number, Series string }

type Manual struct{}

func (Manual) Issue(_ context.Context, inv Invoice) (Receipt, error) {
	if inv.ExternalNumber == "" {
		return Receipt{}, ErrNeedsNumber
	}
	return Receipt{inv.ExternalNumber, inv.ExternalSeries}, nil
}

// Void does nothing here: staff cancel the invoice in the portal themselves.
func (Manual) Void(context.Context, Invoice, string) error { return nil }

type Buyer struct{ Name, TaxCode, Address, ExternalNumber, ExternalSeries string }

// split takes the VAT out of an amount that includes it.
func split(amount int64, percent int) (net, vat int64) {
	n, d := amount*100, int64(100+percent)
	if n < 0 {
		net = -((-n + d/2) / d)
	} else {
		net = (n + d/2) / d
	}
	return net, amount - net
}

const columns = `i.id, coalesce(i.number, 0), i.status, i.folio_id, i.billing_period_id, i.reservation_id, r.code, g.name, i.buyer_name, i.buyer_tax_code, i.buyer_address,
	i.seller_legal_name, i.seller_tax_code, i.seller_address, i.vat_percent, i.currency, i.net, i.vat, i.total,
	i.external_number, i.external_series, i.void_reason, i.refused_reason, coalesce(u.name, ''), i.issued_at, i.voided_at, coalesce(rb.number, 0)`

const from = ` from invoice i join reservation r on r.id = i.reservation_id join guest g on g.id = r.guest_id left join app_user u on u.id = i.issued_by left join invoice rb on rb.id = i.replaced_by `

// find returns the invoices of a property that match a condition, newest first, with their lines when asked.
func find(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, withLines bool, cond string, args ...any) ([]Invoice, error) {
	rows, err := tx.Query(ctx, `select `+columns+from+`where i.property_id = $1 and `+cond+` order by i.number desc limit 200`, append([]any{propertyID}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Invoice{}
	for rows.Next() {
		var v Invoice
		if err := rows.Scan(&v.ID, &v.Number, &v.Status, &v.FolioID, &v.BillingPeriodID, &v.ReservationID, &v.Code, &v.GuestName, &v.BuyerName, &v.BuyerTaxCode, &v.BuyerAddress,
			&v.Seller.LegalName, &v.Seller.TaxCode, &v.Seller.Address, &v.VATPercent, &v.Currency, &v.Net, &v.VAT, &v.Total,
			&v.ExternalNumber, &v.ExternalSeries, &v.VoidReason, &v.RefusedReason, &v.IssuedBy, &v.IssuedAt, &v.VoidedAt, &v.ReplacedBy); err != nil {
			return nil, err
		}
		v.Lines = []Line{}
		out = append(out, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil || !withLines {
		return out, err
	}
	for i := range out {
		ls, err := tx.Query(ctx, `select description, quantity, amount, net, vat, vat_percent from invoice_line where invoice_id = $1 order by position`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for ls.Next() {
			var l Line
			if err := ls.Scan(&l.Description, &l.Quantity, &l.Amount, &l.Net, &l.VAT, &l.VATPercent); err != nil {
				ls.Close()
				return nil, err
			}
			out[i].Lines = append(out[i].Lines, l)
		}
		if err := ls.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func one(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, cond string, args ...any) (Invoice, error) {
	list, err := find(ctx, tx, propertyID, true, cond, args...)
	if err != nil || len(list) == 0 {
		if err == nil {
			err = ErrNotFound
		}
		return Invoice{}, err
	}
	return list[0], nil
}

// Issue copies the settled folio, or one paid month of a long stay, into a new invoice and asks the provider for its number. The
// number is taken inside the transaction, so a refusal by the provider leaves no gap.
func Issue(ctx context.Context, tx pgx.Tx, p Provider, a access.Actor, folioID uuid.UUID, month *uuid.UUID, b Buyer, now time.Time) (Invoice, error) {
	var reservationID uuid.UUID
	// The folio row is locked so two people issuing at once cannot both pass the checks below.
	if err := tx.QueryRow(ctx, `select reservation_id from folio where id = $1 and property_id = $2 for update`, folioID, a.PropertyID).Scan(&reservationID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = ErrNotFound
		}
		return Invoice{}, err
	}
	inv := Invoice{ID: ids.New(), FolioID: folioID, BillingPeriodID: month, ReservationID: reservationID, Status: "issued", IssuedAt: now,
		BuyerName: b.Name, BuyerTaxCode: b.TaxCode, BuyerAddress: b.Address, ExternalNumber: b.ExternalNumber, ExternalSeries: b.ExternalSeries}
	if err := tx.QueryRow(ctx, `select seller_legal_name, seller_tax_code, seller_address, vat_percent, currency from property where id = $1`, a.PropertyID).
		Scan(&inv.Seller.LegalName, &inv.Seller.TaxCode, &inv.Seller.Address, &inv.VATPercent, &inv.Currency); err != nil {
		return Invoice{}, err
	}
	if inv.Seller.LegalName == "" || inv.Seller.TaxCode == "" || inv.Seller.Address == "" {
		return Invoice{}, ErrSellerMissing
	}
	var active bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from invoice where folio_id = $1 and billing_period_id is not distinct from $2 and status = 'issued')`, folioID, month).Scan(&active); err != nil || active {
		if err == nil {
			err = ErrAlreadyInvoiced
		}
		return Invoice{}, err
	}
	// Ensure brings the folio lines up to date before they are read.
	if _, _, err := folio.Ensure(ctx, tx, a.OrgID, a.PropertyID, reservationID, now); err != nil {
		return Invoice{}, err
	}
	sent := true
	if month != nil {
		err := tx.QueryRow(ctx, `select status in ('open', 'issued') from billing_period where id = $1 and folio_id = $2`, month, folioID).Scan(&sent)
		if errors.Is(err, pgx.ErrNoRows) {
			return Invoice{}, ErrNotFound
		} else if err != nil {
			return Invoice{}, err
		}
	}
	owed, err := folio.Owed(ctx, tx, folioID, month)
	if err != nil {
		return Invoice{}, err
	}
	periods, err := vatPeriods(ctx, tx, a.PropertyID)
	if err != nil {
		return Invoice{}, err
	}
	rows, err := tx.Query(ctx, `select description, quantity, quantity * unit_price, night, vat_percent from folio_line where folio_id = $1 and billing_period_id is not distinct from $2 order by auto desc, night nulls last, created_at, id`, folioID, month)
	if err != nil {
		return Invoice{}, err
	}
	for rows.Next() {
		var l Line
		var night *time.Time
		var rate *int
		if err := rows.Scan(&l.Description, &l.Quantity, &l.Amount, &night, &rate); err != nil {
			rows.Close()
			return Invoice{}, err
		}
		l.VATPercent = inv.VATPercent
		if rate != nil { // a meal keeps the rate it was sold at
			l.VATPercent = *rate
		}
		if night != nil {
			for _, p := range periods {
				if !night.Before(p.from) && !night.After(p.to) {
					l.VATPercent = p.percent
				}
			}
		}
		l.Net, l.VAT = split(l.Amount, l.VATPercent)
		inv.Lines = append(inv.Lines, l)
		inv.Total, inv.Net, inv.VAT = inv.Total+l.Amount, inv.Net+l.Net, inv.VAT+l.VAT
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Invoice{}, err
	}
	if !sent || owed > 0 || inv.Total <= 0 {
		if month != nil {
			return Invoice{}, ErrMonthNotSettled
		}
		return Invoice{}, ErrNotSettled
	}
	if err := tx.QueryRow(ctx, `insert into invoice_counter (property_id, organization_id, last_number) values ($1, $2, 1)
		on conflict (property_id) do update set last_number = invoice_counter.last_number + 1 returning last_number`, a.PropertyID, a.OrgID).Scan(&inv.Number); err != nil {
		return Invoice{}, err
	}
	rc, err := p.Issue(ctx, inv)
	if err != nil {
		if errors.Is(err, ErrNeedsNumber) || errors.Is(err, ErrPending) {
			return Invoice{}, err
		}
		return Invoice{}, errors.Join(ErrProvider, err)
	}
	inv.ExternalNumber, inv.ExternalSeries = rc.Number, rc.Series
	if _, err := tx.Exec(ctx, `insert into invoice (id, organization_id, property_id, folio_id, reservation_id, number, status, buyer_name, buyer_tax_code, buyer_address,
		seller_legal_name, seller_tax_code, seller_address, vat_percent, currency, net, vat, total, external_number, external_series, issued_by, issued_at, billing_period_id)
		values ($1, $2, $3, $4, $5, $6, 'issued', $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)`,
		inv.ID, a.OrgID, a.PropertyID, folioID, reservationID, inv.Number, b.Name, b.TaxCode, b.Address, inv.Seller.LegalName, inv.Seller.TaxCode, inv.Seller.Address,
		inv.VATPercent, inv.Currency, inv.Net, inv.VAT, inv.Total, inv.ExternalNumber, inv.ExternalSeries, a.UserID, now, month); err != nil {
		return Invoice{}, err
	}
	for i, l := range inv.Lines {
		if _, err := tx.Exec(ctx, `insert into invoice_line (invoice_id, organization_id, position, description, quantity, amount, net, vat, vat_percent) values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			inv.ID, a.OrgID, i, l.Description, l.Quantity, l.Amount, l.Net, l.VAT, l.VATPercent); err != nil {
			return Invoice{}, err
		}
	}
	return inv, audit.Record(ctx, tx, audit.Entry{Action: "invoice.issued", TargetType: "invoice", TargetID: inv.ID, TargetLabel: "#" + strconv.Itoa(inv.Number),
		After: map[string]any{"total": inv.Total, "externalNumber": inv.ExternalNumber}})
}

// Void cancels an issued invoice. Its number stays used, so the sequence keeps no gap.
func Void(ctx context.Context, tx pgx.Tx, p Provider, a access.Actor, id uuid.UUID, reason string, now time.Time) error {
	if _, err := tx.Exec(ctx, `select 1 from invoice where id = $1 and property_id = $2 for update`, id, a.PropertyID); err != nil {
		return err
	}
	inv, err := one(ctx, tx, a.PropertyID, `i.id = $2`, id)
	if err != nil {
		return err
	}
	if inv.Status != "issued" {
		return ErrAlreadyVoided
	}
	if err := p.Void(ctx, inv, reason); err != nil {
		return errors.Join(ErrProvider, err)
	}
	if _, err := tx.Exec(ctx, `update invoice set status = 'voided', void_reason = $2, voided_by = $3, voided_at = $4 where id = $1`, id, reason, a.UserID, now); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "invoice.voided", TargetType: "invoice", TargetID: id, TargetLabel: "#" + strconv.Itoa(inv.Number), Reason: reason})
}

// Fix replaces an issued invoice that has wrong buyer details. The old invoice stays in the list as
// fixed, with its own number; the new one takes the next number. If the provider refuses, nothing changes.
func Fix(ctx context.Context, tx pgx.Tx, p Provider, a access.Actor, id uuid.UUID, b Buyer, now time.Time) (Invoice, error) {
	if _, err := tx.Exec(ctx, `select 1 from invoice where id = $1 and property_id = $2 for update`, id, a.PropertyID); err != nil {
		return Invoice{}, err
	}
	old, err := one(ctx, tx, a.PropertyID, `i.id = $2`, id)
	if err != nil {
		return Invoice{}, err
	}
	if old.Status != "issued" {
		return Invoice{}, ErrAlreadyFixed
	}
	if _, err := tx.Exec(ctx, `update invoice set status = 'fixed' where id = $1`, id); err != nil {
		return Invoice{}, err
	}
	inv, err := Issue(ctx, tx, p, a, old.FolioID, old.BillingPeriodID, b, now)
	if err != nil {
		return Invoice{}, err
	}
	if _, err := tx.Exec(ctx, `update invoice set replaced_by = $2 where id = $1`, id, inv.ID); err != nil {
		return Invoice{}, err
	}
	return inv, audit.Record(ctx, tx, audit.Entry{Action: "invoice.fixed", TargetType: "invoice", TargetID: id,
		TargetLabel: "#" + strconv.Itoa(old.Number), After: map[string]any{"replacedBy": inv.Number}})
}

// RecordRefusal keeps a refused attempt in the list, without a number, so staff can fix it and send it again.
// folioID may also be the id of the invoice being fixed.
func RecordRefusal(ctx context.Context, tx pgx.Tx, a access.Actor, folioID uuid.UUID, month *uuid.UUID, b Buyer, reason string, now time.Time) error {
	_, err := tx.Exec(ctx, `insert into invoice (id, organization_id, property_id, folio_id, reservation_id, status, buyer_name, buyer_tax_code, buyer_address,
			seller_legal_name, seller_tax_code, seller_address, vat_percent, currency, net, vat, total, refused_reason, issued_by, issued_at, billing_period_id)
		select $1, $2, $3, f.id, f.reservation_id, 'refused', $5, $6, $7, p.seller_legal_name, p.seller_tax_code, p.seller_address, p.vat_percent, f.currency,
			(t.total - round(t.total * 100.0 / (100 + p.vat_percent)))::bigint, round(t.total * 100.0 / (100 + p.vat_percent))::bigint, t.total, $8, $9, $10, m.id
		from folio f join property p on p.id = f.property_id
		cross join lateral (select coalesce((select billing_period_id from invoice where id = $4), $11::uuid) as id) m
		cross join lateral (select coalesce(sum(quantity * unit_price), 0)::bigint as total from folio_line where folio_id = f.id and billing_period_id is not distinct from m.id) t
		where f.id = coalesce((select folio_id from invoice where id = $4), $4) and f.property_id = $3`,
		ids.New(), a.OrgID, a.PropertyID, folioID, b.Name, b.TaxCode, b.Address, reason, a.UserID, now, month)
	return err
}
