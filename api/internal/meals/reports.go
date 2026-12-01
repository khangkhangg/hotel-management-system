package meals

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/money"
)

type loggedPurchase struct {
	PaidOn string `json:"paidOn"`
	Buyer  string `json:"buyer"`
	Total  int64  `json:"total"`
	Lines  int    `json:"lines"`
	Reason string `json:"reason"`
}

type loggedRequest struct {
	Kind      string         `json:"kind"`
	Status    string         `json:"status"`
	Approver  string         `json:"approver"`
	StandIn   string         `json:"standIn"` // set once the request has passed to them
	AskedBy   string         `json:"askedBy"`
	AskedAt   time.Time      `json:"askedAt"`
	DecideBy  time.Time      `json:"decideBy"`
	DecidedBy string         `json:"decidedBy"`
	Reason    string         `json:"reason"`
	Figures   map[string]any `json:"figures"`
}

type foodLog struct {
	Currency  string           `json:"currency"`
	Meals     int              `json:"meals"`
	Closed    int              `json:"closed"`
	Counted   int              `json:"counted"`
	AsBooked  int              `json:"asBooked"`
	Booked    []kitchenBooked  `json:"booked"`
	Purchases []loggedPurchase `json:"purchases"`
	Approvals []loggedRequest  `json:"approvals"`
}

func (h *handler) mountReports(mux *http.ServeMux) {
	for path, f := range map[string]http.HandlerFunc{"/api/meals/reports": h.foodLogs, "/api/meals/reports.csv": h.foodCSV} {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{
			http.MethodGet: httpx.Wrap(access.Require(h.Deps, access.BudgetView)(f)),
		}))
	}
}

func (h *handler) loadFoodLog(ctx context.Context, tx pgx.Tx, property uuid.UUID, fromText, toText string) (*foodLog, error) {
	res, err := booked(ctx, tx, property, fromText, toText) // also checks the dates
	if err != nil {
		return nil, err
	}
	out := &foodLog{Booked: res.(map[string]any)["days"].([]kitchenBooked), Purchases: []loggedPurchase{}, Approvals: []loggedRequest{}}
	from, _ := time.Parse(time.DateOnly, fromText)
	to, _ := time.Parse(time.DateOnly, toText)
	today, err := hotelToday(ctx, tx, property, h.Clock())
	if err != nil {
		return nil, err
	}
	// shortcut: every past date counts 3 meals, also dates before the hotel served any, until a start date is stored
	end := to.AddDate(0, 0, 1)
	if end.After(today) {
		end = today
	}
	if end.After(from) {
		out.Meals = int(end.Sub(from)/(24*time.Hour)) * len(slotOrder)
	}
	var early int // today's meals count once they are closed
	if err := tx.QueryRow(ctx, `select count(*), count(*) filter (where kind = 'counted'), count(*) filter (where date >= $4)
		from meal_close where property_id = $1 and date between $2 and $3`, property, from, to, today).Scan(&out.Closed, &out.Counted, &early); err != nil {
		return nil, err
	}
	out.Meals, out.AsBooked = out.Meals+early, out.Closed-out.Counted
	if err := tx.QueryRow(ctx, `select currency from property where id = $1`, property).Scan(&out.Currency); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `select paid_on::text, buyer, total, (select count(*) from purchase_line l where l.purchase_id = p.id), reason
		from purchase p where property_id = $1 and paid_on between $2 and $3 order by paid_on desc, created_at desc`, property, from, to)
	if err != nil {
		return nil, err
	}
	if out.Purchases, err = pgx.AppendRows(out.Purchases, rows, pgx.RowToStructByPos[loggedPurchase]); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `select q.kind, q.status, q.approver, case when q.passed_at is null then '' else coalesce(s.name, '') end,
		u.name, q.created_at, q.decide_by, coalesce(d.name, ''), q.reason, q.figures
		from approval_request q join property p on p.id = q.property_id join app_user u on u.id = q.requested_by
		left join app_user s on s.id = q.stand_in left join app_user d on d.id = q.decided_by
		where q.property_id = $1 and (q.created_at at time zone p.time_zone)::date between $2 and $3
		order by q.created_at desc, q.id desc`, property, from, to)
	if err != nil {
		return nil, err
	}
	out.Approvals, err = pgx.AppendRows(out.Approvals, rows, pgx.RowToStructByPos[loggedRequest])
	return out, err
}

