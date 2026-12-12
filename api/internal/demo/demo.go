// Package demo runs the public demo hotel. Anyone may pick a role and look around, without a password, in an organization of its own.
// Nothing here is reachable unless DEMO_MODE=1.
package demo

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demoseed"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ratelimit"
	"hotelpms/api/internal/session"

	"github.com/google/uuid"
)

// Lifetime is how long a demo visit lasts, in the cookie and on the server.
const Lifetime = 4 * time.Hour

// Picking a role has no password to guess, so the cap only stops a flood.
const loginsPerHour = 300

type roleInfo struct {
	Role        string `json:"role"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

var roles = []roleInfo{
	{"owner", "Owner", "Sees everything: money, prices, team and settings."},
	{"manager", "Manager", "Runs the day: approvals, reports, schedule and team."},
	{"front_desk", "Front desk", "Arrivals, check-in, bookings, payments and guest messages."},
	{"revenue", "Revenue", "Prices, rate plans, channels and sales reports."},
	{"housekeeping", "Housekeeping", "Room status, cleaning tasks and maintenance."},
	{"kitchen", "Kitchen", "Meal packages, dishes, orders and diet notes."},
}

type handler struct{ httpx.Deps }

// Mount adds the demo routes when the demo is on. Without DEMO_MODE the roles and login addresses do not exist.
// The status address always answers, because the staff app asks on every page and a 404 is a console error.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	mux.HandleFunc("/api/demo/status", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.status}))
	if !d.Demo {
		return
	}
	mux.HandleFunc("/api/demo/roles", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.roles}))
	mux.HandleFunc("/api/demo/login", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.login}))
}

func (h *handler) roles(w http.ResponseWriter, _ *http.Request) { httpx.JSON(w, http.StatusOK, roles) }

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Role string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	var who *demoseed.Login
	for i, l := range demoseed.Logins {
		if l.Role == in.Role {
			who = &demoseed.Logins[i]
		}
	}
	if who == nil {
		httpx.Error(w, http.StatusBadRequest, "unknown_role", "Pick one of the demo roles.")
		return
	}
	ctx, now := r.Context(), h.Clock()
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !ratelimit.Allow(ctx, h.Pool, "demo-login:"+ip, now, loginsPerHour, time.Hour) {
		wait := ratelimit.RetryAfter(ctx, h.Pool, "demo-login:"+ip, now, time.Hour)
		w.Header().Set("Retry-After", strconv.Itoa(wait))
		httpx.Error(w, http.StatusTooManyRequests, "too_many_attempts", fmt.Sprintf("Too many demo sign-ins from this address. Try again in %d minutes.", (wait+59)/60))
		return
	}
	var org *uuid.UUID
	var u account.User
	err := db.WithoutOrg(ctx, h.Pool, func(tx pgx.Tx) (err error) {
		if err = tx.QueryRow(ctx, `select demo_org_id()`).Scan(&org); err == nil && org == nil {
			return errNoDemo
		}
		if err == nil {
			u, err = account.ByEmail(ctx, tx, who.Email())
		}
		return err
	})
	var id string
	if err == nil {
		err = db.WithOrg(ctx, h.Pool, *org, func(tx pgx.Tx) error {
			var ok bool
			if err := tx.QueryRow(ctx, `select exists (select 1 from membership where user_id = $1 and organization_id = $2 and role = $3)`, u.ID, *org, who.Role).Scan(&ok); err != nil || !ok {
				return errNoDemo
			}
			s, err := session.Create(ctx, tx, u.ID, session.StageFull, "demo", now)
			if err != nil {
				return err
			}
			id = s.ID
			if err := account.TouchSignIn(ctx, tx, u.ID, now); err != nil {
				return err
			}
			return session.SetOrganization(ctx, tx, s.ID, *org)
		})
	}
	if err != nil {
		log.Printf("demo login: %v", err)
		httpx.Error(w, http.StatusServiceUnavailable, "demo_unavailable", "The demo hotel is being set up. Try again in a minute.")
		return
	}
	session.SetCookieFor(w, id, h.CookieSecure, Lifetime)
	httpx.JSON(w, http.StatusOK, map[string]string{"next": "app", "role": who.Role})
}

// status tells the app whether the visitor is in the demo hotel, so it can show the banner.
func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]bool{"demo": inDemo(r.Context(), h.Pool, r)})
}
