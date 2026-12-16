package workitems_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/testkit"
	"hotelpms/api/internal/workitems"
)

var ctx = context.Background()

type fakeRoster []workitems.Member

func (f fakeRoster) Today(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time) ([]workitems.Member, error) {
	return f, nil
}

type hotel struct {
	w                *testkit.World
	owner, mgr, desk *testkit.Person
	desk2, hk, mgrB  *testkit.Person
	prop             uuid.UUID
}

func newHotel(t *testing.T) *hotel {
	t.Helper()
	workitems.SetRoster(nil)
	w := testkit.New(t, workitems.Mount)
	h := &hotel{w: w, prop: w.A1}
	h.owner = w.Member(w.OrgA, nil, "owner")
	h.mgr = w.Member(w.OrgA, &w.A1, "manager")
	h.desk = w.Member(w.OrgA, &w.A1, "front_desk")
	h.desk2 = w.Member(w.OrgA, &w.A1, "front_desk")
	h.hk = w.Member(w.OrgA, &w.A1, "housekeeping")
	h.mgrB = w.Member(w.OrgB, &w.B1, "manager")
	return h
}

func (h *hotel) exec(sql string, args ...any) {
	h.w.T.Helper()
	testkit.Must(h.w.T, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, sql, args...)
		return err
	}))
}

// reservation makes a guest and a reservation and returns the reservation id.
func (h *hotel) reservation(name, locale string, total int64) uuid.UUID {
	h.w.T.Helper()
	g, r := ids.New(), ids.New()
	h.exec(`insert into guest (id, organization_id, name, locale, created_at) values ($1, $2, $3, $4, $5)`, g, h.w.OrgA, name, locale, h.w.Now)
	h.exec(`insert into reservation (id, organization_id, property_id, code, guest_id, total, currency, created_at) values ($1, $2, $3, $4, $5, $6, 'USD', $7)`,
		r, h.w.OrgA, h.prop, strings.ToUpper(r.String()[28:]), g, total, h.w.Now)
	return r
}

func (h *hotel) chat(res uuid.UUID, ago time.Duration) {
	h.exec(`insert into guest_message (id, organization_id, property_id, reservation_id, sender, body, created_at) values ($1, $2, $3, $4, 'guest', 'Hello', $5)`,
		ids.New(), h.w.OrgA, h.prop, res, h.w.Now.Add(-ago))
}

func (h *hotel) refund(res uuid.UUID, amount int64, ago time.Duration) uuid.UUID {
	f, p, r := ids.New(), ids.New(), ids.New()
	h.exec(`insert into folio (id, organization_id, property_id, reservation_id, currency, created_at) values ($1, $2, $3, $4, 'USD', $5)`, f, h.w.OrgA, h.prop, res, h.w.Now)
	h.exec(`insert into payment (id, organization_id, folio_id, method, amount, created_at) values ($1, $2, $3, 'cash', $4, $5)`, p, h.w.OrgA, f, amount, h.w.Now)
	h.exec(`insert into refund (id, organization_id, payment_id, amount, reason, status, created_at, method) values ($1, $2, $3, $4, 'Left early', 'pending', $5, 'cash')`, r, h.w.OrgA, p, amount, h.w.Now.Add(-ago))
	return r
}

type itemJSON struct {
	Detail     string                 `json:"detail"`
	Kind       string                 `json:"kind"`
	ID         uuid.UUID              `json:"id"`
	Subject    string                 `json:"subject"`
	Text       string                 `json:"text"`
	CheckKind  string                 `json:"checkKind"`
	Facts      map[string]any         `json:"facts"`
	Waiting    int                    `json:"waitingMinutes"`
	PastTarget bool                   `json:"pastTarget"`
	Money      *int64                 `json:"money"`
	Owner      *struct{ Name string } `json:"owner"`
	Suggested  *struct {
		ID      uuid.UUID `json:"id"`
		Name    string    `json:"name"`
		Reasons []string  `json:"reasons"`
	} `json:"suggested"`
}

type nowJSON struct {
	Hidden     []string `json:"hidden"`
	Waiting    int      `json:"waiting"`
	PastTarget int      `json:"pastTarget"`
	OnShift    int      `json:"onShift"`
	Groups     []struct {
		Role  string     `json:"role"`
		Items []itemJSON `json:"items"`
		NoOne bool       `json:"nobodyOnDuty"`
	} `json:"groups"`
	Rooms []struct {
		RoomID  uuid.UUID `json:"roomId"`
		Number  string    `json:"number"`
		Cleaner string    `json:"cleaner"`
		Late    int       `json:"lateMinutes"`
		Ready   *string   `json:"readyBy"`
	} `json:"rooms"`
	Today []struct{ Name, Status string } `json:"today"`
	Roles map[string]int                  `json:"roles"`
}

