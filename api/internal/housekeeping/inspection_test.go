package housekeeping_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
)

func (h *hotel) inspectRoom(number string) string {
	h.w.T.Helper()
	room := h.roomID(number)
	h.keeper.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, `{"status":"inspect"}`).Want(h.w.T, 204)
	return room
}

// Inspection-fixed-myself: the inspector fixed the problem on the spot. It is saved and the room is ready.
func TestFixedItMyselfKeepsTheProblemOnRecordAndPassesTheRoom(t *testing.T) {
	h := newHotel(t, 1)
	room := h.inspectRoom("101")
	path := "/api/rooms/" + room + "/inspection"
	h.keeper.Do("POST", path, &h.prop, `{"failed":["bed"],"fixed":["floor"]}`).Want(t, 400, "bad_request")
	h.keeper.Do("POST", path, &h.prop, `{"failed":["bed","floor"],"fixed":["bed"]}`).Want(t, 204)
	if got := h.roomStatus(room); got != "dirty" {
		t.Fatalf("one problem is still open, room is %q", got)
	}
	h.inspectRoom("101")
	h.keeper.Do("POST", path, &h.prop, `{"failed":["bed","floor"],"fixed":["bed","floor"]}`).Want(t, 204)
	if got := h.roomStatus(room); got != "clean" {
		t.Fatalf("every problem was fixed on the spot, room is %q", got)
	}
	var fixed int
	must(t, db.WithOrg(context.Background(), h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `select count(*) from room_inspection where cardinality(failed) = 2 and cardinality(fixed) = 2`).Scan(&fixed)
	}))
	if fixed != 1 {
		t.Fatalf("want the fixed problems kept on the record, got %d rows", fixed)
	}
}

// Inspection-sendback: sending a room back adds 15 minutes to its cleaning.
func TestSendingARoomBackAddsFifteenMinutesToItsCleaning(t *testing.T) {
	h := newHotel(t, 1)
	room := h.inspectRoom("101")
	h.keeper.Do("POST", "/api/rooms/"+room+"/inspection", &h.prop, `{"failed":["bathroom"]}`).Want(t, 204)
	h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(t, 200, `"extraMinutes":15`)
}

// Inspection-sheet: one photo of the problem, kept with the latest inspection of the room.
func TestAnInspectionCanCarryOnePhotoThatIsSniffedAndCapped(t *testing.T) {
	h := newHotel(t, 1)
	room := h.inspectRoom("101")
	path := "/api/rooms/" + room + "/inspection-photo"
	h.keeper.Do("POST", path, &h.prop, pngHeader+"data").Want(t, 404)
	h.keeper.Do("POST", "/api/rooms/"+room+"/inspection", &h.prop, `{"failed":["bathroom"]}`).Want(t, 204)
	h.keeper.Do("GET", path, &h.prop, "").Want(t, 404)
	h.keeper.Do("POST", path, &h.prop, "not an image at all").Want(t, 400, "bad_photo")
	h.keeper.Do("POST", path, &h.prop, pngHeader+strings.Repeat("x", 2<<20)).Want(t, 413, "photo_too_big")
	h.keeper.Do("POST", path, &h.prop, pngHeader+"data").Want(t, 204)
	if got := h.mgr.Do("GET", path, &h.prop, "").Want(t, 200).Body; got != pngHeader+"data" {
		t.Fatalf("the photo came back changed: %q", got)
	}
	h.desk.Do("POST", path, &h.prop, pngHeader+"data").Want(t, 403)
}

// A room that passes inspection is clean, so its cleaning task for the day is done and leaves the housekeeper's list.
func TestPassingAnInspectionClosesTheCleaningTask(t *testing.T) {
	h := newHotel(t, 1)
	room := h.inspectRoom("101")
	path := "/api/rooms/" + room + "/inspection"
	h.keeper.Do("POST", path, &h.prop, `{"failed":["bathroom"]}`).Want(h.w.T, 204) // sending it back opens the task
	h.inspectRoom("101")
	h.keeper.Do("POST", path, &h.prop, `{"failed":[]}`).Want(h.w.T, 204)
	got := h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(h.w.T, 200, `"status":"done"`)
	if strings.Contains(got.Body, `"status":"todo"`) {
		t.Fatalf("the passed room still has a task to do: %s", got.Body)
	}
}

// The cleaner is warned before starting a room that has an open issue, so the task list says which rooms have one.
func TestATaskSaysWhenItsRoomHasAnOpenIssue(t *testing.T) {
	h := newHotel(t, 1)
	room := h.inspectRoom("101")
	h.keeper.Do("POST", "/api/rooms/"+room+"/inspection", &h.prop, `{"failed":["bathroom"]}`).Want(h.w.T, 204) // opens a task
	got := h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(h.w.T, 200, `"openIssue":false`)
	if strings.Contains(got.Body, `"openIssue":true`) {
		t.Fatalf("no issue yet: %s", got.Body)
	}
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, `{"roomId":"`+room+`","description":"Tap drips"}`).Want(h.w.T, 201)
	h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(h.w.T, 200, `"openIssue":true`, `"openIssueText":"Tap drips"`)
}
