package channelpricing_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/channelpricing"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

const good = `{"name":"Booking.com","kind":"booking_site","priceRuleKind":"percent","priceRuleValue":1200,"commissionBp":1800,"allotmentPerNight":4,"active":true,"validFrom":"2026-12-01","validTo":"2026-12-31"}`

type row struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Quote *struct {
		Guest, Commission, Kept int64
	} `json:"quote"`
}

func world(t *testing.T) *testkit.World { return testkit.New(t, channelpricing.Mount) }

// member is a person at property A1; an owner belongs to the whole organization.
func member(w *testkit.World, role string) *testkit.Person {
	if role == "owner" {
		return w.Member(w.OrgA, nil, role)
	}
	return w.Member(w.OrgA, &w.A1, role)
}

func list(t *testing.T, p *testkit.Person, prop *uuid.UUID, query string) []row {
	t.Helper()
	r := p.Do("GET", "/api/sales-channels"+query, prop, "").Want(t, 200)
	var out []row
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	return out
}

func TestOnlyOwnerAndManagerCanOpenOrChangeChannels(t *testing.T) {
	w := world(t)
	for _, role := range []string{"front_desk", "housekeeping", "revenue"} {
		p := member(w, role)
		p.Do("GET", "/api/sales-channels", &w.A1, "").Want(t, 403)
		p.Do("POST", "/api/sales-channels", &w.A1, good).Want(t, 403)
		p.Do("GET", "/api/sales-channels/quote?base=1000", &w.A1, "").Want(t, 403)
	}
	for _, role := range []string{"owner", "manager"} {
		p := member(w, role)
		p.Do("POST", "/api/sales-channels", &w.A1, strings.Replace(good, "Booking.com", "Seller "+role, 1)).Want(t, 201)
	}
}

func TestOwnerAddsChangesAndRemovesAChannelAndTheLadderShowsTheEffect(t *testing.T) {
	w := world(t)
	o := w.Member(w.OrgA, nil, "owner")
	o.Do("POST", "/api/sales-channels", &w.A1, good).Want(t, 201)
	rows := list(t, o, &w.A1, "?base=1000000")
	if len(rows) != 1 || rows[0].Name != "Booking.com" || rows[0].Quote == nil || rows[0].Quote.Guest != 1120000 || rows[0].Quote.Commission != 201600 || rows[0].Quote.Kept != 918400 {
		t.Fatalf("ladder row: %+v", rows)
	}
	if list(t, o, &w.A1, "")[0].Quote != nil {
		t.Error("a quote was made with no base price")
	}
	o.Do("PUT", "/api/sales-channels/"+rows[0].ID, &w.A1, strings.Replace(good, `"active":true`, `"active":false`, 1)).Want(t, 200)
	o.Do("DELETE", "/api/sales-channels/"+rows[0].ID, &w.A1, "").Want(t, 204)
	if n := len(list(t, o, &w.A1, "")); n != 0 {
		t.Errorf("%d channels left after delete", n)
	}
	o.Do("DELETE", "/api/sales-channels/"+rows[0].ID, &w.A1, "").Want(t, 404)
}

func TestAQuoteWorksBeforeTheChannelIsSaved(t *testing.T) {
	w := world(t)
	m := w.Member(w.OrgA, &w.A1, "manager")
	r := m.Do("GET", "/api/sales-channels/quote?base=12345&kind=percent&value=1200&commissionBp=1800", &w.A1, "").Want(t, 200)
	var q struct{ Guest, Commission, Kept int64 }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &q))
	if q.Guest != 13826 || q.Commission != 2489 || q.Kept != 11337 {
		t.Errorf("quote %+v", q)
	}
	m.Do("GET", "/api/sales-channels/quote?base=12345&kind=percent&value=-5&commissionBp=0", &w.A1, "").Want(t, 400)
}

func TestTheServerRefusesBadChannels(t *testing.T) {
	w := world(t)
	o := w.Member(w.OrgA, nil, "owner")
	for name, body := range map[string]string{
		"blank name":    strings.Replace(good, "Booking.com", " ", 1),
		"negative rule": strings.Replace(good, "1200", "-1", 1),
		"rule over 100": strings.Replace(good, "1200", "10001", 1),
		"commission":    strings.Replace(good, "1800", "10001", 1),
		"bad date":      strings.Replace(good, "2026-12-01", "tomorrow", 1),
		"not json":      "{",
	} {
		if r := o.Do("POST", "/api/sales-channels", &w.A1, body); r.Status != 400 {
			t.Errorf("%s: status %d", name, r.Status)
		}
	}
	if n := len(list(t, o, &w.A1, "")); n != 0 {
		t.Errorf("%d bad channels were saved", n)
	}
}

func TestChannelsOfOneOrganizationAreInvisibleToAnother(t *testing.T) {
	w := world(t)
	a := w.Member(w.OrgA, nil, "owner")
	a.Do("POST", "/api/sales-channels", &w.A1, good).Want(t, 201)
	id := list(t, a, &w.A1, "")[0].ID
	b := w.Member(w.OrgB, nil, "owner")
	if n := len(list(t, b, &w.B1, "")); n != 0 {
		t.Errorf("org B reads %d channels of org A", n)
	}
	b.Do("PUT", "/api/sales-channels/"+id, &w.B1, good).Want(t, 404)
	b.Do("DELETE", "/api/sales-channels/"+id, &w.B1, "").Want(t, 404)
	// The database itself refuses, not only the handler.
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgB, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(testkit.Ctx, `select count(*) from sales_channel`).Scan(&n); err != nil || n != 0 {
			return fmt.Errorf("org B sees %d rows, err %v", n, err)
		}
		return nil
	}))
	err := db.WithOrg(testkit.Ctx, w.Pool, w.OrgB, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into sales_channel (id, organization_id, property_id, name, kind, price_rule_kind, price_rule_value, commission_bp)
			values ($1, $2, $3, 'x', 'other', 'percent', 0, 0)`, uuid.New(), w.OrgA, w.A1)
		return err
	})
	if err == nil {
		t.Error("org B wrote a row for org A")
	}
}
