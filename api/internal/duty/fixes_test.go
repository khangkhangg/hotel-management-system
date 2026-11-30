package duty_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/activity"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/duty"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

type fixRow struct {
	ShiftID      string  `json:"shiftId"`
	Name         string  `json:"name"`
	EndedAt      string  `json:"endedAt"`
	SuggestedEnd *string `json:"suggestedEnd"`
}

// A shift the system closed at the planned end is a clock fix for the manager. The suggested end is the last
// cleaning task the person finished, if any. Nothing is changed until a manager applies it with /correct.
func TestAnAutoClosedShiftBecomesAClockFixWithTheLastTaskAsSuggestion(t *testing.T) {
	w := testkit.New(t, duty.Mount, activity.Mount, rooms.Mount)
	h := member(w, "housekeeping")
	m := member(w, "manager")
	idOf := func(r testkit.Reply) string {
		var b struct{ ID string }
		testkit.Must(t, json.Unmarshal([]byte(r.Body), &b))
		return b.ID
	}
	rt := idOf(m.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	room := idOf(m.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, rt)).Want(t, 201))

	h.Do("POST", "/api/duty/start", &w.A1, `{"plannedEnd":"2026-11-23T20:00:00Z"}`).Want(t, 201)
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into housekeeping_task (id, organization_id, property_id, room_id, date, status, assigned_to, created_at, done_at)
			values ($1, $2, $3, $4, '2026-11-23', 'done', $5, $6, $6)`, uuid.New(), w.OrgA, w.A1, room, h.ID, time.Date(2026, 11, 23, 18, 40, 0, 0, time.UTC))
		return err
	}))
	h.Do("GET", "/api/duty/fixes", &w.A1, "").Want(t, 403)

	w.Advance(8*time.Hour + 59*time.Minute)
	getMe(t, h)
	w.Advance(2 * time.Minute)
	getMe(t, h) // the grace has passed, so the shift closes by itself

	var fixes []fixRow
	testkit.Must(t, json.Unmarshal([]byte(m.Do("GET", "/api/duty/fixes", &w.A1, "").Want(t, 200).Body), &fixes))
	if len(fixes) != 1 || fixes[0].EndedAt != "2026-11-23T20:00:00Z" || fixes[0].SuggestedEnd == nil || *fixes[0].SuggestedEnd != "2026-11-23T18:40:00Z" {
		t.Fatalf("one fix with the last task as the suggestion: %+v", fixes)
	}
	if r := shifts(t, m)[0]; r.EndKind != "auto_closed" {
		t.Fatalf("a suggestion changes nothing by itself: %+v", r)
	}

	m.Do("POST", "/api/duty/shifts/"+fixes[0].ShiftID+"/correct", &w.A1, `{"endedAt":"2026-11-23T18:40:00Z","note":"Last task"}`).Want(t, 200)
	testkit.Must(t, json.Unmarshal([]byte(m.Do("GET", "/api/duty/fixes", &w.A1, "").Want(t, 200).Body), &fixes))
	if len(fixes) != 0 {
		t.Fatalf("a corrected shift is no longer a fix: %+v", fixes)
	}
}
