package demo_test

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demo"
	"hotelpms/api/internal/demoseed"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/testkit"
)

func TestGuardBlocksWhatCouldHarmOthersForDemoSessionsOnly(t *testing.T) {
	w, srv, _ := server(t, true)
	res, _ := call(srv, "POST", "/api/demo/login", `{"role":"owner"}`, "")
	demoSid := sid(res)
	real := w.Member(w.OrgA, nil, "owner")
	realCookie := newCookie(real.Session)
	for _, c := range []struct{ method, path, body, ctype string }{
		{"POST", "/api/staff/invites", `{"email":"x@y.com","role":"manager"}`, ""},
		{"POST", "/api/staff/00000000-0000-0000-0000-000000000001/reset-sign-in", `{}`, ""},
		{"POST", "/api/password-reset", `{"email":"owner@riverside.invalid"}`, ""},
		{"GET", "/api/admin/organizations", ``, ""},
		{"POST", "/api/admin/organizations", `{}`, ""},
		{"DELETE", "/api/organizations/00000000-0000-0000-0000-000000000001", ``, ""},
		{"PUT", "/api/channel", `{"provider":"channex","secretSetting":"STRIPE_SECRET_KEY"}`, ""},
		{"PUT", "/api/invoice-provider", `{"baseUrl":"https://example.org/hook"}`, ""},
		{"PATCH", "/api/staff/00000000-0000-0000-0000-000000000001", `{"email":"someone@else.com"}`, ""},
	} {
		res, body := callAs(srv, c.method, c.path, c.body, "application/json", demoSid)
		if res.StatusCode != 403 || !strings.Contains(body, "demo_blocked") {
			t.Errorf("demo %s %s: %d %s, want 403 demo_blocked", c.method, c.path, res.StatusCode, body)
		}
		if c.path != "/api/admin/organizations" {
			res, body = callAs(srv, c.method, c.path, c.body, "application/json", realCookie)
			if strings.Contains(body, "demo_blocked") {
				t.Errorf("a real session is blocked on %s %s: %s", c.method, c.path, body)
			}
		}
	}
}

func TestGuardLimitsUploadsToSmallPictures(t *testing.T) {
	_, srv, _ := server(t, true)
	res, _ := call(srv, "POST", "/api/demo/login", `{"role":"manager"}`, "")
	c := sid(res)
	big := strings.Repeat("a", 3<<20)
	for _, u := range []struct {
		ctype, body string
		want        int
	}{
		{"text/csv", "a,b\n1,2\n", 415},
		{"application/pdf", "%PDF", 415},
		{"multipart/form-data; boundary=x", "--x--", 415},
		{"image/png", big, 413},
		{"application/json", big + big, 413},
	} {
		res, body := callAs(srv, "POST", "/api/site/photos", u.body, u.ctype, c)
		if res.StatusCode != u.want || !strings.Contains(body, "demo_blocked") {
			t.Errorf("%s: %d %.80s, want %d demo_blocked", u.ctype, res.StatusCode, body, u.want)
		}
	}
	res2, body := callAs(srv, "POST", "/api/site/photos", `{"kind":"gallery","data":"AAAA"}`, "application/json", c)
	if strings.Contains(body, "demo_blocked") {
		t.Errorf("a small picture request was blocked (%d): %s", res2.StatusCode, body)
	}
}

func TestStatusSaysWhoIsInTheDemo(t *testing.T) {
	w, srv, _ := server(t, true)
	res, _ := call(srv, "POST", "/api/demo/login", `{"role":"revenue"}`, "")
	if _, body := call(srv, "GET", "/api/demo/status", "", "", sid(res)); !strings.Contains(body, `"demo":true`) {
		t.Errorf("demo session: %s", body)
	}
	real := w.Member(w.OrgA, nil, "owner")
	if _, body := call(srv, "GET", "/api/demo/status", "", "", newCookie(real.Session)); !strings.Contains(body, `"demo":false`) {
		t.Errorf("real session: %s", body)
	}
	if _, body := call(srv, "GET", "/api/demo/status", "", ""); !strings.Contains(body, `"demo":false`) {
		t.Errorf("no session: %s", body)
	}
}