func get(t *testing.T, p *testkit.Person, prop uuid.UUID) nowJSON {
	t.Helper()
	r := p.Do("GET", "/api/team/now", &prop, "").Want(t, 200)
	var out nowJSON
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	return out
}

func (n nowJSON) group(role string) []itemJSON {
	for _, g := range n.Groups {
		if g.Role == role {
			return g.Items
		}
	}
	return nil
}

func TestRankPastTargetThenTimeLeftThenMoneyThenWait(t *testing.T) {
	m := func(v int64) *int64 { return &v }
	d := func(min int) *time.Time { x := time.Date(2026, 11, 23, 12, min, 0, 0, time.UTC); return &x }
	items := []workitems.Item{
		{ID: "wait-long", WaitingMinutes: 50},
		{ID: "money-big-time-left", Money: m(4100000), Due: d(40)},
		{ID: "chat-past-late", PastTarget: true, Due: d(-1)},
		{ID: "same-time-small", Money: m(100), Due: d(20)},
		{ID: "same-time-big", Money: m(5000), Due: d(20)},
		{ID: "chat-past-later", PastTarget: true, Due: d(-5)},
		{ID: "mine", Owner: &workitems.Person{}, PastTarget: true, Due: d(-30)},
	}
	workitems.Rank(items)
	got := []string{}
	for _, i := range items {
		got = append(got, i.ID)
	}
	// Ruled order: past target, least time left, money, wait. A claimed item keeps its place.
	want := "mine chat-past-later chat-past-late same-time-big same-time-small money-big-time-left wait-long"
	if strings.Join(got, " ") != want {
		t.Fatalf("got %v want %s", got, want)
	}
}

func TestKindsAreOneList(t *testing.T) {
	want := "chat review_reply date_change refund risky_booking cancel_call alert guest_care arrival departure price_exception housekeeping_task"
	if strings.Join(workitems.Kinds, " ") != want {
		t.Fatalf("kinds: %v", workitems.Kinds)
	}
}

