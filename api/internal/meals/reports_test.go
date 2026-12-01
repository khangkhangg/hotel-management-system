package meals_test

import (
	"encoding/csv"
	"fmt"
	"strings"
	"testing"
	"time"
)

const reportURL = "/api/meals/reports?from=2026-12-01&to=2026-12-02"

func TestCountedAndAsBookedAreReportedApart(t *testing.T) {
	h, cook, _, _ := newServing(t)
	h.close(cook, "counted", 6, 3, 2).Want(t, 204)
	h.w.Now = h.w.Now.Add(29 * time.Hour) // Dec 2, 12:00
	cook = h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	cook.Do("POST", "/api/meals/close", &h.w.A1, `{"date":"2026-12-02","slot":"breakfast","kind":"as_booked"}`).Want(t, 204)

	// 3 meals of Dec 1 have passed and 1 meal of today is closed
	body := manager.Do("GET", reportURL, &h.w.A1, "").Want(t, 200).Body
	wantAll(t, body, `"meals":4,"closed":2,"counted":1,"asBooked":1`, `"date":"2026-12-01","slot":"breakfast","dish":"Pho bo","portions":`)
}

func TestRevenueRoleGets403OnFoodLogs(t *testing.T) {
	h := newMealHotel(t)
	for _, role := range []string{"revenue", "kitchen", "front_desk", "housekeeping"} {
		p := h.w.Member(h.w.OrgA, &h.w.A1, role)
		p.Do("GET", reportURL, &h.w.A1, "").Want(t, 403)
		p.Do("GET", "/api/meals/reports.csv?view=spending&from=2026-12-01&to=2026-12-02", &h.w.A1, "").Want(t, 403)
	}
}

func TestFoodLogsListPurchasesAndApprovals(t *testing.T) {
	s := shopHotel(t)
	id := s.send(t, s.cook)
	decide(s.w, s.owner, id, "reject", "=1+1").Want(t, 204)

	url := "?from=2026-11-01&to=2026-11-30"
	body := s.owner.Do("GET", "/api/meals/reports"+url, &s.w.A1, "").Want(t, 200).Body
	wantAll(t, body, `"currency":`, `"paidOn":"2026-11-20","buyer":"Hoa","total":93000,"lines":0`,
		`"kind":"purchase","status":"rejected","approver":"owner"`, `"reason":"=1+1"`, `"total":11400`)

	out := s.owner.Do("GET", "/api/meals/reports.csv"+url+"&view=spending", &s.w.A1, "").Want(t, 200).Body
	wantAll(t, out, "purchase,2026-11-20", "930.00", "request,2026-11-30", "114.00", "'=1+1")
}

func TestFoodCSVStopsSpreadsheetFormulas(t *testing.T) {
	h, cook, _, _ := newServing(t)
	h.close(cook, "counted", 6, 3, 2).Want(t, 204)
	h.one(t, `with d as (update dish set name = '=HYPERLINK("x")' where id = $1 returning 1) select count(*)::text from d`, h.pho)
	h.one(t, `with u as (update app_user set name = '@SUM(A1)' where id = $1 returning 1) select count(*)::text from u`, cook.ID)
	h.one(t, `with p as (insert into purchase (id, organization_id, property_id, paid_on, buyer, reason, total, idempotency_key, recorded_by, created_at)
		select gen_random_uuid(), $1, $2, '2026-12-01', '+Hoa', '-2+3', 500, 'k', $3, now() returning 1) select count(*)::text from p`, h.w.OrgA, h.w.A1, cook.ID)
	owner := h.owner
	for view, parts := range map[string][]string{"meals": {"'=HYPERLINK", "'@SUM"}, "spending": {"'+Hoa", "'-2+3"}} {
		out := owner.Do("GET", fmt.Sprintf("/api/meals/reports.csv?from=2026-12-01&to=2026-12-02&view=%s", view), &h.w.A1, "").Want(t, 200).Body
		wantAll(t, out, parts...)
		rows, err := csv.NewReader(strings.NewReader(out)).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			for _, cell := range row {
				if cell != "" && strings.ContainsRune("=+-@", rune(cell[0])) {
					t.Errorf("%s: cell %q would run as a formula", view, cell)
				}
			}
		}
	}
}
