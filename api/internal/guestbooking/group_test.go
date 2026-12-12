package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const newGroup = `{"name":"Pham wedding","contactName":"Mai Pham","contactEmail":"mai.group@example.com","arrival":"2026-12-10","departure":"2026-12-12","rooms":2,"releaseOn":"2026-12-01"}`

func TestGroupBookingLinksStaysAndAddsUpRevenue(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	a, b := h.book(t, "hotel", "2026-12-10", "2026-12-12"), h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, strings.ToLower(a.Code))).Want(t, 204)
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, b.Code)).Want(t, 204)
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, b.Code)).Want(t, 409, "already_linked")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, `{"code":"NOPE0000"}`).Want(t, 404)
	sum := h.row(t, `select sum(total)::text from reservation where code in ($1, $2)`, a.Code, b.Code)
	desk.Do("GET", "/api/group-bookings", h.prop, "").Want(t, 200, "Pham wedding", `"linked":2`)
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, a.Code, b.Code, `"total":`+sum, "mai.group@example.com")
	rev := h.w.Member(h.w.OrgA, h.prop, "revenue")
	if got := rev.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, a.Code); strings.Contains(got.Body, "mai.group@example.com") {
		t.Fatalf("revenue sees a group contact: %s", got.Body)
	}
	h.w.Member(h.w.OrgA, h.prop, "housekeeping").Do("GET", "/api/group-bookings", h.prop, "").Want(t, 403)
	rev.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 403)
}

func TestGroupBookingReleaseClosesTheBlock(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	desk.Do("POST", "/api/group-bookings/"+id+"/release", h.prop, "").Want(t, 204)
	desk.Do("POST", "/api/group-bookings/"+id+"/release", h.prop, "").Want(t, 409, "group_released")
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, a.Code)).Want(t, 409, "group_released")
	desk.Do("GET", "/api/group-bookings", h.prop, "").Want(t, 200, `"status":"released"`)
}

func TestGroupBookingNeedsANameAndDatesInOrder(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("POST", "/api/group-bookings", h.prop, strings.Replace(newGroup, "Pham wedding", " ", 1)).Want(t, 400)
	desk.Do("POST", "/api/group-bookings", h.prop, strings.Replace(newGroup, `"departure":"2026-12-12"`, `"departure":"2026-12-10"`, 1)).Want(t, 400)
	desk.Do("POST", "/api/group-bookings", h.prop, strings.Replace(newGroup, `"rooms":2`, `"rooms":0`, 1)).Want(t, 400)
}

func TestRoomingListLinksEachCodeAndNamesTheBadLines(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	b := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	list := "code\n" + a.Code + "\n" + b.Code + "\nNOPE0000\n" + a.Code + "\n"
	desk.Do("POST", "/api/group-bookings/"+id+"/rooming-list", h.prop, list).Want(t, 200,
		`"linked":2`, `"line":4,"code":"NOPE0000","reason":"not_found"`, `"line":5,"code":"`+a.Code+`","reason":"already_linked"`)
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, `"linked":2`)
	desk.Do("POST", "/api/group-bookings/"+id+"/rooming-list", h.prop, strings.Repeat("x\n", 501)).Want(t, 400)
	h.w.Member(h.w.OrgA, h.prop, "housekeeping").Do("POST", "/api/group-bookings/"+id+"/rooming-list", h.prop, list).Want(t, 403)
}

func TestAGroupCanBeRenamedAndDeletedOnlyWhileNoStayIsLinked(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	desk.Do("PUT", "/api/group-bookings/"+id, h.prop, `{"name":"Pham family","contactName":"Lan Pham","contactEmail":"lan@example.com"}`).Want(t, 204)
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, `"name":"Pham family"`)
	desk.Do("PUT", "/api/group-bookings/"+id, h.prop, `{"name":""}`).Want(t, 400)
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, a.Code)).Want(t, 204)
	desk.Do("DELETE", "/api/group-bookings/"+id, h.prop, "").Want(t, 409, "group_has_stays")
	desk.Do("DELETE", "/api/group-bookings/"+id+"/link/"+a.Code, h.prop, "").Want(t, 204)
	desk.Do("DELETE", "/api/group-bookings/"+id, h.prop, "").Want(t, 204)
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 404)
}

func TestGroupRevenueAddsExtrasOfTheLinkedStays(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, a.Code)).Want(t, 204)
	h.exec(t, `insert into folio_line (id, organization_id, folio_id, kind, description, quantity, unit_price, created_at)
		select gen_random_uuid(), f.organization_id, f.id, 'extra', 'Dinner', 2, 5000, now()
		from folio f join reservation r on r.id = f.reservation_id where r.code = $1`, a.Code)
	rooms := h.row(t, `select total::text from reservation where code = $1`, a.Code)
	withExtras := h.row(t, `select (total + 10000)::text from reservation where code = $1`, a.Code)
	got := desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200)
	for _, want := range []string{`"rooms":` + rooms, `"extras":10000`, `"total":` + withExtras + `,"currency"`} {
		if !strings.Contains(got.Body, want) {
			t.Fatalf("want %s in %s", want, got.Body)
		}
	}
	var body struct {
		Stays []struct{ Total int64 } `json:"stays"`
	}
	if err := json.Unmarshal([]byte(got.Body), &body); err != nil || len(body.Stays) != 1 {
		t.Fatalf("stays: %v %s", err, got.Body)
	}
	roomsTotal, _ := strconv.ParseInt(rooms, 10, 64)
	if want := roomsTotal + 10000; body.Stays[0].Total != want {
		t.Fatalf("the stay row shows %d, want rooms plus extras %d", body.Stays[0].Total, want)
	}
}

func TestGroupBookingRefusesAReleaseDateInThePast(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("POST", "/api/group-bookings", h.prop, strings.Replace(newGroup, "2026-12-01", "2026-11-22", 1)).Want(t, 400)
	desk.Do("POST", "/api/group-bookings", h.prop, strings.Replace(newGroup, "2026-12-01", "2026-11-23", 1)).Want(t, 201)
}
