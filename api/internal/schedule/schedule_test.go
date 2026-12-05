package schedule_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/duty"
	"hotelpms/api/internal/schedule"
	"hotelpms/api/internal/testkit"
)

// The test clock is Mon 23 Nov 2026, so next week starts Mon 30 Nov.
const week = "2026-11-30"

type hotel struct {
	w                     *testkit.World
	owner, mgr, desk, rev *testkit.Person
	tuan, hoa, bao, lan   *testkit.Person
	stranger              *testkit.Person
}

func newHotel(t *testing.T) *hotel {
	w := testkit.New(t, schedule.Mount)
	h := &hotel{w: w, owner: w.Member(w.OrgA, nil, "owner")}
	h.mgr = w.Member(w.OrgA, &w.A1, "manager")
	h.desk = w.Member(w.OrgA, &w.A1, "front_desk")
	h.rev = w.Member(w.OrgA, &w.A1, "revenue")
	h.tuan = w.Member(w.OrgA, &w.A1, "housekeeping")
	h.hoa = w.Member(w.OrgA, &w.A1, "housekeeping")
	h.bao = w.Member(w.OrgA, &w.A1, "housekeeping")
	h.lan = h.desk
	h.stranger = w.Member(w.OrgB, nil, "owner")
	for _, p := range []struct {
		who  *testkit.Person
		body string
	}{
		{h.tuan, `{"team":"housekeeping","kind":"full","maxWeekMinutes":2880}`},
		{h.hoa, `{"team":"housekeeping","kind":"full","maxWeekMinutes":2880}`},
		{h.bao, `{"team":"housekeeping","kind":"part","maxWeekMinutes":1920}`},
		{h.lan, `{"team":"front_desk","kind":"full","maxWeekMinutes":2880}`},
	} {
		h.mgr.Do("PUT", "/api/schedule/people/"+p.who.ID.String(), &w.A1, p.body).Want(t, http.StatusOK)
	}
	return h
}

func (h *hotel) shift(t *testing.T, p *testkit.Person, day string, from, to int, team string) schedule.Shift {
	t.Helper()
	r := h.mgr.Do("POST", "/api/schedule/shifts", &h.w.A1,
		fmt.Sprintf(`{"userId":%q,"day":%q,"start":%d,"end":%d,"team":%q}`, p.ID, day, from*60, to*60, team)).Want(t, http.StatusCreated)
	var out struct{ Shift schedule.Shift }
	decode(t, r.Body, &out)
	return out.Shift
}

func decode(t *testing.T, body string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), v); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
}

type weekView struct {
	Published      bool
	Changed        bool
	BudgetMinutes  int
	PlannedMinutes int
	NightOnCall    string
	People         []struct {
		UserID      uuid.UUID
		Name        string
		WeekMinutes int
		AtLimit     bool
	}
	Shifts []schedule.Shift
	Leave  []struct {
		ID     uuid.UUID
		UserID uuid.UUID
		State  string
	}
	Cover map[string]map[string]schedule.Cover
	Fixes []struct {
		Day, Team, Kind string
		Suggestion      *struct {
			UserID     uuid.UUID
			Start, End int
		}
	}
}

func (h *hotel) week(t *testing.T, p *testkit.Person) weekView {
	t.Helper()
	var v weekView
	decode(t, p.Do("GET", "/api/schedule/week?start="+week, &h.w.A1, "").Want(t, http.StatusOK).Body, &v)
	return v
}

func TestOnlyOwnersAndManagersPlanTheWeek(t *testing.T) {
	h := newHotel(t)
	for _, p := range []*testkit.Person{h.desk, h.rev, h.tuan} {
		p.Do("GET", "/api/schedule/week?start="+week, &h.w.A1, "").Want(t, http.StatusForbidden)
		p.Do("POST", "/api/schedule/shifts", &h.w.A1, `{}`).Want(t, http.StatusForbidden)
		p.Do("POST", "/api/schedule/publish?start="+week, &h.w.A1, "").Want(t, http.StatusForbidden)
	}
	h.owner.Do("GET", "/api/schedule/week?start="+week, &h.w.A1, "").Want(t, http.StatusOK)
	if r := h.stranger.Do("GET", "/api/schedule/week?start="+week, &h.w.A1, ""); r.Status == http.StatusOK {
		t.Fatalf("another organization's owner read the week: %s", r.Body)
	}
}

