// Package onboarding remembers where a new owner stopped in the first-run wizard, so the wizard can be left and resumed.
// A hotel with no row never used the wizard, so nothing sends its owner there.
package onboarding

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

var steps = []string{"basics", "rooms", "prices", "payments", "contact", "content", "preview", "golive"}

// Start opens the wizard for a property made by sign-up or by `server setup`. tx must be opened for the same organization.
func Start(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, now time.Time) error {
	_, err := tx.Exec(ctx, `insert into onboarding_progress (property_id, organization_id, updated_at) values ($1, $2, $3) on conflict do nothing`, property, org, now)
	return err
}

func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	guard := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(d, access.OwnersManage)(f))
	}
	mux.HandleFunc("/api/onboarding", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: guard(h.get), http.MethodPut: guard(h.put)}))
}

type handler struct{ httpx.Deps }

type state struct {
	Started bool     `json:"started"`
	Step    string   `json:"step"`
	Skipped []string `json:"skipped"`
	Done    bool     `json:"done"`
}

func load(ctx context.Context, tx pgx.Tx, property uuid.UUID) (state, error) {
	s := state{Step: steps[0], Skipped: []string{}}
	err := tx.QueryRow(ctx, `select step, skipped, done from onboarding_progress where property_id = $1`, property).Scan(&s.Step, &s.Skipped, &s.Done)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, nil
	}
	s.Started = err == nil
	return s, err
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var s state
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (err error) {
		s, err = load(r.Context(), tx, a.PropertyID)
		return
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	// A field that is left out keeps its saved value.
	var in struct {
		Step    *string
		Skipped *[]string
		Done    *bool
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	bad := in.Step != nil && !slices.Contains(steps, *in.Step)
	for _, s := range derefSkipped(in.Skipped) {
		bad = bad || !slices.Contains(steps, s)
	}
	if bad {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "That step is not in the wizard.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := Start(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock()); err != nil {
			return err
		}
		s, err := load(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		if in.Step != nil {
			s.Step = *in.Step
		}
		if in.Skipped != nil {
			s.Skipped = *in.Skipped
		}
		if in.Done != nil {
			s.Done = *in.Done
		}
		_, err = tx.Exec(r.Context(), `update onboarding_progress set step = $2, skipped = $3, done = $4, updated_at = $5 where property_id = $1`, a.PropertyID, s.Step, s.Skipped, s.Done, h.Clock())
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func derefSkipped(p *[]string) []string {
	if p == nil {
		return nil
	}
	return *p
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}
