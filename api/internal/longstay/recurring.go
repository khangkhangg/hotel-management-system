package longstay

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// Charge is what a long stay pays on every bill.
type Charge struct {
	ID           uuid.UUID  `json:"id"`
	ExtraID      *uuid.UUID `json:"-"`
	Description  string     `json:"description"`
	Quantity     int        `json:"quantity"`
	Price        int64      `json:"price"`
	Cost         int64      `json:"-"`
	CommissionBP int64      `json:"-"`
	To           *string    `json:"to"` // the day it was ended
}

// AddCharge puts a monthly charge on a long stay, from the next month that has not started.
func AddCharge(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID uuid.UUID, c Charge, now time.Time) (uuid.UUID, error) {
	today, err := hotelToday(ctx, tx, propertyID, now)
	if err != nil {
		return uuid.Nil, err
	}
	id := ids.New()
	tag, err := tx.Exec(ctx, `insert into recurring_charge (id, organization_id, reservation_id, extra_id, description, quantity, unit_price, unit_cost, commission_bp, from_date, created_at)
		select $1, $2, r.id, $3, $4, $5, $6, $7, $8, $9, $10 from reservation r join long_stay l on l.reservation_id = r.id
		where r.id = $11 and r.property_id = $12 and r.status in ('pending', 'confirmed', 'checked_in')`,
		id, orgID, c.ExtraID, c.Description, c.Quantity, c.Price, c.Cost, c.CommissionBP, today, now, reservationID, propertyID)
	if err != nil {
		return uuid.Nil, err
	}
	if tag.RowsAffected() == 0 {
		return uuid.Nil, pgx.ErrNoRows
	}
	if err := redraft(ctx, tx, orgID, reservationID, now); err != nil {
		return uuid.Nil, err
	}
	return id, audit.Record(ctx, tx, audit.Entry{Action: "recurring_charge.added", TargetType: "reservation", TargetID: reservationID, TargetLabel: c.Description, After: c})
}

// redraft works the draft bills of a stay out again.
func redraft(ctx context.Context, tx pgx.Tx, orgID, reservationID uuid.UUID, now time.Time) error {
	rows, err := tx.Query(ctx, `select id from billing_period where reservation_id = $1 and status = 'draft' order by seq`, reservationID)
	if err != nil {
		return err
	}
	drafts, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, id := range drafts {
		if _, err := PostMeterLines(ctx, tx, orgID, id, now); err != nil {
			return err
		}
	}
	return nil
}

// postCharges makes a draft bill carry the charges that run on the day its month starts.
// The caller holds the folio lock.
func postCharges(ctx context.Context, tx pgx.Tx, periodID uuid.UUID, now time.Time) error {
	const runs = `(c.from_date is null or c.from_date <= lower(p.period)) and (c.to_date is null or lower(p.period) <= c.to_date)`
	if _, err := tx.Exec(ctx, `delete from folio_line l using recurring_charge c, billing_period p
		where p.id = $1 and l.billing_period_id = p.id and l.recurring_charge_id = c.id and not (`+runs+`)`, periodID); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `select c.id, p.organization_id, p.folio_id from billing_period p join recurring_charge c on c.reservation_id = p.reservation_id
		where p.id = $1 and `+runs+` and not exists (select 1 from folio_line l where l.billing_period_id = p.id and l.recurring_charge_id = c.id)
		order by c.created_at, c.id`, periodID)
	if err != nil {
		return err
	}
	type due struct{ Charge, Org, Folio uuid.UUID }
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	for _, d := range list {
		line := ids.New()
		if _, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, billing_period_id, recurring_charge_id, kind, description, quantity, unit_price, created_at)
			select $1, $2, $3, $4, id, 'extra', description, quantity, unit_price, $6 from recurring_charge where id = $5`,
			line, d.Org, d.Folio, periodID, d.Charge, now); err != nil {
			return err
		}
		// A catalog extra counts as one sale per month in the extras report.
		if _, err := tx.Exec(ctx, `insert into extra_sale (folio_line_id, organization_id, property_id, reservation_id, extra_id, source, quantity, amount, cost, commission, sold_at)
			select $1, c.organization_id, r.property_id, r.id, c.extra_id, r.source_channel, c.quantity, c.quantity * c.unit_price, c.quantity * c.unit_cost,
				(c.quantity * c.unit_price * c.commission_bp + 5000) / 10000, $3
			from recurring_charge c join reservation r on r.id = c.reservation_id where c.id = $2 and c.extra_id is not null`, line, d.Charge, now); err != nil {
			return err
		}
	}
	return nil
}

func (h *handler) mountCharges(mux *http.ServeMux) {
	on := func(p access.Permission, fn http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, p)(fn))
	}
	mux.HandleFunc("/api/reservations/{id}/recurring-charges", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: on(access.ReservationsView, h.listCharges), http.MethodPost: on(access.PaymentsTake, h.addCharge)}))
	mux.HandleFunc("/api/reservations/{id}/recurring-charges/{chargeId}", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodDelete: on(access.PaymentsTake, h.endCharge)}))
}

var noStay = refusal{http.StatusNotFound, "not_found", "There is no such long stay or charge."}

func (h *handler) listCharges(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	reservationID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, noStay)
		return
	}
	out := []Charge{}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select c.id, c.description, c.quantity, c.unit_price, c.to_date::text from recurring_charge c
			join reservation r on r.id = c.reservation_id where r.id = $1 and r.property_id = $2 order by c.created_at, c.description`, reservationID, a.PropertyID)
		if err != nil {
			return err
		}
		var c Charge
		_, err = pgx.ForEachRow(rows, []any{&c.ID, &c.Description, &c.Quantity, &c.Price, &c.To}, func() error {
			out = append(out, c)
			return nil
		})
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) addCharge(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in Charge
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Description = strings.TrimSpace(in.Description)
	if in.Description == "" || len(in.Description) > 200 || in.Quantity < 1 || in.Quantity > 1000 || in.Price < 1 || in.Price > 1e11 {
		fail(w, bad("Give a name, a quantity and a price above zero."))
		return
	}
	reservationID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, noStay)
		return
	}
	var id uuid.UUID
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (err error) {
		id, err = AddCharge(r.Context(), tx, a.OrgID, a.PropertyID, reservationID, in, h.Clock())
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = noStay
	}
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// endCharge stops a charge. Lines on started or sent months stay.
func (h *handler) endCharge(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	reservationID, err1 := uuid.Parse(r.PathValue("id"))
	chargeID, err2 := uuid.Parse(r.PathValue("chargeId"))
	if err1 != nil || err2 != nil {
		fail(w, noStay)
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx, now := r.Context(), h.Clock()
		today, err := hotelToday(ctx, tx, a.PropertyID, now)
		if err != nil {
			return err
		}
		var name string
		err = tx.QueryRow(ctx, `update recurring_charge c set to_date = $4 from reservation r
			where r.id = c.reservation_id and c.id = $1 and r.id = $2 and r.property_id = $3 and c.to_date is null returning c.description`,
			chargeID, reservationID, a.PropertyID, today).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return noStay
		} else if err != nil {
			return err
		}
		if err := redraft(ctx, tx, a.OrgID, reservationID, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "recurring_charge.ended", TargetType: "reservation", TargetID: reservationID, TargetLabel: name})
	})
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
