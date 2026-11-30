package longstay

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

const (
	periodNights = 30
	// minRent keeps every night price at zero or above after rounding.
	minRent  = 900
	maxMoney = 1_000_000_000_000
)

// NightPrices is the price of each night of a long stay. Each 30 night period adds up to the rent.
// A shorter last period costs rent / 30 for each night ("per_30", the only part-period price so far).
func NightPrices(rent int64, arrival, departure time.Time, partPeriod string) []int64 {
	nights := int(departure.Sub(arrival).Hours() / 24)
	out := make([]int64, 0, nights)
	for left := nights; left > 0; left -= periodNights {
		n := int64(min(left, periodNights))
		total := (rent*n + periodNights/2) / periodNights
		each := (total + n/2) / n
		for range n - 1 {
			out = append(out, each)
		}
		out = append(out, total-each*(n-1)) // the last night takes the rounding remainder
	}
	return out
}

// MonthlyLine is a monthly extra of an itemized plan. Required ones are charged to every stay.
type MonthlyLine struct {
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Optional bool   `json:"optional"`
}

// PlanTerms is what one long stay plan sets for itself. The rest comes from the hotel rules.
type PlanTerms struct {
	Model          string        `json:"model"` // all_in, or mini_apartment for itemized bills
	MonthlyRent    int64         `json:"monthlyRent"`
	Deposit        int64         `json:"deposit"`
	DepositMonths  int           `json:"depositMonths"`
	CleaningFee    int64         `json:"cleaningFee"`
	CleanEveryDays int           `json:"cleanEveryDays"`
	CleanVisit     int64         `json:"cleanVisitPrice"`
	DueDays        int           `json:"dueDays"`
	Includes       string        `json:"includes"`
	MonthlyExtras  []MonthlyLine `json:"monthlyExtras"` // for itemized bills
}

type planIn struct {
	RoomTypeID uuid.UUID `json:"roomTypeId"`
	Name       string    `json:"name"`
	PlanTerms
}

func (p *planIn) valid() bool {
	p.Name, p.Includes = strings.TrimSpace(p.Name), strings.TrimSpace(p.Includes)
	money := func(v ...int64) bool {
		return !slices.ContainsFunc(v, func(n int64) bool { return n < 0 || n > maxMoney })
	}
	return p.Name != "" && len(p.Name) <= 120 && len(p.Includes) <= 500 && len(p.MonthlyExtras) <= 20 &&
		!slices.ContainsFunc(p.MonthlyExtras, func(l MonthlyLine) bool {
			return strings.TrimSpace(l.Name) == "" || len(l.Name) > 100 || l.Price < 1 || l.Price > maxMoney
		}) &&
		(p.Model == "all_in" || p.Model == "mini_apartment") &&
		p.MonthlyRent >= minRent && money(p.MonthlyRent, p.Deposit, p.CleaningFee, p.CleanVisit) &&
		p.DepositMonths >= 0 && p.DepositMonths <= 12 && (p.Deposit == 0 || p.DepositMonths == 0) &&
		p.CleanEveryDays >= 0 && p.CleanEveryDays <= 90 && p.DueDays >= 0 && p.DueDays <= 28
}

type planView struct {
	RatePlanID string   `json:"ratePlanId"`
	RoomTypeID string   `json:"roomTypeId"`
	Name       string   `json:"name"`
	Currency   string   `json:"currency"`
	Defaults   any      `json:"defaults"` // the country pack's terms, by fee model
	Rules      *RuleSet `json:"rules"`
	PlanTerms
}

