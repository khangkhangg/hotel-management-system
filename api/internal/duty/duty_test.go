package duty_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/activity"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/duty"
	"hotelpms/api/internal/testkit"
)

func world(t *testing.T) *testkit.World { return testkit.New(t, duty.Mount, activity.Mount) }

func member(w *testkit.World, role string) *testkit.Person {
	if role == "owner" {
		return w.Member(w.OrgA, nil, role)
	}
	return w.Member(w.OrgA, &w.A1, role)
}

type shiftRow struct {
	ID            string   `json:"id"`
	UserID        string   `json:"userId"`
	Name          string   `json:"name"`
	StartedAt     string   `json:"startedAt"`
	PlannedEnd    string   `json:"plannedEnd"`
	EndedAt       string   `json:"endedAt"`
	EndKind       string   `json:"endKind"`
	BreakMinutes  int      `json:"breakMinutes"`
	WorkedMinutes int      `json:"workedMinutes"`
	Warnings      []string `json:"warnings"`
}

type me struct {
	Shift *struct {
		ID           string `json:"id"`
		StartedAt    string `json:"startedAt"`
		OnBreak      bool   `json:"onBreak"`
		BreakSeconds int    `json:"breakSeconds"`
		CanUndo      bool   `json:"canUndo"`
	} `json:"shift"`
	AutoClosed *struct {
		EndedAt string `json:"endedAt"`
	} `json:"autoClosed"`
}

func getMe(t *testing.T, p *testkit.Person) me {
	t.Helper()
	var m me
	testkit.Must(t, json.Unmarshal([]byte(p.Do("GET", "/api/duty/me", &p.W.A1, "").Want(t, 200).Body), &m))
	return m
}

func shifts(t *testing.T, p *testkit.Person) []shiftRow {
	t.Helper()
	var out []shiftRow
	testkit.Must(t, json.Unmarshal([]byte(p.Do("GET", "/api/duty/shifts", &p.W.A1, "").Want(t, 200).Body), &out))
	return out
}

func TestStartBreakAndEndAddUpTheDurations(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	m := member(w, "manager")
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	w.Advance(4 * time.Hour)
	h.Do("POST", "/api/duty/break/start", &w.A1, "").Want(t, 200)
	if !getMe(t, h).Shift.OnBreak {
		t.Fatal("expected the break to show")
	}
	w.Advance(30 * time.Minute)
	h.Do("POST", "/api/duty/break/end", &w.A1, "").Want(t, 200)
	w.Advance(3*time.Hour + 30*time.Minute)
	h.Do("POST", "/api/duty/end", &w.A1, `{"note":"Room 205 needs a second look"}`).Want(t, 200)
	rows := shifts(t, m)
	if len(rows) != 1 || rows[0].BreakMinutes != 30 || rows[0].WorkedMinutes != 450 || rows[0].EndKind != "manual" {
		t.Fatalf("rows: %+v", rows)
	}
}

func TestSecondStartWhileOpenIsRefusedWithTheReason(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 409, "already on a shift")
}

