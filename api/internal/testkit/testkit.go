// Package testkit builds a running API with two organizations, signed-in people and a small HTTP client,
// so each area's tests can be written against the real routes and a real database.
package testkit

import (
	"context"
	"fmt"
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
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/session"
	"hotelpms/api/internal/tenant"
)

var Ctx = context.Background()

// World is organization A (properties A1 and A2) and organization B (property B1).
type World struct {
	T          *testing.T
	Pool       *pgxpool.Pool
	Mail       *mail.Fake
	Srv        *httptest.Server
	OrgA, OrgB uuid.UUID
	A1, A2, B1 uuid.UUID
	Now        time.Time
	n          int
	people     []*Person
}

func Must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Beside takes the first locks in org A, lets other run until it ends or waits on a lock, then takes the rest.
func (w *World) Beside(other func() error, first, rest func(pgx.Tx) error) {
	w.T.Helper()
	done := make(chan error, 1)
	err := db.WithOrg(Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		if err := first(tx); err != nil {
			return err
		}
		go func() { done <- other() }()
		for deadline := time.Now().Add(10 * time.Second); len(done) == 0 && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			var waiting bool
			if err := w.Pool.QueryRow(Ctx, `select exists (select 1 from pg_stat_activity where datname = current_database() and wait_event_type = 'Lock')`).Scan(&waiting); err != nil {
				return err
			}
			if waiting {
				break
			}
		}
		return rest(tx)
	})
	if err != nil {
		w.T.Errorf("holder of the first locks: %v", err)
	}
	if err := <-done; err != nil {
		w.T.Errorf("run beside it: %v", err)
	}
}

// New starts a server with the given routes. The clock is fixed at noon UTC on 2026-11-23 until moved with Advance.
func New(t *testing.T, mounts ...httpx.Mount) *World {
	t.Helper()
	return NewWith(t, func(*World) []httpx.Mount { return mounts })
}

// NewWith is New for routes that need the database first, such as the ones that use the notification hub.
func NewWith(t *testing.T, build func(w *World) []httpx.Mount) *World {
	t.Helper()
	w := &World{T: t, Pool: testdb.New(t), Mail: mail.NewFake(), Now: time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)}
	mk := func(name string, slugs ...string) (org uuid.UUID, props []uuid.UUID) {
		Must(t, db.WithoutOrg(Ctx, w.Pool, func(tx pgx.Tx) (e error) { org, e = tenant.CreateOrganization(Ctx, tx, name); return }))
		Must(t, db.WithOrg(Ctx, w.Pool, org, func(tx pgx.Tx) error {
			for _, s := range slugs {
				id, err := tenant.CreateProperty(Ctx, tx, org, tenant.PropertyInput{Name: s, Slug: s, TimeZone: "UTC", Currency: "USD", DefaultLocale: "en"})
				if err != nil {
					return err
				}
				props = append(props, id)
			}
			return nil
		}))
		return
	}
	a, b := []uuid.UUID{}, []uuid.UUID{}
	w.OrgA, a = mk("A", "a1", "a2")
	w.OrgB, b = mk("B", "b1")
	w.A1, w.A2, w.B1 = a[0], a[1], b[0]
	w.Srv = httptest.NewServer(httpx.NewRouter(httpx.Deps{Pool: w.Pool, Mail: w.Mail, Now: func() time.Time { return w.Now }, Background: func(f func()) { f() }}, build(w)...))
	t.Cleanup(w.Srv.Close)
	return w
}

// Advance moves the clock. Everyone signed in gets a fresh session, so a long jump does not sign them out.
func (w *World) Advance(d time.Duration) {
	w.Now = w.Now.Add(d)
	for _, p := range w.people {
		p.signIn()
	}
}

// Person is a signed-in user with a session in one organization.
type Person struct {
	W       *World
	ID      uuid.UUID
	Email   string
	Name    string
	Session string
	Org     uuid.UUID
}

// Member creates a signed-in person; property nil means an organization-wide owner.
func (w *World) Member(org uuid.UUID, property *uuid.UUID, role string) *Person {
	w.T.Helper()
	w.n++
	p := &Person{W: w, Org: org, Email: fmt.Sprintf("p%d@hotel.com", w.n), Name: fmt.Sprintf("Person %d", w.n)}
	Must(w.T, db.WithoutOrg(Ctx, w.Pool, func(tx pgx.Tx) (e error) {
		p.ID, e = account.Create(Ctx, tx, p.Email, p.Name)
		return
	}))
	Must(w.T, db.WithOrg(Ctx, w.Pool, org, func(tx pgx.Tx) error { return tenant.AddMembership(Ctx, tx, org, p.ID, property, role) }))
	p.signIn()
	w.people = append(w.people, p)
	return p
}

func (p *Person) signIn() {
	w := p.W
	Must(w.T, db.WithoutOrg(Ctx, w.Pool, func(tx pgx.Tx) error {
		s, err := session.Create(Ctx, tx, p.ID, session.StageFull, "test", w.Now)
		if err != nil {
			return err
		}
		p.Session = s.ID
		return session.SetOrganization(Ctx, tx, s.ID, p.Org)
	}))
}

type Reply struct {
	Status  int
	Body    string
	Cookies []*http.Cookie
	Header  http.Header
}

// Do sends a request as the person (nil means signed out). A JSON body may be given for methods that change things.
func (p *Person) Do(method, path string, property *uuid.UUID, body string) Reply {
	p.W.T.Helper()
	return do(p.W, p, method, path, property, body)
}

// Anon sends a request with no session.
func (w *World) Anon(method, path, body string) Reply { return do(w, nil, method, path, nil, body) }

func do(w *World, p *Person, method, path string, property *uuid.UUID, body string) Reply {
	w.T.Helper()
	req, err := http.NewRequest(method, w.Srv.URL+path, strings.NewReader(body))
	Must(w.T, err)
	if p != nil {
		req.AddCookie(&http.Cookie{Name: "sid", Value: p.Session})
	}
	if property != nil {
		req.Header.Set("X-Property-Id", property.String())
	}
	if method != http.MethodGet {
		req.Header.Set("X-CSRF-Token", "t")
		req.AddCookie(&http.Cookie{Name: "csrf", Value: "t"})
	}
	res, err := http.DefaultClient.Do(req)
	Must(w.T, err)
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return Reply{res.StatusCode, string(b), res.Cookies(), res.Header}
}

// Want fails the test unless the status matches and the body contains each text.
func (r Reply) Want(t *testing.T, status int, contains ...string) Reply {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d, want %d; body %s", r.Status, status, r.Body)
	}
	for _, c := range contains {
		if !strings.Contains(r.Body, c) {
			t.Fatalf("body %s does not contain %q", r.Body, c)
		}
	}
	return r
}

// AnonWith sends a request with no session, no CSRF token and the given headers, as a payment provider's webhook arrives.
func (w *World) AnonWith(method, path, body string, headers map[string]string) Reply {
	w.T.Helper()
	req, err := http.NewRequest(method, w.Srv.URL+path, strings.NewReader(body))
	Must(w.T, err)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	Must(w.T, err)
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return Reply{res.StatusCode, string(b), res.Cookies(), res.Header}
}
