package demo_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demo"
	"hotelpms/api/internal/demoseed"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/signin"
	"hotelpms/api/internal/staff"
	"hotelpms/api/internal/testkit"
)

var ctx = context.Background()

// server runs the demo routes (when on) and the sign-in and staff routes over a fresh database that holds the demo organization and a real one.
func server(t *testing.T, on bool) (w *testkit.World, srv *httptest.Server, demoOrg uuid.UUID) {
	t.Helper()
	w = testkit.New(t)
	var err error
	demoOrg, _, err = demoseed.Accounts(ctx, w.Pool)
	testkit.Must(t, err)
	d := httpx.Deps{Pool: w.Pool, Mail: w.Mail, Demo: on, Now: func() time.Time { return w.Now }}
	if on {
		d.Guard = demo.Guard(w.Pool)
	}
	srv = httptest.NewServer(httpx.NewRouter(d, demo.Mount, signin.Mount, staff.Mount))
	t.Cleanup(srv.Close)
	return
}

// realHotel is organization A of the world with a room type in it, so the checks have rows to hide.
func realHotel(t *testing.T, w *testkit.World) (uuid.UUID, uuid.UUID) {
	t.Helper()
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, extra_adult_price, extra_child_price, created_at)
			values (gen_random_uuid(), $1, $2, 'Real room', 1, 1, 0, 0, now())`, w.OrgA, w.A1)
		return err
	}))
	return w.OrgA, w.A1
}

func call(srv *httptest.Server, method, path, body, ip string, cookies ...*http.Cookie) (*http.Response, string) {
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if method != http.MethodGet {
		req.Header.Set("X-CSRF-Token", "t")
		req.AddCookie(&http.Cookie{Name: "csrf", Value: "t"})
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func sid(res *http.Response) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == "sid" {
			return c
		}
	}
	return nil
}

func TestRoutesAreNotThereUnlessDemoModeIsOn(t *testing.T) {
	_, srv, _ := server(t, false)
	if res, _ := call(srv, "GET", "/api/demo/roles", "", ""); res.StatusCode != 404 {
		t.Errorf("roles with the flag off: %d, want 404", res.StatusCode)
	}
	if res, _ := call(srv, "POST", "/api/demo/login", `{"role":"owner"}`, ""); res.StatusCode != 404 || sid(res) != nil {
		t.Errorf("login with the flag off: %d, want 404 and no cookie", res.StatusCode)
	}
}

// The staff app asks on every page, so a hotel without the demo must answer "no", not 404 (a 404 is a console error).
func TestStatusAnswersNoWhenDemoModeIsOff(t *testing.T) {
	_, srv, _ := server(t, false)
	if res, body := call(srv, "GET", "/api/demo/status", "", ""); res.StatusCode != 200 || !strings.Contains(body, `"demo":false`) {
		t.Errorf("status with the flag off: %d %s, want 200 and demo false", res.StatusCode, body)
	}
}

func TestRolesListTheSixRoles(t *testing.T) {
	_, srv, _ := server(t, true)
	res, body := call(srv, "GET", "/api/demo/roles", "", "")
	if res.StatusCode != 200 {
		t.Fatalf("status %d: %s", res.StatusCode, body)
	}
	for _, want := range []string{`"role":"owner"`, `"role":"manager"`, `"role":"front_desk"`, `"role":"revenue"`, `"role":"housekeeping"`, `"role":"kitchen"`, `"label":`, `"description":`} {
		if !strings.Contains(body, want) {
			t.Errorf("roles body lacks %s: %s", want, body)
		}
	}
	if strings.Contains(body, "invalid") || strings.Contains(body, "@") {
		t.Errorf("roles show a sign-in address: %s", body)
	}
}

func TestLoginGivesAShortSessionInTheDemoOrganizationOnly(t *testing.T) {
	w, srv, demoOrg := server(t, true)
	res, body := call(srv, "POST", "/api/demo/login", `{"role":"front_desk"}`, "")
	c := sid(res)
	if res.StatusCode != 200 || c == nil {
		t.Fatalf("login: %d %s", res.StatusCode, body)
	}
	if c.MaxAge != int((4*time.Hour).Seconds()) || !c.HttpOnly {
		t.Errorf("cookie lifetime %d, http only %v; want 14400 and true", c.MaxAge, c.HttpOnly)
	}
	var org uuid.UUID
	var stage string
	testkit.Must(t, db.WithoutOrg(ctx, w.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select org_id, stage from session where user_id = (select id from app_user where email = 'lan@riverside.invalid') order by created_at desc limit 1`).Scan(&org, &stage)
	}))
	if org != demoOrg || stage != "full" {
		t.Errorf("session org %v stage %s, want the demo org %v and full", org, stage, demoOrg)
	}
	if res, body := call(srv, "GET", "/api/me", "", "", c); res.StatusCode != 200 || !strings.Contains(body, "front_desk") {
		t.Errorf("me: %d %s", res.StatusCode, body)
	}
}

