package pricingengine

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/suggest"
)

type handler struct{ httpx.Deps }

// Mount adds the routes and plugs the engine into suggest, so approving a price suggestion
// changes the rate and undoing it puts the old rate back.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	suggest.Register("price", applier{})
	h := &handler{d}
	route := func(method, path string, p access.Permission, f http.HandlerFunc) {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{method: httpx.Wrap(access.Require(d, p)(f))}))
	}
	route(http.MethodPost, "/api/pricing/engine/run", access.RatesEdit, h.run)
	route(http.MethodPost, "/api/pricing/engine/{id}/ask-owner", access.RatesEdit, h.askOwner)
	route(http.MethodDelete, "/api/pricing/seasons/{id}", access.RatesApprove, h.deleteSeason)
	mux.HandleFunc("/api/pricing/seasons", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  httpx.Wrap(access.Require(d, access.RatesEdit)(http.HandlerFunc(h.listSeasons))),
		http.MethodPost: httpx.Wrap(access.Require(d, access.RatesApprove)(http.HandlerFunc(h.addSeason))),
	}))
}

func (h *handler) scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

func (h *handler) run(w http.ResponseWriter, r *http.Request) {
	a, ok := h.scope(w, r)
	if !ok {
		return
	}
	var n int
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		n, e = Run(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock())
		return e
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"written": n})
}

// askOwner marks a suggestion that needs a person as asked, so the owner sees who wants it.
func (h *handler) askOwner(w http.ResponseWriter, r *http.Request) {
	a, ok := h.scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update suggestion set change = change || jsonb_build_object('askedBy', $3::text, 'askedAt', $4::text)
where id = $1 and property_id = $2 and kind = 'price' and state = 'open'`, id, a.PropertyID, a.UserID.String(), h.Clock().Format(time.RFC3339))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "price_suggestion.asked_owner", TargetType: "suggestion", TargetID: id})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type seasonOut struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	From    string    `json:"from"`
	To      string    `json:"to"`
	Percent int       `json:"percent"`
}

func (h *handler) listSeasons(w http.ResponseWriter, r *http.Request) {
	a, ok := h.scope(w, r)
	if !ok {
		return
	}
	out := []seasonOut{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select id, name, to_char(starts_on, 'YYYY-MM-DD'), to_char(ends_on, 'YYYY-MM-DD'), percent from pricing_season where property_id = $1 order by starts_on`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s seasonOut
			if err := rows.Scan(&s.ID, &s.Name, &s.From, &s.To, &s.Percent); err != nil {
				return err
			}
			out = append(out, s)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) addSeason(w http.ResponseWriter, r *http.Request) {
	a, ok := h.scope(w, r)
	if !ok {
		return
	}
	var in seasonOut
	if !httpx.Decode(w, r, &in) {
		return
	}
	from, e1 := time.Parse("2006-01-02", in.From)
	to, e2 := time.Parse("2006-01-02", in.To)
	if in.Name == "" || e1 != nil || e2 != nil || to.Before(from) || in.Percent < 1 || in.Percent > 100 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a name, a start and end date, and a percent from 1 to 100.")
		return
	}
	in.ID = ids.New()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into pricing_season (id, organization_id, property_id, name, starts_on, ends_on, percent) values ($1, $2, $3, $4, $5, $6, $7)`,
			in.ID, a.OrgID, a.PropertyID, in.Name, from, to, in.Percent); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "pricing_season.added", TargetType: "property", TargetID: a.PropertyID, After: in})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, in)
}

func (h *handler) deleteSeason(w http.ResponseWriter, r *http.Request) {
	a, ok := h.scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `delete from pricing_season where id = $1 and property_id = $2`, id, a.PropertyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "pricing_season.deleted", TargetType: "property", TargetID: a.PropertyID})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// applier changes the rate when a price suggestion is approved or undone. It refuses (stale)
// when the rate is no longer what the suggestion started from, or the limits no longer allow it.
type applier struct{}

type change struct {
	RatePlanID uuid.UUID `json:"ratePlanId"`
	Date       string    `json:"date"`
	From       int64     `json:"from"`
	To         int64     `json:"to"`
}

func decode(s suggest.Suggestion) (c change, ok bool) {
	b, _ := json.Marshal(s.Change)
	_ = json.Unmarshal(b, &c)
	return c, c.RatePlanID != uuid.Nil // records without a rate plan (older ones) are only recorded
}

func set(ctx context.Context, tx pgx.Tx, c change, now time.Time, from, to int64) error {
	today := time.Time{}
	if err := tx.QueryRow(ctx, `select ($1::timestamptz at time zone time_zone)::date from rate_plan rp join property p on p.id = rp.property_id where rp.id = $2`, now, c.RatePlanID).Scan(&today); err != nil {
		return err
	}
	if d, err := time.Parse("2006-01-02", c.Date); err == nil && d.Before(today) {
		return suggest.ErrPast
	}
	var cur int64
	var floor, ceiling, lowest *int64
	err := tx.QueryRow(ctx, `select r.price, l.floor_price, l.ceiling_price, rp.lowest_price from rate r join rate_plan rp on rp.id = r.rate_plan_id
left join price_limit l on l.room_type_id = rp.room_type_id where r.rate_plan_id = $1 and r.date = $2::date`, c.RatePlanID, c.Date).Scan(&cur, &floor, &ceiling, &lowest)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (cur != from || floor != nil && to < *floor || lowest != nil && to < *lowest || ceiling != nil && to > *ceiling) {
		return suggest.ErrStale
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update rate set price = $3 where rate_plan_id = $1 and date = $2::date`, c.RatePlanID, c.Date, to); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `insert into price_review (organization_id, rate_plan_id, date, reviewed_at) select organization_id, id, $2::date, $3 from rate_plan where id = $1
on conflict (rate_plan_id, date) do update set reviewed_at = excluded.reviewed_at`, c.RatePlanID, c.Date, now)
	return err
}

func (applier) Approved(ctx context.Context, tx pgx.Tx, s suggest.Suggestion) error {
	c, ok := decode(s)
	if !ok {
		return nil
	}
	return set(ctx, tx, c, time.Now(), c.From, c.To)
}

func (applier) Undone(ctx context.Context, tx pgx.Tx, s suggest.Suggestion) error {
	c, ok := decode(s)
	if !ok {
		return nil
	}
	return set(ctx, tx, c, time.Now(), c.To, c.From)
}