func TestOnlyOneTakerWinsAClaim(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 100)
	h.chat(r, 5*time.Minute)
	path := "/api/team/items/chat/" + r.String() + "/claim"
	codes := make(chan int, 8)
	for i := 0; i < 8; i++ {
		p := h.desk
		if i%2 == 1 {
			p = h.desk2
		}
		go func() { codes <- p.Do("POST", path, &h.prop, "").Status }()
	}
	var ok, taken int
	for i := 0; i < 8; i++ {
		switch <-codes {
		case 200:
			ok++
		case 409:
			taken++
		}
	}
	_ = ok
	n := get(t, h.mgr, h.prop)
	if o := n.group("front_desk")[0].Owner; o == nil {
		t.Fatal("nobody owns the item")
	}
	var owners int
	testkit.Must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(distinct owner_id) from work_item_state where subject_id = $1`, r).Scan(&owners)
	}))
	if owners != 1 || taken == 0 {
		t.Fatalf("owners %d, refused %d: a second person must be refused", owners, taken)
	}
}

func TestNowRanksGroupsAndFlagsPastTarget(t *testing.T) {
	h := newHotel(t)
	r1, r2 := h.reservation("Wei Chen", "en", 100), h.reservation("Ana Ruiz", "es", 100)
	h.chat(r1, 17*time.Minute)
	h.chat(r2, 3*time.Minute)
	h.refund(h.reservation("Big Spender", "en", 900), 4100, 38*time.Minute)

	n := get(t, h.mgr, h.prop)
	if n.Waiting != 3 || n.PastTarget != 2 {
		t.Fatalf("waiting %d past target %d, want 3 and 2", n.Waiting, n.PastTarget)
	}
	desk := n.group("front_desk")
	if len(desk) != 2 || desk[0].Subject != "Wei Chen" || !desk[0].PastTarget || desk[1].PastTarget {
		t.Fatalf("desk group %+v", desk)
	}
	mg := n.group("manager")
	if len(mg) != 1 || mg[0].Kind != "refund" || mg[0].Money == nil || *mg[0].Money != 4100 {
		t.Fatalf("manager group %+v", mg)
	}
	if mg[0].Detail != "Left early" {
		t.Fatalf("a refund row carries the reason the desk gave, so the decision can be made on the row: %+v", mg[0])
	}
	if n.Roles["front_desk"] != 2 || n.Roles["manager"] != 1 {
		t.Fatalf("roles %v", n.Roles)
	}
}

func TestNothingWaitingIsEmpty(t *testing.T) {
	h := newHotel(t)
	n := get(t, h.owner, h.prop)
	if n.Waiting != 0 || len(n.Groups) != 0 || len(n.Rooms) != 0 {
		t.Fatalf("%+v", n)
	}
}

func TestPrivacyAndAccess(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 100)
	h.chat(r, 20*time.Minute)
	h.refund(h.reservation("Big Spender", "en", 900), 4100, time.Minute)
	h.exec(`insert into booking_risk (reservation_id, organization_id, property_id, score, level, status, ip_hash, email_hash, created_at) values ($1, $2, $3, 80, 'high', 'review', 'x', 'y', $4)`,
		h.reservation("Risky", "en", 7000), h.w.OrgA, h.prop, h.w.Now)

	n := get(t, h.desk, h.prop)
	if len(n.Groups) != 1 || n.Groups[0].Role != "front_desk" {
		t.Fatalf("front desk should see only its own group: %+v", n.Groups)
	}
	for _, i := range n.Groups[0].Items {
		if i.Money != nil {
			t.Fatal("front desk was shown money")
		}
	}
	h.hk.Do("GET", "/api/team/now", &h.prop, "").Want(t, 403)
	other := get(t, h.mgrB, h.w.B1)
	if other.Waiting != 0 {
		t.Fatal("another organization's items are visible")
	}
}

func TestClaimReleaseAssignAreAuditedAndExclusive(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 100)
	h.chat(r, 20*time.Minute)
	path := "/api/team/items/chat/" + r.String()

	h.desk.Do("POST", path+"/claim", &h.prop, "").Want(t, 200)
	h.desk2.Do("POST", path+"/claim", &h.prop, "").Want(t, 409)
	n := get(t, h.mgr, h.prop)
	if n.Waiting != 0 || n.group("front_desk")[0].Owner == nil {
		t.Fatalf("a claimed item is not waiting and shows its owner: %+v", n)
	}
	h.desk2.Do("POST", path+"/release", &h.prop, "").Want(t, 409) // not the owner
	h.desk.Do("POST", path+"/release", &h.prop, "").Want(t, 200)
	h.desk.Do("POST", path+"/assign", &h.prop, `{"userId":"`+h.desk2.ID.String()+`"}`).Want(t, 403)
	h.mgr.Do("POST", path+"/assign", &h.prop, `{"userId":"`+h.desk2.ID.String()+`"}`).Want(t, 200)
	h.desk.Do("POST", path+"/claim", &h.prop, "").Want(t, 409)
	h.mgr.Do("POST", path+"/take-over", &h.prop, "").Want(t, 200)
	h.mgr.Do("POST", "/api/team/items/bogus/"+r.String()+"/claim", &h.prop, "").Want(t, 400)

	var n2 int
	testkit.Must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from audit_log where action like 'team.%'`).Scan(&n2)
	}))
	if n2 != 4 {
		t.Fatalf("audit entries: %d, want 4 (claim, release, assign, take over)", n2)
	}
}

