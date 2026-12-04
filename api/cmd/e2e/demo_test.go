package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

// emptyHotel gives a property with two room types, eight rooms and prices for 60 nights, through the same API the app uses.
func emptyHotel(t *testing.T, more ...httpx.Mount) (*testkit.World, *testkit.Person) {
	t.Helper()
	w := testkit.New(t, append([]httpx.Mount{rooms.Mount, booking.Mount, folio.Mount}, more...)...)
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	for _, ty := range []struct {
		name  string
		base  int
		max   int
		price int
		nums  []string
	}{{"Deluxe", 2, 3, 12000, []string{"101", "102", "103", "104", "105", "106"}}, {"Suite", 2, 4, 30000, []string{"201", "202"}}} {
		id := fmtID(t, mgr.Do("POST", "/api/room-types", &w.A1, fmt.Sprintf(`{"name":%q,"baseGuests":%d,"maxGuests":%d,"extraAdultPrice":2000,"extraChildPrice":1000}`, ty.name, ty.base, ty.max)).Want(t, 201))
		for i, n := range ty.nums {
			mgr.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":%q,"floor":%d}`, id, n, 1+i/4)).Want(t, 201)
		}
		plan := fmtID(t, mgr.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, id)).Want(t, 201))
		mgr.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-22","price":%d}`, plan, ty.price)).Want(t, 200)
	}
	return w, w.Member(w.OrgA, nil, "owner")
}

func count(t *testing.T, w *testkit.World, q string, args ...any) int {
	t.Helper()
	var n int
	testkit.Must(t, db.WithOrg(context.Background(), w.Pool, w.OrgA, func(tx pgx.Tx) error { return tx.QueryRow(context.Background(), q, args...).Scan(&n) }))
	return n
}

func TestTheDemoHotelShowsEveryStateAWorkingDayHas(t *testing.T) {
	w, owner := emptyHotel(t)
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	ctx := context.Background()
	today := time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)
	testkit.Must(t, populateDemo(ctx, w.Pool, w.OrgA, w.A1, owner.ID, desk.ID, today, w.Now))

	for _, c := range []struct {
		what string
		sql  string
		min  int
	}{
		{"arrivals today", `select count(*) from reservation r join reservation_room rr on rr.reservation_id = r.id where r.status = 'confirmed' and lower(rr.stay) = $1::date`, 3},
		{"arrivals today with no room", `select count(*) from reservation r join reservation_room rr on rr.reservation_id = r.id where r.status = 'confirmed' and lower(rr.stay) = $1::date and rr.room_id is null`, 1},
		{"guests in the house", `select count(*) from reservation where status = 'checked_in'`, 2},
		{"guests who left", `select count(*) from reservation where status = 'checked_out'`, 1},
		{"later arrivals", `select count(*) from reservation r join reservation_room rr on rr.reservation_id = r.id where r.status = 'confirmed' and lower(rr.stay) > $1::date`, 3},
		{"cancelled", `select count(*) from reservation where status = 'cancelled'`, 1},
		{"no-shows", `select count(*) from reservation where status = 'no_show'`, 1},
		{"payments", `select count(*) from payment where $1::date is not null`, 3},
		{"refunds waiting", `select count(*) from refund where status = 'pending' and $1::date is not null`, 1},
		{"refunds done", `select count(*) from refund where status = 'done' and $1::date is not null`, 1},
		{"guest messages", `select count(*) from guest_message where $1::date is not null`, 4},
		{"stays whose last message is the guest's", `select count(*) from (select distinct on (reservation_id) sender from guest_message where $1::date is not null order by reservation_id, created_at desc) x where sender = 'guest'`, 2},
		{"dirty rooms", `select count(*) from room where status = 'dirty' and $1::date is not null`, 1},
		{"rooms being inspected", `select count(*) from room where status = 'inspect' and $1::date is not null`, 1},
		{"rooms out of order", `select count(*) from room where status = 'out_of_order' and $1::date is not null`, 1},
		{"open maintenance tickets", `select count(*) from maintenance_ticket where status <> 'done' and $1::date is not null`, 2},
		{"lost items", `select count(*) from lost_item where $1::date is not null`, 1},
		{"reviews", `select count(*) from review where $1::date is not null`, 3},
		{"reviews with a reply", `select count(*) from review where reply <> '' and $1::date is not null`, 1},
		{"notes on a stay", `select count(*) from note where reservation_id is not null and $1::date is not null`, 1},
	} {
		args := []any{}
		if strings.Contains(c.sql, "$1") {
			args = append(args, today)
		}
		if got := count(t, w, c.sql, args...); got < c.min {
			t.Errorf("%s: %d, want at least %d", c.what, got, c.min)
		}
	}
	// The front desk's work is recorded as the front desk's. Rooms and tickets stay with the owner.
	for _, c := range []struct {
		what string
		sql  string
		who  uuid.UUID
		min  int
	}{
		{"payments taken by the front desk", `select count(*) from payment where taken_by = $1`, desk.ID, 3},
		{"payments taken by anyone else", `select count(*) from payment where taken_by is distinct from $1`, desk.ID, 0},
		{"refunds asked for by the front desk", `select count(*) from refund where requested_by = $1`, desk.ID, 2},
		{"bookings made by the front desk", `select count(*) from audit_log where action = 'reservation.created' and actor_user_id = $1`, desk.ID, 10},
		{"bookings made by the owner", `select count(*) from audit_log where action = 'reservation.created' and actor_user_id = $1`, owner.ID, 0},
		{"tickets opened by the owner", `select count(*) from maintenance_ticket where created_by = $1`, owner.ID, 3},
	} {
		got := count(t, w, c.sql, c.who)
		if got < c.min || (c.min == 0 && got != 0) {
			t.Errorf("%s: %d, want %d", c.what, got, c.min)
		}
	}
	// Running it again changes nothing, so a restart never doubles the hotel.
	before := count(t, w, `select count(*) from reservation`)
	testkit.Must(t, populateDemo(ctx, w.Pool, w.OrgA, w.A1, owner.ID, desk.ID, today, w.Now))
	if after := count(t, w, `select count(*) from reservation`); after != before {
		t.Errorf("a second run changed the reservations from %d to %d", before, after)
	}
}

func fmtID(t *testing.T, r testkit.Reply) string {
	t.Helper()
	var out struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	return out.ID
}
