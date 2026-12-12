package housekeeping_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
	"hotelpms/api/internal/housekeeping"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

var ctx = testkit.Ctx

func must(t *testing.T, err error) { t.Helper(); testkit.Must(t, err) }

type hotel struct {
	w                 *testkit.World
	mgr, desk, keeper *testkit.Person
	prop              uuid.UUID
	rt, rp            string
}

func idOf(t *testing.T, r testkit.Reply) string {
	t.Helper()
	var b struct{ ID string }
	must(t, json.Unmarshal([]byte(r.Body), &b))
	return b.ID
}

func newHotel(t *testing.T, nRooms int) *hotel {
	w := testkit.New(t, rooms.Mount, booking.Mount, housekeeping.Mount)
	h := &hotel{w: w, prop: w.A1}
	h.mgr = w.Member(w.OrgA, &w.A1, "manager")
	h.desk = w.Member(w.OrgA, &w.A1, "front_desk")
	h.keeper = w.Member(w.OrgA, &w.A1, "housekeeping")
	h.rt = idOf(t, h.mgr.Do("POST", "/api/room-types", &h.prop, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	for i := 0; i < nRooms; i++ {
		h.mgr.Do("POST", "/api/rooms", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"number":"%d","floor":%d}`, h.rt, 101+i, 1+i/10)).Want(t, 201)
	}
	h.rp = idOf(t, h.mgr.Do("POST", "/api/rate-plans", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, h.rt)).Want(t, 201))
	h.mgr.Do("PUT", "/api/rates", &h.prop, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, h.rp)).Want(t, 200)
	return h
}

func (h *hotel) roomID(number string) string {
	h.w.T.Helper()
	var rows []struct{ ID, Number string }
	must(h.w.T, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/rooms", &h.prop, "").Want(h.w.T, 200).Body), &rows))
	for _, r := range rows {
		if r.Number == number {
			return r.ID
		}
	}
	h.w.T.Fatalf("no room %s", number)
	return ""
}

func (h *hotel) book(from, to string) string {
	h.w.T.Helper()
	return idOf(h.w.T, h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(
		`{"guest":{"name":"Mai Pham","email":"mai@hotel.com","phone":"+84 90 111 2222"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":2,"children":0}]}`, h.rt, h.rp, from, to)).Want(h.w.T, 201))
}

func (h *hotel) stay(number string) string {
	h.w.T.Helper()
	res := h.book("2026-11-23", "2026-11-24")
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID(number))).Want(h.w.T, 204)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-in", &h.prop, "").Want(h.w.T, 204)
	return res
}

type task struct {
	ID           string
	RoomNumber   string
	Status       string
	RoomStatus   string
	StartedAt    string
	UsualMinutes int
	Occupied     bool
	LeavesBy     string
	SentBack    *struct {
		Items []string
		Note  string
	}
}

func (h *hotel) tasks(p *testkit.Person) []task {
	h.w.T.Helper()
	var out []task
	must(h.w.T, json.Unmarshal([]byte(p.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(h.w.T, 200).Body), &out))
	return out
}

func TestCheckingOutCreatesOneCleaningTaskPerRoom(t *testing.T) {
	h := newHotel(t, 2)
	res := h.stay("101")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	got := h.tasks(h.keeper)
	if len(got) != 1 || got[0].RoomNumber != "101" || got[0].Status != "todo" || got[0].RoomStatus != "dirty" {
		t.Fatalf("%+v", got)
	}
}

func TestHousekeepingNeverSeesGuestDataOrMoney(t *testing.T) {
	h := newHotel(t, 2)
	res := h.stay("101")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	other := h.book("2026-11-23", "2026-11-25") // an arrival today in another room
	h.desk.Do("POST", "/api/reservations/"+other+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q,"force":true,"reason":"cleaning now"}`, h.roomID("102"))).Want(t, 204)
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Tap drips"}`, h.roomID("101"))).Want(t, 201)
	for _, path := range []string{"/api/housekeeping/tasks?date=2026-11-23", "/api/maintenance-tickets", "/api/rooms"} {
		body := h.keeper.Do("GET", path, &h.prop, "").Want(t, 200).Body
		for _, secret := range []string{"Mai", "mai@", "+84", "10000", "20000", "price", "total", "guest"} {
			if strings.Contains(body, secret) {
				t.Fatalf("%s shows %q to housekeeping: %s", path, secret, body)
			}
		}
	}
}

func TestAHousekeeperWorksATaskThroughToClean(t *testing.T) {
	h := newHotel(t, 1)
	res := h.stay("101")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	id := h.tasks(h.keeper)[0].ID
	h.keeper.Do("PATCH", "/api/housekeeping/tasks/"+id, &h.prop, `{"status":"in_progress"}`).Want(t, 204)
	if got := h.tasks(h.keeper)[0]; got.Status != "in_progress" || got.RoomStatus != "dirty" {
		t.Fatalf("%+v", got)
	}
	h.keeper.Do("PATCH", "/api/housekeeping/tasks/"+id, &h.prop, `{"status":"done"}`).Want(t, 204)
	if got := h.tasks(h.keeper)[0]; got.Status != "done" || got.RoomStatus != "clean" {
		t.Fatalf("%+v", got)
	}
	h.keeper.Do("PATCH", "/api/housekeeping/tasks/"+id, &h.prop, `{"status":"flying"}`).Want(t, 400)
	h.keeper.Do("PATCH", "/api/housekeeping/tasks/"+uuid.NewString(), &h.prop, `{"status":"done"}`).Want(t, 404)
	h.desk.Do("PATCH", "/api/housekeeping/tasks/"+id, &h.prop, `{"status":"todo"}`).Want(t, 403)
	rev := h.w.Member(h.w.OrgA, &h.prop, "revenue")
	rev.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(t, 403)
}

func TestRoomStatusCanBeSetButNotToOutOfOrder(t *testing.T) {
	h := newHotel(t, 1)
	room := h.roomID("101")
	for _, s := range []string{"dirty", "inspect", "clean"} {
		h.keeper.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, fmt.Sprintf(`{"status":%q}`, s)).Want(t, 204)
	}
	h.keeper.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"out_of_order"}`).Want(t, 400)
	h.desk.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"dirty"}`).Want(t, 403)
}