// getPlan returns one long stay plan with the pack defaults and hotel rules its editor shows. "new" has no plan yet.
func (h *handler) getPlan(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var out planView
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if id := r.PathValue("ratePlanId"); id != "new" {
			plan, err := uuid.Parse(id)
			if err != nil {
				return pgx.ErrNoRows
			}
			t := &out.PlanTerms
			if err := tx.QueryRow(r.Context(), `select p.id::text, p.room_type_id::text, p.name, l.model, l.monthly_rent, l.deposit, l.deposit_months, l.cleaning_fee, l.clean_every_days, l.clean_visit_price, l.due_days, l.includes, l.monthly_extras
				from long_stay_plan l join rate_plan p on p.id = l.rate_plan_id where p.id = $1 and p.property_id = $2`, plan, a.PropertyID).
				Scan(&out.RatePlanID, &out.RoomTypeID, &out.Name, &t.Model, &t.MonthlyRent, &t.Deposit, &t.DepositMonths, &t.CleaningFee, &t.CleanEveryDays, &t.CleanVisit, &t.DueDays, &t.Includes, &t.MonthlyExtras); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(r.Context(), `select currency from property where id = $1`, a.PropertyID).Scan(&out.Currency); err != nil {
			return err
		}
		rules, err := Rules(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		out.Rules = &rules
		out.Defaults = seed.PlanDefaults[rules.Pack]
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = refusal{http.StatusNotFound, "not_found", "There is no such long stay plan."}
	}
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// putPlan creates a rate plan with its long stay terms ("new"), or changes one. Booked stays keep their copy.
func (h *handler) putPlan(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in planIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !in.valid() {
		fail(w, bad("Check the name, the monthly rent and the money terms."))
		return
	}
	ctx := r.Context()
	missing := refusal{http.StatusNotFound, "not_found", "There is no such room type or long stay plan."}
	creating := r.PathValue("ratePlanId") == "new"
	id := ids.New()
	if !creating {
		var err error
		if id, err = uuid.Parse(r.PathValue("ratePlanId")); err != nil {
			fail(w, missing)
			return
		}
	}
	err := db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var tag pgconn.CommandTag
		var err error
		if creating {
			// No penalty on the rate plan: a late cancel of a long stay follows the hotel's long stay rules.
			tag, err = tx.Exec(ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, created_at)
				select $1, organization_id, property_id, id, $4, $5 from room_type where id = $2 and property_id = $3`,
				id, in.RoomTypeID, a.PropertyID, in.Name, h.Clock())
		} else {
			tag, err = tx.Exec(ctx, `update rate_plan p set name = $3 from long_stay_plan l where l.rate_plan_id = p.id and p.id = $1 and p.property_id = $2`, id, a.PropertyID, in.Name)
		}
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return missing
		}
		if _, err := tx.Exec(ctx, `insert into long_stay_plan (rate_plan_id, organization_id, model, monthly_rent, deposit, deposit_months, cleaning_fee, clean_every_days, clean_visit_price, due_days, includes, monthly_extras)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, coalesce($12, '[]'::jsonb))
			on conflict (rate_plan_id) do update set model = excluded.model, monthly_rent = excluded.monthly_rent, deposit = excluded.deposit, deposit_months = excluded.deposit_months,
				cleaning_fee = excluded.cleaning_fee, clean_every_days = excluded.clean_every_days, clean_visit_price = excluded.clean_visit_price, due_days = excluded.due_days, includes = excluded.includes, monthly_extras = excluded.monthly_extras`,
			id, a.OrgID, in.Model, in.MonthlyRent, in.Deposit, in.DepositMonths, in.CleaningFee, in.CleanEveryDays, in.CleanVisit, in.DueDays, in.Includes, in.MonthlyExtras); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "long_stay_plan.saved", TargetType: "rate_plan", TargetID: id, TargetLabel: in.Name, After: in})
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		err = refusal{http.StatusConflict, "name_taken", "That name is already used."}
	}
	switch {
	case err != nil:
		fail(w, err)
	case creating:
		httpx.JSON(w, http.StatusCreated, map[string]string{"ratePlanId": id.String()})
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// IsPlan tells whether a rate plan is a long stay plan.
func IsPlan(ctx context.Context, tx pgx.Tx, ratePlanID uuid.UUID) (yes bool, err error) {
	err = tx.QueryRow(ctx, `select exists (select 1 from long_stay_plan where rate_plan_id = $1)`, ratePlanID).Scan(&yes)
	return yes, err
}

// Stay is what a booked long stay is priced and limited by.
type Stay struct {
	MonthlyRent          int64
	PartPeriod           string
	MinNights, MaxNights int
}

// Booked returns the copied terms of a reservation, or nil when it is not a long stay.
func Booked(ctx context.Context, tx pgx.Tx, reservationID uuid.UUID) (*Stay, error) {
	var s Stay
	err := tx.QueryRow(ctx, `select monthly_rent, part_period, min_nights, max_nights from long_stay where reservation_id = $1`, reservationID).
		Scan(&s.MonthlyRent, &s.PartPeriod, &s.MinNights, &s.MaxNights)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &s, err
}

// Book copies the plan's terms and the hotel's rules onto a new reservation. A nightly plan copies nothing.
func Book(ctx context.Context, tx pgx.Tx, propertyID, reservationID, ratePlanID uuid.UUID) error {
	rules, err := Rules(ctx, tx, propertyID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `insert into long_stay (reservation_id, organization_id, plan_id, model, monthly_rent, part_period, min_nights, max_nights, bill_on, due_days, cleaning_fee, deposit,
			notice_days, grace_days, late_fee_flat, late_fee_percent, clean_every_days, clean_visit_price, includes, free_cancel_days, late_cancel_cost)
		select $1, organization_id, rate_plan_id, model, monthly_rent, $3, $4, $5, bill_on, due_days, cleaning_fee,
			case when deposit_months > 0 then deposit_months * monthly_rent else deposit end, $6, $7, $8, $9, clean_every_days, clean_visit_price, includes, $10, $11
		from long_stay_plan where rate_plan_id = $2`,
		reservationID, ratePlanID, rules.PartPeriodPrice, rules.MinNights, rules.MaxNights, rules.NoticeDays, rules.GraceDays, rules.LateFeeFlat, rules.LateFeePercent, rules.FreeCancelDays, rules.LateCancelCost)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `insert into recurring_charge (id, organization_id, reservation_id, description, quantity, unit_price)
		select gen_random_uuid(), p.organization_id, $1, e->>'name', 1, (e->>'price')::bigint
		from long_stay_plan p, jsonb_array_elements(p.monthly_extras) e
		where p.rate_plan_id = $2 and p.model = 'mini_apartment' and not (e->>'optional')::boolean`, reservationID, ratePlanID)
	return err
}
