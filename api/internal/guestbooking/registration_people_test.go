package guestbooking_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"

	"hotelpms/api/internal/db/testdb"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/testkit"
	"hotelpms/api/migrations"
)

type person struct {
	ID             string `json:"id"`
	FullName       string `json:"fullName"`
	DocumentNumber string `json:"documentNumber"`
	Status         string `json:"status"`
	DocumentPhoto  string `json:"documentPhoto"`
}

func people(t *testing.T, p *testkit.Person, h *hotel, id string) []person {
	t.Helper()
	var out struct{ People []person }
	testkit.Must(t, json.Unmarshal([]byte(p.Do("GET", "/api/reservations/"+id+"/registration", h.prop, "").Want(t, 200).Body), &out))
	return out.People
}

// second is another guest of the same booking.
func second(extra string) string {
	return strings.NewReplacer("Anna Meyer", "Ben Meyer", "C01X00T47", "D22").Replace(reg(extra))
}

func TestEveryGuestOfABookingKeepsAnOwnRegistration(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	id, tok := stayID(t, h, m.Code), h.link(t, m.Code, "mai@hotel.com")
	url, desktop := "/api/manage/"+tok+"/registration", "/api/reservations/"+id+"/registration"

	h.w.Anon("PUT", url, reg("")).Want(t, 200)
	h.w.Anon("PUT", url, second("")).Want(t, 200)
	h.w.Anon("PUT", url, strings.Replace(second(""), "D22", "d22", 1)).Want(t, 200) // the same person again
	h.w.Anon("GET", url, "").Want(t, 200, `"people":2`, `"status":"received"`, `"photoDays":30`)
	got := people(t, desk, h, id)
	if len(got) != 2 || got[0].FullName != "Anna Meyer" || got[1].FullName != "Ben Meyer" {
		t.Fatalf("people = %+v", got)
	}
	r := h.mgr.Do("GET", "/api/registrations/export?from=2026-12-01&to=2026-12-20", h.prop, "").Want(t, 200, "Anna Meyer", "Ben Meyer")
	if n := strings.Count(strings.TrimSpace(r.Body), "\n"); n != 2 {
		t.Fatalf("export rows = %d", n)
	}

	// The desk checks one person. The guest can still change or add the others.
	anna := got[0].ID
	desk.Do("PUT", desktop, h.prop, reg(`,"id":"`+anna+`"`)).Want(t, 200)
	h.w.Anon("PUT", url, reg("")).Want(t, 409, "already_verified")
	h.w.Anon("GET", url, "").Want(t, 200, `"status":"received"`)
	h.w.Anon("PUT", url, second("")).Want(t, 200)

	// The desk corrects a typed number by id, and cannot give 2 people 1 number.
	desk.Do("PUT", desktop, h.prop, strings.Replace(second(`,"id":"`+got[1].ID+`"`), "D22", "D23", 1)).Want(t, 200)
	desk.Do("PUT", desktop, h.prop, reg(`,"id":"`+got[1].ID+`"`)).Want(t, 409, "duplicate")
	desk.Do("PUT", desktop, h.prop, reg(`,"id":"00000000-0000-0000-0000-000000000001"`)).Want(t, 404)
	if now := people(t, desk, h, id); len(now) != 2 || now[1].DocumentNumber != "D23" || now[1].Status != "verified" {
		t.Fatalf("after the correction = %+v", now)
	}
	h.w.Anon("GET", url, "").Want(t, 200, `"status":"verified"`)

	h.w.Member(h.w.OrgA, h.prop, "housekeeping").Do("DELETE", desktop+"?person="+anna, h.prop, "").Want(t, 403)
	desk.Do("DELETE", desktop+"?person="+anna, h.prop, "").Want(t, 204)
	desk.Do("DELETE", desktop+"?person="+anna, h.prop, "").Want(t, 404)
	if now := people(t, desk, h, id); len(now) != 1 {
		t.Fatalf("after the removal = %+v", now)
	}
}

func TestAGuestLinkAddsAtMost20People(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	url := "/api/manage/" + h.link(t, m.Code, "mai@hotel.com") + "/registration"
	for i := 0; i < 20; i++ {
		h.w.Anon("PUT", url, strings.Replace(reg(""), "C01X00T47", fmt.Sprintf("N%d", i), 1)).Want(t, 200)
	}
	h.w.Anon("PUT", url, reg("")).Want(t, 409, "too_many")
	h.w.Anon("PUT", url, strings.Replace(reg(""), "C01X00T47", "N3", 1)).Want(t, 200)
}

