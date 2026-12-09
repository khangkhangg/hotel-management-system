package demo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/session"
)

var errNoDemo = errors.New("demo: the demo hotel is not set up")

// inDemo says whether the request's session belongs to a person working in the demo organization.
func inDemo(ctx context.Context, pool *pgxpool.Pool, r *http.Request) bool {
	id := session.ReadCookie(r)
	if id == "" {
		return false
	}
	var is bool
	err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		org, ok := session.OrgOf(ctx, tx, id)
		if !ok {
			return nil
		}
		return tx.QueryRow(ctx, `select demo_org_id() = $1`, org).Scan(&is)
	})
	return err == nil && is
}

// maxJSON leaves room for a 2 MB photo sent as base64 text; maxFile is the most a raw upload may be.
const (
	maxJSON = 3 << 20
	maxFile = 2 << 20
)

// WritesPerHour is how many changes one demo session may make in an hour.
var WritesPerHour = 60

// shortcut: fixed one-hour window kept in memory, so a restart clears it; fine for a nightly-reset demo.
var writes = &writeCount{start: map[string]time.Time{}, n: map[string]int{}}

type writeCount struct {
	mu    sync.Mutex
	start map[string]time.Time
	n     map[string]int
}

// take counts one write for the session and returns how long to wait when it is over the limit.
func (c *writeCount) take(id string) time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if len(c.start) > 5000 {
		for k, s := range c.start {
			if now.Sub(s) >= time.Hour {
				delete(c.start, k)
				delete(c.n, k)
			}
		}
	}
	if s, ok := c.start[id]; !ok || now.Sub(s) >= time.Hour {
		c.start[id], c.n[id] = now, 0
	}
	if c.n[id] >= WritesPerHour {
		return time.Hour - now.Sub(c.start[id])
	}
	c.n[id]++
	return 0
}

// Guard blocks what could harm other people when the request comes from a demo session: mail to strangers, real channel and
// invoice calls, new accounts, the super admin area, and uploads that are large or not pictures. Everyone else passes untouched.
func Guard(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/api/") || !inDemo(r.Context(), pool, r) {
				next.ServeHTTP(w, r)
				return
			}
			if why := blocked(r); why != "" {
				httpx.Error(w, http.StatusForbidden, "demo_blocked", why+" This is a demo hotel.")
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && !uncounted(r.URL.Path) {
				if wait := writes.take(session.ReadCookie(r)); wait > 0 {
					w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
					httpx.Error(w, http.StatusTooManyRequests, "demo_limit", "This demo session has made a lot of changes this hour. Please wait a little, or come back later. The demo hotel resets every night.")
					return
				}
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Body != nil {
				limit := int64(maxFile)
				kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
				switch {
				case r.ContentLength == 0 && kind == "":
				case kind == "application/json":
					limit = maxJSON
				case strings.HasPrefix(kind, "image/"):
				default:
					httpx.Error(w, http.StatusUnsupportedMediaType, "demo_blocked", "Only pictures can be uploaded in the demo hotel.")
					return
				}
				if r.ContentLength > limit {
					httpx.Error(w, http.StatusRequestEntityTooLarge, "demo_blocked", "Files in the demo hotel can be up to 2 MB.")
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, limit)
				if kind == "application/json" && changesEmail(r) {
					if raw, err := io.ReadAll(r.Body); err != nil {
						httpx.Error(w, http.StatusRequestEntityTooLarge, "demo_blocked", "Files in the demo hotel can be up to 2 MB.")
						return
					} else if hasEmail(raw) {
						httpx.Error(w, http.StatusForbidden, "demo_blocked", "The sign-in email of the demo team cannot be changed. This is a demo hotel.")
						return
					} else {
						r.Body = io.NopCloser(bytes.NewReader(raw))
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// uncounted: guests searching and booking, signing out and demo login must work even over the limit.
func uncounted(p string) bool {
	return strings.HasPrefix(p, "/api/public/") || strings.HasPrefix(p, "/api/sign-out") || strings.HasPrefix(p, "/api/demo/")
}

// blocked names what is switched off for a demo session at this address, or says nothing for an address that is fine.
func blocked(r *http.Request) string {
	p, change := r.URL.Path, r.Method != http.MethodGet && r.Method != http.MethodHead
	switch {
	case strings.HasPrefix(p, "/api/admin"), strings.HasPrefix(p, "/api/super"):
		return "The super admin area is closed."
	case strings.HasPrefix(p, "/api/organization") && change:
		return "The organization cannot be changed or deleted."
	case p == "/api/staff/invites" || strings.HasPrefix(p, "/api/password-reset") || strings.HasSuffix(p, "/reset-sign-in"):
		return "Invitations and resets send real email, so they are off."
	case p == "/api/channel" && change, strings.HasPrefix(p, "/api/invoice-provider") && change:
		return "Connections to outside services cannot be changed."
	}
	return ""
}

func changesEmail(r *http.Request) bool {
	return r.URL.Path == "/api/me" || strings.HasPrefix(r.URL.Path, "/api/staff/") || strings.HasPrefix(r.URL.Path, "/api/account")
}

func hasEmail(raw []byte) bool {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return false
	}
	for k := range m {
		if strings.EqualFold(k, "email") {
			return true
		}
	}
	return false
}