func TestLoginRefusesUnknownRoles(t *testing.T) {
	_, srv, _ := server(t, true)
	if res, _ := call(srv, "POST", "/api/demo/login", `{"role":"admin"}`, ""); res.StatusCode != 400 {
		t.Errorf("unknown role: %d, want 400", res.StatusCode)
	}
}

// Picking a role has no password to guess, so a visitor clicking through the
// six roles several times must never be stopped. Only a flood is refused, and
// the refusal says how long to wait.
func TestRoleSignInsAreNotThrottledLikePasswords(t *testing.T) {
	_, srv, _ := server(t, true)
	for i := 0; i < 60; i++ {
		if res, _ := call(srv, "POST", "/api/demo/login", `{"role":"kitchen"}`, ""); res.StatusCode != 200 {
			t.Fatalf("role sign-in %d refused with %d", i+1, res.StatusCode)
		}
	}
	var last *http.Response
	for i := 0; i < 400; i++ {
		last, _ = call(srv, "POST", "/api/demo/login", `{"role":"kitchen"}`, "")
		if last.StatusCode == 429 {
			break
		}
	}
	if last.StatusCode != 429 {
		t.Fatalf("a flood of 460 sign-ins was never refused; last %d", last.StatusCode)
	}
	if n, _ := strconv.Atoi(last.Header.Get("Retry-After")); n < 1 || n > 3600 {
		t.Errorf("Retry-After %q, want 1 to 3600 seconds", last.Header.Get("Retry-After"))
	}
}

func TestDemoLoginCannotUseTheNormalSignIn(t *testing.T) {
	_, srv, _ := server(t, true)
	res, _ := call(srv, "POST", "/api/sign-in", `{"email":"owner@riverside.invalid","password":"anything at all 1"}`, "")
	if res.StatusCode != 401 {
		t.Errorf("password sign-in as a demo user: %d, want 401", res.StatusCode)
	}
}

// A demo session sees nothing of another organization, on every table that has an organization_id column.
func TestDemoSessionSeesZeroRowsOfAnotherOrganization(t *testing.T) {
	w, _, demoOrg := server(t, true)
	other, _ := realHotel(t, w)
	var tables []string
	testkit.Must(t, db.WithoutOrg(ctx, w.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select table_name from information_schema.columns where table_schema = 'public' and column_name = 'organization_id' order by 1`)
		if err != nil {
			return err
		}
		tables, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	}))
	if len(tables) < 50 {
		t.Fatalf("only %d tables have an organization_id; the check is not looking at the schema", len(tables))
	}
	seen := 0
	testkit.Must(t, db.WithOrg(ctx, w.Pool, demoOrg, func(tx pgx.Tx) error {
		for _, tb := range tables {
			var n int
			if err := tx.QueryRow(ctx, `select count(*) from `+pgx.Identifier{tb}.Sanitize()+` where organization_id = $1`, other).Scan(&n); err != nil {
				return err
			}
			if n != 0 {
				t.Errorf("table %s: the demo session sees %d rows of another organization", tb, n)
			}
			seen++
		}
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from organization where id = $1`, other).Scan(&n); err != nil || n != 0 {
			t.Errorf("the demo session sees the other organization itself (%d, %v)", n, err)
		}
		return nil
	}))
	if seen != len(tables) {
		t.Errorf("checked %d of %d tables", seen, len(tables))
	}
}