func TestAWeekMustStartOnMonday(t *testing.T) {
	h := newHotel(t)
	h.mgr.Do("GET", "/api/schedule/week?start=2026-12-01", &h.w.A1, "").Want(t, http.StatusBadRequest, "Monday")
}

func TestTheWeekShowsHoursBudgetAndCoverButNoPay(t *testing.T) {
	h := newHotel(t)
	h.mgr.Do("PUT", "/api/schedule/settings", &h.w.A1, fmt.Sprintf(`{"budgetMinutes":17700,"nightUserId":%q}`, h.lan.ID)).Want(t, http.StatusOK)
	h.mgr.Do("PUT", "/api/schedule/settings", &h.w.A1, fmt.Sprintf(`{"budgetMinutes":17700,"nightUserId":%q}`, h.rev.ID)).Want(t, http.StatusBadRequest)
	h.shift(t, h.tuan, "2026-12-05", 7, 15, schedule.Housekeeping)
	h.shift(t, h.hoa, "2026-12-05", 7, 15, schedule.Housekeeping)
	// Saturday needs 3 people all morning and a 4th at the turnover peak.
	h.mgr.Do("PUT", "/api/schedule/need", &h.w.A1, `{"day":"2026-12-05","team":"housekeeping","blocks":[{"start":420,"end":900,"people":2},{"start":660,"end":900,"people":1}]}`).Want(t, http.StatusOK)
	r := h.mgr.Do("GET", "/api/schedule/week?start="+week, &h.w.A1, "").Want(t, http.StatusOK)
	for _, word := range []string{"pay", "wage", "rate"} {
		if strings.Contains(strings.ToLower(r.Body), `"`+word) {
			t.Fatalf("the week names %q: %s", word, r.Body)
		}
	}
	var v weekView
	decode(t, r.Body, &v)
	if v.BudgetMinutes != 17700 || v.PlannedMinutes != 16*60 || v.Published || v.NightOnCall != "Person 3" {
		t.Fatalf("got %+v", v)
	}
	sat := v.Cover["2026-12-05"][schedule.Housekeeping]
	if sat.Status != "short" || sat.NeedMinutes != 20*60 || len(sat.Short) != 1 || sat.Short[0].Start != 11*60 {
		t.Fatalf("saturday %+v", sat)
	}
	// Bao is free that day with hours left, so the fix offers him the gap.
	found := false
	for _, f := range v.Fixes {
		if f.Day == "2026-12-05" && f.Team == schedule.Housekeeping && f.Kind == "short" {
			found = f.Suggestion != nil && f.Suggestion.UserID == h.bao.ID && f.Suggestion.Start == 11*60 && f.Suggestion.End == 15*60
		}
	}
	if !found {
		t.Fatalf("no fix offering Bao the gap: %+v", v.Fixes)
	}
	// With no bookings and no need set, a housekeeping day still needs one person and the desk one from 06 to 22.
	mon := v.Cover[week]
	if mon[schedule.Housekeeping].NeedMinutes != 8*60 || mon[schedule.FrontDesk].NeedMinutes != 16*60 {
		t.Fatalf("monday %+v", mon)
	}
}

