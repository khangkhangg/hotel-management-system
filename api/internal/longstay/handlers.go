package longstay

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

type handler struct{ httpx.Deps }

// Mount adds the long stay routes. The settings are the owner's and manager's, the plans are for whoever edits rates.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	route := func(methods map[string]http.HandlerFunc) http.HandlerFunc {
		for m, fn := range methods {
			methods[m] = httpx.Wrap(access.Require(d, access.UsersManage)(fn))
		}
		return httpx.Methods(methods)
	}
	plans := func(fn http.HandlerFunc) http.HandlerFunc { return httpx.Wrap(access.Require(d, access.RatesEdit)(fn)) }
	mux.HandleFunc("/api/long-stay-plans/{ratePlanId}", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: plans(h.getPlan), http.MethodPut: plans(h.putPlan)}))
	mux.HandleFunc("/api/long-stay/rules", route(map[string]http.HandlerFunc{http.MethodGet: h.getRules, http.MethodPut: h.putRules}))
	mux.HandleFunc("/api/long-stay/tax-rules", route(map[string]http.HandlerFunc{http.MethodGet: h.listTax, http.MethodPost: h.saveTax}))
	mux.HandleFunc("/api/long-stay/tax-rules/{id}", route(map[string]http.HandlerFunc{http.MethodPut: h.saveTax}))
	h.mountMeters(mux)
	h.mountCharges(mux)
}

type refusal struct {
	status        int
	code, message string
}

func (r refusal) Error() string { return r.message }

func bad(message string) error { return refusal{http.StatusBadRequest, "bad_request", message} }

func fail(w http.ResponseWriter, err error) {
	var r refusal
	if !errors.As(err, &r) {
		r = refusal{http.StatusInternalServerError, "internal", "Something went wrong."}
	}
	httpx.Error(w, r.status, r.code, r.message)
}

