package guestbooking_test

import (
	"encoding/json"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

func TestTheStayPanelShowsWhichPolicyVersionTheGuestTicked(t *testing.T) {
	h := newHotel(t, 3)
	h.owner.Do("PUT", "/api/site/policy-ack", h.prop, `{"required":true}`).Want(t, 204)
	h.owner.Do("PUT", "/api/site/texts/en/policies", h.prop, `{"body":"No parties after 22:00."}`).Want(t, 204)
	v := h.policyVersion(t)
	var made struct{ Code string }
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("POST", "/api/public/a1/bookings", withPolicy(h.booking("hotel", "2026-12-10", "2026-12-12"), v)).Want(t, 201).Body), &made))
	id := h.row(t, `select id::text from reservation where code = $1`, made.Code)
	var got struct{ PolicyVersion string }
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/reservations/"+id, h.prop, "").Want(t, 200).Body), &got))
	if got.PolicyVersion == "" || got.PolicyVersion != v {
		t.Fatalf("the stay must show version %q, got %q", v, got.PolicyVersion)
	}
}

func TestAReturningGuestGetsEachBookingInItsOwnLanguage(t *testing.T) {
	h := newHotel(t, 3)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-10", "2026-12-12")).Want(t, 201)
	vi := strings.Replace(h.booking("hotel", "2026-12-14", "2026-12-16"), `"locale":"en"`, `"locale":"vi"`, 1) // same email, other language
	n := len(h.w.Mail.Sent())
	h.w.Anon("POST", "/api/public/a1/bookings", vi).Want(t, 201)
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 || !strings.Contains(sent[n].Text, "Tổng cộng") {
		t.Fatalf("the second booking must write to the guest in Vietnamese: %d mails, %q", len(sent)-n, sent[len(sent)-1].Text)
	}
	if first := h.row(t, `select r.locale from reservation r order by r.created_at limit 1`); first != "en" {
		t.Fatalf("the first booking keeps its own language, got %q", first)
	}
}
