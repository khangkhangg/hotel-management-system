package platform_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
	"hotelpms/api/internal/demoseed"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/platform"
	"hotelpms/api/internal/session"
	"hotelpms/api/internal/tenant"
)

var ctx = context.Background()

const adminEmail = "boss@platform.test"

type world struct {
	pool       *pgxpool.Pool
	srv        *httptest.Server
	orgA, orgB uuid.UUID
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newWorld(t *testing.T, superAdmins ...string) *world {
	t.Helper()
	w := &world{pool: testdb.New(t)}
	mk := func(name string) uuid.UUID {
		var org uuid.UUID
		must(t, db.WithoutOrg(ctx, w.pool, func(tx pgx.Tx) (e error) { org, e = tenant.CreateOrganization(ctx, tx, name); return }))
		must(t, db.WithOrg(ctx, w.pool, org, func(tx pgx.Tx) error {
			_, e := tenant.CreateProperty(ctx, tx, org, tenant.PropertyInput{Name: name + " Hotel", Slug: strings.ToLower(name) + "-hotel", TimeZone: "UTC", Currency: "USD", DefaultLocale: "en"})
			return e
		}))
		return org
	}
	w.orgA, w.orgB = mk("Alpha"), mk("Bravo")
	d := httpx.Deps{Pool: w.pool, Now: time.Now, SuperAdminEmails: superAdmins}
	w.srv = httptest.NewServer(httpx.NewRouter(d, platform.Mount))
	t.Cleanup(w.srv.Close)
	return w
}

type person struct {
	id      uuid.UUID
	session string
}

// signedIn makes a user with a full session. org nil means no organization chosen.
func (w *world) signedIn(t *testing.T, email string, org *uuid.UUID, role string) person {
	t.Helper()
	var p person
	must(t, db.WithoutOrg(ctx, w.pool, func(tx pgx.Tx) error {
		var e error
		if p.id, e = account.Create(ctx, tx, email, "Test"); e != nil {
			return e
		}
		s, e := session.Create(ctx, tx, p.id, session.StageFull, "test", time.Now())
		p.session = s.ID
		return e
	}))
	if org != nil {
		must(t, db.WithOrg(ctx, w.pool, *org, func(tx pgx.Tx) error { return tenant.AddMembership(ctx, tx, *org, p.id, nil, role) }))
	}
	return p
}

type reply struct {
	status int
	body   string
}

func (p person) do(w *world, method, path, body string) reply {
	req, _ := http.NewRequest(method, w.srv.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if method != "GET" {
		req.Header.Set("X-CSRF-Token", "t")
		req.AddCookie(&http.Cookie{Name: "csrf", Value: "t"})
	}
	if p.session != "" {
		req.AddCookie(&http.Cookie{Name: "sid", Value: p.session})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, string(raw)}
}

func decode[T any](t *testing.T, r reply) T {
	t.Helper()
	var v T
	must(t, json.Unmarshal([]byte(r.body), &v))
	return v
}

type orgRow struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Plan       string    `json:"plan"`
	Active     bool      `json:"active"`
	Properties []struct {
		Name string `json:"name"`
	} `json:"properties"`
	Members []struct {
		UserID uuid.UUID `json:"userId"`
		Email  string    `json:"email"`
		Role   string    `json:"role"`
		Status string    `json:"status"`
	} `json:"members"`
}

func (w *world) auditActions(t *testing.T, org uuid.UUID) (actions []string, actor *uuid.UUID, role string) {
	t.Helper()
	must(t, db.WithOrg(ctx, w.pool, org, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select action, actor_user_id, actor_role from audit_log where organization_id = $1 order by seq`, org)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a string
			if err := rows.Scan(&a, &actor, &role); err != nil {
				return err
			}
			actions = append(actions, a)
		}
		return rows.Err()
	}))
	return
}

var adminRoutes = [][2]string{
	{"GET", "/api/admin/me"},
	{"GET", "/api/admin/organizations"},
	{"GET", "/api/admin/organizations/" + uuid.Nil.String()},
	{"PATCH", "/api/admin/organizations/" + uuid.Nil.String()},
	{"POST", "/api/admin/organizations/" + uuid.Nil.String() + "/owners"},
	{"DELETE", "/api/admin/organizations/" + uuid.Nil.String() + "/owners/" + uuid.Nil.String()},
	{"GET", "/api/admin/users"},
	{"GET", "/api/admin/health"},
	{"POST", "/api/admin/demo/reseed"},
}

func TestEveryAdminRouteRefusesAnOrdinaryOwnerAndAnonymous(t *testing.T) {
	w := newWorld(t, adminEmail)
	owner := w.signedIn(t, "owner@hotel.test", &w.orgA, "owner")
	for _, r := range adminRoutes {
		if got := owner.do(w, r[0], r[1], "{}"); got.status != 403 {
			t.Errorf("owner %s %s: %d, want 403", r[0], r[1], got.status)
		}
		if got := (person{}).do(w, r[0], r[1], "{}"); got.status != 401 {
			t.Errorf("anonymous %s %s: %d, want 401", r[0], r[1], got.status)
		}
	}
}

func TestNobodyIsAdminWhenNoEmailIsConfigured(t *testing.T) {
	w := newWorld(t)
	p := w.signedIn(t, adminEmail, nil, "")
	if got := p.do(w, "GET", "/api/admin/me", ""); got.status != 403 {
		t.Fatalf("no configured email: %d", got.status)
	}
}

func TestAdminListsEveryOrganizationWithItsProperties(t *testing.T) {
	w := newWorld(t, " Boss@Platform.test ")
	admin := w.signedIn(t, adminEmail, nil, "")
	if got := admin.do(w, "GET", "/api/admin/me", ""); got.status != 200 {
		t.Fatalf("me: %d %s", got.status, got.body)
	}
	got := admin.do(w, "GET", "/api/admin/organizations", "")
	if got.status != 200 {
		t.Fatalf("%d %s", got.status, got.body)
	}
	orgs := decode[[]orgRow](t, got)
	if len(orgs) != 2 || orgs[0].Name != "Alpha" || orgs[1].Name != "Bravo" || !orgs[0].Active || orgs[0].Plan == "" {
		t.Fatalf("orgs: %+v", orgs)
	}
	if len(orgs[0].Properties) != 1 || orgs[0].Properties[0].Name != "Alpha Hotel" {
		t.Fatalf("properties: %+v", orgs[0].Properties)
	}
}

func TestPlatformPowerDoesNotLeakToTheNextRequest(t *testing.T) {
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	admin.do(w, "GET", "/api/admin/organizations", "")
	var n int
	must(t, db.WithoutOrg(ctx, w.pool, func(tx pgx.Tx) error { return tx.QueryRow(ctx, `select count(*) from organization`).Scan(&n) }))
	if n != 0 {
		t.Fatalf("a plain transaction sees %d organizations", n)
	}
}

func TestOpeningAnOrganizationShowsMembersAndIsLogged(t *testing.T) {
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	w.signedIn(t, "owner@alpha.test", &w.orgA, "owner")
	got := admin.do(w, "GET", "/api/admin/organizations/"+w.orgA.String(), "")
	if got.status != 200 {
		t.Fatalf("%d %s", got.status, got.body)
	}
	o := decode[orgRow](t, got)
	if len(o.Members) != 1 || o.Members[0].Email != "owner@alpha.test" || o.Members[0].Role != "owner" {
		t.Fatalf("members: %+v", o.Members)
	}
	if got := admin.do(w, "GET", "/api/admin/organizations/"+uuid.NewString(), ""); got.status != 404 {
		t.Fatalf("unknown org: %d", got.status)
	}
	actions, actor, role := w.auditActions(t, w.orgA)
	if len(actions) != 1 || actions[0] != "platform.organization_viewed" || actor == nil || *actor != admin.id || role != "platform admin" {
		t.Fatalf("audit: %v %v %q", actions, actor, role)
	}
}

func TestAdminChangesNamePlanAndActiveFlag(t *testing.T) {
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	path := "/api/admin/organizations/" + w.orgB.String()
	if got := admin.do(w, "PATCH", path, `{"name":"  "}`); got.status != 400 {
		t.Fatalf("blank name: %d", got.status)
	}
	got := admin.do(w, "PATCH", path, `{"name":"Bravo Group","plan":"pro","active":false}`)
	if got.status != 200 {
		t.Fatalf("%d %s", got.status, got.body)
	}
	o := decode[orgRow](t, got)
	if o.Name != "Bravo Group" || o.Plan != "pro" || o.Active {
		t.Fatalf("after: %+v", o)
	}
	actions, _, role := w.auditActions(t, w.orgB)
	if len(actions) != 1 || actions[0] != "platform.organization_changed" || role != "platform admin" {
		t.Fatalf("audit: %v %q", actions, role)
	}
	if o := decode[orgRow](t, admin.do(w, "PATCH", path, `{"plan":"standard"}`)); o.Name != "Bravo Group" || o.Active {
		t.Fatalf("a partial change must keep the other fields: %+v", o)
	}
}

func TestAdminAddsAndRemovesOwners(t *testing.T) {
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	first := w.signedIn(t, "first@alpha.test", &w.orgA, "owner")
	second := w.signedIn(t, "second@alpha.test", nil, "")
	base := "/api/admin/organizations/" + w.orgA.String()

	if got := admin.do(w, "POST", base+"/owners", `{"email":"nobody@nowhere.test"}`); got.status != 404 {
		t.Fatalf("unknown person: %d", got.status)
	}
	for range 2 { // adding twice changes nothing the second time
		if got := admin.do(w, "POST", base+"/owners", `{"email":"Second@Alpha.test"}`); got.status != 200 {
			t.Fatalf("add: %d %s", got.status, got.body)
		}
	}
	o := decode[orgRow](t, admin.do(w, "GET", base, ""))
	if len(o.Members) != 2 {
		t.Fatalf("members after add: %+v", o.Members)
	}
	if got := admin.do(w, "DELETE", base+"/owners/"+second.id.String(), ""); got.status != 200 {
		t.Fatalf("remove: %d %s", got.status, got.body)
	}
	if got := admin.do(w, "DELETE", base+"/owners/"+first.id.String(), ""); got.status != 409 {
		t.Fatalf("the last owner must stay: %d", got.status)
	}
	o = decode[orgRow](t, admin.do(w, "GET", base, ""))
	active := 0
	for _, m := range o.Members {
		if m.Status == "active" {
			active++
		}
	}
	if active != 1 {
		t.Fatalf("active owners: %+v", o.Members)
	}
	actions, _, _ := w.auditActions(t, w.orgA)
	want := []string{"platform.owner_added", "platform.organization_viewed", "platform.owner_removed", "platform.organization_viewed"}
	if strings.Join(actions, ",") != strings.Join(want, ",") {
		t.Fatalf("audit: %v", actions)
	}
}

func TestUserListAcrossOrganizationsAndSearch(t *testing.T) {
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	w.signedIn(t, "lan@alpha.test", &w.orgA, "owner")
	w.signedIn(t, "ben@bravo.test", &w.orgB, "owner")
	type user struct {
		Email         string `json:"email"`
		Organizations int    `json:"organizations"`
	}
	all := decode[[]user](t, admin.do(w, "GET", "/api/admin/users", ""))
	if len(all) != 3 {
		t.Fatalf("users: %+v", all)
	}
	found := decode[[]user](t, admin.do(w, "GET", "/api/admin/users?q=bravo", ""))
	if len(found) != 1 || found[0].Email != "ben@bravo.test" || found[0].Organizations != 1 {
		t.Fatalf("search: %+v", found)
	}
}

func TestHealthReportsVersionAndMigrations(t *testing.T) {
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	got := admin.do(w, "GET", "/api/admin/health", "")
	if got.status != 200 {
		t.Fatalf("%d %s", got.status, got.body)
	}
	h := decode[struct {
		Version    string `json:"version"`
		Migrations struct {
			Applied int   `json:"applied"`
			Latest  int64 `json:"latest"`
		} `json:"migrations"`
		Sweepers []struct{ Name string } `json:"sweepers"`
	}](t, got)
	if h.Version == "" || h.Migrations.Applied < 10 || h.Migrations.Latest < 590 {
		t.Fatalf("health: %+v", h)
	}
}

func TestReseedNeedsADemoHotel(t *testing.T) {
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	if got := admin.do(w, "POST", "/api/admin/demo/reseed", ""); got.status != 409 || !strings.Contains(got.body, "no_demo") {
		t.Fatalf("%d %s", got.status, got.body)
	}
	var n int
	must(t, db.WithoutOrg(ctx, w.pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from platform_request`).Scan(&n)
	}))
	if n != 0 {
		t.Fatalf("%d requests recorded with no demo hotel", n)
	}
}

