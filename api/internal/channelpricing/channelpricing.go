// Package channelpricing holds the sellers and booking sites a hotel sells through, and what each
// one pays and charges (spec smart-pricing-plan, phase 2). Owners and managers use it.
package channelpricing

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// Channel is one seller. Quote is filled only when a base price is asked for.
type Channel struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name"`
	Kind              string    `json:"kind"`
	PriceRuleKind     string    `json:"priceRuleKind"`
	PriceRuleValue    int64     `json:"priceRuleValue"`
	CommissionBP      int64     `json:"commissionBp"`
	AllotmentPerNight *int      `json:"allotmentPerNight"`
	Active            bool      `json:"active"`
	ValidFrom         string    `json:"validFrom"`
	ValidTo           string    `json:"validTo"`
	Quote             *Night    `json:"quote,omitempty"`
}

type handler struct{ httpx.Deps }

// Mount adds the routes. Only owners and managers may open or change channels.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	wrap := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(d, access.SalesChannelsManage)(f))
	}
	mux.HandleFunc("/api/sales-channels", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.list), http.MethodPost: wrap(h.create)}))
	mux.HandleFunc("/api/sales-channels/quote", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(h.quote)}))
	mux.HandleFunc("/api/sales-channels/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: wrap(h.put), http.MethodDelete: wrap(h.remove)}))
}

func bad(w http.ResponseWriter) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the channel and try again.")
}

// fail answers a database error and says whether there was one.
func fail(w http.ResponseWriter, err error) bool {
	var pg *pgconn.PgError
	switch {
	case err == nil:
		return false
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.As(err, &pg) && pg.Code == "23514":
		bad(w)
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
	return true
}

func nullDate(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func read(w http.ResponseWriter, r *http.Request) (Channel, bool) {
	var c Channel
	d := json.NewDecoder(io.LimitReader(r.Body, 4<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil || Validate(c) != nil {
		bad(w)
		return c, false
	}
	return c, true
}

// scope is the signed-in person and the property they work in.
func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	base, _ := strconv.ParseInt(r.URL.Query().Get("base"), 10, 64)
	out := []Channel{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select id, name, kind, price_rule_kind, price_rule_value, commission_bp, allotment_per_night, active,
			coalesce(to_char(valid_from, 'YYYY-MM-DD'), ''), coalesce(to_char(valid_to, 'YYYY-MM-DD'), '')
			from sales_channel where property_id = $1 order by created_at, name`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c Channel
			if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &c.PriceRuleKind, &c.PriceRuleValue, &c.CommissionBP, &c.AllotmentPerNight, &c.Active, &c.ValidFrom, &c.ValidTo); err != nil {
				return err
			}
			if base > 0 {
				n := Resolve(base, Rule{c.PriceRuleKind, c.PriceRuleValue, c.CommissionBP})
				c.Quote = &n
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// quote prices one night for a rule that is not saved yet, so the form can show its effect.
func (h *handler) quote(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	base, e1 := strconv.ParseInt(q.Get("base"), 10, 64)
	value, e2 := strconv.ParseInt(q.Get("value"), 10, 64)
	comm, e3 := strconv.ParseInt(q.Get("commissionBp"), 10, 64)
	rule := Rule{q.Get("kind"), value, comm}
	if e1 != nil || e2 != nil || e3 != nil || base < 0 || checkRule(rule) != nil {
		bad(w)
		return
	}
	httpx.JSON(w, http.StatusOK, Resolve(base, rule))
}

// save writes the channel, then records who did it.
func (h *handler) save(w http.ResponseWriter, r *http.Request, a access.Actor, id uuid.UUID, c Channel, query, action string) bool {
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), query, id, a.OrgID, a.PropertyID, c.Name, c.Kind, c.PriceRuleKind, c.PriceRuleValue, c.CommissionBP, c.AllotmentPerNight, c.Active, nullDate(c.ValidFrom), nullDate(c.ValidTo))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: action, TargetType: "sales_channel", TargetID: id, TargetLabel: c.Name, After: c})
	})
	return !fail(w, err)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	c, ok := read(w, r)
	if !ok {
		return
	}
	c.ID = ids.New()
	if h.save(w, r, a, c.ID, c, `insert into sales_channel (id, organization_id, property_id, name, kind, price_rule_kind, price_rule_value, commission_bp, allotment_per_night, active, valid_from, valid_to)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`, "sales_channel.created") {
		httpx.JSON(w, http.StatusCreated, c)
	}
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	c, ok := read(w, r)
	if !ok {
		return
	}
	c.ID = id
	// $2 and $3 are the same organization and property the row already has; the where clause makes them a filter.
	if h.save(w, r, a, id, c, `update sales_channel set name = $4, kind = $5, price_rule_kind = $6, price_rule_value = $7, commission_bp = $8,
		allotment_per_night = $9, active = $10, valid_from = $11, valid_to = $12, updated_at = now()
		where id = $1 and organization_id = $2 and property_id = $3`, "sales_channel.changed") {
		httpx.JSON(w, http.StatusOK, c)
	}
}

func (h *handler) remove(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(r.Context(), `delete from sales_channel where id = $1 and property_id = $2 returning name`, id, a.PropertyID).Scan(&name); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "sales_channel.removed", TargetType: "sales_channel", TargetID: id, TargetLabel: name})
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}
