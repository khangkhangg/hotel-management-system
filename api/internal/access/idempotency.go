package access

import (
	"bytes"
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// once makes a change sent with an Idempotency-Key apply one time. A phone that
// reconnects sends its queued taps again, and the repeat gets the first answer.
func once(d httpx.Deps, a Actor, next http.Handler, w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" || r.Method == http.MethodGet || r.Method == http.MethodHead || len(key) > 100 {
		next.ServeHTTP(w, r)
		return
	}
	var mine bool
	var status int
	var ctype string
	var body []byte
	err := db.WithOrg(r.Context(), d.Pool, a.OrgID, func(tx pgx.Tx) error {
		var n int64
		if err := tx.QueryRow(r.Context(), `insert into idempotency_key (organization_id, user_id, key, method, path)
			values ($1, $2, $3, $4, $5) on conflict do nothing returning 1`, a.OrgID, a.UserID, key, r.Method, r.URL.Path).Scan(&n); err == nil {
			mine = true
			return nil
		} else if err != pgx.ErrNoRows {
			return err
		}
		return tx.QueryRow(r.Context(), `select status, content_type, body from idempotency_key
			where organization_id = $1 and user_id = $2 and key = $3`, a.OrgID, a.UserID, key).Scan(&status, &ctype, &body)
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	if !mine {
		if status == 0 {
			httpx.Error(w, http.StatusConflict, "in_progress", "This change is still being saved. Try again in a moment.")
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Idempotent-Replay", "true")
		w.WriteHeader(status)
		w.Write(body)
		return
	}
	rec := &recorder{ResponseWriter: w, status: http.StatusOK}
	next.ServeHTTP(rec, r)
	// shortcut: a server error frees the key so the retry runs again, a refusal (4xx) is kept as the answer.
	ctx := context.WithoutCancel(r.Context())
	_ = db.WithOrg(ctx, d.Pool, a.OrgID, func(tx pgx.Tx) error {
		if rec.status >= 500 {
			_, err := tx.Exec(ctx, `delete from idempotency_key where organization_id = $1 and user_id = $2 and key = $3`, a.OrgID, a.UserID, key)
			return err
		}
		_, err := tx.Exec(ctx, `update idempotency_key set status = $4, content_type = $5, body = $6
			where organization_id = $1 and user_id = $2 and key = $3`, a.OrgID, a.UserID, key, rec.status, w.Header().Get("Content-Type"), rec.body.Bytes())
		return err
	})
}

// recorder passes the answer on and keeps a copy of it.
type recorder struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (r *recorder) WriteHeader(s int) { r.status = s; r.ResponseWriter.WriteHeader(s) }
func (r *recorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}
func (r *recorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