func TestReseedBuildsTheDemoHotelAndRecordsWhoAsked(t *testing.T) {
	w := newWorld(t, adminEmail)
	w.srv.Close()
	d := httpx.Deps{Pool: w.pool, Now: time.Now, SuperAdminEmails: []string{adminEmail}, Demo: true}
	w.srv = httptest.NewServer(httpx.NewRouter(d, platform.Mount))
	t.Cleanup(w.srv.Close)
	admin := w.signedIn(t, adminEmail, nil, "")
	if got := admin.do(w, "POST", "/api/admin/demo/reseed", ""); got.status != 200 {
		t.Fatalf("%d %s", got.status, got.body)
	}
	var who uuid.UUID
	var kind string
	must(t, db.WithoutOrg(ctx, w.pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select kind, requested_by from platform_request`).Scan(&kind, &who)
	}))
	if kind != "demo_reseed" || who != admin.id {
		t.Fatalf("recorded %q by %v", kind, who)
	}
	org, property, err := demoseed.Riverside(ctx, w.pool, time.Now())
	must(t, err)
	var rooms int
	must(t, db.WithOrg(ctx, w.pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from room where property_id = $1`, property).Scan(&rooms)
	}))
	if rooms == 0 {
		t.Fatal("the demo hotel has no rooms after a reseed")
	}
}

func TestHealthShowsWhenEachJobLastRan(t *testing.T) {
	platform.SetSweepers(map[string]time.Duration{"ran job": time.Minute, "idle job": time.Minute}, time.Now())
	heartbeat.Beat("ran job")
	w := newWorld(t, adminEmail)
	admin := w.signedIn(t, adminEmail, nil, "")
	got := admin.do(w, "GET", "/api/admin/health", "")
	h := decode[struct {
		Sweepers []struct {
			Name    string     `json:"name"`
			LastRun *time.Time `json:"lastRun"`
		} `json:"sweepers"`
	}](t, got)
	seen := map[string]bool{}
	for _, s := range h.Sweepers {
		seen[s.Name] = s.LastRun != nil
	}
	if !seen["ran job"] || seen["idle job"] {
		t.Fatalf("last runs %+v", seen)
	}
}
