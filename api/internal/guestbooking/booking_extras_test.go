package guestbooking_test

import (
	"encoding/json"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

// withNotes adds the optional special requests and arrival time to a booking body.
func withNotes(body, requests, arrival string) string {
	return strings.Replace(body, `"locale":"en"`, `"locale":"en","requests":`+quote(requests)+`,"arrivalTime":`+quote(arrival), 1)
}

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }

func TestARequestAndAnArrivalTimeReachTheManagePageAndTheStatusKeepsThemPrivate(t *testing.T) {
	h := newHotel(t, 3)
	r := h.w.Anon("POST", "/api/public/a1/bookings", withNotes(h.booking("hotel", "2026-12-13", "2026-12-14"), "High floor, quiet room", "15:30")).Want(t, 201)
	var m made
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &m))

	status := h.w.Anon("GET", "/api/public/a1/bookings/"+m.Code, "").Want(t, 200)
	if strings.Contains(status.Body, "High floor") {
		t.Fatalf("the public status shows what the guest asked for: %s", status.Body)
	}
	if !strings.Contains(status.Body, `"total"`) {
		t.Fatalf("a refresh needs the total on the status: %s", status.Body)
	}

	page := h.w.Anon("GET", "/api/manage/"+h.link(t, m.Code, "mai@hotel.com"), "").Want(t, 200)
	if !strings.Contains(page.Body, `"requests":"High floor, quiet room"`) || !strings.Contains(page.Body, `"arrivalTime":"15:30"`) {
		t.Fatalf("the manage page does not show the requests and the arrival time: %s", page.Body)
	}
}

func TestRequestsAndArrivalTimeAreChecked(t *testing.T) {
	h := newHotel(t, 3)
	for _, c := range []struct{ requests, arrival string }{{strings.Repeat("x", 1001), ""}, {"", "25:99"}, {"", "late"}} {
		h.w.Anon("POST", "/api/public/a1/bookings", withNotes(h.booking("hotel", "2026-12-10", "2026-12-12"), c.requests, c.arrival)).Want(t, 400)
	}
}

func TestTheGuestCanDownloadTheStayForTheirCalendar(t *testing.T) {
	h := newHotel(t, 3)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	ics := h.w.Anon("GET", "/api/public/a1/bookings/"+m.Code+"/calendar.ics", "").Want(t, 200).Body
	for _, want := range []string{"BEGIN:VCALENDAR", "BEGIN:VEVENT", "DTSTART;VALUE=DATE:20261210", "DTEND;VALUE=DATE:20261212", m.Code, "END:VCALENDAR"} {
		if !strings.Contains(ics, want) {
			t.Fatalf("the calendar file lacks %q: %s", want, ics)
		}
	}
	h.w.Anon("GET", "/api/public/a1/bookings/NOSUCH/calendar.ics", "").Want(t, 404)
}

func TestThePublicPageNamesTheHotelsTimeZone(t *testing.T) {
	h := newHotel(t, 3)
	if body := h.w.Anon("GET", "/api/public/a1", "").Want(t, 200).Body; !strings.Contains(body, `"timeZone":"`) {
		t.Fatalf("the page does not name the time zone: %s", body)
	}
}