func TestMailToDemoPeopleIsDroppedAndOtherMailGoesOut(t *testing.T) {
	w := testkit.New(t)
	_, property, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	_ = property
	var guest string
	testkit.Must(t, db.WithoutOrg(ctx, w.Pool, func(tx pgx.Tx) error { return nil }))
	org, _, _ := demoseed.Accounts(ctx, w.Pool)
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select email from guest where email like '%@example.com' limit 1`).Scan(&guest)
	}))
	inner := mail.NewFake()
	s := demo.GuardMail(inner, w.Pool)
	for _, to := range []string{guest, "owner@riverside.invalid", "someone@example.org", "typed@nowhere.test"} {
		if err := s.Send(ctx, mail.Message{To: to, Subject: "x", Text: "y"}); err != nil {
			t.Errorf("send to %s: %v", to, err)
		}
	}
	if err := s.Send(ctx, mail.Message{To: "real.owner@gmail.com", Subject: "code", Text: "123456"}); err != nil {
		t.Fatal(err)
	}
	if sent := inner.Sent(); len(sent) != 1 || sent[0].To != "real.owner@gmail.com" {
		t.Errorf("sent %v; only the real address should go out", sent)
	}
}

func TestSessionsOfDemoPeopleEndAfterFourHours(t *testing.T) {
	w, srv, _ := server(t, true)
	call(srv, "POST", "/api/demo/login", `{"role":"owner"}`, "")
	real := w.Member(w.OrgA, nil, "owner")
	n, err := demo.ExpireSessions(ctx, w.Pool, time.Now().Add(demo.Lifetime+time.Minute))
	testkit.Must(t, err)
	var left int
	testkit.Must(t, db.WithoutOrg(ctx, w.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from session where user_id = $1`, real.ID).Scan(&left)
	}))
	if n != 1 || left != 1 {
		t.Errorf("expired %d demo sessions, real person has %d sessions; want 1 and 1", n, left)
	}
}

func TestNightlyResetPutsTheDemoBackAndLeavesOthersAlone(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	other := `select (select count(*) from property) + (select count(*) from membership) + (select count(*) from reservation) + (select count(*) from guest)`
	seed := `select (select count(*) from room_type) + (select count(*) from room) + (select count(*) from reservation) + (select count(*) from guest) + (select count(*) from extra) + (select count(*) from review) + (select count(*) from audit_log)`
	var nSeed, nOther, nOtherAfter int
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error { return tx.QueryRow(ctx, seed).Scan(&nSeed) }))
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error { return tx.QueryRow(ctx, other).Scan(&nOther) }))
	// A visitor makes a mess.
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update property set late_checkout_fee = 1`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into extra (id, organization_id, property_id, name, kind, unit, price, created_at) select gen_random_uuid(), organization_id, id, 'Junk', 'service', 'each', 5, now() from property`)
		return err
	}))
	testkit.Must(t, demo.Reset(ctx, w.Pool, w.Now))
	var nAfter, fee int
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select late_checkout_fee from property`).Scan(&fee); err != nil {
			return err
		}
		return tx.QueryRow(ctx, seed).Scan(&nAfter)
	}))
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error { return tx.QueryRow(ctx, other).Scan(&nOtherAfter) }))
	if fee != 300000 || nAfter < nSeed-5 || nAfter > nSeed+5 {
		t.Errorf("after the reset: late check-out fee %d (want 300000), rows %d (seed had %d)", fee, nAfter, nSeed)
	}
	if nOtherAfter != nOther {
		t.Errorf("another organization changed: %d rows, was %d", nOtherAfter, nOther)
	}
}

func TestDroppedDemoMailKeepsItsTextInTheLogSoATesterCanOpenTheLink(t *testing.T) {
	w := testkit.New(t)
	_, property, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	var guest string
	org, _, err := demoseed.Accounts(ctx, w.Pool)
	testkit.Must(t, err)
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select email from guest where email like '%@example.com' limit 1`).Scan(&guest)
	}))
	_ = property
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	s := demo.GuardMail(mail.NewFake(), w.Pool)
	testkit.Must(t, s.Send(ctx, mail.Message{To: guest, Subject: "Manage", Text: "open https://x.test/manage?token=abc"}))
	if !strings.Contains(buf.String(), "token=abc") {
		t.Fatalf("log has no mail text: %q", buf.String())
	}
}
