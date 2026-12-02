// Package platform is the area for the people who run the service itself. They are named in
// the server's settings (SUPERADMIN_EMAILS), sign in the normal way, and get a few routes
// under /api/admin. Everything they do goes to the activity trail of the organization it
// touches, with "platform admin" as the role. Their reach into other organizations is the
// platform row-level policies and nothing else.
package platform

import (
	"context"
	"errors"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demo"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

const role = "platform admin"

type Sweeper struct {
	Name    string     `json:"name"`
	Every   string     `json:"every"`
	Since   time.Time  `json:"since"`
	LastRun *time.Time `json:"lastRun"` // nil until the job has run since the server started
}

var sweepers []Sweeper

// SetSweepers records the background jobs the server started and how often each runs.
// Each job calls heartbeat.Beat with its name, and health shows that as its last run.
func SetSweepers(every map[string]time.Duration, now time.Time) {
	sweepers = nil
	for name, d := range every {
		sweepers = append(sweepers, Sweeper{Name: name, Every: d.String(), Since: now.UTC()})
	}
	slices.SortFunc(sweepers, func(a, b Sweeper) int { return strings.Compare(a.Name, b.Name) })
}

type handler struct{ d httpx.Deps }

// Mount registers the platform routes.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	route := func(path string, f map[string]func(http.ResponseWriter, *http.Request, uuid.UUID)) {
		m := map[string]http.HandlerFunc{}
		for method, fn := range f {
			m[method] = h.admin(fn)
		}
		mux.HandleFunc(path, httpx.Methods(m))
	}
	type fns = map[string]func(http.ResponseWriter, *http.Request, uuid.UUID)
	route("/api/admin/me", fns{http.MethodGet: h.me})
	route("/api/admin/organizations", fns{http.MethodGet: h.listOrganizations})
	route("/api/admin/organizations/{id}", fns{http.MethodGet: h.view, http.MethodPatch: h.patch})
	route("/api/admin/organizations/{id}/owners", fns{http.MethodPost: h.addOwner})
	route("/api/admin/organizations/{id}/owners/{userId}", fns{http.MethodDelete: h.removeOwner})
	route("/api/admin/users", fns{http.MethodGet: h.users})
	route("/api/admin/health", fns{http.MethodGet: h.health})
	route("/api/admin/demo/reseed", fns{http.MethodPost: h.reseed})
}

// admin lets f run only for a signed-in person whose email is in SUPERADMIN_EMAILS.
// The check is here, on the server, for every request; the web app only hides links.
func (h *handler) admin(f func(http.ResponseWriter, *http.Request, uuid.UUID)) http.HandlerFunc {
	return h.d.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid := httpx.SessionFrom(r.Context()).UserID
		var email string
		err := db.WithUser(r.Context(), h.d.Pool, uid, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `select email from app_user where id = $1`, uid).Scan(&email)
		})
		if err != nil {
			httpx.InternalError(w, err)
			return
		}
		if !slices.ContainsFunc(h.d.SuperAdminEmails, func(e string) bool { return strings.EqualFold(strings.TrimSpace(e), email) }) {
			httpx.Error(w, http.StatusForbidden, "forbidden", "This area is for the people who run the service.")
			return
		}
		f(w, r, uid)
	})).ServeHTTP
}

func (h *handler) me(w http.ResponseWriter, _ *http.Request, _ uuid.UUID) {
	httpx.JSON(w, http.StatusOK, map[string]bool{"admin": true})
}

type property struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug"`
	TimeZone string    `json:"timeZone"`
	Currency string    `json:"currency"`
}

