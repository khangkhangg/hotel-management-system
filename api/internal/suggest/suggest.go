// Package suggest is the one place every engine's suggestions are kept. A person approves,
// rejects or undoes them here; the engine that made one applies the change through a Handler.
package suggest

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// Reason is one line of "why": what was looked at, its value, and a note.
type Reason struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note"`
}

// Suggestion is one proposal. ExpectedEffect is in minor units of the property's currency.
type Suggestion struct {
	ID             uuid.UUID  `json:"id"`
	PropertyID     uuid.UUID  `json:"propertyId"`
	Kind           string     `json:"kind"`
	Target         string     `json:"target"`
	Title          string     `json:"title"`
	Change         any        `json:"change"`
	Reason         []Reason   `json:"reason"`
	ExpectedEffect int64      `json:"expectedEffect"`
	Risk           string     `json:"risk"`
	Confidence     string     `json:"confidence"`
	State          string     `json:"state"`
	ExpiresAt      time.Time  `json:"expiresAt"`
	DecidedBy      *uuid.UUID `json:"decidedBy"`
	DecidedAt      *time.Time `json:"decidedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
}

// Input is what an engine hands to Add.
type Input struct {
	PropertyID          uuid.UUID
	Kind, Target, Title string
	Change              any
	Reason              []Reason
	ExpectedEffect      int64
	Risk, Confidence    string
	ExpiresAt           time.Time
}

// Handler is how an engine plugs in. Both calls run in the decision's transaction, so a
// failure leaves the suggestion as it was.
type Handler interface {
	Approved(ctx context.Context, tx pgx.Tx, s Suggestion) error
	Undone(ctx context.Context, tx pgx.Tx, s Suggestion) error
}

var (
	mu       sync.RWMutex
	handlers = map[string]Handler{}
)

// Register sets the handler for one kind. A kind with none is only recorded.
func Register(kind string, h Handler) {
	mu.Lock()
	defer mu.Unlock()
	handlers[kind] = h
}

// Add stores a new open suggestion. Engines call it inside the organization's transaction.
func Add(ctx context.Context, tx pgx.Tx, org uuid.UUID, in Input) (uuid.UUID, error) {
	if in.Reason == nil {
		in.Reason = []Reason{}
	}
	if in.Change == nil {
		in.Change = map[string]any{}
	}
	id := ids.New()
	_, err := tx.Exec(ctx, `insert into suggestion (id, organization_id, property_id, kind, target, title, change, reason,
		expected_effect, risk, confidence, expires_at) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		id, org, in.PropertyID, in.Kind, in.Target, in.Title, in.Change, in.Reason, in.ExpectedEffect, in.Risk, in.Confidence, in.ExpiresAt)
	return id, err
}

const cols = `id, property_id, kind, target, title, change, reason, expected_effect, risk, confidence, state,
	expires_at, decided_by, decided_at, created_at`

func scan(row pgx.Row) (s Suggestion, err error) {
	err = row.Scan(&s.ID, &s.PropertyID, &s.Kind, &s.Target, &s.Title, &s.Change, &s.Reason, &s.ExpectedEffect, &s.Risk,
		&s.Confidence, &s.State, &s.ExpiresAt, &s.DecidedBy, &s.DecidedAt, &s.CreatedAt)
	return
}

var (
	errExpired     = errors.New("suggest: expired")
	errDecided     = errors.New("suggest: already decided")
	errNeedsPerson = errors.New("suggest: needs a person")
	// ErrStale is what an engine returns when the world moved since it wrote the suggestion.
	ErrStale = errors.New("suggest: stale")
	// ErrPast is what an engine returns when the night has already passed in the hotel's time zone.
	ErrPast = errors.New("suggest: past night")
)