func TestDemoSessionCannotWriteAnotherOrganization(t *testing.T) {
	w, _, demoOrg := server(t, true)
	other, prop := realHotel(t, w)
	err := db.WithOrg(ctx, w.Pool, demoOrg, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, extra_adult_price, extra_child_price, created_at)
			values (gen_random_uuid(), $1, $2, 'Planted', 1, 1, 0, 0, now())`, other, prop)
		return e
	})
	if err == nil {
		t.Error("a demo session wrote a row into another organization")
	}
}

func TestStaffListShowsOnlyTheDemoTeam(t *testing.T) {
	w, srv, _ := server(t, true)
	real := w.Member(w.OrgA, nil, "owner")
	res, _ := call(srv, "POST", "/api/demo/login", `{"role":"owner"}`, "")
	_, body := call(srv, "GET", "/api/staff", "", "", sid(res))
	if strings.Contains(body, real.Email) || !strings.Contains(body, "riverside.invalid") {
		t.Errorf("the demo owner's team list is wrong: %s", body)
	}
}

func newCookie(id string) *http.Cookie { return &http.Cookie{Name: "sid", Value: id} }

func callAs(srv *httptest.Server, method, path, body, ctype string, c *http.Cookie) (*http.Response, string) {
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", ctype)
	req.Header.Set("X-CSRF-Token", "t")
	req.AddCookie(&http.Cookie{Name: "csrf", Value: "t"})
	req.AddCookie(c)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func TestTheUpkeepArrangesTheRiversideExtrasOnceAndForAll(t *testing.T) {
	w := testkit.New(t)
	run := func() { testkit.Must(t, demo.ArrangeExtras(ctx, w.Pool, w.OrgA)) }
	state := func() (got string) {
		testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select string_agg(name || ':' || needs_arranging || ':' || meal_slot || ':' || (meal_dish_id is not null), ' ' order by name) from extra`).Scan(&got)
		}))
		return
	}
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into dish (id, organization_id, property_id, name) values (gen_random_uuid(), $1, $2, 'Eggs and bread')`, w.OrgA, w.A1); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into extra (id, organization_id, property_id, name, kind, unit, price, created_at)
			select gen_random_uuid(), $1, $2, n, 'service', 'each', 1000, now() from unnest(array['Airport transfer', 'Breakfast buffet', 'Spa massage']) n`, w.OrgA, w.A1)
		return err
	}))
	run()
	want := "Airport transfer:true::false Breakfast buffet:false:breakfast:true Spa massage:false::false"
	if got := state(); got != want {
		t.Fatalf("got %s", got)
	}
	run()
	if got := state(); got != want {
		t.Fatalf("second run changed it: %s", got)
	}
}

func TestDemoSignInIsRecorded(t *testing.T) {
	w, srv, org := server(t, true)
	if res, body := call(srv, "POST", "/api/demo/login", `{"role":"owner"}`, ""); res.StatusCode != 200 {
		t.Fatalf("login: %d %s", res.StatusCode, body)
	}
	var at *time.Time
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select last_sign_in_at from app_user where email = $1`, demoseed.Logins[0].Email()).Scan(&at)
	}))
	if at == nil || !at.Equal(w.Now.Truncate(time.Microsecond)) {
		t.Fatalf("last sign-in %v, want %v", at, w.Now)
	}
}