func TestShiftClosesAfterTheGraceAndAManagerCorrectsIt(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	m := member(w, "manager")
	h.Do("POST", "/api/duty/start", &w.A1, `{"plannedEnd":"2026-11-23T20:00:00Z"}`).Want(t, 201)
	w.Advance(8*time.Hour + 59*time.Minute)
	if getMe(t, h).Shift == nil {
		t.Fatal("still inside the grace period, the shift must stay open")
	}
	w.Advance(2 * time.Minute)
	got := getMe(t, h)
	if got.Shift != nil || got.AutoClosed == nil {
		t.Fatalf("after the grace the shift is auto-closed: %+v", got)
	}
	rows := shifts(t, m)
	if rows[0].EndKind != "auto_closed" || rows[0].EndedAt != "2026-11-23T20:00:00Z" {
		t.Fatalf("auto close ends at the planned end: %+v", rows[0])
	}
	m.Do("POST", "/api/duty/shifts/"+rows[0].ID+"/correct", &w.A1, `{"endedAt":"2026-11-23T19:30:00Z","note":"Left early"}`).Want(t, 200)
	if r := shifts(t, m)[0]; r.EndKind != "corrected" || r.EndedAt != "2026-11-23T19:30:00Z" {
		t.Fatalf("corrected: %+v", r)
	}
	m.Do("GET", "/api/activity", &w.A1, "").Want(t, 200, "duty.shift.corrected")
	var n int
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from audit_log where action = 'duty.shift.auto_closed'`).Scan(&n)
	}))
	if n != 1 {
		t.Fatalf("the auto close leaves one audit entry, got %d", n)
	}
	h.Do("POST", "/api/duty/shifts/"+rows[0].ID+"/correct", &w.A1, `{"endedAt":"2026-11-23T19:00:00Z"}`).Want(t, 403)
}

func TestAPersonCanSayAnAutoClosedShiftIsWrong(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	m := member(w, "manager")
	h.Do("POST", "/api/duty/start", &w.A1, `{"plannedEnd":"2026-11-23T20:00:00Z"}`).Want(t, 201)
	h.Do("POST", "/api/duty/wrong", &w.A1, "").Want(t, 409) // nothing closed yet
	w.Advance(10 * time.Hour)
	h.Do("POST", "/api/duty/wrong", &w.A1, "").Want(t, 204)
	m.Do("GET", "/api/activity", &w.A1, "").Want(t, 200, "duty.shift.disputed")
}

func TestAnAskCannotStartAShiftForSomeoneElse(t *testing.T) {
	w := world(t)
	a := member(w, "front_desk")
	b := member(w, "housekeeping")
	a.Do("POST", "/api/duty/start", &w.A1, fmt.Sprintf(`{"userId":%q}`, b.ID)).Want(t, 201)
	if getMe(t, b).Shift != nil || getMe(t, a).Shift == nil {
		t.Fatal("the shift belongs to the signed-in person only")
	}
}

func TestKioskNeedsTheRightPinLocksAfterFiveAndNeverShowsPins(t *testing.T) {
	w := world(t)
	desk := member(w, "front_desk")
	m := member(w, "manager")
	h := member(w, "housekeeping")
	m.Do("PUT", "/api/duty/staff/"+h.ID.String()+"/pin", &w.A1, `{"pin":"4821"}`).Want(t, 204)
	m.Do("PUT", "/api/duty/staff/"+h.ID.String()+"/pin", &w.A1, `{"pin":"12"}`).Want(t, 400)
	clock := func(pin string) testkit.Reply {
		return desk.Do("POST", "/api/duty/kiosk/clock", &w.A1, fmt.Sprintf(`{"userId":%q,"pin":%q,"action":"in"}`, h.ID, pin))
	}
	for i := 0; i < 5; i++ {
		clock("0000").Want(t, 403, "PIN")
	}
	clock("4821").Want(t, 429)
	w.Advance(6 * time.Minute)
	clock("4821").Want(t, 201)
	list := desk.Do("GET", "/api/duty/kiosk", &w.A1, "").Want(t, 200).Body
	if strings.Contains(list, "4821") || strings.Contains(strings.ToLower(list), "pin_hash") || strings.Contains(strings.ToLower(list), "pinhash") {
		t.Fatalf("PIN data leaked: %s", list)
	}
	var stored string
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select pin_hash from duty_staff where user_id = $1`, h.ID).Scan(&stored)
	}))
	if stored == "" || stored == "4821" {
		t.Fatalf("PIN must be stored hashed, got %q", stored)
	}
}