func TestSuggestedOwnerUsesDutyLanguageAndLoad(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{
		{ID: h.desk.ID, Name: "Lan Vo", Role: access.FrontDesk, Status: "on_shift", Languages: []string{"en", "vi"}},
		{ID: h.desk2.ID, Name: "Bao Tran", Role: access.FrontDesk, Status: "on_shift", Languages: []string{"vi"}},
		{ID: h.mgr.ID, Name: "Mai Pham", Role: access.Manager, Status: "on_shift"},
		{ID: h.hk.ID, Name: "Hoa Dang", Role: access.Housekeeping, Status: "on_shift"},
	})
	en, vi := h.reservation("Wei Chen", "en", 1), h.reservation("Nam Le", "vi", 1)
	h.chat(en, 5*time.Minute)
	h.chat(vi, 4*time.Minute)

	n := get(t, h.mgr, h.prop)
	var chen, le itemJSON
	for _, i := range n.group("front_desk") {
		if i.Subject == "Wei Chen" {
			chen = i
		} else {
			le = i
		}
	}
	if chen.Suggested == nil || chen.Suggested.Name != "Lan Vo" || !has(chen.Suggested.Reasons, "speaks:en") {
		t.Fatalf("english chat: %+v", chen.Suggested)
	}
	if le.Suggested == nil || le.Suggested.Name == "" || !has(le.Suggested.Reasons, "speaks:vi") {
		t.Fatalf("vietnamese chat: %+v", le.Suggested)
	}
	if n.OnShift != 4 {
		t.Fatalf("on shift %d", n.OnShift)
	}

	// Lan takes the english chat; for the next vietnamese item Bao has the lighter load.
	h.desk.Do("POST", "/api/team/items/chat/"+en.String()+"/claim", &h.prop, "").Want(t, 200)
	vi2 := h.reservation("Mai Lan", "vi", 1)
	h.chat(vi2, 2*time.Minute)
	for _, i := range get(t, h.mgr, h.prop).group("front_desk") {
		if i.ID == vi2 && (i.Suggested == nil || i.Suggested.Name != "Bao Tran" || !has(i.Suggested.Reasons, "lightest_load")) {
			t.Fatalf("lightest load: %+v", i.Suggested)
		}
	}
}

func has(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func TestNobodyOnDutyForARoleIsFlagged(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{{ID: h.mgr.ID, Name: "Mai Pham", Role: access.Manager, Status: "on_shift"}})
	h.chat(h.reservation("Wei Chen", "en", 1), 5*time.Minute)
	n := get(t, h.mgr, h.prop)
	it := n.group("front_desk")[0]
	// The manager can cover the desk, and the role is marked as having nobody of its own.
	if it.Suggested == nil || it.Suggested.Name != "Mai Pham" || !has(it.Suggested.Reasons, "can_cover") {
		t.Fatalf("%+v", it.Suggested)
	}
	if !n.Groups[0].NoOne {
		t.Fatal("expected nobodyOnDuty on the desk group")
	}
}

