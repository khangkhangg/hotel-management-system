package suggest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/session"
	"hotelpms/api/internal/suggest"
	"hotelpms/api/internal/tenant"
)

var (
	ctx = context.Background()
	now = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// fake is the one engine handler these tests plug in.
type fake struct {
	approved, undone []uuid.UUID
	fail, stale      bool
}

func (f *fake) Approved(_ context.Context, _ pgx.Tx, s suggest.Suggestion) error {
	if f.stale {
		return suggest.ErrStale
	}
	if f.fail {
		return errors.New("engine failed")
	}
	f.approved = append(f.approved, s.ID)
	return nil
}

func (f *fake) Undone(_ context.Context, _ pgx.Tx, s suggest.Suggestion) error {
	f.undone = append(f.undone, s.ID)
	return nil
}

type world struct {
	t          *testing.T
	pool       *pgxpool.Pool
	srv        *httptest.Server
	orgA, orgB uuid.UUID
	propA      uuid.UUID
	propB      uuid.UUID
	h          *fake
	n          int
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, pool: testdb.New(t), h: &fake{}}
	mk := func(name string) (org, prop uuid.UUID) {
		must(t, db.WithoutOrg(ctx, w.pool, func(tx pgx.Tx) (e error) { org, e = tenant.CreateOrganization(ctx, tx, name); return }))
		must(t, db.WithOrg(ctx, w.pool, org, func(tx pgx.Tx) (e error) {
			prop, e = tenant.CreateProperty(ctx, tx, org, tenant.PropertyInput{Name: "p", Slug: name + "-p", TimeZone: "UTC", Currency: "USD", DefaultLocale: "en"})
			return
		}))
		return
	}
	w.orgA, w.propA = mk("a")
	w.orgB, w.propB = mk("b")
	suggest.Register("price", w.h)
	w.srv = httptest.NewServer(httpx.NewRouter(httpx.Deps{Pool: w.pool, Now: func() time.Time { return now }}, suggest.Mount))
	t.Cleanup(w.srv.Close)
	return w
}

type person struct {
	w       *world
	id      uuid.UUID
	session string
	prop    uuid.UUID
}

func (w *world) member(org, prop uuid.UUID, role string) *person {
	w.t.Helper()
	w.n++
	p := &person{w: w, prop: prop}
	must(w.t, db.WithOrg(ctx, w.pool, org, func(tx pgx.Tx) (e error) {
		p.id, e = account.Create(ctx, tx, fmt.Sprintf("p%d@hotel.com", w.n), "Person")
		return
	}))
	must(w.t, db.WithOrg(ctx, w.pool, org, func(tx pgx.Tx) error {
		scope := &prop
		if role == "owner" { // an owner covers the whole organization
			scope = nil
		}
		return tenant.AddMembership(ctx, tx, org, p.id, scope, role)
	}))
	must(w.t, db.WithOrg(ctx, w.pool, org, func(tx pgx.Tx) error {
		s, err := session.Create(ctx, tx, p.id, session.StageFull, "test", now)
		if err != nil {
			return err
		}
		p.session = s.ID
		return session.SetOrganization(ctx, tx, s.ID, org)
	}))
	return p
}

func (p *person) call(method, path string, body any) (int, []byte) {
	p.w.t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, p.w.srv.URL+path, bytes.NewReader(raw))
	req.AddCookie(&http.Cookie{Name: "sid", Value: p.session})
	req.AddCookie(&http.Cookie{Name: "csrf", Value: "x"})
	req.Header.Set("X-CSRF-Token", "x")
	req.Header.Set("X-Property-Id", p.prop.String())
	res, err := http.DefaultClient.Do(req)
	must(p.w.t, err)
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, b
}

// add stores a suggestion in org A's property, valid for a day unless in says otherwise.
func (w *world) add(in suggest.Input) uuid.UUID {
	w.t.Helper()
	if in.Risk == "" {
		in.Risk = "safe"
	}
	if in.ExpiresAt.IsZero() {
		in.ExpiresAt = now.Add(24 * time.Hour)
	}
	in.PropertyID, in.Kind, in.Confidence = w.propA, "price", "high"
	var id uuid.UUID
	must(w.t, db.WithOrg(ctx, w.pool, w.orgA, func(tx pgx.Tx) (e error) { id, e = suggest.Add(ctx, tx, w.orgA, in); return }))
	return id
}

func (w *world) state(id uuid.UUID) (s string) {
	w.t.Helper()
	must(w.t, db.WithOrg(ctx, w.pool, w.orgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select state from suggestion where id = $1`, id).Scan(&s)
	}))
	return
}

func (w *world) audited(action string, id uuid.UUID) (n int) {
	w.t.Helper()
	must(w.t, db.WithOrg(ctx, w.pool, w.orgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from audit_log where action = $1 and target_id = $2`, action, id).Scan(&n)
	}))
	return
}

