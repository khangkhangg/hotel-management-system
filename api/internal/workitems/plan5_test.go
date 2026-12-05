package workitems_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/testkit"
	"hotelpms/api/internal/workitems"
)

type plan5 struct {
	Cleaners int `json:"cleaners"`
	Lanes []struct {
		Name  string `json:"name"`
		Rooms []struct {
			Number  string `json:"number"`
			GuestIn bool   `json:"guestIn"`
		} `json:"rooms"`
	} `json:"lanes"`
	NoCleaner []struct{ Number string } `json:"noCleaner"`
	Off       []struct{ Name, From string }
	AtLimit   []struct {
		Name  string
		Hours int
		Limit int
	}
}

func (h *hotel) plan5(t *testing.T) (p plan5) {
	t.Helper()
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/team/plan", &h.prop, "").Want(t, 200).Body), &p))
	return p
}

// Rooms-manager-guest-late: a room whose leaving guest is still checked in says so in the plan.
func TestThePlanSaysWhenTheGuestIsStillInTheRoom(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{{ID: h.hk.ID, Name: "Tuan Le", Role: access.Housekeeping, Status: "on_shift"}})
	r := h.room("205", "12:00")
	leaving := h.reservation("Leaving guest", "en", 1)
	h.exec(`update reservation set status = 'checked_in' where id = $1`, leaving)
	h.exec(`insert into reservation_room (id, organization_id, reservation_id, room_type_id, room_id, rate_plan_id, stay, adults)
		select $1, organization_id, $2, room_type_id, room_id, rate_plan_id, daterange('2026-11-22', '2026-11-23'), 1 from reservation_room where room_id = $3 limit 1`, uuid.New(), leaving, r)
	p := h.plan5(t)
	if len(p.Lanes) != 1 || len(p.Lanes[0].Rooms) != 1 || !p.Lanes[0].Rooms[0].GuestIn {
		t.Fatalf("plan %+v", p)
	}
}

// Rooms-manager-sick: a cleaner marked off from 12:30 takes the room they can finish by then and not the next one.
func TestACleanerOffSickFromMidShiftOnlyTakesWhatTheyCanFinish(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{{ID: h.hk.ID, Name: "Tuan Le", Role: access.Housekeeping, Status: "on_shift"}})
	h.room("205", "12:00")
	h.room("112", "12:20")
	h.desk.Do("POST", "/api/team/sick", &h.prop, fmt.Sprintf(`{"userId":%q,"from":"12:30"}`, h.hk.ID)).Want(t, 403)
	h.mgr.Do("POST", "/api/team/sick", &h.prop, fmt.Sprintf(`{"userId":%q,"from":"12:30"}`, h.hk.ID)).Want(t, 204)
	p := h.plan5(t)
	if len(p.Lanes) != 1 || len(p.Lanes[0].Rooms) != 1 || len(p.NoCleaner) != 1 || len(p.Off) != 1 || p.Off[0].From != "12:30" {
		t.Fatalf("plan %+v", p)
	}
	h.mgr.Do("DELETE", "/api/team/sick/"+h.hk.ID.String(), &h.prop, "").Want(t, 204)
	if p := h.plan5(t); len(p.Lanes[0].Rooms) != 2 || len(p.Off) != 0 {
		t.Fatalf("after undo %+v", p)
	}
}

// Rooms-manager-limit: someone who already works the weekly limit gets rooms only when nobody else can take them.
func TestACleanerAtTheWeeklyLimitGetsRoomsLast(t *testing.T) {
	h := newHotel(t)
	other := h.w.Member(h.w.OrgA, &h.w.A1, "housekeeping")
	workitems.SetRoster(fakeRoster{
		{ID: h.hk.ID, Name: "Tuan Le", Role: access.Housekeeping, Status: "on_shift"},
		{ID: other.ID, Name: "Hoa Dang", Role: access.Housekeeping, Status: "on_shift"},
	})
	for _, day := range []string{"23", "24", "25", "26", "27", "28"} { // Mon to Sat, 8 hours each: 48 hours
		h.exec(`insert into schedule_shift (id, organization_id, property_id, user_id, day, start_minute, end_minute, team, created_at) values ($1, $2, $3, $4, $5::date, 360, 840, 'housekeeping', $6)`,
			uuid.New(), h.w.OrgA, h.prop, h.hk.ID, "2026-11-"+day, h.w.Now)
	}
	h.room("205", "12:00")
	h.room("112", "12:20")
	p := h.plan5(t)
	if len(p.Lanes) != 1 || p.Lanes[0].Name != "Hoa Dang" || len(p.Lanes[0].Rooms) != 2 || len(p.AtLimit) != 1 || p.AtLimit[0].Name != "Tuan Le" || p.AtLimit[0].Hours != 48 || p.AtLimit[0].Limit != 48 {
		t.Fatalf("plan %+v", p)
	}
}

// Rooms-manager-nobody: "nobody is on shift" is only said when nobody is; an empty plan with housekeepers on shift is not that.
func TestAnEmptyPlanKnowsHowManyHousekeepersAreOnShift(t *testing.T) {
	h := newHotel(t)
	workitems.SetRoster(fakeRoster{{ID: h.hk.ID, Name: "Tuan Le", Role: access.Housekeeping, Status: "on_shift"}})
	if p := h.plan5(t); len(p.Lanes) != 0 || p.Cleaners != 1 {
		t.Fatalf("plan %+v", p)
	}
	workitems.SetRoster(fakeRoster{})
	if p := h.plan5(t); p.Cleaners != 0 {
		t.Fatalf("plan %+v", p)
	}
}