func (h *hotel) blocked(date string) (blocked, total int) {
	must(h.w.T, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select blocked, total from inventory where room_type_id = $1 and date = $2`, h.rt, date).Scan(&blocked, &total)
	}))
	return
}

func TestABlockingTicketTakesTheRoomOutOfSaleUntilItIsClosed(t *testing.T) {
	h := newHotel(t, 3)
	r := h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Ceiling leak","blocksFrom":"2026-12-10","blocksTo":"2026-12-13"}`, h.roomID("101"))).Want(t, 201)
	ticket := idOf(t, r)
	for date, want := range map[string]int{"2026-12-09": 0, "2026-12-10": 1, "2026-12-12": 1, "2026-12-13": 0} {
		if b, _ := h.blocked(date); b != want {
			t.Fatalf("%s: blocked %d, want %d", date, b, want)
		}
	}
	// Only two rooms can be sold on a blocked night.
	h.book("2026-12-11", "2026-12-12")
	h.book("2026-12-11", "2026-12-12")
	h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(`{"guest":{"name":"X"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-11","to":"2026-12-12","adults":1,"children":0}]}`, h.rt, h.rp)).Want(t, 409, "sold_out")
	h.mgr.Do("PATCH", "/api/maintenance-tickets/"+ticket, &h.prop, `{"status":"done","resolution":"Roof fixed"}`).Want(t, 204)
	if b, _ := h.blocked("2026-12-11"); b != 0 {
		t.Fatalf("still blocked after closing: %d", b)
	}
	h.mgr.Do("PATCH", "/api/maintenance-tickets/"+ticket, &h.prop, `{"status":"done"}`).Want(t, 409, "already_closed")
	if b, _ := h.blocked("2026-12-11"); b != 0 {
		t.Fatalf("closing twice changed the block: %d", b)
	}
}

func TestATicketThatClashesWithABookingNamesIt(t *testing.T) {
	h := newHotel(t, 2)
	res := h.book("2026-12-10", "2026-12-12")
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID("101"))).Want(t, 204)
	got := h.mgr.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Floor","blocksFrom":"2026-12-11","blocksTo":"2026-12-14"}`, h.roomID("101"))).Want(t, 201, `"clashes":["`+res)
	_ = got
	// Without dates it blocks nothing and clashes with nothing.
	h.mgr.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Squeaky door"}`, h.roomID("102"))).Want(t, 201, `"clashes":[]`)
}