func TestSavingAShiftWarnsButStillSaves(t *testing.T) {
	h := newHotel(t)
	h.shift(t, h.tuan, "2026-12-01", 14, 22, schedule.Housekeeping)
	r := h.mgr.Do("POST", "/api/schedule/shifts", &h.w.A1,
		fmt.Sprintf(`{"userId":%q,"day":"2026-12-02","start":360,"end":840,"team":"housekeeping"}`, h.tuan.ID)).Want(t, http.StatusCreated, `"rest"`)
	var out struct {
		Shift schedule.Shift
	}
	decode(t, r.Body, &out)
	h.mgr.Do("PUT", "/api/schedule/shifts/"+out.Shift.ID.String(), &h.w.A1,
		fmt.Sprintf(`{"userId":%q,"day":"2026-12-02","start":420,"end":660,"team":"housekeeping"}`, h.tuan.ID)).Want(t, http.StatusOK, `"end":660`)
	h.mgr.Do("POST", "/api/schedule/shifts", &h.w.A1, `{"day":"2026-12-02","start":900,"end":600,"team":"housekeeping"}`).Want(t, http.StatusBadRequest, "end")
	h.mgr.Do("POST", "/api/schedule/shifts", &h.w.A1,
		fmt.Sprintf(`{"userId":%q,"day":"2026-12-02","start":420,"end":900,"team":"housekeeping"}`, h.rev.ID)).Want(t, http.StatusBadRequest, "schedule")
	h.mgr.Do("DELETE", "/api/schedule/shifts/"+out.Shift.ID.String(), &h.w.A1, "").Want(t, http.StatusNoContent)
	if v := h.week(t, h.mgr); len(v.Shifts) != 1 {
		t.Fatalf("shifts %+v", v.Shifts)
	}
}

func TestStaffNeverSeeADraft(t *testing.T) {
	h := newHotel(t)
	h.shift(t, h.tuan, "2026-11-30", 7, 15, schedule.Housekeeping)
	h.tuan.Do("GET", "/api/schedule/mine?start="+week, &h.w.A1, "").Want(t, http.StatusOK, `"shifts":[]`)
	h.mgr.Do("POST", "/api/schedule/publish?start="+week, &h.w.A1, "").Want(t, http.StatusOK, `"people":1`)
	h.tuan.Do("GET", "/api/schedule/mine?start="+week, &h.w.A1, "").Want(t, http.StatusOK, `"start":420`)
	// A change after publishing stays in the draft until the week is published again.
	h.shift(t, h.tuan, "2026-12-01", 7, 15, schedule.Housekeeping)
	r := h.tuan.Do("GET", "/api/schedule/mine?start="+week, &h.w.A1, "").Want(t, http.StatusOK)
	if strings.Contains(r.Body, "2026-12-01") {
		t.Fatalf("a draft shift reached staff: %s", r.Body)
	}
	if v := h.week(t, h.mgr); !v.Published || !v.Changed {
		t.Fatalf("got %+v", v)
	}
	// Other people's shifts are not in anyone's own list.
	h.hoa.Do("GET", "/api/schedule/mine?start="+week, &h.w.A1, "").Want(t, http.StatusOK, `"shifts":[]`)
}

