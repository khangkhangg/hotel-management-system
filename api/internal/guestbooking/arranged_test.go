package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

// arrangedBooking sells "Airport transfer", which the hotel must arrange, with a booking made on the website.
func (h *hotel) arrangedBooking(t *testing.T) (res string, transfer string) {
	t.Helper()
	transfer = idOf(t, h.owner.Do("POST", "/api/extras", h.prop, `{"name":"Airport transfer","kind":"service","unit":"each","price":3500,"needsArranging":true}`).Want(t, 201))
	body := strings.Replace(h.booking("hotel", "2026-12-10", "2026-12-11"), `{"guest"`, fmt.Sprintf(`{"extras":[{"id":%q,"quantity":1}],"guest"`, transfer), 1)
	var m made
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 201).Body), &m))
	return h.row(t, `select id::text from reservation where code = $1`, m.Code), transfer
}

func (h *hotel) requests(t *testing.T) []asked {
	t.Helper()
	var list []asked
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/service-requests", h.prop, "").Want(t, 200).Body), &list))
	return list
}

func (h *hotel) extraTotal(t *testing.T, res string) string {
	return h.row(t, `select coalesce(sum(l.quantity * l.unit_price), 0)::text from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = $1 and l.kind = 'extra'`, res)
}

func TestAnExtraTheHotelArrangesBecomesARequestTheDeskConfirms(t *testing.T) {
	h := newHotel(t, 2)
	res, _ := h.arrangedBooking(t)
	list := h.requests(t)
	if len(list) != 1 || list[0].Status != "pending" || list[0].Service != "Airport transfer" {
		t.Fatalf("requests: %+v", list)
	}
	h.mgr.Do("GET", "/api/service-requests", h.prop, "").Want(t, 200, `"folioLineId":"`) // the panel matches a request to its bill line
	h.mgr.Do("POST", "/api/service-requests/"+list[0].ID+"/accept", h.prop, `{"time":"soon"}`).Want(t, 400)
	h.mgr.Do("POST", "/api/service-requests/"+list[0].ID+"/accept", h.prop, `{"time":"09:30"}`).Want(t, 204)
	if got := h.requests(t); got[0].Status != "confirmed" || got[0].Time != "09:30" {
		t.Fatalf("confirmed: %+v", got)
	}
	token := h.link(t, h.row(t, `select code from reservation where id = $1`, res), "mai@hotel.com")
	h.w.Anon("GET", "/api/manage/"+token, "").Want(t, 200, `"serviceRequests"`, "Airport transfer", `"confirmed"`)
	if got := h.extraTotal(t, res); got != "3500" {
		t.Fatalf("the extra was billed again on confirm: %s", got)
	}
}

func TestDecliningAnArrangedExtraTakesItOffTheBill(t *testing.T) {
	h := newHotel(t, 2)
	res, _ := h.arrangedBooking(t)
	id := h.requests(t)[0].ID
	h.mgr.Do("POST", "/api/service-requests/"+id+"/decline", h.prop, `{"reason":"No driver that day."}`).Want(t, 204)
	if got := h.extraTotal(t, res); got != "0" {
		t.Fatalf("a declined extra still on the bill: %s", got)
	}
}

func TestCancellingTheBookingDeclinesItsOpenRequests(t *testing.T) {
	h := newHotel(t, 2)
	res, _ := h.arrangedBooking(t)
	h.mgr.Do("POST", "/api/reservations/"+res+"/cancel", h.prop, "").Want(t, 204)
	if got := h.requests(t); got[0].Status != "declined" {
		t.Fatalf("after cancel: %+v", got)
	}
}

func TestAnotherHotelDoesNotSeeTheRequests(t *testing.T) {
	h := newHotel(t, 2)
	h.arrangedBooking(t)
	other := h.w.Member(h.w.OrgB, &h.w.B1, "manager")
	other.Do("GET", "/api/service-requests", &h.w.B1, "").Want(t, 200, "[]")
}
