package extras_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/channelpricing"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

type hotel struct {
	rt, rp             string
	rooms              int
	w                  *testkit.World
	prop               uuid.UUID
	owner, desk, other *testkit.Person
	res                string
}

func id(t *testing.T, r testkit.Reply) string {
	t.Helper()
	var b struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &b))
	return b.ID
}

func newHotel(t *testing.T) *hotel {
	w := testkit.New(t, rooms.Mount, extras.Mount, booking.Mount, folio.Mount, channelpricing.Mount)
	h := &hotel{w: w, prop: w.A1}
	h.owner = w.Member(w.OrgA, nil, "owner")
	h.desk = w.Member(w.OrgA, &w.A1, "front_desk")
	h.other = w.Member(w.OrgA, &w.A1, "housekeeping")
	return h
}

func TestOnlyPeopleWhoSetRatesChangeTheCatalogAndStaffSeeIt(t *testing.T) {
	h := newHotel(t)
	body := `{"name":"Airport pickup","kind":"service","unit":"each","price":2500}`
	h.desk.Do("POST", "/api/extras", &h.prop, body).Want(t, 403)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, body).Want(t, 201))
	h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"","kind":"service","unit":"each","price":2500}`).Want(t, 400)
	h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Free","kind":"service","unit":"each","price":0}`).Want(t, 400)
	h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Odd","kind":"spa","unit":"each","price":10}`).Want(t, 400)
	h.owner.Do("POST", "/api/extras", &h.prop, body).Want(t, 409, "name_taken")
	h.desk.Do("GET", "/api/extras", &h.prop, "").Want(t, 200, "Airport pickup")
	h.owner.Do("PATCH", "/api/extras/"+x, &h.prop, `{"active":false}`).Want(t, 200)
	if got := h.desk.Do("GET", "/api/extras", &h.prop, "").Want(t, 200).Body; strings.TrimSpace(got) != "[]" {
		t.Fatalf("a switched-off extra still listed to staff selling: %s", got)
	}
	h.owner.Do("GET", "/api/extras?all=1", &h.prop, "").Want(t, 200, "Airport pickup")
}

// book makes a 2 night stay for 2 adults and returns the reservation id.
func (h *hotel) book(t *testing.T) string {
	if h.rt == "" {
		h.rt = id(t, h.owner.Do("POST", "/api/room-types", &h.prop, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
		h.rp = id(t, h.owner.Do("POST", "/api/rate-plans", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, h.rt)).Want(t, 201))
		h.owner.Do("PUT", "/api/rates", &h.prop, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, h.rp)).Want(t, 200)
	}
	h.rooms++
	h.owner.Do("POST", "/api/rooms", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"number":"%d","floor":1}`, h.rt, 100+h.rooms)).Want(t, 201)
	return id(t, h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(
		`{"guest":{"name":"Mai Pham","email":"mai@hotel.com","adults":2,"children":0},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}]}`, h.rt, h.rp)).Want(t, 201))
}

func TestSellingAnExtraPostsOneFolioLineScaledByItsUnit(t *testing.T) {
	h := newHotel(t)
	res := h.book(t)
	each := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Airport pickup","kind":"service","unit":"each","price":2500}`).Want(t, 201))
	night := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Breakfast","kind":"service","unit":"per_person_night","price":800}`).Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":2}`, each)).Want(t, 201)
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, night)).Want(t, 201)
	var f struct {
		Lines []struct {
			Description string
			Quantity    int
			UnitPrice   int64
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200).Body), &f))
	got := map[string]int{}
	for _, l := range f.Lines {
		got[l.Description] = l.Quantity
	}
	if got["Airport pickup"] != 2 || got["Breakfast"] != 4 { // 2 adults x 2 nights
		t.Fatalf("%v", got)
	}
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, `{"extraId":"`+uuid.NewString()+`","quantity":1}`).Want(t, 404)
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":0}`, each)).Want(t, 400)
	h.owner.Do("PATCH", "/api/extras/"+each, &h.prop, `{"active":false}`).Want(t, 200)
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, each)).Want(t, 404)
}

func TestAPerPersonNightExtraCanCoverMoreThanAThousandUnits(t *testing.T) {
	h := newHotel(t)
	h.book(t)
	res := id(t, h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(
		`{"guest":{"name":"Mai Pham","email":"mai@hotel.com"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-12","to":"2026-12-31","adults":2,"children":0}]}`, h.rt, h.rp)).Want(t, 201))
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Breakfast","kind":"service","unit":"per_person_night","price":800}`).Want(t, 201))
	// 2 guests, 19 nights and 30 portions are 1140 units.
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":30}`, x)).Want(t, 201)
}

func TestAnExtraCannotBeSoldOnAClosedStayOrInAnAbsurdAmount(t *testing.T) {
	h := newHotel(t)
	res := h.book(t)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Breakfast","kind":"service","unit":"per_person_night","price":800}`).Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":101}`, x)).Want(t, 400)
	h.desk.Do("POST", "/api/reservations/"+res+"/cancel", &h.prop, "").Want(t, 204)
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, x)).Want(t, 400)
}

func TestCancellingABookingVoidsItsUndeliveredExtras(t *testing.T) {
	h := newHotel(t)
	total := func(res string) int64 {
		var f struct{ Total int64 }
		testkit.Must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200).Body), &f))
		return f.Total
	}
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Airport pickup","kind":"service","unit":"each","price":350000}`).Want(t, 201))
	with, without := h.book(t), h.book(t)
	h.desk.Do("POST", "/api/reservations/"+with+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, x)).Want(t, 201)
	// The dialog before the cancel gives what the bill says after it.
	preview := func(res string) string {
		return h.desk.Do("GET", "/api/reservations/"+res+"/cancel-preview", &h.prop, "").Want(t, 200).Body
	}
	if a, b := preview(with), preview(without); a != b {
		t.Fatalf("the preview counts the extra that the cancel takes off: %s against %s", a, b)
	}
	for _, r := range []string{with, without} {
		h.desk.Do("POST", "/api/reservations/"+r+"/cancel", &h.prop, "").Want(t, 204)
	}
	if a, b := total(with), total(without); a != b {
		t.Fatalf("cancelled booking still charges its extra: total %d against %d", a, b)
	}
}