func (h *handler) getRules(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var res struct {
		Pack     string   `json:"pack"`
		Country  string   `json:"country"`
		Currency string   `json:"currency"`
		Values   RuleSet  `json:"values"`
		Defaults RuleSet  `json:"defaults"`
		Changed  []string `json:"changed"`
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		s, err := load(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		if res.Values, res.Defaults, err = merge(s.country, s.overrides); err != nil {
			return err
		}
		res.Country, res.Pack = s.country, res.Values.Pack
		res.Changed = append([]string{}, slices.Sorted(maps.Keys(res.Values.Changed))...)
		return tx.QueryRow(r.Context(), `select currency from property where id = $1`, a.PropertyID).Scan(&res.Currency)
	})
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func fields(r RuleSet) (out map[string]json.RawMessage, err error) {
	raw, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return out, json.Unmarshal(raw, &out)
}

// putRules takes the values to change. null, or the pack's own value, goes back to following the pack.
func (h *handler) putRules(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in map[string]json.RawMessage
	if !httpx.Decode(w, r, &in) {
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		s, err := load(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		before, _, err := merge(s.country, s.overrides)
		if err != nil {
			return err
		}
		for k, v := range in {
			if string(v) == "null" {
				delete(s.overrides, k)
			} else {
				s.overrides[k] = v
			}
		}
		values, defaults, err := merge(s.country, s.overrides)
		if err != nil {
			return bad("One of the values is not a rule this hotel has.")
		}
		if err := values.valid(); err != nil {
			return bad(err.Error())
		}
		if a.Role != access.Owner && !slices.Equal(values.WaiveRoles, before.WaiveRoles) {
			return refusal{http.StatusForbidden, "forbidden", "Only the owner can change who may waive a late fee."}
		}
		got, err := fields(values)
		if err != nil {
			return err
		}
		pack, err := fields(defaults)
		if err != nil {
			return err
		}
		keep := map[string]json.RawMessage{}
		for k := range s.overrides {
			if string(got[k]) != string(pack[k]) {
				keep[k] = got[k]
			}
		}
		if _, err := tx.Exec(r.Context(), `insert into long_stay_rules (property_id, organization_id, overrides) values ($1, $2, $3)
			on conflict (property_id) do update set overrides = excluded.overrides`, a.PropertyID, a.OrgID, keep); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "long_stay_rules.changed", TargetType: "property", TargetID: a.PropertyID, After: in})
	})
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) listTax(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var res struct {
		Country string    `json:"country"`
		Region  string    `json:"region"`
		Rules   []TaxRule `json:"rules"`
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (err error) {
		if err = tx.QueryRow(r.Context(), `select coalesce((select country from hotel_rules where property_id = $1), ''), region from property where id = $1`, a.PropertyID).Scan(&res.Country, &res.Region); err != nil {
			return err
		}
		res.Rules, err = allTaxRules(r.Context(), tx)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)

// saveTax adds a rule (POST) or writes one by its id (PUT). useSeed puts a seeded row's own terms back.
func (h *handler) saveTax(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in struct {
		TaxRule
		UseSeed bool `json:"useSeed"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	id, rowID := r.PathValue("id"), ids.New()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		var seedKey *string
		if i := slices.IndexFunc(seed.TaxRules, func(s TaxRule) bool { return s.ID == id }); i >= 0 {
			seedKey = &id
			if in.UseSeed {
				all, err := allTaxRules(ctx, tx)
				if err != nil {
					return err
				}
				in.TaxRule = seed.TaxRules[i]
				in.Active = all[i].Active
			}
		} else if id != "" {
			parsed, err := uuid.Parse(id)
			if err != nil {
				return refusal{http.StatusNotFound, "not_found", "There is no such tax rule."}
			}
			rowID = parsed
		}
		in.TaxName, in.Region = strings.TrimSpace(in.TaxName), strings.TrimSpace(in.Region)
		if !countryCode.MatchString(in.Country) || in.TaxName == "" || len(in.TaxName) > 80 || len(in.Region) > 80 || in.Threshold < 1 || in.Threshold > 3650 ||
			!slices.Contains([]string{"nights", "months"}, in.Unit) || !slices.Contains([]string{"exempt", "reduced", "cap_nights"}, in.Effect) {
			return bad("Give a country code, a tax name, how many nights or months, and the effect.")
		}
		var today string
		if err := tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date::text from property where id = $1`, a.PropertyID, h.Clock()).Scan(&today); err != nil {
			return err
		}
		var from *string
		if in.Active {
			from = &today
		}
		const insert = `insert into long_stay_tax_rule (id, organization_id, seed_key, country, region, tax_name, threshold, unit, effect, agreement, refund, active_from)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::date)`
		const set = ` country = $4, region = $5, tax_name = $6, threshold = $7, unit = $8, effect = $9, agreement = $10, refund = $11,
			active_from = case when $12::date is not null then coalesce(long_stay_tax_rule.active_from, $12::date) end`
		query := insert
		switch {
		case seedKey != nil:
			query = insert + ` on conflict (organization_id, seed_key) do update set` + set
		case id != "":
			query = `update long_stay_tax_rule set` + set + ` where id = $1 and organization_id = $2 and seed_key is not distinct from $3`
		}
		tag, err := tx.Exec(ctx, query, rowID, a.OrgID, seedKey, in.Country, in.Region, in.TaxName, in.Threshold, in.Unit, in.Effect, in.Agreement, in.Refund, from)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			place := in.Region
			if place == "" {
				place = in.Country
			}
			return refusal{http.StatusConflict, "already_on", place + " " + in.TaxName + " is already on."}
		}
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return refusal{http.StatusNotFound, "not_found", "There is no such tax rule."}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "long_stay_tax_rule.saved", TargetType: "property", TargetID: a.PropertyID,
			After: map[string]any{"rule": id, "country": in.Country, "region": in.Region, "tax": in.TaxName, "active": in.Active}})
	})
	switch {
	case err != nil:
		fail(w, err)
	case id == "":
		httpx.JSON(w, http.StatusCreated, map[string]string{"id": rowID.String()})
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