type member struct {
	UserID     uuid.UUID  `json:"userId"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Role       string     `json:"role"`
	Status     string     `json:"status"`
	PropertyID *uuid.UUID `json:"propertyId"`
}

type organization struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Plan       string     `json:"plan"`
	Active     bool       `json:"active"`
	CreatedAt  time.Time  `json:"createdAt"`
	Properties []property `json:"properties"`
	Members    []member   `json:"members,omitempty"`
}

func loadOrganizations(ctx context.Context, tx pgx.Tx, only uuid.UUID, withMembers bool) ([]organization, error) {
	rows, err := tx.Query(ctx, `select id, name, plan, active, created_at from organization where $1 = '00000000-0000-0000-0000-000000000000'::uuid or id = $1 order by name, id`, only)
	if err != nil {
		return nil, err
	}
	orgs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (o organization, err error) {
		o.Properties = []property{}
		err = r.Scan(&o.ID, &o.Name, &o.Plan, &o.Active, &o.CreatedAt)
		return
	})
	if err != nil {
		return nil, err
	}
	at := map[uuid.UUID]*organization{}
	for i := range orgs {
		at[orgs[i].ID] = &orgs[i]
	}
	rows, err = tx.Query(ctx, `select organization_id, id, name, slug, time_zone, currency from property order by name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var org uuid.UUID
		var p property
		if err := rows.Scan(&org, &p.ID, &p.Name, &p.Slug, &p.TimeZone, &p.Currency); err != nil {
			return nil, err
		}
		if o := at[org]; o != nil {
			o.Properties = append(o.Properties, p)
		}
	}
	rows.Close()
	if !withMembers {
		return orgs, rows.Err()
	}
	rows, err = tx.Query(ctx, `select m.organization_id, u.id, u.email, u.name, m.role, m.status, m.property_id
		from membership m join app_user u on u.id = m.user_id order by u.email, m.created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var org uuid.UUID
		var m member
		if err := rows.Scan(&org, &m.UserID, &m.Email, &m.Name, &m.Role, &m.Status, &m.PropertyID); err != nil {
			return nil, err
		}
		if o := at[org]; o != nil {
			o.Members = append(o.Members, m)
		}
	}
	return orgs, rows.Err()
}

var errNoOrganization = errors.New("platform: no such organization")

func loadOne(ctx context.Context, tx pgx.Tx, id uuid.UUID) (organization, error) {
	orgs, err := loadOrganizations(ctx, tx, id, true)
	if err != nil {
		return organization{}, err
	}
	if len(orgs) == 0 {
		return organization{}, errNoOrganization
	}
	return orgs[0], nil
}

// note writes one entry to the trail of the organization the work was about.
func note(ctx context.Context, tx pgx.Tx, uid uuid.UUID, org organization, action string, before, after any) error {
	ctx = audit.WithWho(ctx, audit.Who{UserID: uid, OrgID: org.ID, Role: role})
	return audit.Record(ctx, tx, audit.Entry{Action: action, TargetType: "organization", TargetID: org.ID, TargetLabel: org.Name, Before: before, After: after})
}

func (h *handler) listOrganizations(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	var orgs []organization
	err := db.WithPlatform(r.Context(), h.d.Pool, uid, uuid.Nil, func(tx pgx.Tx) (e error) {
		orgs, e = loadOrganizations(r.Context(), tx, uuid.Nil, false)
		return
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, orgs)
}

// orgID reads the {id} in the path, answering 404 itself when it is not one.
func orgID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no such organization.")
	}
	return id, err == nil
}

// run does fn for one organization and answers with the organization as it is afterwards.
func (h *handler) run(w http.ResponseWriter, r *http.Request, uid uuid.UUID, fn func(tx pgx.Tx, o organization) error) {
	id, ok := orgID(w, r)
	if !ok {
		return
	}
	var out organization
	err := db.WithPlatform(r.Context(), h.d.Pool, uid, id, func(tx pgx.Tx) error {
		o, err := loadOne(r.Context(), tx, id)
		if err != nil {
			return err
		}
		if err := fn(tx, o); err != nil {
			return err
		}
		out, err = loadOne(r.Context(), tx, id)
		return err
	})
	switch {
	case errors.Is(err, errNoOrganization):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no such organization.")
	case errors.Is(err, errBadInput):
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
	case errors.Is(err, errUnknownPerson):
		httpx.Error(w, http.StatusNotFound, "no_such_person", "Nobody has an account with that email.")
	case errors.Is(err, errLastOwner):
		httpx.Error(w, http.StatusConflict, "last_owner", "An organization needs at least one owner. Add another owner first.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, out)
	}
}

var (
	errBadInput      = errors.New("Give a name, a plan or an active setting.")
	errUnknownPerson = errors.New("platform: no such person")
	errLastOwner     = errors.New("platform: last owner")
)

// view opens an organization for reading. Opening it is itself written to its trail.
func (h *handler) view(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	h.run(w, r, uid, func(tx pgx.Tx, o organization) error {
		return note(r.Context(), tx, uid, o, "platform.organization_viewed", nil, nil)
	})
}

func (h *handler) patch(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	var in struct {
		Name   *string `json:"name"`
		Plan   *string `json:"plan"`
		Active *bool   `json:"active"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	for _, s := range []*string{in.Name, in.Plan} {
		if s != nil {
			*s = strings.TrimSpace(*s)
			if *s == "" {
				httpx.Error(w, http.StatusBadRequest, "bad_request", "A name or a plan cannot be blank.")
				return
			}
		}
	}
	if in.Name == nil && in.Plan == nil && in.Active == nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", errBadInput.Error())
		return
	}
	h.run(w, r, uid, func(tx pgx.Tx, o organization) error {
		if _, err := tx.Exec(r.Context(), `update organization set name = coalesce($2, name), plan = coalesce($3, plan), active = coalesce($4, active) where id = $1`, o.ID, in.Name, in.Plan, in.Active); err != nil {
			return err
		}
		pick := func(s *string, old string) string {
			if s != nil {
				return *s
			}
			return old
		}
		active := o.Active
		if in.Active != nil {
			active = *in.Active
		}
		return note(r.Context(), tx, uid, o, "platform.organization_changed",
			map[string]any{"name": o.Name, "plan": o.Plan, "active": o.Active},
			map[string]any{"name": pick(in.Name, o.Name), "plan": pick(in.Plan, o.Plan), "active": active})
	})
}