func (h *handler) foodLogs(w http.ResponseWriter, r *http.Request) {
	var out *foodLog
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		out, err = h.loadFoodLog(r.Context(), tx, a.PropertyID, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		return err
	}, func() { httpx.JSON(w, http.StatusOK, out) })
}

// foodCSV is 1 view of the logs as a file. Every typed text goes through httpx.CSVCell.
func (h *handler) foodCSV(w http.ResponseWriter, r *http.Request) {
	from, to, view := r.URL.Query().Get("from"), r.URL.Query().Get("to"), r.URL.Query().Get("view")
	var rows [][]string
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		log, err := h.loadFoodLog(r.Context(), tx, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		if view == "spending" {
			rows, err = spendingRows(r.Context(), tx, a.PropertyID, log)
			return err
		}
		closes, err := closedMeals(r.Context(), tx, a.PropertyID, from, to)
		rows = mealRows(closes, log.Booked)
		return err
	}, func() {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="food-log.csv"`)
		_ = csv.NewWriter(w).WriteAll(rows)
	})
}

func mealRows(closes []*historyClose, booked []kitchenBooked) [][]string {
	rows := [][]string{{"record", "date", "meal", "dish", "closed_as", "closed_by", "booked", "served", "walk_ins", "left_over"}}
	for _, c := range closes {
		left := ""
		if c.LeftOver != nil {
			left = fmt.Sprint(*c.LeftOver)
		}
		rows = append(rows, []string{"closed_meal", c.Date, c.Slot, "", c.Kind, httpx.CSVCell(c.By), fmt.Sprint(c.Booked), fmt.Sprint(c.Served), fmt.Sprint(c.WalkIns), left})
		for _, d := range c.Dishes {
			rows = append(rows, []string{"closed_dish", c.Date, c.Slot, httpx.CSVCell(d.Name), c.Kind, httpx.CSVCell(c.By), fmt.Sprint(d.Included + d.Ordered), fmt.Sprint(d.Served), "", ""})
		}
	}
	for _, b := range booked {
		rows = append(rows, []string{"booked", b.Date, b.Slot, httpx.CSVCell(b.Dish), "", "", fmt.Sprint(b.Portions), "", "", ""})
	}
	return rows
}

// figure reads an amount from an approval's figures, trying the names each kind of request uses.
func figure(f map[string]any, names ...string) (int64, bool) {
	for _, name := range names {
		if n, ok := f[name].(float64); ok {
			return int64(n), true
		}
	}
	return 0, false
}

func spendingRows(ctx context.Context, tx pgx.Tx, property uuid.UUID, log *foodLog) ([][]string, error) {
	var zone string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, property).Scan(&zone); err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, err
	}
	cur := log.Currency
	rows := [][]string{{"record", "date", "what", "by", "amount", "cost", "margin_estimate", "status", "approver", "decided_by", "reason", "currency"}}
	for _, p := range log.Purchases {
		rows = append(rows, []string{"purchase", p.PaidOn, fmt.Sprintf("%d lines", p.Lines), httpx.CSVCell(p.Buyer), money.Plain(p.Total, cur), "", "", "paid", "", "", httpx.CSVCell(p.Reason), cur})
	}
	for _, x := range log.Approvals {
		name, _ := x.Figures["name"].(string)
		amount, cost, margin, approver := "", "", "", x.Approver
		value, hasValue := figure(x.Figures, "total", "sales", "price", "after")
		if hasValue {
			amount = money.Plain(value, cur)
		}
		if c, ok := figure(x.Figures, "cost"); ok {
			cost = money.Plain(c, cur)
			if hasValue {
				margin = money.Plain(value-c, cur)
			}
		}
		if x.StandIn != "" {
			approver = x.StandIn
		}
		rows = append(rows, []string{"request", x.AskedAt.In(loc).Format(time.DateOnly), httpx.CSVCell(strings.TrimSpace(x.Kind + " " + name)), httpx.CSVCell(x.AskedBy),
			amount, cost, margin, x.Status, httpx.CSVCell(approver), httpx.CSVCell(x.DecidedBy), httpx.CSVCell(x.Reason), cur})
	}
	return rows, nil
}