func TestListShowsOpenSuggestionsBiggestEffectFirst(t *testing.T) {
	w := newWorld(t)
	small := w.add(suggest.Input{Title: "small", ExpectedEffect: 1000})
	big := w.add(suggest.Input{Title: "big", ExpectedEffect: 90000})
	mid := w.add(suggest.Input{Title: "mid", ExpectedEffect: 5000})
	w.add(suggest.Input{Title: "old", ExpectedEffect: 99999, ExpiresAt: now.Add(-time.Hour)})
	gone := w.add(suggest.Input{Title: "rejected", ExpectedEffect: 80000})
	owner := w.member(w.orgA, w.propA, "owner")
	if code, _ := owner.call("POST", "/api/suggestions/"+gone.String()+"/reject", nil); code != 200 {
		t.Fatalf("reject: %d", code)
	}

	code, b := owner.call("GET", "/api/suggestions", nil)
	var got []suggest.Suggestion
	must(t, json.Unmarshal(b, &got))
	if code != 200 || len(got) != 3 || got[0].ID != big || got[1].ID != mid || got[2].ID != small {
		t.Fatalf("%d, want big, mid, small: %s", code, b)
	}
}

func TestApproveRecordsTheDecisionCallsTheHandlerAndWritesAuditOnce(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "Raise Dec 24", ExpectedEffect: 5000})
	mgr := w.member(w.orgA, w.propA, "manager")

	code, b := mgr.call("POST", "/api/suggestions/"+id.String()+"/approve", nil)
	var s suggest.Suggestion
	must(t, json.Unmarshal(b, &s))
	if code != 200 || s.State != "approved" || s.DecidedBy == nil || *s.DecidedBy != mgr.id || s.DecidedAt == nil {
		t.Fatalf("%d %s", code, b)
	}
	if len(w.h.approved) != 1 || w.h.approved[0] != id {
		t.Fatalf("handler calls: %v", w.h.approved)
	}
	if n := w.audited("suggestion.approved", id); n != 1 {
		t.Fatalf("audit entries: %d", n)
	}
}

func TestRejectRecordsTheDecisionWithoutCallingTheHandler(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "x"})
	rev := w.member(w.orgA, w.propA, "revenue")

	if code, b := rev.call("POST", "/api/suggestions/"+id.String()+"/reject", nil); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	if w.state(id) != "rejected" || len(w.h.approved) != 0 || w.audited("suggestion.rejected", id) != 1 {
		t.Fatalf("state %s, calls %v", w.state(id), w.h.approved)
	}
}

func TestUndoPutsAnApprovedSuggestionBackAndTellsTheHandler(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "x"})
	owner := w.member(w.orgA, w.propA, "owner")
	if code, _ := owner.call("POST", "/api/suggestions/"+id.String()+"/undo", nil); code != 409 {
		t.Fatalf("undo of an open suggestion: %d, want 409", code)
	}
	owner.call("POST", "/api/suggestions/"+id.String()+"/approve", nil)

	if code, b := owner.call("POST", "/api/suggestions/"+id.String()+"/undo", nil); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	if w.state(id) != "undone" || len(w.h.undone) != 1 || w.audited("suggestion.undone", id) != 1 {
		t.Fatalf("state %s, undone %v", w.state(id), w.h.undone)
	}
}

func TestBatchApproveTakesOnlySafeItemsAndReportsWhatItLeft(t *testing.T) {
	w := newWorld(t)
	a := w.add(suggest.Input{Title: "a"})
	b := w.add(suggest.Input{Title: "b"})
	risky := w.add(suggest.Input{Title: "risky", Risk: "check"})
	owner := w.member(w.orgA, w.propA, "owner")

	code, body := owner.call("POST", "/api/suggestions/approve-safe", map[string]any{"ids": []uuid.UUID{a, b, risky}})
	var got struct{ Approved, Left []uuid.UUID }
	must(t, json.Unmarshal(body, &got))
	if code != 200 || len(got.Approved) != 2 || len(got.Left) != 1 || got.Left[0] != risky {
		t.Fatalf("%d %s", code, body)
	}
	if w.state(a) != "approved" || w.state(b) != "approved" || w.state(risky) != "open" || len(w.h.approved) != 2 {
		t.Fatalf("states %s %s %s", w.state(a), w.state(b), w.state(risky))
	}
}

func TestAnExpiredSuggestionCannotBeApproved(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "old", ExpiresAt: now.Add(-time.Minute)})
	owner := w.member(w.orgA, w.propA, "owner")

	code, b := owner.call("POST", "/api/suggestions/"+id.String()+"/approve", nil)
	if code != 409 || !bytes.Contains(b, []byte("expired")) || len(w.h.approved) != 0 {
		t.Fatalf("%d %s", code, b)
	}
	code, body := owner.call("POST", "/api/suggestions/approve-safe", map[string]any{"ids": []uuid.UUID{id}})
	if code != 200 || bytes.Contains(body, []byte(`"approved":["`)) {
		t.Fatalf("batch took an expired item: %d %s", code, body)
	}
}

