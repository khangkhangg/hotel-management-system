package automation

import (
	"net/http"
	"regexp"
	"slices"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"

	"github.com/jackc/pgx/v5"
)

var clock = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// Mount adds the settings routes. Managers and owners (the people who manage users) change them.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	manage := func(f http.HandlerFunc) http.HandlerFunc { return httpx.Wrap(access.Require(d, access.UsersManage)(f)) }
	mux.HandleFunc("/api/automations", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: manage(func(w http.ResponseWriter, r *http.Request) {
		a := access.ActorFrom(r.Context())
		var out []Setting
		err := db.WithOrg(r.Context(), d.Pool, a.OrgID, func(tx pgx.Tx) (err error) { out, err = load(r.Context(), tx, a.PropertyID); return })
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		httpx.JSON(w, http.StatusOK, out)
	})}))
	mux.HandleFunc("/api/automations/{kind}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: manage(func(w http.ResponseWriter, r *http.Request) {
		a := access.ActorFrom(r.Context())
		kind := r.PathValue("kind")
		if !slices.Contains(Kinds, kind) {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
			return
		}
		var in struct {
			Enabled bool   `json:"enabled"`
			Cutoff  string `json:"cutoff"`
		}
		if !httpx.Decode(w, r, &in) {
			return
		}
		if in.Cutoff != "" && !clock.MatchString(in.Cutoff) {
			httpx.Error(w, http.StatusBadRequest, "bad_request", "Give the time like 18:00.")
			return
		}
		err := db.WithOrg(r.Context(), d.Pool, a.OrgID, func(tx pgx.Tx) error {
			before, err := load(r.Context(), tx, a.PropertyID)
			if err != nil {
				return err
			}
			cur := before[slices.Index(Kinds, kind)]
			if in.Cutoff == "" {
				in.Cutoff = cur.Cutoff
			}
			if _, err := tx.Exec(r.Context(), `insert into automation_setting (organization_id, property_id, kind, enabled, cutoff, updated_at) values ($1, $2, $3, $4, $5, $6)
				on conflict (property_id, kind) do update set enabled = excluded.enabled, cutoff = excluded.cutoff, updated_at = excluded.updated_at`,
				a.OrgID, a.PropertyID, kind, in.Enabled, in.Cutoff, d.Clock()); err != nil {
				return err
			}
			return audit.Record(r.Context(), tx, audit.Entry{Action: "automation.changed", TargetType: "automation", TargetID: a.PropertyID, TargetLabel: kind,
				Before: map[string]any{"enabled": cur.Enabled, "cutoff": cur.Cutoff}, After: map[string]any{"enabled": in.Enabled, "cutoff": in.Cutoff}})
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})}))
}
