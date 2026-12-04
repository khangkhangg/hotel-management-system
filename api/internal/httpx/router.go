// Package httpx holds the HTTP plumbing shared by every route: the router, JSON errors, CSRF and sessions.
package httpx

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/password"
)

// Deps is everything routes need. It grows as tasks add routes.
type Deps struct {
	Pool             *pgxpool.Pool
	Mail             mail.Sender
	Now              func() time.Time // injected so tests control time
	CookieSecure     bool
	BaseURL          string                          // the address people use, for links in emails
	Passwords        password.BreachChecker          // checks new passwords against breach lists; nil skips the check
	Demo             bool                            // the public demo hotel is open (DEMO_MODE=1)
	Guard            func(http.Handler) http.Handler // wraps every route; the demo uses it to block what could harm others
	SuperAdminEmails []string                        // people allowed into /api/admin (SUPERADMIN_EMAILS); empty means nobody
	TrustedProxies   []netip.Prefix                  // peers whose X-Forwarded-For is believed; none by default
	Background       func(func())                    // runs work after the response is decided; nil starts a goroutine, tests run it at once
}

// Clock returns the current time from Now, or the real time when Now is not set.
func (d Deps) Clock() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// Spawn runs f in the background, so a response does not wait for it (and so cannot reveal how long it took).
func (d Deps) Spawn(f func()) {
	if d.Background != nil {
		d.Background(f)
		return
	}
	go f()
}

// Mount registers a package's routes. Packages that import httpx provide one, so httpx never imports them.
type Mount func(mux *http.ServeMux, d Deps)

func NewRouter(d Deps, mounts ...Mount) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", Methods(map[string]http.HandlerFunc{
		http.MethodGet: func(w http.ResponseWriter, r *http.Request) {
			JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		},
	}))
	mux.HandleFunc("/api/csrf", Methods(map[string]http.HandlerFunc{http.MethodGet: d.issueCSRF}))
	for _, mount := range mounts {
		mount(mux, d)
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	})
	var h http.Handler = mux
	if d.Guard != nil {
		h = d.Guard(h)
	}
	return RealIP(d.TrustedProxies)(Trace(LogFailures(noNUL(d.csrf(h)))))
}

// noNUL answers 400 to a NUL in the address or in a JSON body. PostgreSQL text cannot hold one, so it would end as a 500.
// Only a body that opens with { or [ is read, so a photo goes through untouched and keeps its own size limit.
func noNUL(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bad := strings.Contains(r.URL.Path, "\x00") || strings.Contains(r.URL.RawQuery, "%00")
		if !bad && r.Body != nil && r.Body != http.NoBody {
			br := bufio.NewReader(r.Body)
			head, _ := br.Peek(16)
			r.Body = struct {
				io.Reader
				io.Closer
			}{br, r.Body}
			if first := bytes.TrimLeft(head, " \t\r\n"); len(first) > 0 && (first[0] == '{' || first[0] == '[') {
				b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // the first megabyte is read, the rest goes on to the handler's own size limit
				bad = bytes.IndexByte(b, 0) >= 0 || bytes.Contains(bytes.ToLower(b), []byte(`\u0000`))
				r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(b), r.Body))
			}
		}
		if bad {
			Error(w, http.StatusBadRequest, "bad_request", "The request could not be read.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// Error writes {"error":{"code":"...","message":"..."}}, the shape every route uses.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

// Decode reads a small JSON body into dst. It answers 400 itself and returns false when the body is bad.
func Decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		Error(w, http.StatusBadRequest, "bad_request", "The request could not be read.")
		return false
	}
	return true
}

// Methods dispatches by HTTP method and answers any other method with 405 and an Allow header.
// A route registered for all methods plus this helper keeps wrong-method calls from falling into the 404 handler.
func Methods(handlers map[string]http.HandlerFunc) http.HandlerFunc {
	allow := ""
	for m := range handlers {
		if allow != "" {
			allow += ", "
		}
		allow += m
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if h, ok := handlers[r.Method]; ok {
			h(w, r)
			return
		}
		w.Header().Set("Allow", allow)
		Error(w, http.StatusMethodNotAllowed, "method_not_allowed", "This address does not accept "+r.Method+" requests.")
	}
}

// Conflict answers 409 with the usual error shape plus extra fields, such as who changed the row first.
func Conflict(w http.ResponseWriter, code, message string, more map[string]any) {
	e := map[string]any{"code": code, "message": message}
	for k, v := range more {
		e[k] = v
	}
	JSON(w, http.StatusConflict, map[string]any{"error": e})
}