func TestTwoPeopleApprovingTheSameSuggestionGetOneWinAndOne409(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "x"})
	a, b := w.member(w.orgA, w.propA, "owner"), w.member(w.orgA, w.propA, "manager")

	codes := make([]int, 2)
	var wg sync.WaitGroup
	for i, p := range []*person{a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = p.call("POST", "/api/suggestions/"+id.String()+"/approve", nil)
		}()
	}
	wg.Wait()
	if codes[0]+codes[1] != 200+409 || len(w.h.approved) != 1 {
		t.Fatalf("codes %v, handler calls %d", codes, len(w.h.approved))
	}
}

func TestAFailingHandlerLeavesTheSuggestionOpen(t *testing.T) {
	w := newWorld(t)
	w.h.fail = true
	id := w.add(suggest.Input{Title: "x"})
	owner := w.member(w.orgA, w.propA, "owner")

	if code, _ := owner.call("POST", "/api/suggestions/"+id.String()+"/approve", nil); code != 500 {
		t.Fatalf("status %d, want 500", code)
	}
	if w.state(id) != "open" || w.audited("suggestion.approved", id) != 0 {
		t.Fatalf("state %s", w.state(id))
	}
}

func TestOnlyOwnerManagerAndRevenueCanUseSuggestions(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "x"})
	for role, want := range map[string]int{"owner": 200, "manager": 200, "revenue": 200, "front_desk": 403, "housekeeping": 403} {
		p := w.member(w.orgA, w.propA, role)
		if code, _ := p.call("GET", "/api/suggestions", nil); code != want {
			t.Errorf("%s lists: %d, want %d", role, code, want)
		}
		if role != "owner" && role != "manager" && role != "revenue" {
			for _, path := range []string{"/approve", "/reject", "/undo"} {
				if code, _ := p.call("POST", "/api/suggestions/"+id.String()+path, nil); code != 403 {
					t.Errorf("%s %s: %d, want 403", role, path, code)
				}
			}
			if code, _ := p.call("POST", "/api/suggestions/approve-safe", map[string]any{"ids": []uuid.UUID{id}}); code != 403 {
				t.Errorf("%s batch: %d, want 403", role, code)
			}
		}
	}
	if w.state(id) != "open" {
		t.Fatalf("a refused role changed the suggestion: %s", w.state(id))
	}
}

func TestAnotherOrganizationCannotSeeOrDecideSuggestions(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "x"})
	other := w.member(w.orgB, w.propB, "owner")

	if _, b := other.call("GET", "/api/suggestions", nil); string(bytes.TrimSpace(b)) != "[]" {
		t.Fatalf("org B sees %s", b)
	}
	if code, _ := other.call("POST", "/api/suggestions/"+id.String()+"/approve", nil); code != 404 {
		t.Fatalf("org B approves: %d, want 404", code)
	}
	var n int
	must(t, db.WithOrg(ctx, w.pool, w.orgB, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from suggestion`).Scan(&n)
	}))
	if n != 0 || w.state(id) != "open" {
		t.Fatalf("row level security leaked %d rows", n)
	}
}

func TestRevenueCannotApproveARiskyOneButOwnerCan(t *testing.T) {
	w := newWorld(t)
	id := w.add(suggest.Input{Title: "risky", Risk: "check"})
	rev := w.member(w.orgA, w.propA, "revenue")
	if code, b := rev.call("POST", "/api/suggestions/"+id.String()+"/approve", nil); code != 403 || !bytes.Contains(b, []byte("needs_person")) || w.state(id) != "open" {
		t.Fatalf("revenue: %d %s %s", code, b, w.state(id))
	}
	safe := w.add(suggest.Input{Title: "safe"})
	if code, b := rev.call("POST", "/api/suggestions/"+safe.String()+"/approve", nil); code != 200 {
		t.Fatalf("revenue approves a safe one: %d %s", code, b)
	}
	if code, b := w.member(w.orgA, w.propA, "manager").call("POST", "/api/suggestions/"+id.String()+"/approve", nil); code != 200 {
		t.Fatalf("manager: %d %s", code, b)
	}
}

func TestAStaleEngineAnswerIsA409AndLeavesTheSuggestionOpen(t *testing.T) {
	w := newWorld(t)
	w.h.stale = true
	id := w.add(suggest.Input{Title: "x"})
	code, b := w.member(w.orgA, w.propA, "owner").call("POST", "/api/suggestions/"+id.String()+"/approve", nil)
	if code != 409 || !bytes.Contains(b, []byte("stale")) || w.state(id) != "open" {
		t.Fatalf("%d %s %s", code, b, w.state(id))
	}
}
