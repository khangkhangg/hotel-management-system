package folio_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"hotelpms/api/internal/forecast"
	"hotelpms/api/internal/reports"
)

// The one room is rented, left early with the rent still running, and rented again from 1 Dec.
func TestAnUnusedRentedNightThatIsSoldAgainCountsOnce(t *testing.T) {
	h := newLongHotel(t)
	var rooms []struct{ ID string }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/rooms", &h.prop, "").Want(t, 200).Body), &rooms))
	assign := func(res string) {
		h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q,"force":true,"reason":"Cleaned"}`, rooms[0].ID)).Want(t, 204)
	}
	first := h.stay("2026-11-23", "2027-01-22")
	assign(first)
	h.checkIn(first)
	h.on("2026-11-27")
	h.desk.Do("POST", "/api/reservations/"+first+"/check-out", &h.prop, `{"confirm":true}`).Want(t, 204)
	assign(h.stay("2026-12-01", "2026-12-31"))
	h.on("2026-12-07")

	var week reports.Weekly
	must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/reports/weekly", &h.prop, "").Want(t, 200).Body), &week))
	// 30 Nov was not sold again, so the rented night still counts.
	if week.ThisWeek.Sold != 7 || week.Nights[0].Booked != 1 {
		t.Errorf("weekly: sold %d, tonight %d, want 7 and 1", week.ThisWeek.Sold, week.Nights[0].Booked)
	}
	var month forecast.Summary
	must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/reports/summary?period=month", &h.prop, "").Want(t, 200).Body), &month))
	if month.Now.Sold != 7 {
		t.Errorf("summary: sold %d from 1 to 7 Dec, want 7", month.Now.Sold)
	}
}
