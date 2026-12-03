package guestbooking_test

import (
	"strings"
	"testing"
)

func TestTheArrivalMailCarriesTheHotelLogo(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	h.owner.Do("POST", "/api/site/photos", h.prop, `{"kind":"logo","caption":"","data":"`+logoPNG+`"}`).Want(t, 201)
	m := h.today(t)
	h.verify(t, m.Code)
	id := stayID(t, h, m.Code)
	n := len(h.w.Mail.Sent())
	h.w.Member(h.w.OrgA, h.prop, "front_desk").Do("POST", "/api/reservations/"+id+"/arrival/send", h.prop, "").Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 || !strings.Contains(sent[n].HTML, "<img") {
		t.Fatalf("the arrival mail must carry the logo: %d mails, html %q", len(sent)-n, sent[len(sent)-1].HTML)
	}
}