func TestTicketInputIsChecked(t *testing.T) {
	h := newHotel(t, 1)
	room := h.roomID("101")
	for _, bad := range []string{
		fmt.Sprintf(`{"roomId":%q,"description":""}`, room),
		fmt.Sprintf(`{"roomId":%q,"description":"x","blocksFrom":"2026-12-12","blocksTo":"2026-12-10"}`, room),
		fmt.Sprintf(`{"roomId":%q,"description":"x","blocksFrom":"2026-12-12"}`, room),
		fmt.Sprintf(`{"roomId":%q,"description":"x","blocksFrom":"2026-12-01","blocksTo":"2028-12-01"}`, room),
		`{"roomId":"nope","description":"x"}`,
	} {
		h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, bad).Want(t, 400)
	}
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"x"}`, uuid.NewString())).Want(t, 404)
	h.desk.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"x"}`, room)).Want(t, 201) // the front desk may report an issue (access.IssuesReport)
	h.w.Anon("GET", "/api/maintenance-tickets", "").Want(t, 401)
	other := h.w.Member(h.w.OrgB, &h.w.B1, "housekeeping")
	other.Do("PATCH", "/api/rooms/"+room+"/status", &h.w.B1, `{"status":"dirty"}`).Want(t, 404)
	_ = time.Now
}

func TestARoomUnderABlockingTicketIsNeverAssigned(t *testing.T) {
	h := newHotel(t, 2)
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Ceiling leak","blocksFrom":"2026-12-10","blocksTo":"2026-12-13"}`, h.roomID("101"))).Want(t, 201)
	res := h.book("2026-12-11", "2026-12-12")
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID("101"))).Want(t, 409, "room_not_ready")
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q,"force":true,"reason":"try"}`, h.roomID("101"))).Want(t, 409, "room_not_ready")
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID("102"))).Want(t, 204)
	// Nights outside the block are fine.
	later := h.book("2026-12-14", "2026-12-15")
	h.desk.Do("POST", "/api/reservations/"+later+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID("101"))).Want(t, 204)
}

func TestARoomWhoseGuestArrivedAndLeftTodayIsNotAnArrivalToPrepare(t *testing.T) {
	h := newHotel(t, 1)
	res := h.stay("101")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	got := h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(t, 200).Body
	if strings.Contains(got, `"arrivalToday":true`) {
		t.Fatalf("a room the guest already left is shown as an arrival today: %s", got)
	}
}

func TestARoomWithAnArrivalStillToComeIsMarkedAsAnArrival(t *testing.T) {
	h := newHotel(t, 1)
	leaving := h.stay("101")
	h.w.Advance(24 * time.Hour)
	h.desk.Do("POST", "/api/reservations/"+leaving+"/check-out", &h.prop, "").Want(t, 204)
	arriving := h.book("2026-11-24", "2026-11-25")
	h.desk.Do("POST", "/api/reservations/"+arriving+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q,"force":true,"reason":"cleaning now"}`, h.roomID("101"))).Want(t, 204)
	got := h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-24", &h.prop, "").Want(t, 200).Body
	if !strings.Contains(got, `"arrivalToday":true`) {
		t.Fatalf("housekeeping is not told which room has an arrival today: %s", got)
	}
}

