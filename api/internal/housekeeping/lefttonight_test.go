package housekeeping_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Issues-stop-tonight: the desk is told how many rooms of the type are left to sell tonight.
func TestStopSellingTonightSaysHowManyOfTheTypeAreLeft(t *testing.T) {
	h := newHotel(t, 3)
	r := h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Safe will not lock"}`, h.roomID("101")))
	r.Want(t, 201)
	ticket := idOf(t, r)
	res := h.desk.Do("POST", "/api/maintenance-tickets/"+ticket+"/stop-tonight", &h.prop, "")
	res.Want(t, 200)
	var got struct {
		RoomType string `json:"roomType"`
		Before   int    `json:"before"`
		After    int    `json:"after"`
	}
	must(t, json.Unmarshal([]byte(res.Body), &got))
	if got.RoomType != "Deluxe" || got.Before != 3 || got.After != 2 {
		t.Fatalf("left tonight = %+v, want Deluxe 3 to 2", got)
	}
}

// Issues-housekeeping: a housekeeper sees only the problems they reported, the manager sees all.
func TestAHousekeeperSeesOnlyTheProblemsTheyReported(t *testing.T) {
	h := newHotel(t, 3)
	other := h.w.Member(h.w.OrgA, &h.w.A1, "housekeeping")
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Mine"}`, h.roomID("101"))).Want(t, 201)
	other.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Theirs"}`, h.roomID("102"))).Want(t, 201)
	if n := strings.Count(h.keeper.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200).Body, `"description":`); n != 1 {
		t.Fatalf("housekeeper sees %d problems, want 1", n)
	}
	if n := strings.Count(h.mgr.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200).Body, `"description":`); n != 2 {
		t.Fatalf("manager sees %d problems, want 2", n)
	}
}

// Inspection-second, -desk-panel: the desk reads every inspection of the room today, newest first; one after a send-back is a second look.
func TestTheDeskReadsTodaysInspectionsOfARoomAndSeesTheSecondLook(t *testing.T) {
	h := newHotel(t, 1)
	room := h.inspectRoom("101")
	h.keeper.Do("POST", "/api/rooms/"+room+"/inspection", &h.prop, `{"failed":["bathroom"],"note":"Hair in the drain"}`).Want(t, 204)
	h.w.Advance(10 * time.Minute)
	h.mgr.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"inspect"}`).Want(t, 204)
	h.mgr.Do("POST", "/api/rooms/"+room+"/inspection", &h.prop, `{"failed":[]}`).Want(t, 204)
	var got []struct {
		Inspector string   `json:"inspector"`
		Passed    bool     `json:"passed"`
		Failed    []string `json:"failed"`
		Second    bool     `json:"second"`
	}
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/rooms/"+room+"/inspections", &h.prop, "").Want(t, 200).Body), &got))
	if len(got) != 2 || !got[0].Passed || !got[0].Second || got[0].Inspector != h.mgr.Name || got[1].Passed || got[1].Second || got[1].Failed[0] != "bathroom" || got[1].Inspector != h.keeper.Name {
		t.Fatalf("inspections = %+v", got)
	}
}

// Rooms-phone-request: what the guest asked for on the registration shows on the cleaner's card, never the guest.
func TestACleanerSeesWhatTheArrivingGuestAskedFor(t *testing.T) {
	h := newHotel(t, 1)
	leaving := h.stay("101")
	h.w.Advance(24 * time.Hour)
	h.desk.Do("POST", "/api/reservations/"+leaving+"/check-out", &h.prop, "").Want(t, 204)
	arriving := h.book("2026-11-24", "2026-11-25")
	h.desk.Do("POST", "/api/reservations/"+arriving+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q,"force":true,"reason":"cleaning now"}`, h.roomID("101"))).Want(t, 204)
	// A second guest who asked for nothing does not hide the request.
	h.exec(`insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality, document_type, document_number, arrival_date, departure_date, created_at, updated_at)
		values ($1, $2, $3, $4, 'Olga Petrova', '1990-01-01', 'female', 'Russia', 'passport', 'X0', '2026-11-24', '2026-11-25', now(), now())`, uuid.New(), h.w.OrgA, h.prop, uuid.MustParse(arriving))
	h.exec(`insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality, document_type, document_number, arrival_date, departure_date, requests, created_at, updated_at)
		values ($1, $2, $3, $4, 'Ivan Petrov', '1990-01-01', 'male', 'Russia', 'passport', 'X1', '2026-11-24', '2026-11-25', 'Add a baby cot', now(), now())`, uuid.New(), h.w.OrgA, h.prop, uuid.MustParse(arriving))
	body := h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-24", &h.prop, "").Want(t, 200).Body
	if !strings.Contains(body, `"requests":"Add a baby cot"`) || strings.Contains(body, "Ivan") {
		t.Fatalf("tasks = %s", body)
	}
}
