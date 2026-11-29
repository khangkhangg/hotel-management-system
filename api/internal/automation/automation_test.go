package automation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/automation"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/messaging"
	"hotelpms/api/internal/notes"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

var ctx = context.Background()

type hotel struct {
	w         *testkit.World
	mgr, desk *testkit.Person
	rt, rp    string
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newHotel(t *testing.T) *hotel {
	t.Helper()
	w := testkit.New(t, rooms.Mount, booking.Mount, notes.Mount(nil), automation.Mount, messaging.Mount)
	h := &hotel{w: w, mgr: w.Member(w.OrgA, &w.A1, "manager"), desk: w.Member(w.OrgA, &w.A1, "front_desk")}
	id := func(r testkit.Reply) string {
		var v struct{ ID string }
		must(t, json.Unmarshal([]byte(r.Body), &v))
		return v.ID
	}
	h.rt = id(h.mgr.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	h.mgr.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, h.rt)).Want(t, 201)
	h.rp = id(h.mgr.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, h.rt)).Want(t, 201))
	h.mgr.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-20","to":"2027-01-01","price":10000}`, h.rp)).Want(t, 200)
	return h
}

func (h *hotel) book(from, to string) string {
	h.w.T.Helper()
	r := h.desk.Do("POST", "/api/reservations", &h.w.A1, fmt.Sprintf(
		`{"guest":{"name":"Mai Pham","email":"mai@hotel.com","phone":"+84 90 000 0000"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":2,"children":0}]}`, h.rt, h.rp, from, to)).Want(h.w.T, 201)
	var v struct{ ID string }
	must(h.w.T, json.Unmarshal([]byte(r.Body), &v))
	return v.ID
}

func (h *hotel) room() string {
	var rows []struct{ ID, Number string }
	must(h.w.T, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/rooms", &h.w.A1, "").Want(h.w.T, 200).Body), &rows))
	return rows[0].ID
}

func (h *hotel) run() {
	h.w.T.Helper()
	must(h.w.T, automation.Run(ctx, h.w.Pool, h.w.Now))
}

// at moves the clock to the given time on 23 Nov and renews everyone's session.
func (h *hotel) at(hour, min int) {
	h.w.Now = time.Date(2026, 11, 23, hour, min, 0, 0, time.UTC)
	h.w.Advance(0)
}

func (h *hotel) set(kind string, on bool, extra string) {
	h.w.T.Helper()
	h.mgr.Do("PUT", "/api/automations/"+kind, &h.w.A1, fmt.Sprintf(`{"enabled":%v%s}`, on, extra)).Want(h.w.T, 204)
}

func (h *hotel) status(id string) string {
	var d struct{ Status string }
	must(h.w.T, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+id, &h.w.A1, "").Want(h.w.T, 200).Body), &d))
	return d.Status
}