func TestLeaveShowsItsEffectAndApprovingMovesTheShiftToTheCover(t *testing.T) {
	h := newHotel(t)
	h.mgr.Do("PUT", "/api/schedule/need", &h.w.A1, `{"day":"2026-12-03","team":"housekeeping","blocks":[{"start":420,"end":900,"people":2}]}`).Want(t, http.StatusOK)
	h.shift(t, h.tuan, "2026-12-03", 7, 15, schedule.Housekeeping)
	h.shift(t, h.hoa, "2026-12-03", 7, 15, schedule.Housekeeping)
	h.shift(t, h.bao, "2026-12-04", 7, 15, schedule.Housekeeping)
	r := h.tuan.Do("POST", "/api/schedule/leave", &h.w.A1, `{"firstDay":"2026-12-03","lastDay":"2026-12-03","note":"Family"}`).Want(t, http.StatusCreated)
	var leave struct{ ID uuid.UUID }
	decode(t, r.Body, &leave)
	h.tuan.Do("POST", "/api/schedule/leave", &h.w.A1, `{"firstDay":"2026-12-05","lastDay":"2026-12-04"}`).Want(t, http.StatusBadRequest)

	v := h.week(t, h.mgr)
	thu := v.Cover["2026-12-03"][schedule.Housekeeping]
	if thu.Status != "leave" || thu.IfApprovedMinutes != 8*60 {
		t.Fatalf("thursday %+v", thu)
	}
	// Tuan's Thursday is not counted in his week while the leave waits.
	for _, p := range v.People {
		if p.UserID == h.tuan.ID && p.WeekMinutes != 0 {
			t.Fatalf("tuan %+v", p)
		}
	}

	var effect struct {
		Covers []schedule.Candidate
	}
	decode(t, h.mgr.Do("GET", "/api/schedule/leave/"+leave.ID.String()+"/effect", &h.w.A1, "").Want(t, http.StatusOK, `"ifApprovedMinutes":480`).Body, &effect)
	if len(effect.Covers) == 0 || effect.Covers[0].UserID != h.bao.ID {
		t.Fatalf("covers %+v", effect.Covers)
	}
	h.tuan.Do("POST", "/api/schedule/leave/"+leave.ID.String()+"/approve", &h.w.A1, `{}`).Want(t, http.StatusForbidden)
	h.mgr.Do("POST", "/api/schedule/leave/"+leave.ID.String()+"/approve", &h.w.A1, fmt.Sprintf(`{"coverUserId":%q}`, h.bao.ID)).Want(t, http.StatusOK)
	h.mgr.Do("POST", "/api/schedule/leave/"+leave.ID.String()+"/decline", &h.w.A1, "").Want(t, http.StatusConflict)

	v = h.week(t, h.mgr)
	thu = v.Cover["2026-12-03"][schedule.Housekeeping]
	if thu.Status != "ok" || thu.HaveMinutes != 16*60 {
		t.Fatalf("thursday after approval %+v", thu)
	}
	for _, s := range v.Shifts {
		if s.Day == "2026-12-03" && *s.UserID == h.tuan.ID {
			t.Fatalf("tuan still works thursday")
		}
	}
	h.mgr.Do("GET", "/api/schedule/leave", &h.w.A1, "").Want(t, http.StatusOK, `"state":"approved"`)
	var n int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from audit_log where action = 'schedule.leave.approved'`).Scan(&n)
	}))
	if n != 1 {
		t.Fatalf("audit entries %d", n)
	}
}

func TestASwapNeedsBothPeopleThenAManager(t *testing.T) {
	h := newHotel(t)
	s := h.shift(t, h.tuan, "2026-12-01", 7, 15, schedule.Housekeeping)
	h.hoa.Do("POST", "/api/schedule/swaps", &h.w.A1, fmt.Sprintf(`{"shiftId":%q,"toUserId":%q}`, s.ID, h.bao.ID)).Want(t, http.StatusForbidden)
	r := h.tuan.Do("POST", "/api/schedule/swaps", &h.w.A1, fmt.Sprintf(`{"shiftId":%q,"toUserId":%q}`, s.ID, h.hoa.ID)).Want(t, http.StatusCreated)
	var swap struct{ ID uuid.UUID }
	decode(t, r.Body, &swap)
	h.mgr.Do("POST", "/api/schedule/swaps/"+swap.ID.String()+"/approve", &h.w.A1, "").Want(t, http.StatusConflict)
	h.bao.Do("POST", "/api/schedule/swaps/"+swap.ID.String()+"/accept", &h.w.A1, "").Want(t, http.StatusForbidden)
	h.hoa.Do("POST", "/api/schedule/swaps/"+swap.ID.String()+"/accept", &h.w.A1, "").Want(t, http.StatusOK)
	h.mgr.Do("POST", "/api/schedule/swaps/"+swap.ID.String()+"/approve", &h.w.A1, "").Want(t, http.StatusOK)
	for _, sh := range h.week(t, h.mgr).Shifts {
		if sh.ID == s.ID && *sh.UserID != h.hoa.ID {
			t.Fatalf("shift still with %v", sh.UserID)
		}
	}
}

func TestCopyLastWeekAndTheSuggestedDraft(t *testing.T) {
	h := newHotel(t)
	h.shift(t, h.tuan, "2026-11-23", 7, 15, schedule.Housekeeping)
	h.shift(t, h.lan, "2026-11-24", 6, 14, schedule.FrontDesk)
	h.mgr.Do("POST", "/api/schedule/copy?start="+week, &h.w.A1, "").Want(t, http.StatusOK, `"added":2`)
	v := h.week(t, h.mgr)
	if len(v.Shifts) != 2 || v.Shifts[0].Day != "2026-11-30" {
		t.Fatalf("copied %+v", v.Shifts)
	}
	h.mgr.Do("POST", "/api/schedule/copy?start="+week, &h.w.A1, "").Want(t, http.StatusConflict)

	// The suggested draft fills an empty week from the people on the schedule only, within their limits and leave.
	next := "2026-12-07"
	h.tuan.Do("POST", "/api/schedule/leave", &h.w.A1, `{"firstDay":"2026-12-07","lastDay":"2026-12-13"}`).Want(t, http.StatusCreated)
	h.mgr.Do("POST", "/api/schedule/draft?start="+next, &h.w.A1, "").Want(t, http.StatusOK)
	var d weekView
	decode(t, h.mgr.Do("GET", "/api/schedule/week?start="+next, &h.w.A1, "").Want(t, http.StatusOK).Body, &d)
	known := map[uuid.UUID]bool{h.hoa.ID: true, h.bao.ID: true, h.lan.ID: true}
	minutes := map[uuid.UUID]int{}
	for _, s := range d.Shifts {
		if s.UserID == nil {
			continue
		}
		if !known[*s.UserID] {
			t.Fatalf("draft gave a shift to %v", *s.UserID)
		}
		minutes[*s.UserID] += s.End - s.Start
	}
	if minutes[h.bao.ID] > 1920 || minutes[h.hoa.ID] > 2880 || minutes[h.hoa.ID] == 0 {
		t.Fatalf("hours %v", minutes)
	}
}

func TestAnotherOrganizationSeesNoScheduleRows(t *testing.T) {
	h := newHotel(t)
	h.shift(t, h.tuan, "2026-11-30", 7, 15, schedule.Housekeeping)
	var n int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgB, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select (select count(*) from schedule_shift) + (select count(*) from schedule_person)`).Scan(&n)
	}))
	if n != 0 {
		t.Fatalf("organization B sees %d rows", n)
	}
}

