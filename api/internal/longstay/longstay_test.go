package longstay_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/rules"
	"hotelpms/api/internal/testkit"
)

type rulesOut struct {
	Pack     string           `json:"pack"`
	Values   longstay.RuleSet `json:"values"`
	Defaults longstay.RuleSet `json:"defaults"`
	Changed  []string         `json:"changed"`
}

func read[T any](t *testing.T, p *testkit.Person, prop uuid.UUID, path string) (out T) {
	t.Helper()
	body := p.Do("GET", path, &prop, "").Want(t, 200).Body
	testkit.Must(t, json.Unmarshal([]byte(body), &out))
	return out
}

func setCountry(t *testing.T, w *testkit.World, country string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into hotel_rules (property_id, organization_id, country, vat_percent) values ($1, $2, $3, 0)`, w.A1, w.OrgA, country)
		return err
	}))
}

func TestUnknownCountryUsesTheGenericPackAndCanSave(t *testing.T) {
	w := testkit.New(t, longstay.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	setCountry(t, w, "ZZ")

	got := read[rulesOut](t, owner, w.A1, "/api/long-stay/rules")
	v := got.Values
	if got.Pack != "generic" || v.MinNights != 28 || v.MaxNights != 365 || v.NoticeDays != 30 || v.GraceDays != 5 || v.LateFeeFlat != 0 || len(got.Changed) != 0 {
		t.Fatalf("generic pack: %+v", got)
	}
	if !reflect.DeepEqual(v.WaiveRoles, []access.Role{access.Owner}) || !reflect.DeepEqual(v.ReadingRoles, []access.Role{access.Housekeeping, access.Manager, access.Owner}) {
		t.Fatalf("roles: %+v", v)
	}
	if !reflect.DeepEqual(v.DepositUseRoles, []access.Role{access.FrontDesk, access.Manager, access.Owner}) || !reflect.DeepEqual(v.DepositDamageRoles, []access.Role{access.Manager, access.Owner}) {
		t.Fatalf("deposit roles: %+v %+v", v.DepositUseRoles, v.DepositDamageRoles)
	}
	owner.Do("PUT", "/api/long-stay/rules", &w.A1, `{"graceDays":9}`).Want(t, 204)
}

func TestAChangedValueSurvivesAPackDefault(t *testing.T) {
	w := testkit.New(t, longstay.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	// The same value as the pack is not a change.
	owner.Do("PUT", "/api/long-stay/rules", &w.A1, `{"graceDays":9,"noticeDays":30}`).Want(t, 204)
	setCountry(t, w, "US")

	got := read[rulesOut](t, owner, w.A1, "/api/long-stay/rules")
	if got.Pack != "US" || got.Values.GraceDays != 9 || got.Defaults.GraceDays != 5 || got.Values.LateFeeFlat != 2500 || !reflect.DeepEqual(got.Changed, []string{"graceDays"}) {
		t.Fatalf("%+v", got)
	}
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		r, err := longstay.Rules(testkit.Ctx, tx, w.A1)
		if r.GraceDays != 9 || r.Pack != "US" || !r.Changed["graceDays"] || r.Changed["noticeDays"] {
			t.Fatalf("Rules(): %+v", r)
		}
		return err
	}))

	owner.Do("PUT", "/api/long-stay/rules", &w.A1, `{"graceDays":null}`).Want(t, 204)
	if got = read[rulesOut](t, owner, w.A1, "/api/long-stay/rules"); got.Values.GraceDays != 5 || len(got.Changed) != 0 {
		t.Fatalf("after reset: %+v", got)
	}
}

func TestOnlyOwnerOrManagerReadsAndWritesLongStayRules(t *testing.T) {
	w := testkit.New(t, longstay.Mount)
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	for _, role := range []string{"front_desk", "revenue", "housekeeping"} {
		p := w.Member(w.OrgA, &w.A1, role)
		p.Do("GET", "/api/long-stay/rules", &w.A1, "").Want(t, 403)
		p.Do("PUT", "/api/long-stay/rules", &w.A1, `{"graceDays":9}`).Want(t, 403)
		p.Do("GET", "/api/long-stay/tax-rules", &w.A1, "").Want(t, 403)
		p.Do("POST", "/api/long-stay/tax-rules", &w.A1, `{}`).Want(t, 403)
		p.Do("PUT", "/api/long-stay/tax-rules/us-texas", &w.A1, `{}`).Want(t, 403)
	}
	mgr.Do("PUT", "/api/long-stay/rules", &w.A1, `{"graceDays":9,"waiveRoles":["owner"]}`).Want(t, 204)
	// A manager cannot give themselves the right to waive a late fee.
	mgr.Do("PUT", "/api/long-stay/rules", &w.A1, `{"waiveRoles":["manager","owner"]}`).Want(t, 403)

	other := w.Member(w.OrgB, nil, "owner")
	if got := read[rulesOut](t, other, w.B1, "/api/long-stay/rules"); got.Values.GraceDays != 5 {
		t.Fatalf("org B sees org A rules: %+v", got)
	}
	other.Do("GET", "/api/long-stay/rules", &w.A1, "").Want(t, 403)
}

func TestBadLongStayRulesAreRefused(t *testing.T) {
	w := testkit.New(t, longstay.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	for _, body := range []string{
		`{"nope":1}`, `{"minNights":0}`, `{"maxNights":366}`, `{"maxNights":20}`, `{"graceDays":-1}`, `{"graceDays":"5"}`,
		`{"lateFeeFlat":-1}`, `{"lateFeePercent":101}`, `{"partPeriodPrice":"free"}`, `{"lateCancelCost":"x"}`,
		`{"waiveRoles":[]}`, `{"waiveRoles":["housekeeping"]}`, `{"depositUseRoles":[]}`, `{"depositDamageRoles":["housekeeping"]}`, `{"readingRoles":["front_desk"]}`, `{"readingRoles":["owner","owner"]}`,
		`{"depositCovers":""}`,
	} {
		if r := owner.Do("PUT", "/api/long-stay/rules", &w.A1, body); r.Status != 400 {
			t.Errorf("%s: status %d %s", body, r.Status, r.Body)
		}
	}
}

func taxRules(t *testing.T, p *testkit.Person, prop uuid.UUID) map[string]longstay.TaxRule {
	t.Helper()
	got := read[struct {
		Rules []longstay.TaxRule `json:"rules"`
	}](t, p, prop, "/api/long-stay/tax-rules")
	byID := map[string]longstay.TaxRule{}
	for _, r := range got.Rules {
		byID[r.ID] = r
	}
	return byID
}

const texas = `{"country":"US","region":"Texas","taxName":"Hotel occupancy tax","threshold":30,"unit":"nights","effect":"exempt","agreement":true,"refund":false,"active":true}`

func TestSeededTaxRowsAreUnverifiedAndOff(t *testing.T) {
	w := testkit.New(t, longstay.Mount)
	all := taxRules(t, w.Member(w.OrgA, nil, "owner"), w.A1)
	if len(all) != 7 {
		t.Fatalf("want 7 seeded rows, got %d", len(all))
	}
	for id, r := range all {
		if r.Verified || r.Active || !r.Seeded || r.Changed || r.Source == "" {
			t.Errorf("%s: %+v", id, r)
		}
	}
}

func TestOwnerOrManagerManagesTaxRules(t *testing.T) {
	w := testkit.New(t, longstay.Mount)
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	mgr.Do("PUT", "/api/long-stay/tax-rules/us-texas", &w.A1, texas).Want(t, 204)
	got := taxRules(t, mgr, w.A1)["us-texas"]
	if !got.Active || got.ActiveFrom == nil || *got.ActiveFrom != "2026-11-23" || got.Changed || got.Verified {
		t.Fatalf("switched on: %+v", got)
	}

	// A second active rule for the same place and tax is refused.
	own := strings.Replace(texas, `"threshold":30`, `"threshold":60`, 1)
	mgr.Do("POST", "/api/long-stay/tax-rules", &w.A1, own).Want(t, 409, "already_on")
	made := mgr.Do("POST", "/api/long-stay/tax-rules", &w.A1, strings.Replace(own, `"active":true`, `"active":false`, 1)).Want(t, 201)
	var id struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(made.Body), &id))
	mgr.Do("PUT", "/api/long-stay/tax-rules/"+id.ID, &w.A1, own).Want(t, 409, "already_on")

	// A changed seeded row stays in place and can go back to the seed values.
	mgr.Do("PUT", "/api/long-stay/tax-rules/us-texas", &w.A1, own).Want(t, 204)
	if got = taxRules(t, mgr, w.A1)["us-texas"]; !got.Changed || got.Threshold != 60 || got.Source == "" {
		t.Fatalf("changed: %+v", got)
	}
	mgr.Do("PUT", "/api/long-stay/tax-rules/us-texas", &w.A1, `{"useSeed":true}`).Want(t, 204)
	if got = taxRules(t, mgr, w.A1)["us-texas"]; got.Changed || got.Threshold != 30 || !got.Active {
		t.Fatalf("seed values: %+v", got)
	}

	for _, bad := range []string{`{}`, strings.Replace(texas, "US", "usa", 1), strings.Replace(texas, `30`, `0`, 1), strings.Replace(texas, "nights", "years", 1), strings.Replace(texas, "exempt", "free", 1)} {
		mgr.Do("POST", "/api/long-stay/tax-rules", &w.A1, bad).Want(t, 400)
	}
	mgr.Do("PUT", "/api/long-stay/tax-rules/"+uuid.NewString(), &w.A1, texas).Want(t, 404)
	mgr.Do("PUT", "/api/long-stay/tax-rules/nope", &w.A1, texas).Want(t, 404)

	other := w.Member(w.OrgB, nil, "owner")
	if all := taxRules(t, other, w.B1); len(all) != 7 || all["us-texas"].Active {
		t.Fatalf("org B sees org A tax rules: %+v", all)
	}
	other.Do("PUT", "/api/long-stay/tax-rules/"+id.ID, &w.B1, texas).Want(t, 404)
}

func TestTaxRulesForAPlace(t *testing.T) {
	w := testkit.New(t, longstay.Mount)
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		none, err := longstay.TaxRules(testkit.Ctx, tx, "US", "")
		if err != nil || len(none) != 0 {
			t.Fatalf("with no region only country-wide rows apply: %+v %v", none, err)
		}
		tx1, err := longstay.TaxRules(testkit.Ctx, tx, "US", "texas")
		if err != nil || len(tx1) != 1 || tx1[0].ID != "us-texas" {
			t.Fatalf("Texas: %+v", tx1)
		}
		uk, err := longstay.TaxRules(testkit.Ctx, tx, "GB", "London")
		if len(uk) != 1 || uk[0].Effect != "reduced" || uk[0].Threshold != 28 {
			t.Fatalf("UK: %+v", uk)
		}
		return err
	}))
}

func TestSavingACountryInHotelRulesAppliesItsPack(t *testing.T) {
	w := testkit.New(t, rules.Mount, longstay.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"US","vatPercent":0,"region":"Texas"}`).Want(t, 204)
	if got := read[rulesOut](t, owner, w.A1, "/api/long-stay/rules"); got.Pack != "US" {
		t.Fatalf("pack after choosing the US: %+v", got)
	}
	owner.Do("GET", "/api/long-stay/tax-rules", &w.A1, "").Want(t, 200, `"country":"US"`, `"id":"us-texas"`)
}

func TestHotelRulesKeepAnOptionalRegion(t *testing.T) {
	w := testkit.New(t, rules.Mount, longstay.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":8,"region":" Da Nang "}`).Want(t, 204)
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":10}`).Want(t, 204)
	owner.Do("GET", "/api/rules", &w.A1, "").Want(t, 200, `"region":"Da Nang"`)
	owner.Do("GET", "/api/long-stay/tax-rules", &w.A1, "").Want(t, 200, `"country":"VN"`, `"region":"Da Nang"`)
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":10,"region":"`+strings.Repeat("x", 81)+`"}`).Want(t, 400)
}