func TestKioskClockOutAndManagerFixOfAStaleShift(t *testing.T) {
	w := world(t)
	desk := member(w, "front_desk")
	m := member(w, "manager")
	h := member(w, "housekeeping")
	m.Do("PUT", "/api/duty/staff/"+h.ID.String()+"/pin", &w.A1, `{"pin":"4821"}`).Want(t, 204)
	m.Do("PUT", "/api/duty/staff/"+m.ID.String()+"/pin", &w.A1, `{"pin":"9999"}`).Want(t, 204)
	h.Do("POST", "/api/duty/start", &w.A1, `{"plannedEnd":"2026-11-23T20:00:00Z"}`).Want(t, 201)
	w.Advance(8*time.Hour + 30*time.Minute)
	var list struct {
		People []struct {
			UserID  string `json:"userId"`
			Clocked bool   `json:"clocked"`
			Overdue bool   `json:"overdue"`
			ShiftID string `json:"shiftId"`
		} `json:"people"`
	}
	testkit.Must(t, json.Unmarshal([]byte(desk.Do("GET", "/api/duty/kiosk", &w.A1, "").Want(t, 200).Body), &list))
	var id string
	for _, p := range list.People {
		if p.UserID == h.ID.String() && p.Clocked && p.Overdue {
			id = p.ShiftID
		}
	}
	if id == "" {
		t.Fatalf("the shift past its planned end shows as still clocked in: %+v", list)
	}
	fix := func(pin string) testkit.Reply {
		return desk.Do("POST", "/api/duty/kiosk/fix", &w.A1, fmt.Sprintf(`{"managerId":%q,"pin":%q,"shiftId":%q}`, m.ID, pin, id))
	}
	fix("1111").Want(t, 403)
	// the housekeeper's own PIN does not open a manager fix
	desk.Do("POST", "/api/duty/kiosk/fix", &w.A1, fmt.Sprintf(`{"managerId":%q,"pin":"4821","shiftId":%q}`, h.ID, id)).Want(t, 403)
	fix("9999").Want(t, 200)
	if r := shifts(t, m)[0]; r.EndKind != "corrected" || r.EndedAt != "2026-11-23T20:00:00Z" {
		t.Fatalf("manager fix closes at the planned end: %+v", r)
	}
}

func TestOnlyManagersSeeOthersAndOnlyTheirOwnProperty(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	h.Do("GET", "/api/duty/shifts", &w.A1, "").Want(t, 403)
	h.Do("GET", "/api/duty/now", &w.A1, "").Want(t, 403)
	m := member(w, "manager")
	if n := len(shifts(t, m)); n != 1 {
		t.Fatalf("manager sees %d", n)
	}
	other := w.Member(w.OrgB, &w.B1, "manager")
	other.Do("GET", "/api/duty/shifts", &w.B1, "").Want(t, 200, "[]")
	m.Do("GET", "/api/duty/shifts", &w.A2, "").Want(t, 403)
}

func TestLabourRulesOnlyWarn(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	m := member(w, "manager")
	m.Do("PUT", "/api/duty/rules", &w.A1, `{"country":"VN","enabled":true,"maxShiftMinutes":60,"minBreakMinutes":30,"minRestMinutes":660}`).Want(t, 200)
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	w.Advance(2 * time.Hour)
	h.Do("POST", "/api/duty/end", &w.A1, "{}").Want(t, 200)
	r := shifts(t, m)[0]
	if len(r.Warnings) == 0 || r.Warnings[0] != "max_hours" {
		t.Fatalf("expected a warning, got %+v", r.Warnings)
	}
	w.Advance(time.Hour)
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	m.Do("PUT", "/api/duty/rules", &w.A1, `{"country":"VN","enabled":false,"maxShiftMinutes":60,"minBreakMinutes":30,"minRestMinutes":660}`).Want(t, 200)
	for _, r := range shifts(t, m) {
		if len(r.Warnings) != 0 {
			t.Fatalf("rule off means no warning: %+v", r)
		}
	}
}

