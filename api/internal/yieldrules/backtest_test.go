package yieldrules_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"hotelpms/api/internal/yieldrules"
)

func TestAMinimumStayAndWeekdaysShapeTheNight(t *testing.T) {
	r := rule("min_stay", 2, 0)
	r.Weekdays = 1<<4 | 1<<5 // Friday and Saturday
	if got := yieldrules.Apply(night("2026-12-11", deluxe, 10, 0, 100), []yieldrules.Rule{r}); got.MinStay != 2 {
		t.Fatalf("friday: %+v", got)
	}
	if got := yieldrules.Apply(night("2026-12-10", deluxe, 10, 0, 100), []yieldrules.Rule{r}); got.MinStay != 0 {
		t.Fatalf("thursday: %+v", got)
	}
	if (yieldrules.Rule{Kind: "min_stay", Value: 1}).Valid() || !r.Valid() || (yieldrules.Rule{Kind: "auto_close", Value: 1, Weekdays: 200}).Valid() {
		t.Fatal("min stay needs 2 nights or more and weekdays stay within 7 days")
	}
}

func TestReplayClosingAtTwoRoomsLeftCountsMovedSalesAndTheirNet(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 10, 1, h, 0, 0, 0, time.UTC) }
	// 3 rooms: a direct sale, then a booking-site sale (1 room left would be 2 left, so it closes), then a direct sale.
	bs := []yieldrules.Booking{
		{RoomTypeID: deluxe, Date: "2026-10-10", At: at(1), Direct: true, Price: 100},
		{RoomTypeID: deluxe, Date: "2026-10-10", At: at(2), Direct: false, Price: 80},
		{RoomTypeID: deluxe, Date: "2026-10-10", At: at(3), Direct: true, Price: 120},
		{RoomTypeID: deluxe, Date: "2026-10-11", At: at(1), Direct: false, Price: 90}, // nothing closes
	}
	got := yieldrules.Replay(rule("auto_close", 3, 0), bs, map[uuid.UUID]int{deluxe: 3})
	want := yieldrules.Result{Nights: 1, Moved: 1, SoldDirect: 1, Empty: 0, Net: 40}
	if got != want {
		t.Fatalf("%+v want %+v", got, want)
	}
	// no direct sale afterwards: the room stays empty and the net is the lost price
	got = yieldrules.Replay(rule("auto_close", 3, 0), bs[:2], map[uuid.UUID]int{deluxe: 3})
	if got.Empty != 1 || got.Net != -80 || got.SoldDirect != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestReplayOfAPriceRuleAndOfAMinimumStay(t *testing.T) {
	bs := []yieldrules.Booking{{RoomTypeID: deluxe, Date: "2026-10-10", At: time.Now(), Direct: false, Price: 1000}}
	got := yieldrules.Replay(rule("rate_adjust", 5, 10), bs, map[uuid.UUID]int{deluxe: 5})
	if got.Nights != 1 || got.Moved != 1 || got.Net != 100 {
		t.Fatalf("%+v", got)
	}
	// 2026-12-11 is a Friday: a single-night Friday stay at 500 would earn another night if it booked 2
	m := rule("min_stay", 2, 0)
	m.Weekdays = 1 << 4
	one := []yieldrules.Stay{{Date: "2026-12-11", Nights: 1, Price: 500}, {Date: "2026-12-12", Nights: 1, Price: 500}, {Date: "2026-12-11", Nights: 2, Price: 500}}
	if got := yieldrules.ReplayMinStay(m, one); got.Nights != 1 || got.Net != 500 {
		t.Fatalf("%+v", got)
	}
}
