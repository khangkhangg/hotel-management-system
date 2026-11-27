package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"hotelpms/api/internal/schedule"
	"hotelpms/api/internal/testkit"
)

func TestTheDemoScheduleMatchesTheDesignFacts(t *testing.T) {
	w := testkit.New(t, schedule.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	today := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC) // a Friday: next week starts Mon 30 Nov
	for range 2 {
		testkit.Must(t, populateSchedule(testkit.Ctx, w.Pool, w.OrgA, w.A1, today))
	}
	r := owner.Do("GET", "/api/schedule/week?start=2026-11-30", &w.A1, "").Want(t, http.StatusOK)
	var v struct {
		BudgetMinutes, PlannedMinutes int
		NightOnCall                   string
		People                        []struct {
			Name    string
			AtLimit bool
		}
		Cover map[string]map[string]schedule.Cover
	}
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &v))
	if v.BudgetMinutes != 295*60 || v.PlannedMinutes != 277*60 || len(v.People) != 8 || v.NightOnCall != "Mai Pham" {
		t.Fatalf("budget %d planned %d people %d", v.BudgetMinutes, v.PlannedMinutes, len(v.People))
	}
	hk := func(d string) schedule.Cover { return v.Cover[d][schedule.Housekeeping] }
	if hk("2026-12-01").Status != "extra" || hk("2026-12-03").Status != "leave" || hk("2026-12-05").Status != "short" || hk("2026-12-04").Status != "ok" {
		t.Fatalf("tue %s thu %s fri %s sat %s", hk("2026-12-01").Status, hk("2026-12-03").Status, hk("2026-12-04").Status, hk("2026-12-05").Status)
	}
	for d, c := range v.Cover {
		if c[schedule.FrontDesk].Status == "short" {
			t.Fatalf("front desk short on %s", d)
		}
	}
	for _, p := range v.People {
		if p.AtLimit != (p.Name == "Daniel Tran") {
			t.Fatalf("%s at limit %v", p.Name, p.AtLimit)
		}
	}
}