func TestNowListsWhoIsOnDutyWithSinceAndOpenRooms(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	m := member(w, "manager")
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		var room, rt uuid.UUID
		if err := tx.QueryRow(testkit.Ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at) values (gen_random_uuid(), $1, $2, 'Std', 2, 2, now()) returning id`, w.OrgA, w.A1).Scan(&rt); err != nil {
			return err
		}
		if err := tx.QueryRow(testkit.Ctx, `insert into room (id, organization_id, property_id, room_type_id, number, created_at) values (gen_random_uuid(), $1, $2, $3, '205', now()) returning id`, w.OrgA, w.A1, rt).Scan(&room); err != nil {
			return err
		}
		_, err := tx.Exec(testkit.Ctx, `insert into housekeeping_task (id, organization_id, property_id, room_id, date, assigned_to, created_at) values (gen_random_uuid(), $1, $2, $3, '2026-11-23', $4, now())`, w.OrgA, w.A1, room, h.ID)
		return err
	}))
	m.Do("GET", "/api/duty/now", &w.A1, "").Want(t, 200, `"since":"2026-11-23T12:00:00Z"`, `"openCount":1`, `"role":"housekeeping"`)
}

func TestStaffFieldsLeaveAndTheUndoWindow(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	h.Do("PUT", "/api/duty/staff/me", &w.A1, `{"phone":"+84 90 123 4567","languages":["vi"],"skills":["laundry"]}`).Want(t, 204)
	h.Do("PUT", "/api/duty/staff/me", &w.A1, `{"phone":"","languages":["xx"],"skills":[]}`).Want(t, 400)
	h.Do("GET", "/api/duty/staff/me", &w.A1, "").Want(t, 200, "+84 90 123 4567", `"vi"`, "laundry")
	h.Do("POST", "/api/duty/leave", &w.A1, `{"day":"2026-11-28","halfDay":true,"reason":"Family"}`).Want(t, 201)
	h.Do("POST", "/api/duty/leave", &w.A1, `{"day":"2026-11-01","reason":"Past"}`).Want(t, 400)
	h.Do("GET", "/api/duty/leave", &w.A1, "").Want(t, 200, "pending", "2026-11-28")
	h.Do("GET", "/api/duty/week", &w.A1, "").Want(t, 200, `"published":false`)
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	if !getMe(t, h).Shift.CanUndo {
		t.Fatal("undo is open for the first 2 minutes")
	}
	h.Do("POST", "/api/duty/undo", &w.A1, "").Want(t, 200)
	if getMe(t, h).Shift != nil {
		t.Fatal("undo removes the shift")
	}
	h.Do("POST", "/api/duty/start", &w.A1, "{}").Want(t, 201)
	w.Advance(3 * time.Minute)
	h.Do("POST", "/api/duty/undo", &w.A1, "").Want(t, 409)
}

func TestSignedOutAndEveryRoleMayClock(t *testing.T) {
	w := world(t)
	w.Anon("GET", "/api/duty/me", "").Want(t, 401)
	for _, role := range []string{"owner", "manager", "front_desk", "revenue", "housekeeping"} {
		p := member(w, role)
		p.Do("GET", "/api/duty/me", &w.A1, "").Want(t, 200, `"timeZone":"UTC"`, `"today":"2026-11-23"`)
	}
}

func TestStaffAsksForLeaveWithAVietnameseReasonOf270Letters(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	reason := strings.Repeat("Em xin nghỉ vì việc gia đình. ", 9) // 270 letters, 333 bytes
	h.Do("POST", "/api/duty/leave", &w.A1, fmt.Sprintf(`{"day":"2026-11-28","reason":%q}`, reason)).Want(t, 201)
}

func TestLeaveListShowsWhyARequestWasDeclined(t *testing.T) {
	w := world(t)
	h := member(w, "housekeeping")
	h.Do("POST", "/api/duty/leave", &w.A1, `{"day":"2026-11-28","reason":"Family"}`).Want(t, 201)
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update schedule_leave set state = 'declined', decline_reason = 'Two people are already off'`)
		return err
	}))
	h.Do("GET", "/api/duty/leave", &w.A1, "").Want(t, 200, `"declineReason":"Two people are already off"`)
}