func (h *handler) addOwner(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	var in struct {
		Email string `json:"email"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.run(w, r, uid, func(tx pgx.Tx, o organization) error {
		u, err := account.ByEmail(r.Context(), tx, in.Email)
		if errors.Is(err, account.ErrNotFound) {
			return errUnknownPerson
		}
		if err != nil {
			return err
		}
		var id uuid.UUID
		var role, status string
		err = tx.QueryRow(r.Context(), `select id, role, status from membership where organization_id = $1 and user_id = $2 and property_id is null`, o.ID, u.ID).Scan(&id, &role, &status)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			_, err = tx.Exec(r.Context(), `insert into membership (id, organization_id, user_id, property_id, role) values ($1, $2, $3, null, 'owner')`, ids.New(), o.ID, u.ID)
		case err != nil:
		case role == "owner" && status == "active":
			return nil // already an owner: nothing changed, nothing to record
		default:
			_, err = tx.Exec(r.Context(), `update membership set role = 'owner', status = 'active' where id = $1`, id)
		}
		if err != nil {
			return err
		}
		return note(r.Context(), tx, uid, o, "platform.owner_added", nil, map[string]any{"email": u.Email})
	})
}

func (h *handler) removeOwner(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	target, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no such owner.")
		return
	}
	h.run(w, r, uid, func(tx pgx.Tx, o organization) error {
		var owners int
		var email string
		if err := tx.QueryRow(r.Context(), `select count(*), coalesce(max(u.email) filter (where u.id = $2), '') from membership m join app_user u on u.id = m.user_id
			where m.organization_id = $1 and m.property_id is null and m.role = 'owner' and m.status = 'active'`, o.ID, target).Scan(&owners, &email); err != nil {
			return err
		}
		if email == "" {
			return errNoOrganization // not an active owner here: the same 404 as an unknown organization
		}
		if owners < 2 {
			return errLastOwner
		}
		if _, err := tx.Exec(r.Context(), `update membership set status = 'deactivated' where organization_id = $1 and user_id = $2 and property_id is null and role = 'owner'`, o.ID, target); err != nil {
			return err
		}
		return note(r.Context(), tx, uid, o, "platform.owner_removed", map[string]any{"email": email}, nil)
	})
}

func (h *handler) users(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	type user struct {
		ID            uuid.UUID  `json:"id"`
		Email         string     `json:"email"`
		Name          string     `json:"name"`
		Status        string     `json:"status"`
		LastSignInAt  *time.Time `json:"lastSignInAt"`
		Organizations int        `json:"organizations"`
	}
	out := []user{}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	err := db.WithPlatform(r.Context(), h.d.Pool, uid, uuid.Nil, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select u.id, u.email, u.name, u.status, u.last_sign_in_at,
				(select count(distinct organization_id) from membership m where m.user_id = u.id)
			from app_user u
			where $1 = '' or position($1 in lower(u.email)) > 0 or position($1 in lower(u.name)) > 0
			order by u.email limit 200`, q)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (u user, err error) {
			err = r.Scan(&u.ID, &u.Email, &u.Name, &u.Status, &u.LastSignInAt, &u.Organizations)
			return
		})
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func withLastRun(in []Sweeper) []Sweeper {
	out := append([]Sweeper{}, in...)
	for i := range out {
		if t, ok := heartbeat.Last(out[i].Name); ok {
			out[i].LastRun = &t
		}
	}
	return out
}

func (h *handler) health(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	version := "dev"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				version = s.Value[:7]
			}
		}
	}
	var applied int
	var latest int64
	err := db.WithPlatform(r.Context(), h.d.Pool, uid, uuid.Nil, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select count(*), coalesce(max(version_id), 0) from goose_db_version where is_applied and version_id > 0`).Scan(&applied, &latest)
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"version":    version,
		"migrations": map[string]any{"applied": applied, "latest": latest},
		"sweepers":   withLastRun(sweepers),
	})
}

// reseed sets the demo hotel up again: it records who asked, then clears the demo organization and
// seeds it as it was first built. Only a server that runs the public demo has a demo hotel to reset.
func (h *handler) reseed(w http.ResponseWriter, r *http.Request, uid uuid.UUID) {
	if !h.d.Demo {
		httpx.Error(w, http.StatusConflict, "no_demo", "This server has no demo hotel to reset.")
		return
	}
	err := db.WithPlatform(r.Context(), h.d.Pool, uid, uuid.Nil, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `insert into platform_request (id, kind, requested_by) values ($1, 'demo_reseed', $2)`, ids.New(), uid)
		return err
	})
	if err == nil {
		err = demo.Reset(r.Context(), h.d.Pool, h.d.Now())
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"done": true})
}