func (h *hotel) messages(id string) (out []string) {
	must(h.w.T, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select body from guest_message where reservation_id = $1 and sender = 'staff' order by created_at`, uuid.MustParse(id))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b string
			if err := rows.Scan(&b); err != nil {
				return err
			}
			out = append(out, b)
		}
		return rows.Err()
	}))
	return
}

func TestSettingsAreOffByDefaultAndOnlyManagersChangeThem(t *testing.T) {
	h := newHotel(t)
	r := h.mgr.Do("GET", "/api/automations", &h.w.A1, "").Want(t, 200)
	var list []struct {
		Kind    string `json:"kind"`
		Enabled bool   `json:"enabled"`
		Cutoff  string `json:"cutoff"`
	}
	must(t, json.Unmarshal([]byte(r.Body), &list))
	if len(list) != 3 || list[0].Kind != "no_show" || list[0].Cutoff != "18:00" {
		t.Fatalf("want 3 settings, no_show first with cutoff 18:00, got %+v", list)
	}
	for _, s := range list {
		if s.Enabled {
			t.Fatalf("%s is on by default", s.Kind)
		}
	}
	h.desk.Do("PUT", "/api/automations/no_show", &h.w.A1, `{"enabled":true}`).Want(t, 403)
	h.mgr.Do("PUT", "/api/automations/nonsense", &h.w.A1, `{"enabled":true}`).Want(t, 404)
	h.mgr.Do("PUT", "/api/automations/no_show", &h.w.A1, `{"enabled":true,"cutoff":"25:99"}`).Want(t, 400)
	h.set("no_show", true, `,"cutoff":"20:30"`)
	h.set("no_show", false, "")
	h.mgr.Do("GET", "/api/automations", &h.w.A1, "").Want(t, 200, `"enabled":false,"cutoff":"20:30"`)
	h.set("no_show", true, "")
	h.mgr.Do("GET", "/api/automations", &h.w.A1, "").Want(t, 200, `"enabled":true`, `"cutoff":"20:30"`)
}

func TestNoShowWaitsForTheCutoffAndOnlyRunsWhenSwitchedOn(t *testing.T) {
	h := newHotel(t)
	id := h.book("2026-11-23", "2026-11-25")
	h.run() // switched off
	h.at(20, 0)
	h.run()
	if got := h.status(id); got != "confirmed" {
		t.Fatalf("switched off, status %q", got)
	}
	h.set("no_show", true, "")
	h.at(12, 0)
	h.run()
	if got := h.status(id); got != "confirmed" {
		t.Fatalf("before the cut-off, status %q", got)
	}
	h.at(18, 30)
	h.run()
	if got := h.status(id); got != "no_show" {
		t.Fatalf("after the cut-off, status %q", got)
	}
	h.mgr.Do("GET", "/api/reservations/"+id+"/thread", &h.w.A1, "").Want(t, 200, `"author":"Automatic"`, "reservation.no_show", `"undoable":true`)
}

func TestAnAutomaticNoShowCanBeUndoneLaterByAnyoneAndDoesNotComeBack(t *testing.T) {
	h := newHotel(t)
	id := h.book("2026-11-23", "2026-11-25")
	h.set("no_show", true, "")
	h.at(19, 0)
	h.run()
	h.at(23, 30) // far past a person's two minutes
	h.desk.Do("POST", "/api/reservations/"+id+"/undo", &h.w.A1, "").Want(t, 204)
	if got := h.status(id); got != "confirmed" {
		t.Fatalf("after undo, status %q", got)
	}
	h.run()
	if got := h.status(id); got != "confirmed" {
		t.Fatalf("the automation ran again after an undo: %q", got)
	}
}

func TestAnAutomaticActionCannotBeUndoneAfterItsWindow(t *testing.T) {
	h := newHotel(t)
	id := h.book("2026-11-23", "2026-11-25")
	h.set("no_show", true, "")
	h.at(19, 0)
	h.run()
	was := booking.AutoUndoWindow
	booking.AutoUndoWindow = time.Nanosecond
	defer func() { booking.AutoUndoWindow = was }()
	time.Sleep(5 * time.Millisecond)
	h.desk.Do("POST", "/api/reservations/"+id+"/undo", &h.w.A1, "").Want(t, 409, "nothing_to_undo")
	h.mgr.Do("GET", "/api/reservations/"+id+"/thread", &h.w.A1, "").Want(t, 200, "reservation.no_show")
	if got := h.status(id); got != "no_show" {
		t.Fatalf("status %q", got)
	}
}

func TestRoomReadyMessageIsSentOnceWhenTheRoomIsClean(t *testing.T) {
	h := newHotel(t)
	id := h.book("2026-11-23", "2026-11-25")
	room := h.room()
	h.desk.Do("POST", "/api/reservations/"+id+"/assign", &h.w.A1, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	h.set("room_ready", true, "")
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update room set status = 'dirty' where id = $1`, room)
		return err
	}))
	h.run()
	if n := len(h.messages(id)); n != 0 {
		t.Fatalf("a dirty room got a ready message (%d)", n)
	}
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update room set status = 'clean' where id = $1`, room)
		return err
	}))
	h.run()
	h.run()
	if m := h.messages(id); len(m) != 1 {
		t.Fatalf("want 1 ready message, got %v", m)
	}
	h.mgr.Do("GET", "/api/reservations/"+id+"/thread", &h.w.A1, "").Want(t, 200, "reservation.room_ready_sent", `"author":"Automatic"`)
	h.desk.Do("POST", "/api/reservations/"+id+"/undo", &h.w.A1, "").Want(t, 204)
	if n := len(h.messages(id)); n != 0 {
		t.Fatalf("undo left %d messages", n)
	}
	h.run()
	if n := len(h.messages(id)); n != 0 {
		t.Fatalf("the message came back after an undo (%d)", n)
	}
}

func TestReviewRequestFollowsCheckOut(t *testing.T) {
	h := newHotel(t)
	id := h.book("2026-11-23", "2026-11-25")
	room := h.room()
	h.desk.Do("POST", "/api/reservations/"+id+"/assign", &h.w.A1, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	h.set("review_request", true, "")
	h.desk.Do("POST", "/api/reservations/"+id+"/check-in", &h.w.A1, "").Want(t, 204)
	h.run()
	if n := len(h.messages(id)); n != 0 {
		t.Fatalf("a guest still in the house got a review request (%d)", n)
	}
	h.desk.Do("POST", "/api/reservations/"+id+"/check-out", &h.w.A1, "").Want(t, 204)
	h.run()
	h.run()
	if m := h.messages(id); len(m) != 1 {
		t.Fatalf("want 1 review request, got %v", m)
	}
	h.mgr.Do("GET", "/api/reservations/"+id+"/thread", &h.w.A1, "").Want(t, 200, "reservation.review_requested")
}

func TestRoomReadyUsesTheHotelsOwnWordsAndIsLogged(t *testing.T) {
	h := newHotel(t)
	id := h.book("2026-11-23", "2026-11-25")
	room := h.room()
	h.desk.Do("POST", "/api/reservations/"+id+"/assign", &h.w.A1, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	var ts []struct{ ID, RuleKind string }
	must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/messages/templates", &h.w.A1, "").Want(t, 200).Body), &ts))
	for _, x := range ts {
		if x.RuleKind == "room_ready" {
			h.mgr.Do("PUT", "/api/messages/templates/"+x.ID+"/texts/en", &h.w.A1, `{"subject":"Ready","body":"Hi {guest name}, room for {booking code} is ready."}`).Want(t, 204)
		}
	}
	h.set("room_ready", true, "")
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update room set status = 'dirty' where id = $1`, room)
		return err
	}))
	h.run()
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update room set status = 'clean' where id = $1`, room)
		return err
	}))
	h.run()
	m := h.messages(id)
	if len(m) != 1 || !strings.HasPrefix(m[0], "Hi Mai Pham, room for ") {
		t.Fatalf("messages %q", m)
	}
	var n int
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from message_log where kind = 'room_ready' and status = 'sent'`).Scan(&n)
	}))
	if n != 1 {
		t.Fatalf("%d log rows, want 1", n)
	}
}