// move changes a suggestion from one state to another and asks its handler (if any) to follow.
// The update only matches while the row is still in the from state, so two people deciding at
// once cannot both win: the second finds nothing to change. Only open suggestions that have not
// expired can be decided, and onlySafe skips risky ones.
func move(ctx context.Context, tx pgx.Tx, a access.Actor, now time.Time, id uuid.UUID, from, to string, onlySafe bool,
	call func(Handler, context.Context, pgx.Tx, Suggestion) error) (Suggestion, error) {
	s, err := scan(tx.QueryRow(ctx, `update suggestion set state = $3, decided_by = $4, decided_at = $5
		where id = $1 and property_id = $2 and state = $6 and (expires_at > $5 or $6 <> 'open') and (risk = 'safe' or not $7)
		returning `+cols, id, a.PropertyID, to, a.UserID, now, from, onlySafe))
	if errors.Is(err, pgx.ErrNoRows) {
		var state, risk string
		var expires time.Time
		err = tx.QueryRow(ctx, `select state, risk, expires_at from suggestion where id = $1 and property_id = $2`, id, a.PropertyID).
			Scan(&state, &risk, &expires)
		switch {
		case err != nil:
		case state == from && from == "open" && !expires.After(now):
			err = errExpired
		case state == from && risk != "safe" && onlySafe:
			err = errNeedsPerson
		default:
			err = errDecided
		}
	}
	if err != nil {
		return s, err
	}
	verb := to
	if from == "approved" && to == "open" {
		verb = "undone" // undo puts the suggestion back on the list
	}
	mu.RLock()
	h := handlers[s.Kind]
	mu.RUnlock()
	if h != nil && call != nil {
		if err := call(h, ctx, tx, s); err != nil {
			return s, err
		}
	}
	return s, audit.Record(ctx, tx, audit.Entry{Action: "suggestion." + verb, TargetType: "suggestion", TargetID: id, TargetLabel: s.Title,
		Before: map[string]string{"state": from}, After: map[string]string{"state": to}})
}

type handler struct{ httpx.Deps }

// Mount adds the routes. People who set rates decide on suggestions.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	route := func(method, path string, f http.HandlerFunc) {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{method: httpx.Wrap(access.Require(d, access.RatesEdit)(f))}))
	}
	route(http.MethodGet, "/api/suggestions", h.list)
	route(http.MethodPost, "/api/suggestions/approve-safe", h.approveSafe)
	route(http.MethodPost, "/api/suggestions/{id}/approve", h.act("open", "approved", Handler.Approved))
	route(http.MethodPost, "/api/suggestions/{id}/reject", h.act("open", "rejected", nil))
	route(http.MethodPost, "/api/suggestions/{id}/undo", h.act("approved", "open", Handler.Undone))
}

func (h *handler) scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

func fail(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.Is(err, errExpired):
		httpx.Error(w, http.StatusConflict, "expired", "This suggestion has expired.")
	case errors.Is(err, errNeedsPerson):
		httpx.Error(w, http.StatusForbidden, "needs_person", "Only an owner or manager can approve a change outside your limits.")
	case errors.Is(err, ErrPast):
		httpx.Error(w, http.StatusConflict, "past_night", "That night has already passed, so its price cannot change.")
	case errors.Is(err, ErrStale):
		httpx.Error(w, http.StatusConflict, "stale", "The price or the limits changed since this was suggested. Refresh the list.")
	case errors.Is(err, errDecided):
		httpx.Error(w, http.StatusConflict, "decided", "Someone already decided this, or it cannot be changed now.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
	return true
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	a, ok := h.scope(w, r)
	if !ok {
		return
	}
	out := []Suggestion{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		now := h.Clock()
		if _, err := tx.Exec(r.Context(), `update suggestion set state = 'expired' where property_id = $1 and state = 'open' and expires_at <= $2`, a.PropertyID, now); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select `+cols+` from suggestion where property_id = $1 and state = 'open' order by expected_effect desc, created_at`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			s, err := scan(rows)
			if err != nil {
				return err
			}
			out = append(out, s)
		}
		return rows.Err()
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) act(from, to string, call func(Handler, context.Context, pgx.Tx, Suggestion) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, ok := h.scope(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
			return
		}
		var s Suggestion
		err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
			s, e = move(r.Context(), tx, a, h.Clock(), id, from, to, to == "approved" && !access.Can(a.Role, access.RatesApprove), call)
			return
		})
		if !fail(w, err) {
			httpx.JSON(w, http.StatusOK, s)
		}
	}
}

// approveSafe approves the listed suggestions that are safe, each in its own transaction, and
// reports the ones it left: risky, expired, already decided or refused by their engine.
func (h *handler) approveSafe(w http.ResponseWriter, r *http.Request) {
	a, ok := h.scope(w, r)
	if !ok {
		return
	}
	var in struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	out := struct {
		Approved []uuid.UUID `json:"approved"`
		Left     []uuid.UUID `json:"left"`
	}{[]uuid.UUID{}, []uuid.UUID{}}
	for _, id := range in.IDs {
		err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			_, e := move(r.Context(), tx, a, h.Clock(), id, "open", "approved", true, Handler.Approved)
			return e
		})
		if err == nil {
			out.Approved = append(out.Approved, id)
		} else {
			out.Left = append(out.Left, id)
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}