func notifications(t *testing.T, h *hotel, user uuid.UUID) (count int) {
	t.Helper()
	testkit.Must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(sum(1), 0) from notification where user_id = $1 and key like 'workitem:%'`, user).Scan(&count)
	}))
	return
}

func TestEscalationManagerAfter15AndOwnerAfter45OnlyOnce(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 1)
	h.chat(r, 10*time.Minute)
	testkit.Must(t, workitems.Escalate(ctx, h.w.Pool, h.w.Now))
	if notifications(t, h, h.mgr.ID) != 0 {
		t.Fatal("escalated before the 15 minute target")
	}
	later := h.w.Now.Add(10 * time.Minute) // now 20 min old
	testkit.Must(t, workitems.Escalate(ctx, h.w.Pool, later))
	testkit.Must(t, workitems.Escalate(ctx, h.w.Pool, later))
	if notifications(t, h, h.mgr.ID) != 1 || notifications(t, h, h.owner.ID) != 0 {
		t.Fatal("manager once, owner not yet")
	}
	testkit.Must(t, workitems.Escalate(ctx, h.w.Pool, h.w.Now.Add(40*time.Minute))) // 50 min old
	if notifications(t, h, h.owner.ID) != 1 {
		t.Fatal("owner after 30 more minutes")
	}
}

func TestClaimedItemIsNotEscalated(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 1)
	h.chat(r, 10*time.Minute)
	h.desk.Do("POST", "/api/team/items/chat/"+r.String()+"/claim", &h.prop, "").Want(t, 200)
	testkit.Must(t, workitems.Escalate(ctx, h.w.Pool, h.w.Now.Add(60*time.Minute)))
	if notifications(t, h, h.mgr.ID) != 0 {
		t.Fatal("a claimed item was escalated")
	}
}

// room makes a dirty room with a guest arriving today at the given time and an open cleaning task.
func (h *hotel) room(number, arrival string) uuid.UUID {
	h.w.T.Helper()
	rt, rm, rp, res, rr := ids.New(), ids.New(), ids.New(), h.reservation("Guest "+number, "en", 1), ids.New()
	h.exec(`insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at) values ($1, $2, $3, $4, 2, 3, $5)`, rt, h.w.OrgA, h.prop, "T"+number, h.w.Now)
	h.exec(`insert into room (id, organization_id, property_id, room_type_id, number, status, created_at) values ($1, $2, $3, $4, $5, 'dirty', $6)`, rm, h.w.OrgA, h.prop, rt, number, h.w.Now)
	h.exec(`insert into rate_plan (id, organization_id, property_id, room_type_id, name, created_at) values ($1, $2, $3, $4, 'Flex', $5)`, rp, h.w.OrgA, h.prop, rt, h.w.Now)
	h.exec(`insert into reservation_room (id, organization_id, reservation_id, room_type_id, room_id, rate_plan_id, stay, adults) values ($1, $2, $3, $4, $5, $6, daterange('2026-11-23', '2026-11-24'), 1)`,
		rr, h.w.OrgA, res, rt, rm, rp)
	h.exec(`insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality, document_type, document_number, arrival_date, departure_date, arrival_time, created_at, updated_at) values ($1, $2, $3, $4, 'G', '1990-01-01', 'other', 'VN', 'passport', 'X1', '2026-11-23', '2026-11-24', $5, $6, $6)`,
		ids.New(), h.w.OrgA, h.prop, res, arrival, h.w.Now)
	// A second guest who gave no arrival time does not hide the first one's.
	h.exec(`insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality, document_type, document_number, arrival_date, departure_date, created_at, updated_at) values ($1, $2, $3, $4, 'H', '1990-01-01', 'other', 'VN', 'passport', 'X2', '2026-11-23', '2026-11-24', $5, $5)`,
		ids.New(), h.w.OrgA, h.prop, res, h.w.Now)
	h.exec(`insert into housekeeping_task (id, organization_id, property_id, room_id, date, created_at) values ($1, $2, $3, $4, '2026-11-23', $5)`, ids.New(), h.w.OrgA, h.prop, rm, h.w.Now)
	return rm
}

func TestRoomsAtRiskAndCleanNext(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{{ID: h.hk.ID, Name: "Tuan Le", Role: access.Housekeeping, Status: "on_shift"}})
	// One cleaner, 30 minutes a room, now 12:00. 205 arrives 12:00, 112 arrives 12:20.
	r205, r112 := h.room("205", "12:00"), h.room("112", "12:20")
	n := get(t, h.mgr, h.prop)
	if len(n.Rooms) != 2 || n.Rooms[0].Number != "205" || n.Rooms[0].Cleaner != "Tuan Le" || n.Rooms[0].Late != 30 {
		t.Fatalf("rooms %+v", n.Rooms)
	}
	// 112 would be ready at 13:00, 40 minutes late. Cleaning it first makes it 12:30 (10 late) and 205 13:00 (60 late).
	var pv struct {
		ReadyBy   string `json:"readyBy"`
		MovesBack []struct {
			Number  string `json:"number"`
			Minutes int    `json:"minutes"`
		} `json:"movesBack"`
	}
	path := "/api/team/rooms/" + r112.String() + "/order"
	rep := h.mgr.Do("GET", path, &h.prop, "").Want(t, 200)
	testkit.Must(t, json.Unmarshal([]byte(rep.Body), &pv))
	if !strings.Contains(pv.ReadyBy, "12:30") || len(pv.MovesBack) != 1 || pv.MovesBack[0].Number != "205" || pv.MovesBack[0].Minutes != 30 {
		t.Fatalf("preview %+v", pv)
	}
	h.mgr.Do("POST", path, &h.prop, `{"first":true}`).Want(t, 200)
	n = get(t, h.mgr, h.prop)
	if n.Rooms[0].Number != "112" || n.Rooms[0].Late != 10 {
		t.Fatalf("after: %+v", n.Rooms)
	}
	_ = r205
	h.mgr.Do("POST", path, &h.prop, `{"first":false}`).Want(t, 200) // undo
	if get(t, h.mgr, h.prop).Rooms[0].Number != "205" {
		t.Fatal("undo did not restore the order")
	}
	h.desk.Do("POST", path, &h.prop, `{"first":true}`).Want(t, 403)
}

func TestNoCleanerOnDutyStillListsTheRoom(t *testing.T) {
	h := newHotel(t)
	h.room("205", "12:00")
	n := get(t, h.mgr, h.prop)
	if len(n.Rooms) != 1 || n.Rooms[0].Cleaner != "" || n.Rooms[0].Ready != nil {
		t.Fatalf("%+v", n.Rooms)
	}
}

// shift opens a shift for a person now, so duty counts them as on shift.
func (h *hotel) shift(u *testkit.Person, ended bool) {
	h.w.T.Helper()
	end := "null"
	if ended {
		end = "$5"
	}
	h.exec(`insert into duty_shift (id, organization_id, property_id, user_id, started_at, planned_end, ended_at, end_kind, created_at) values ($1, $2, $3, $4, $5::timestamptz - interval '3 hours', $5::timestamptz + interval '5 hours', `+end+`, case when `+end+` is null then null else 'manual' end, $5)`,
		ids.New(), h.w.OrgA, h.prop, u.ID, h.w.Now)
}

func TestDutyRosterSuggestsOnlyPeopleOnShift(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(workitems.DutyRoster{})
	h.shift(h.desk, false)
	h.shift(h.mgr, false)
	h.chat(h.reservation("Wei Chen", "en", 1), 5*time.Minute)
	n := get(t, h.mgr, h.prop)
	it := n.group("front_desk")[0]
	if it.Suggested == nil || it.Suggested.ID != h.desk.ID || n.Groups[0].NoOne || n.OnShift != 2 {
		t.Fatalf("only the desk person on shift is suggested (not the other desk person): %+v onShift=%d", it.Suggested, n.OnShift)
	}
}

func TestDutyRosterNobodyOnDutyWhenShiftsExistButAllClosed(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(workitems.DutyRoster{})
	h.shift(h.desk, true)
	h.chat(h.reservation("Wei Chen", "en", 1), 5*time.Minute)
	n := get(t, h.mgr, h.prop)
	if !n.Groups[0].NoOne || n.group("front_desk")[0].Suggested != nil {
		t.Fatalf("shift data exists and nobody is on it: %+v", n.Groups[0])
	}
}

func TestDutyRosterFallsBackToTheRoleWhenNoShiftDataExists(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(workitems.DutyRoster{})
	h.chat(h.reservation("Wei Chen", "en", 1), 5*time.Minute)
	n := get(t, h.mgr, h.prop)
	if n.Groups[0].NoOne || n.group("front_desk")[0].Suggested == nil {
		t.Fatalf("no shift data: everyone in the role counts: %+v", n.Groups[0])
	}
}

func total(n nowJSON) int {
	c := 0
	for _, g := range n.Groups {
		c += len(g.Items)
	}
	return c
}

func TestSnoozeStaysBeforeTargetAndCloseNeedsReasonUntilNewerActivity(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 100)
	h.chat(r, 5*time.Minute) // due in 10 minutes
	path := "/api/team/items/chat/" + r.String()
	h.desk.Do("POST", path+"/snooze", &h.prop, `{"minutes":45}`).Want(t, 400)
	h.desk.Do("POST", path+"/snooze", &h.prop, `{"minutes":60}`).Want(t, 200)
	if n := get(t, h.mgr, h.prop); total(n) != 0 || len(n.Hidden) != 1 || n.Hidden[0] != "chat/"+r.String() {
		t.Fatalf("snoozed item still listed or not reported as hidden: %+v", n)
	}
	h.w.Now = h.w.Now.Add(11 * time.Minute) // the hour is cut at the target, so it is back before it
	if total(get(t, h.mgr, h.prop)) != 1 {
		t.Fatal("snooze must end at the target, not after it")
	}
	h.desk.Do("POST", path+"/snooze", &h.prop, `{"minutes":30}`).Want(t, 409) // past target now
	h.desk.Do("POST", path+"/claim", &h.prop, "").Want(t, 200)
	h.desk2.Do("POST", path+"/close", &h.prop, `{"reason":"spam"}`).Want(t, 409) // held by someone else
	h.desk.Do("POST", path+"/close", &h.prop, `{}`).Want(t, 400)
	h.desk.Do("POST", path+"/close", &h.prop, `{"reason":"phone"}`).Want(t, 200)
	if total(get(t, h.mgr, h.prop)) != 0 {
		t.Fatal("closed item still listed")
	}
	h.w.Now = h.w.Now.Add(time.Minute)
	h.chat(r, 0)
	if total(get(t, h.mgr, h.prop)) != 1 {
		t.Fatal("a newer guest message must reopen a closed chat")
	}
}

func TestPlanShowsEachCleanersRoomsAndApplyAssignsOnce(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{{ID: h.hk.ID, Name: "Tuan Le", Role: access.Housekeeping, Status: "on_shift"}})
	h.room("205", "12:00")
	h.room("112", "12:20")
	var p planJSON
	testkit.Must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/team/plan", &h.prop, "").Want(t, 200).Body), &p))
	if p.Applied || len(p.Lanes) != 1 || p.Lanes[0].Name != "Tuan Le" || len(p.Lanes[0].Rooms) != 2 || p.Lanes[0].Rooms[0].Number != "205" || p.Lanes[0].Rooms[0].LateMinutes != 30 {
		t.Fatalf("plan %+v", p)
	}
	h.desk.Do("POST", "/api/team/plan/apply", &h.prop, "{}").Want(t, 403)
	h.mgr.Do("POST", "/api/team/plan/apply", &h.prop, "{}").Want(t, 200)
	h.mgr.Do("POST", "/api/team/plan/apply", &h.prop, "{}").Want(t, 200)
	p = planJSON{}
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/team/plan", &h.prop, "").Want(t, 200).Body), &p))
	if !p.Applied {
		t.Fatalf("not applied %+v", p)
	}
	var n int
	testkit.Must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from audit_log where action = 'team.plan_applied'`).Scan(&n)
	}))
	if n != 1 {
		t.Fatalf("audit rows %d, want 1 because the second apply had nothing to give", n)
	}
}