func TestIDPhotosAreDeletedAfterTheStayAndOnCancelButTheFieldsStay(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	photo := `,"documentPhoto":"data:image/png;base64,` + tinyPNG + `"`
	stay := func(from, to string) (string, string) {
		m := h.book(t, "hotel", from, to)
		id := stayID(t, h, m.Code)
		desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg(photo)).Want(t, 200)
		return id, m.Code
	}
	has := func(id string) bool {
		got := people(t, desk, h, id)
		if len(got) != 1 || got[0].DocumentNumber != "C01X00T47" {
			t.Fatalf("the registration fields must stay: %+v", got)
		}
		return got[0].DocumentPhoto != ""
	}
	sweep := func(day string) {
		now, err := time.Parse("2006-01-02", day)
		testkit.Must(t, err)
		testkit.Must(t, guestbooking.DropPhotos(testkit.Ctx, h.w.Pool, now.Add(5*time.Hour)))
	}

	cancelled, _ := stay("2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/reservations/"+cancelled+"/cancel", h.prop, `{}`).Want(t, 204)
	if has(cancelled) {
		t.Fatal("cancelling keeps the photo")
	}

	left, _ := stay("2026-12-10", "2026-12-12")
	inHouse, code := stay("2026-12-10", "2026-12-12")
	// The arrival day is still ahead, so the desk route cannot check this stay in.
	h.sql(t, `update reservation set status = 'checked_in' where code = $1`, code)

	h.mgr.Do("PUT", "/api/registration/settings", h.prop, `{"photoDays":5}`).Want(t, 403)
	h.owner.Do("PUT", "/api/registration/settings", h.prop, `{"photoDays":-1}`).Want(t, 400)
	h.owner.Do("PUT", "/api/registration/settings", h.prop, `{"photoDays":366}`).Want(t, 400)
	h.owner.Do("PUT", "/api/registration/settings", h.prop, `{}`).Want(t, 400)
	h.mgr.Do("GET", "/api/registration/settings", h.prop, "").Want(t, 200, `"photoDays":30`)
	h.owner.Do("PUT", "/api/registration/settings", h.prop, `{"photoDays":5}`).Want(t, 204)
	h.mgr.Do("GET", "/api/registration/settings", h.prop, "").Want(t, 200, `"photoDays":5`)

	sweep("2026-12-16")
	if !has(left) {
		t.Fatal("deleted before the 5th day after departure")
	}
	sweep("2026-12-17")
	if has(left) {
		t.Fatal("the photo stayed 5 days after departure")
	}
	if !has(inHouse) {
		t.Fatal("a guest still in house loses the photo")
	}
	// The count starts at the day the guest really checked out.
	h.sql(t, `update reservation set status = 'checked_out', checked_out_at = '2026-12-20 03:00Z' where id = $1`, inHouse)
	sweep("2026-12-24")
	if !has(inHouse) {
		t.Fatal("deleted before the 5th day after check-out")
	}
	sweep("2026-12-25")
	if has(inHouse) {
		t.Fatal("the photo stayed 5 days after check-out")
	}
}

func TestCheckOutRecordsItsTime(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-11-23", "2026-11-25")
	h.checkIn(t, m.Code)
	h.owner.Do("POST", "/api/reservations/"+stayID(t, h, m.Code)+"/check-out", h.prop, `{}`).Want(t, 204)
	if n := h.row(t, `select count(*)::text from reservation where code = $1 and checked_out_at is not null`, m.Code); n != "1" {
		t.Fatal("check-out time is missing")
	}
}

func TestTheRegistrationMigrationKeepsExistingRows(t *testing.T) {
	h := newHotel(t, 1)
	id := stayID(t, h, h.book(t, "hotel", "2026-12-10", "2026-12-12").Code)
	sqlDB, err := sql.Open("pgx", testdb.MigratorURL(h.w.Pool))
	testkit.Must(t, err)
	defer sqlDB.Close()
	goose.SetBaseFS(migrations.FS)
	testkit.Must(t, goose.SetDialect("postgres"))
	testkit.Must(t, goose.DownTo(sqlDB, ".", 422))
	h.sql(t, `insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality, document_type, document_number, arrival_date, departure_date, created_at, updated_at)
		values (gen_random_uuid(), $1, $2, $3, 'Old Guest', '1990-01-01', 'other', 'DE', 'passport', 'OLD1', '2026-12-10', '2026-12-12', now(), now())`, h.w.OrgA, h.prop, id)
	testkit.Must(t, goose.Up(sqlDB, ".", goose.WithAllowMissing()))
	got := people(t, h.mgr, h, id)
	if len(got) != 1 || got[0].FullName != "Old Guest" || got[0].DocumentNumber != "OLD1" {
		t.Fatalf("people = %+v", got)
	}
}
