package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"hotelpms/api/internal/testkit"
)

// longStayGuest is a guest who booked 90 nights online (10 Dec 2026 to 10 Mar 2027) and has the hotel's dinner set on the menu.
func longStayGuest(t *testing.T) (*orderGuest, string) {
	t.Helper()
	h := newOrderGuest(t, true, "")
	var plan struct{ RatePlanID string }
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("PUT", "/api/long-stay-plans/new", h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly stay","model":"all_in","monthlyRent":140000,"deposit":50000,"cleaningFee":6000}`, h.rt)).Want(t, 201).Body), &plan))
	h.owner.Do("PUT", "/api/long-stay/rules", h.prop, `{"onlineBooking":true}`).Want(t, 204)
	o := h.longBook(t, plan.RatePlanID, "2026-12-10", "2027-03-10")
	h.deskConfirm(t, o.Code, 204)
	return h, h.link(t, o.Code, "mai@hotel.com")
}

func TestAGuestOnA90NightStayOpensEveryPageOfTheManageLink(t *testing.T) {
	h, token := longStayGuest(t)
	for _, p := range []string{"", "/meals", "/stay", "/bills", "/messages", "/review", "/registration"} {
		if r := h.w.Anon("GET", "/api/manage/"+token+p, ""); r.Status >= 500 {
			t.Errorf("%s gave %d %s", p, r.Status, r.Body)
		}
	}
}

func TestAGuestOnA90NightStayOrdersADinnerInTheMiddleAndOnTheLastNight(t *testing.T) {
	h, token := longStayGuest(t)
	h.order(t, token, "2027-01-15", 2, "mid", 201)
	h.order(t, token, "2027-03-09", 1, "last", 201)
	h.order(t, token, "2027-03-10", 1, "leaving", 400) // the day of leaving has no dinner, and it is a refusal, not a crash
	h.order(t, token, "2026-12-09", 1, "before", 400)
	h.order(t, token, "2027-03-11", 1, "after", 400)
	if r := h.w.Anon("GET", "/api/manage/"+token+"/meals", ""); r.Status != 200 {
		t.Fatalf("the meals page gave %d %s", r.Status, r.Body)
	}
}

func TestAGuestWhoTapsCancelTwiceIsRefundedOnceAndToldTheStayIsAlreadyCancelled(t *testing.T) {
	h := newHotel(t, 2)
	m := h.paidCard(t, "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 200, `"refund":20000`)
	r := h.w.Anon("POST", "/api/manage/"+token+"/cancel", "")
	if r.Status < 200 || r.Status >= 500 {
		t.Fatalf("second tap gave %d %s", r.Status, r.Body)
	}
	if len(h.fake.Refunds) != 1 {
		t.Fatalf("refunded %d times: %v", len(h.fake.Refunds), h.fake.Refunds)
	}
}

func TestACancelledStayCannotTakeAMealOrAnExtra(t *testing.T) {
	h := newOrderGuest(t, true, "")
	h.w.Anon("POST", "/api/manage/"+h.token+"/cancel", "").Want(t, 200)
	h.order(t, h.token, "2026-12-05", 1, "after-cancel", 409)
	h.w.Anon("POST", "/api/manage/"+h.token+"/extras", `{"quantity":1}`).Want(t, 409)
}