// The second person to save sees who changed the row first and the row keeps the first person's value.
func TestSecondSaveKeepsTypingAndNamesEditor(t *testing.T) {
	h := newHotel(t, 1)
	room := h.roomID("101")
	h.mgr.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"inspect"}`).Want(t, 204)
	h.keeper.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"clean","expected":"dirty"}`).Want(t, 409, "changed", h.mgr.Name, `"current":"inspect"`)
	h.keeper.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"clean","expected":"inspect"}`).Want(t, 204)

	res := h.stay("101")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	task := h.tasks(h.keeper)[0].ID
	h.keeper.Do("PATCH", "/api/housekeeping/tasks/"+task, &h.prop, `{"status":"in_progress"}`).Want(t, 204)
	h.mgr.Do("PATCH", "/api/housekeeping/tasks/"+task, &h.prop, `{"status":"in_progress","expected":"todo"}`).Want(t, 409, "changed", h.keeper.Name, `"current":"in_progress"`)
	h.mgr.Do("PATCH", "/api/housekeeping/tasks/"+task, &h.prop, `{"status":"done","expected":"in_progress"}`).Want(t, 204)

	id := idOf(t, h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Tap drips"}`, room)).Want(t, 201))
	h.mgr.Do("PATCH", "/api/maintenance-tickets/"+id, &h.prop, `{"status":"done","resolution":"New washer"}`).Want(t, 204)
	h.keeper.Do("PATCH", "/api/maintenance-tickets/"+id, &h.prop, `{"status":"in_progress","expected":"open"}`).Want(t, 409, "already_closed", h.mgr.Name, "New washer")

	h.mgr.Do("PUT", "/api/housekeeping/holds/"+room, &h.prop, `{"date":"2026-11-23","hold":"dnd"}`).Want(t, 204)
	h.keeper.Do("PUT", "/api/housekeeping/holds/"+room, &h.prop, `{"date":"2026-11-23","hold":"refused","expected":""}`).Want(t, 409, "changed", h.mgr.Name, `"current":"dnd"`)
}

// Ruling: front desk may stop selling one night, but not edit tickets, because the board gives the desk this one button.
func TestStopSellingTonightBlocksOneNightForTheDeskAndEndsWithTheTicket(t *testing.T) {
	h := newHotel(t, 3)
	r := h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Safe will not lock"}`, h.roomID("101"))).Want(t, 201)
	ticket := idOf(t, r)
	tonight := "2026-11-23" // the test world's today
	if b, _ := h.blocked(tonight); b != 0 {
		t.Fatalf("blocked before: %d", b)
	}
	h.desk.Do("POST", "/api/maintenance-tickets/"+ticket+"/stop-tonight", &h.prop, "").Want(t, 200)
	if b, _ := h.blocked(tonight); b != 1 {
		t.Fatalf("tonight blocked %d, want 1", b)
	}
	h.desk.Do("POST", "/api/maintenance-tickets/"+ticket+"/stop-tonight", &h.prop, "").Want(t, 409, "already_blocked")
	h.mgr.Do("PATCH", "/api/maintenance-tickets/"+ticket, &h.prop, `{"status":"done","resolution":"New safe"}`).Want(t, 204)
	if b, _ := h.blocked(tonight); b != 0 {
		t.Fatalf("still blocked after closing: %d", b)
	}
	h.desk.Do("PATCH", "/api/maintenance-tickets/"+ticket, &h.prop, `{"status":"done"}`).Want(t, 403)
}

func (h *hotel) exec(sql string, args ...any) {
	h.w.T.Helper()
	must(h.w.T, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, sql, args...); return err }))
}

