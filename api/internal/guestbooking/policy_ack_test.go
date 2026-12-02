package guestbooking_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/testkit"
)

// withPolicy adds the guest's acknowledgement of a policy version to a booking body.
func withPolicy(body, version string) string {
	return strings.Replace(body, `{"guest"`, `{"policyVersion":"`+version+`","guest"`, 1)
}

func (h *hotel) policyVersion(t *testing.T) string {
	t.Helper()
	var info struct {
		Site struct{ PolicyVersion string }
	}
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("GET", "/api/public/a1", "").Want(t, 200).Body), &info))
	return info.Site.PolicyVersion
}

func TestABookingNeedsTheCurrentPolicyVersionWhenTheHotelAsks(t *testing.T) {
	h := newHotel(t, 3)
	h.owner.Do("PUT", "/api/site/policy-ack", h.prop, `{"required":true}`).Want(t, 204)
	h.owner.Do("PUT", "/api/site/texts/en/policies", h.prop, `{"body":"No parties after 22:00."}`).Want(t, 204)
	body := h.booking("hotel", "2026-12-10", "2026-12-12")
	h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 400, "policy_ack_needed")
	h.w.Anon("POST", "/api/public/a1/bookings", withPolicy(body, "")).Want(t, 400, "policy_ack_needed")
	h.w.Anon("POST", "/api/public/a1/bookings", withPolicy(body, "made-up")).Want(t, 409, "policy_changed")

	old := h.policyVersion(t)
	if old == "" {
		t.Fatal("the public page gives no policy version")
	}
	h.w.Anon("POST", "/api/public/a1/bookings", withPolicy(body, old)).Want(t, 201)

	// The hotel changes its words: an acknowledgement of the old words no longer counts.
	h.owner.Do("PUT", "/api/site/texts/en/policies", h.prop, `{"body":"No parties after 21:00."}`).Want(t, 204)
	next := h.policyVersion(t)
	if next == old {
		t.Fatal("the policy version did not change with the words")
	}
	h.w.Advance(11 * time.Minute) // the guest site allows 5 bookings in 10 minutes
	other := h.booking("hotel", "2026-12-14", "2026-12-16")
	h.w.Anon("POST", "/api/public/a1/bookings", withPolicy(other, old)).Want(t, 409, "policy_changed")
	h.w.Anon("POST", "/api/public/a1/bookings", withPolicy(other, next)).Want(t, 201)
}

func TestABookingNeedsNoPolicyVersionWhenTheHotelDoesNotAsk(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("PUT", "/api/site/policy-ack", h.prop, `{"required":false}`).Want(t, 204)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-10", "2026-12-12")).Want(t, 201)
}

func TestAHotelWithNoPolicyWordsStillGivesAVersionToTick(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("PUT", "/api/site/policy-ack", h.prop, `{"required":true}`).Want(t, 204)
	v := h.policyVersion(t)
	if v == "" {
		t.Fatal("a hotel with no policy text gives no version, so a ticked box reads as not ticked")
	}
	h.w.Anon("POST", "/api/public/a1/bookings", withPolicy(h.booking("hotel", "2026-12-10", "2026-12-12"), v)).Want(t, 201)
}
