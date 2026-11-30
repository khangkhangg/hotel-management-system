package invoices

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

var errNoKey = errors.New("invoices: no secrets key")

// Mount adds the invoice routes. Each property uses the provider its admin chose; SECRETS_KEY seals the provider secrets.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	var key []byte
	if v := os.Getenv("SECRETS_KEY"); v != "" {
		sum := sha256.Sum256([]byte(v))
		key = sum[:]
	}
	if os.Getenv("INVOICE_ALLOW_PRIVATE") != "1" { // set only where the hotel's endpoint is on its own network
		httpClient = publicClient()
	}
	MountConfigured(key)(mux, d)
}

// MountConfigured adds the routes with the provider each property chose.
func MountConfigured(key []byte) httpx.Mount { return mount(nil, key) }

func (h *handler) resolve(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID) (Provider, error) {
	if h.provider != nil {
		return h.provider, nil
	}
	s, err := load(ctx, tx, h.key, propertyID)
	if err != nil {
		return nil, err
	}
	return build(s, httpClient)
}

type choice struct {
	Provider string            `json:"provider"`
	Values   map[string]string `json:"values"`
}

func (h *handler) getProvider(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var s stored
	if fail(w, db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) { s, e = load(r.Context(), tx, h.key, a.PropertyID); return })) {
		return
	}
	values := map[string]string{}
	if k, ok := kindOf(s.Provider); ok {
		for _, f := range k.Fields {
			if !f.Secret {
				values[f.Key] = s.Values[f.Key]
			}
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"provider": s.Provider, "values": values, "set": s.Secrets, "providers": descriptors(), "secretsKey": len(h.key) > 0,
		"tested": map[string]any{"ok": s.TestedOK, "at": s.TestedAt, "message": s.Message}})
}

func (h *handler) putProvider(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in choice
	if !httpx.Decode(w, r, &in) {
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		old, e := load(r.Context(), tx, h.key, a.PropertyID)
		if e != nil {
			return e
		}
		plain, secret, e := validate(in.Provider, in.Values, old)
		if e != nil {
			return e
		}
		sealed := []byte{} // never nil: the column is not null
		for _, v := range secret {
			if v == "" {
				continue
			}
			if len(h.key) == 0 {
				return errNoKey
			}
			b, _ := json.Marshal(secret)
			if sealed, e = Seal(h.key, b); e != nil {
				return e
			}
			break
		}
		p, _ := json.Marshal(plain)
		if _, e := tx.Exec(r.Context(), `insert into invoice_provider (property_id, organization_id, provider, settings, secrets, updated_by, updated_at)
			values ($1, $2, $3, $4, $5, $6, $7)
			on conflict (property_id) do update set provider = $3, settings = $4, secrets = $5, updated_by = $6, updated_at = $7,
				tested_at = null, tested_ok = false, tested_message = ''`,
			a.PropertyID, a.OrgID, in.Provider, p, sealed, a.UserID, h.Clock()); e != nil {
			return e
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "invoice_provider.changed", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"provider": in.Provider}})
	})
	switch {
	case errors.Is(err, errBadChoice):
		bad(w, strings.TrimPrefix(err.Error(), errBadChoice.Error()+": "))
	case errors.Is(err, errNoKey):
		httpx.Error(w, http.StatusServiceUnavailable, "secrets_key_missing", "Secrets cannot be saved yet: the server has no SECRETS_KEY. Ask whoever runs the server to set it.")
	case fail(w, err):
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) testProvider(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var p Provider
	if fail(w, db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) { p, e = h.resolve(r.Context(), tx, a.PropertyID); return })) {
		return
	}
	var checkErr error
	if c, ok := p.(Checker); ok {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		checkErr = c.Check(ctx)
	}
	msg := ""
	if checkErr != nil {
		msg = strings.TrimPrefix(checkErr.Error(), ErrProvider.Error()+"\n") // the reason, without the internal prefix
	}
	ok = checkErr == nil
	if fail(w, db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		_, e := tx.Exec(r.Context(), `update invoice_provider set tested_at = $2, tested_ok = $3, tested_message = $4 where property_id = $1`, a.PropertyID, h.Clock(), ok, msg)
		return e
	})) {
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": ok, "message": msg})
}
