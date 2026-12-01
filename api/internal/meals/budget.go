package meals

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/httpx"
)

// Rule is 1 row of "Needs approval". A nil limit is Off.
type Rule struct {
	Kind          string `json:"kind"`
	Approver      string `json:"approver"`
	WeekLimit     *int64 `json:"weekLimit"`
	MonthLimit    *int64 `json:"monthLimit"`
	WeekPortions  *int64 `json:"weekPortions"`
	MonthPortions *int64 `json:"monthPortions"`
	Percent       *int64 `json:"percent"`
}

// Budget is the hotel's food budget and approval rules. A nil amount means purchases are not checked against it.
type Budget struct {
	Period         string `json:"period"`
	Amount         *int64 `json:"amount"`
	AnswerHours    int    `json:"answerHours"`
	OwnerStandIn   string `json:"ownerStandIn"`
	ManagerStandIn string `json:"managerStandIn"`
	Rules          []Rule `json:"rules"`
}

// rule returns the rule of a kind. The Generic pack has every kind.
func (b Budget) rule(kind string) Rule {
	return b.Rules[slices.IndexFunc(b.Rules, func(r Rule) bool { return r.Kind == kind })]
}

// loadBudget is the country pack with the hotel's own rows over it.
func loadBudget(ctx context.Context, tx pgx.Tx, property uuid.UUID) (Budget, error) {
	s, err := load(ctx, tx, property)
	if err != nil {
		return Budget{}, err
	}
	b, err := packApprovals(s.pack)
	if err != nil {
		return b, err
	}
	err = tx.QueryRow(ctx, `select period, amount, answer_hours, coalesce(owner_stand_in::text, ''), coalesce(manager_stand_in::text, '')
		from food_budget where property_id = $1`, property).Scan(&b.Period, &b.Amount, &b.AnswerHours, &b.OwnerStandIn, &b.ManagerStandIn)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return b, err
	}
	rows, err := tx.Query(ctx, `select kind, approver, week_limit, month_limit, week_portions, month_portions, percent
		from approval_rule where property_id = $1`, property)
	if err != nil {
		return b, err
	}
	own, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Rule])
	for _, r := range own {
		b.Rules[slices.IndexFunc(b.Rules, func(x Rule) bool { return x.Kind == r.Kind })] = r
	}
	return b, err
}

type approverOut struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Role string    `json:"role"`
}

// approvers are the owners and managers who work at the property, who may approve or stand in.
func approvers(ctx context.Context, tx pgx.Tx, property uuid.UUID) ([]approverOut, error) {
	rows, err := tx.Query(ctx, `select u.id, u.name, m.role from membership m join app_user u on u.id = m.user_id
		where m.status = 'active' and m.role in ('owner', 'manager') and (m.property_id is null or m.property_id = $1)
		order by m.role desc, u.name`, property)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[approverOut])
}

func (h *handler) mountBudget(mux *http.ServeMux) {
	need := func(p access.Permission, f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, p)(f))
	}
	mux.HandleFunc("/api/meals/budget", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: need(access.BudgetView, h.getBudget), http.MethodPut: need(access.BudgetEdit, h.putBudget),
	}))
}

type spentOut struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Total     int64  `json:"total"`
	Purchases int    `json:"purchases"`
}

func (h *handler) getBudget(w http.ResponseWriter, r *http.Request) {
	var res struct {
		Budget
		Spent  spentOut      `json:"spent"` // this week or month, by the day each purchase was paid
		People []approverOut `json:"people"`
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		ctx := r.Context()
		if res.Budget, err = loadBudget(ctx, tx, a.PropertyID); err != nil {
			return err
		}
		var today time.Time
		if err := tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date from property where id = $1`,
			a.PropertyID, h.Clock()).Scan(&today); err != nil {
			return err
		}
		from, to := span(res.Period, today)
		res.Spent.From, res.Spent.To = from.Format(time.DateOnly), to.Format(time.DateOnly)
		if err := tx.QueryRow(ctx, `select coalesce(sum(total), 0)::bigint, count(*) from purchase where property_id = $1 and paid_on between $2 and $3`,
			a.PropertyID, from, to).Scan(&res.Spent.Total, &res.Spent.Purchases); err != nil {
			return err
		}
		res.People, err = approvers(ctx, tx, a.PropertyID)
		return err
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

func (b Budget) valid() bool {
	bad := func(n *int64) bool { return n != nil && (*n < 0 || *n > 1_000_000_000_000) }
	return (b.Period == "week" || b.Period == "month") && !bad(b.Amount) && b.AnswerHours >= 1 && b.AnswerHours <= 720 &&
		!slices.ContainsFunc(b.Rules, func(r Rule) bool {
			percent := r.Kind == "dish_cost" || r.Kind == "margin"
			return (r.Approver != "owner" && r.Approver != "manager") || bad(r.WeekLimit) || bad(r.MonthLimit) || bad(r.WeekPortions) ||
				bad(r.MonthPortions) || (percent && (r.Percent == nil || *r.Percent < 0 || *r.Percent > 100))
		})
}

// putBudget takes the values to change. A rule that is given replaces the whole row.
func (h *handler) putBudget(w http.ResponseWriter, r *http.Request) {
	var in json.RawMessage
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		b, err := loadBudget(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		all := b.Rules
		b.Rules = nil
		dec := json.NewDecoder(bytes.NewReader(in))
		dec.DisallowUnknownFields()
		if dec.Decode(&b) != nil || !b.valid() || slices.ContainsFunc(b.Rules, func(r Rule) bool {
			return !slices.ContainsFunc(all, func(x Rule) bool { return x.Kind == r.Kind })
		}) {
			return bad("One of the values cannot be used.")
		}
		people, err := approvers(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		for _, id := range []string{b.OwnerStandIn, b.ManagerStandIn} {
			if id != "" && !slices.ContainsFunc(people, func(p approverOut) bool { return p.ID.String() == id }) {
				return bad("Pick an owner or manager as stand-in.")
			}
		}
		if _, err := tx.Exec(ctx, `insert into food_budget (property_id, organization_id, period, amount, answer_hours, owner_stand_in, manager_stand_in)
			values ($1, $2, $3, $4, $5, nullif($6, '')::uuid, nullif($7, '')::uuid)
			on conflict (property_id) do update set period = excluded.period, amount = excluded.amount, answer_hours = excluded.answer_hours,
				owner_stand_in = excluded.owner_stand_in, manager_stand_in = excluded.manager_stand_in`,
			a.PropertyID, a.OrgID, b.Period, b.Amount, b.AnswerHours, b.OwnerStandIn, b.ManagerStandIn); err != nil {
			return err
		}
		for _, r := range b.Rules {
			if _, err := tx.Exec(ctx, `insert into approval_rule (organization_id, property_id, kind, approver, week_limit, month_limit, week_portions, month_portions, percent)
				values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				on conflict (property_id, kind) do update set approver = excluded.approver, week_limit = excluded.week_limit, month_limit = excluded.month_limit,
					week_portions = excluded.week_portions, month_portions = excluded.month_portions, percent = excluded.percent`,
				a.OrgID, a.PropertyID, r.Kind, r.Approver, r.WeekLimit, r.MonthLimit, r.WeekPortions, r.MonthPortions, r.Percent); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "food_budget.changed", TargetType: "property", TargetID: a.PropertyID, After: in})
	}, func() { w.WriteHeader(http.StatusNoContent) })
}
