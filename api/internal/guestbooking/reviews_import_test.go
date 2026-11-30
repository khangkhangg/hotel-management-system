package guestbooking_test

import (
	"strings"
	"testing"
)

func TestManagerImportsBookingComReviewsByBookingNumber(t *testing.T) {
	h := newHotel(t, 3)
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	b := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	h.sql(t, `update reservation set source_channel = 'booking_com', channel_booking_ref = 'BK-1' where code = $1`, a.Code)
	h.sql(t, `update reservation set source_channel = 'booking_com', channel_booking_ref = 'BK-2' where code = $1`, b.Code)
	body := `{"reviews":[
		{"reference":"BK-1","score":9,"name":"Anna","comment":"Lovely"},
		{"reference":"BK-9","score":8,"name":"X","comment":"no such booking"},
		{"reference":"BK-2","score":2,"name":"","comment":"Noisy"},
		{"reference":"BK-1","score":9,"name":"Anna","comment":"again"}]}`
	h.w.Member(h.w.OrgA, h.prop, "front_desk").Do("POST", "/api/reviews/import", h.prop, body).Want(t, 403)
	h.mgr.Do("POST", "/api/reviews/import", h.prop, `{"reviews":[{"reference":"BK-1","score":11,"name":"A","comment":""}]}`).Want(t, 400)
	out := h.mgr.Do("POST", "/api/reviews/import", h.prop, body).Want(t, 200, `"imported":2`, "BK-9", "no_booking", "already").Body
	if strings.Count(out, "BK-") != 2 {
		t.Fatalf("two lines should be skipped: %s", out)
	}
	if got := h.row(t, `select string_agg(rating || ':' || source || ':' || status || ':' || name, ',' order by rating desc) from review`); got != "5:booking_com:hidden:Anna,1:booking_com:hidden:Mai P." {
		t.Fatalf("stored reviews: %q", got)
	}
}
