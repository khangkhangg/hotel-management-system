package booking_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Limits count characters: 200 letters of Vietnamese are 400 bytes and must still fit.
func TestDeskGuestNameAndCheckOutReasonCountCharactersNotBytes(t *testing.T) {
	h := newHotel(t, 1)
	name := func(n int) int {
		body := fmt.Sprintf(`{"guest":{"name":%q},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}]}`, strings.Repeat("Đ", n), h.roomType, h.ratePlan)
		return h.desk.Do("POST", "/api/reservations", &h.property, body).Status
	}
	if s := name(200); s != 201 {
		t.Fatalf("200 characters (400 bytes): status %d, want 201", s)
	}
	if s := name(201); s != 400 {
		t.Fatalf("201 characters: status %d, want 400", s)
	}
	out := func(n int) int {
		return h.desk.Do("POST", "/api/reservations/"+uuid.NewString()+"/check-out", &h.property, fmt.Sprintf(`{"reason":%q}`, strings.Repeat("ệ", n))).Status
	}
	if s := out(500); s == 400 {
		t.Fatalf("500 characters (1500 bytes) was refused as too long")
	}
	if s := out(501); s != 400 {
		t.Fatalf("501 characters: status %d, want 400", s)
	}
}
