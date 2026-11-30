// Package rules holds the hotel rules that depend on the country: which country pack the hotel follows and its VAT.
// Cutoff and late fee stay in the folio package's check-out rules.
package rules

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type pack struct {
	Country  string `json:"country"`
	Verified bool   `json:"verified"`
}

// packs lists the countries a hotel can ask for. Only a verified pack can be chosen, so rules are never guessed.
// shortcut: Vietnam is the only verified pack, add a country here when its rules are checked.
var packs = []pack{{"VN", true}, {"IN", false}, {"BR", false}, {"MX", false}, {"SA", false}}

type out struct {
	Country    string `json:"country"`
	VATPercent int    `json:"vatPercent"`
	Region     string `json:"region"`
	Packs      []pack `json:"packs"`
}

type handler struct{ httpx.Deps }

func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	mux.HandleFunc("/api/rules", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: httpx.Wrap(access.Require(d, access.UsersManage)(http.HandlerFunc(h.get))), // a manager reads the rules and asks the owner
		http.MethodPut: httpx.Wrap(access.Require(d, access.PaymentsConfigure)(http.HandlerFunc(h.put))),
	}))
	mux.HandleFunc("/api/rules/requests", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  httpx.Wrap(access.Require(d, access.UsersManage)(http.HandlerFunc(h.listRequests))),
		http.MethodPost: httpx.Wrap(access.Require(d, access.UsersManage)(http.HandlerFunc(h.ask))),
	}))
	mux.HandleFunc("/api/rules/requests/{id}", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPut: httpx.Wrap(access.Require(d, access.PaymentsConfigure)(http.HandlerFunc(h.answer))),
	}))
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	res := out{Packs: packs}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select coalesce(h.country, ''), coalesce(h.vat_percent, 0), p.region from property p
			left join hotel_rules h on h.property_id = p.id where p.id = $1`, a.PropertyID).Scan(&res.Country, &res.VATPercent, &res.Region)
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in struct {
		Country    string  `json:"country"`
		VATPercent int     `json:"vatPercent"`
		Region     *string `json:"region"` // left out keeps the region
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var known, verified bool
	for _, p := range packs {
		if p.Country == in.Country {
			known, verified = true, p.Verified
		}
	}
	switch {
	case in.Region != nil && len(strings.TrimSpace(*in.Region)) > 80:
		httpx.Error(w, http.StatusBadRequest, "bad_request", "A region is 80 characters or fewer.")
		return
	case !known || in.VATPercent < 0 || in.VATPercent > 100:
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a country from the list and a VAT between 0 and 100.")
		return
	case !verified:
		httpx.Error(w, http.StatusUnprocessableEntity, "pack_unverified", "The rules for this country have not been checked yet, so it cannot be chosen.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into hotel_rules (property_id, organization_id, country, vat_percent) values ($1, $2, $3, $4)
			on conflict (property_id) do update set country = excluded.country, vat_percent = excluded.vat_percent`, a.PropertyID, a.OrgID, in.Country, in.VATPercent); err != nil {
			return err
		}
		if in.Region != nil {
			if _, err := tx.Exec(r.Context(), `update property set region = $2 where id = $1`, a.PropertyID, strings.TrimSpace(*in.Region)); err != nil {
				return err
			}
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "rules.changed", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"country": in.Country, "vatPercent": in.VATPercent}})
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