func TestATaskShowsWhenItStartedAndWhyAnInspectionSentItBack(t *testing.T) {
	h := newHotel(t, 1)
	h.desk.Do("POST", "/api/reservations/"+h.stay("101")+"/check-out", &h.prop, "").Want(t, 204)
	id, room := h.tasks(h.keeper)[0].ID, h.roomID("101")
	if h.tasks(h.keeper)[0].StartedAt != "" {
		t.Fatal("started before anybody started it")
	}
	h.keeper.Do("PATCH", "/api/housekeeping/tasks/"+id, &h.prop, `{"status":"in_progress"}`).Want(t, 204)
	if h.tasks(h.keeper)[0].StartedAt == "" {
		t.Fatal("no start time after Start")
	}
	h.keeper.Do("PATCH", "/api/housekeeping/tasks/"+id, &h.prop, `{"status":"done"}`).Want(t, 204)
	h.keeper.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"inspect"}`).Want(t, 204)
	h.mgr.Do("POST", "/api/rooms/"+room+"/inspection", &h.prop, `{"failed":["bathroom"],"note":"Hair in the drain"}`).Want(t, 204)
	var open task
	for _, x := range h.tasks(h.keeper) {
		if x.Status == "todo" {
			open = x
		}
	}
	if open.SentBack == nil || len(open.SentBack.Items) != 1 || open.SentBack.Items[0] != "bathroom" || open.SentBack.Note != "Hair in the drain" {
		t.Fatalf("sent back %+v", open)
	}
}

func TestATaskSaysWhenTheGuestIsStillInTheRoomAndHowLongItUsuallyTakes(t *testing.T) {
	h := newHotel(t, 2)
	h.stay("101") // checked in, leaves 2026-11-24
	r1, r2 := h.roomID("101"), h.roomID("102")
	h.exec(`insert into housekeeping_task (id, organization_id, property_id, room_id, date, created_at) values ($1, $2, $3, $4, '2026-11-24', now()), ($5, $2, $3, $6, '2026-11-24', now())`,
		uuid.New(), h.w.OrgA, h.prop, r1, uuid.New(), r2)
	h.exec(`insert into housekeeping_task (id, organization_id, property_id, room_id, date, status, created_at, started_at, done_at) values ($1, $2, $3, $4, '2026-11-20', 'done', now(), '2026-11-20 10:00+00', '2026-11-20 10:38+00')`,
		uuid.New(), h.w.OrgA, h.prop, r2)
	var got []task
	must(t, json.Unmarshal([]byte(h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-24", &h.prop, "").Want(t, 200).Body), &got))
	for _, x := range got {
		if x.Occupied != (x.RoomNumber == "101") || x.UsualMinutes != 38 || x.LeavesBy != "12:00" {
			t.Fatalf("%+v", got)
		}
	}
}

func TestTheCalendarListsRoomBlocksUntilTheyAreClosed(t *testing.T) {
	h := newHotel(t, 3)
	r := h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Ceiling leak","blocksFrom":"2026-12-10","blocksTo":"2026-12-12"}`, h.roomID("101"))).Want(t, 201)
	ticket := idOf(t, r)
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Squeaky door"}`, h.roomID("102"))).Want(t, 201)
	read := func() (out struct {
		Blocks []struct{ ID, RoomID, From, To, Reason string }
	}) {
		must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/calendar?from=2026-12-09&to=2026-12-16", &h.prop, "").Want(t, 200).Body), &out))
		return
	}
	got := read().Blocks
	if len(got) != 1 || got[0].ID != ticket || got[0].RoomID != h.roomID("101") || got[0].From != "2026-12-10" || got[0].To != "2026-12-12" || got[0].Reason != "Ceiling leak" {
		t.Fatalf("blocks = %+v, want only the dated ticket", got)
	}
	h.mgr.Do("PATCH", "/api/maintenance-tickets/"+ticket, &h.prop, `{"status":"done","resolution":"Roof fixed"}`).Want(t, 204)
	if n := len(read().Blocks); n != 0 {
		t.Fatalf("a closed ticket still blocks: %d", n)
	}
}

func TestAFixNoteIsCountedInCharactersNotBytes(t *testing.T) {
	h := newHotel(t, 1)
	r := h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Tap drips"}`, h.roomID("101"))).Want(t, 201)
	id := idOf(t, r)
	patch := func(n int) testkit.Reply {
		return h.mgr.Do("PATCH", "/api/maintenance-tickets/"+id, &h.prop, fmt.Sprintf(`{"status":"in_progress","resolution":%q}`, strings.Repeat("é", n)))
	}
	patch(1001).Want(t, 400)
	patch(1000).Want(t, 204) // 2000 bytes
	// An old long note (kept by the NOT VALID cap) must not block a status change.
	owner, err := pgx.Connect(context.Background(), testdb.MigratorURL(h.w.Pool))
	must(t, err)
	defer owner.Close(context.Background())
	for _, q := range []string{
		`select set_config('app.org_id', '` + h.w.OrgA.String() + `', false)`,
		`alter table maintenance_ticket disable trigger maintenance_ticket_resolution_len`,
		`update maintenance_ticket set resolution = repeat('é', 1500) where id = '` + id + `'`,
		`alter table maintenance_ticket enable trigger maintenance_ticket_resolution_len`,
	} {
		_, err := owner.Exec(context.Background(), q)
		must(t, err)
	}
	h.mgr.Do("PATCH", "/api/maintenance-tickets/"+id, &h.prop, fmt.Sprintf(`{"status":"done","resolution":%q}`, strings.Repeat("é", 1500))).Want(t, 204)
}