func TestDecliningLeaveNeedsAReasonAndTheListKeepsIt(t *testing.T) {
	h := newHotel(t)
	var leave struct{ ID uuid.UUID }
	decode(t, h.tuan.Do("POST", "/api/schedule/leave", &h.w.A1, `{"firstDay":"2026-12-03","lastDay":"2026-12-03"}`).Want(t, http.StatusCreated).Body, &leave)
	path := "/api/schedule/leave/" + leave.ID.String() + "/decline"
	h.mgr.Do("POST", path, &h.w.A1, `{}`).Want(t, http.StatusBadRequest)
	h.mgr.Do("POST", path, &h.w.A1, `{"reason":"`+strings.Repeat("x", 301)+`"}`).Want(t, http.StatusBadRequest)
	h.mgr.Do("POST", path, &h.w.A1, `{"reason":"  Two people are already off that day  "}`).Want(t, http.StatusOK, `"declineReason":"Two people are already off that day"`)
	h.mgr.Do("GET", "/api/schedule/leave", &h.w.A1, "").Want(t, http.StatusOK, `"declineReason":"Two people are already off that day"`)
}

// The phone's week comes from the published copy: before publishing nothing, after it the person's own shifts.
func TestPhoneWeekShowsOnlyPublishedShifts(t *testing.T) {
	h := newHotel(t)
	h.shift(t, h.tuan, "2026-11-25", 7, 15, schedule.Housekeeping)
	h.shift(t, h.tuan, "2026-12-01", 8, 16, schedule.Housekeeping)
	read := func() (days []duty.Day, next bool) {
		testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) (err error) {
			days, next, err = duty.PublishedWeek(testkit.Ctx, tx, h.w.A1, h.tuan.ID, h.w.Now)
			return err
		}))
		return
	}
	if days, next := read(); len(days) != 0 || next {
		t.Fatalf("a draft reached the phone: %+v %v", days, next)
	}
	h.mgr.Do("POST", "/api/schedule/publish?start=2026-11-23", &h.w.A1, "").Want(t, http.StatusOK)
	days, next := read()
	if next || len(days) != 7 || days[0].Date != "2026-11-23" || !days[0].Off || days[2].Start != "07:00" || days[2].End != "15:00" {
		t.Fatalf("this week %+v next %v", days, next)
	}
	h.mgr.Do("POST", "/api/schedule/publish?start="+week, &h.w.A1, "").Want(t, http.StatusOK)
	if days, next = read(); !next || days[6].Date != "2026-11-29" {
		t.Fatalf("next week %+v %v", days, next)
	}
}