func TestPlanWithNobodyOnDutyListsRoomsWithoutCleaner(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{})
	h.room("205", "12:00")
	var p planJSON
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/team/plan", &h.prop, "").Want(t, 200).Body), &p))
	if len(p.Lanes) != 0 || len(p.NoCleaner) != 1 {
		t.Fatalf("plan %+v", p)
	}
}

type planJSON struct {
	Applied bool `json:"applied"`
	Lanes   []struct {
		Name     string `json:"name"`
		Finishes string `json:"finishes"`
		Rooms    []struct {
			Number      string `json:"number"`
			LateMinutes int    `json:"lateMinutes"`
		} `json:"rooms"`
	} `json:"lanes"`
	NoCleaner []struct{ Number string } `json:"noCleaner"`
}

func TestAnItemCannotBeGivenToACook(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 100)
	h.chat(r, 20*time.Minute)
	cook := h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
	// the message to the new owner names the guest
	h.mgr.Do("POST", "/api/team/items/chat/"+r.String()+"/assign", &h.prop, `{"userId":"`+cook.ID.String()+`"}`).Want(t, 404)
}

func TestAlertRowCarriesTheSentenceWithGuestAndRoom(t *testing.T) {
	h := newHotel(t)
	res := h.reservation("Gina Grant", "en", 100)
	h.exec(`insert into alert (id, organization_id, property_id, check_kind, subject_type, subject_id, severity, reason, target_role, opened_at)
		values ($1, $2, $3, 'unassigned_arrival', 'reservation', $4, 'warning', '{"text":"Gina Grant arrives today and has no room number.","facts":{"guest":"Gina Grant"}}', 'front_desk', $5)`,
		ids.New(), h.w.OrgA, h.prop, res, h.w.Now)
	for _, it := range get(t, h.desk, h.prop).group("front_desk") {
		if it.Kind == "alert" {
			if it.Text != "Gina Grant arrives today and has no room number." {
				t.Fatalf("alert text %q", it.Text)
			}
			if it.CheckKind != "unassigned_arrival" || it.Facts["guest"] != "Gina Grant" {
				t.Fatalf("the row does not carry what the sentence is made from: %q %v", it.CheckKind, it.Facts)
			}
			return
		}
	}
	t.Fatal("no alert row")
}

// The refund row already holds the decision, so its "refund waits" alert must not list the same money again.
func TestARefundWaitingShowsOnceUnderTheManager(t *testing.T) {
	h := newHotel(t)
	r := h.refund(h.reservation("Big Spender", "en", 900), 9000, time.Minute)
	h.exec(`insert into alert (id, organization_id, property_id, check_kind, subject_type, subject_id, severity, reason, target_role, opened_at)
		values ($1, $2, $3, 'refund_waiting', 'refund', $4, 'warning', '{"amount":9000}', 'manager', $5)`, ids.New(), h.w.OrgA, h.prop, r, h.w.Now)
	if mg := get(t, h.mgr, h.prop).group("manager"); len(mg) != 1 || mg[0].Kind != "refund" {
		t.Fatalf("manager group %+v", mg)
	}
}
