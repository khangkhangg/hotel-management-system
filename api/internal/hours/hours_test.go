package hours_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/hours"
	"hotelpms/api/internal/profit"
	"hotelpms/api/internal/testkit"
)

func day(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }

func in(t *testing.T, w *testkit.World, org uuid.UUID, f func(pgx.Tx) error) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, org, f))
}

func minutes(t *testing.T, w *testkit.World, org, prop uuid.UUID, from, to string, clocked bool) map[uuid.UUID]int64 {
	t.Helper()
	var m map[uuid.UUID]int64
	in(t, w, org, func(tx pgx.Tx) (err error) {
		m, err = hours.Source{}.Minutes(testkit.Ctx, tx, prop, day(from), day(to), clocked)
		return
	})
	return m
}

func clock(t *testing.T, w *testkit.World, org, prop, user uuid.UUID, start, end string, breakSec int) {
	in(t, w, org, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into duty_shift (id, organization_id, property_id, user_id, started_at, planned_end, break_seconds, ended_at, end_kind)
			values (gen_random_uuid(), $1, $2, $3, $4::timestamptz, $5::timestamptz, $6, $5::timestamptz, 'manual')`, org, prop, user, start, end, breakSec)
		return err
	})
}

func publish(t *testing.T, w *testkit.World, org, prop, by uuid.UUID, week string, shifts string) {
	in(t, w, org, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into schedule_week (organization_id, property_id, week_start, published_at, published_by, shifts)
			values ($1, $2, $3::date, now(), $4, $5::jsonb)`, org, prop, week, by, shifts)
		return err
	})
}

func TestClockedMinutesTakeOffBreaksAndKeepToTheDays(t *testing.T) {
	w := testkit.New(t)
	u := w.Member(w.OrgA, &w.A1, "front_desk").ID
	clock(t, w, w.OrgA, w.A1, u, "2026-11-20T08:00:00Z", "2026-11-20T16:00:00Z", 1800) // 450
	clock(t, w, w.OrgA, w.A1, u, "2026-11-22T08:00:00Z", "2026-11-22T10:00:00Z", 0)    // 120, in range
	clock(t, w, w.OrgA, w.A1, u, "2026-11-23T08:00:00Z", "2026-11-23T10:00:00Z", 0)    // out of range
	if got := minutes(t, w, w.OrgA, w.A1, "2026-11-20", "2026-11-22", true)[u]; got != 570 {
		t.Fatalf("clocked minutes = %d, want 570", got)
	}
}

func TestPlannedMinutesCountPublishedShiftsOnly(t *testing.T) {
	w := testkit.New(t)
	u := w.Member(w.OrgA, &w.A1, "front_desk").ID
	shifts := fmt.Sprintf(`[{"id":"%s","userId":"%s","day":"2026-11-24","start":480,"end":960,"team":"front_desk"},{"id":"%s","userId":null,"day":"2026-11-24","start":0,"end":600,"team":"front_desk"}]`,
		uuid.New(), u, uuid.New())
	publish(t, w, w.OrgA, w.A1, u, "2026-11-23", shifts) // 480; the open shift has nobody
	in(t, w, w.OrgA, func(tx pgx.Tx) error {             // a draft shift is not published
		_, err := tx.Exec(testkit.Ctx, `insert into schedule_shift (id, organization_id, property_id, user_id, day, start_minute, end_minute, team)
			values (gen_random_uuid(), $1, $2, $3, '2026-11-25', 0, 600, 'front_desk')`, w.OrgA, w.A1, u)
		return err
	})
	if got := minutes(t, w, w.OrgA, w.A1, "2026-11-23", "2026-11-29", false)[u]; got != 480 {
		t.Fatalf("planned minutes = %d, want 480", got)
	}
	if got := minutes(t, w, w.OrgA, w.A1, "2026-11-25", "2026-11-29", false)[u]; got != 0 {
		t.Fatalf("day outside range counted: %d", got)
	}
}

func TestOtherOrganizationSeesNoHours(t *testing.T) {
	w := testkit.New(t)
	u := w.Member(w.OrgA, &w.A1, "front_desk").ID
	clock(t, w, w.OrgA, w.A1, u, "2026-11-20T08:00:00Z", "2026-11-20T16:00:00Z", 0)
	publish(t, w, w.OrgA, w.A1, u, "2026-11-23", fmt.Sprintf(`[{"id":"%s","userId":"%s","day":"2026-11-24","start":0,"end":60,"team":"front_desk"}]`, uuid.New(), u))
	for _, c := range []bool{true, false} {
		if m := minutes(t, w, w.OrgB, w.A1, "2026-11-01", "2026-12-31", c); len(m) != 0 {
			t.Fatalf("org B read org A hours (clocked=%v): %v", c, m)
		}
		if m := minutes(t, w, w.OrgA, w.A1, "2026-11-01", "2026-12-31", c); len(m) != 1 {
			t.Fatalf("org A lost its own hours (clocked=%v): %v", c, m)
		}
	}
}

func TestProfitReportUsesHoursAndPayStaysWithOwner(t *testing.T) {
	w := testkit.New(t, profit.Mount(hours.Source{}))
	o := w.Member(w.OrgA, nil, "owner")
	m := w.Member(w.OrgA, &w.A1, "manager")
	staff := w.Member(w.OrgA, &w.A1, "front_desk").ID
	clock(t, w, w.OrgA, w.A1, staff, "2026-11-20T08:00:00Z", "2026-11-20T10:00:00Z", 0) // 120 min
	o.Do("PUT", "/api/profit/setup", &w.A1, fmt.Sprintf(`{"payRates":[{"userId":"%s","rate":6000}]}`, staff)).Want(t, 200)
	r := o.Do("GET", "/api/profit/report?from=2026-11-20&to=2026-11-22", &w.A1, "").Want(t, 200)
	var out struct {
		Current struct {
			Staff    int64 `json:"staff"`
			HasStaff bool  `json:"hasStaff"`
		} `json:"current"`
	}
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	if !out.Current.HasStaff || out.Current.Staff != 12000 {
		t.Fatalf("owner staff cost = %+v, want 12000", out.Current)
	}
	for _, p := range []string{"/api/profit/report?from=2026-11-20&to=2026-11-22", "/api/profit/setup"} {
		b := m.Do("GET", p, &w.A1, "").Want(t, 403).Body
		if strings.Contains(b, "12000") || strings.Contains(b, "6000") || strings.Contains(b, "rate") {
			t.Fatalf("manager response carries pay: %s", b)
		}
	}
}
