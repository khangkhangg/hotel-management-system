package siteprofile_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
	"hotelpms/api/internal/testkit"
	"hotelpms/api/internal/translate"
	"hotelpms/api/migrations"
)

type roomContent struct {
	ID     string
	Name   string
	Beds   string
	SizeM2 int
	Photos []struct {
		ID, Caption   string
		Width, Height int
	}
	Descriptions map[string]string
	Auto         []string
}

func (h *hotel) sql(t *testing.T, query string, args ...any) (n int64) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		tag, err := tx.Exec(testkit.Ctx, query, args...)
		n = tag.RowsAffected()
		return err
	}))
	return n
}

func (h *hotel) roomType(t *testing.T, prop uuid.UUID, name string) string {
	t.Helper()
	id := uuid.New()
	h.sql(t, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, size_m2, beds, created_at) values ($1, $2, $3, $4, 2, 2, 24, '1 double', now())`, id, h.w.OrgA, prop, name)
	return id.String()
}

func (h *hotel) rooms(t *testing.T) (out []roomContent) {
	t.Helper()
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/site/rooms", &h.prop, "").Want(t, 200).Body), &out))
	return out
}

func roomUpload(roomType, caption, data string) string {
	return fmt.Sprintf(`{"kind":"room","roomTypeId":%q,"caption":%q,"data":%q}`, roomType, caption, data)
}

func (h *hotel) add(t *testing.T, body string) string {
	t.Helper()
	var out struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("POST", "/api/site/photos", &h.prop, body).Want(t, 201).Body), &out))
	return out.ID
}

func TestRoomPhotosAreListedWithTheirRoomAndSize(t *testing.T) {
	h := newHotel(t)
	twin := h.roomType(t, h.prop, "Twin")
	deluxe := h.roomType(t, h.prop, "Deluxe")
	phone := base64.StdEncoding.EncodeToString(turned(jpegOf(t, marked(80, 40)), 6))
	id := h.add(t, roomUpload(deluxe, "Window", phone))
	got := h.rooms(t)
	if len(got) != 2 || got[0].ID != deluxe || got[0].Name != "Deluxe" || got[0].Beds != "1 double" || got[0].SizeM2 != 24 || got[1].ID != twin {
		t.Fatalf("%+v", got)
	}
	if p := got[0].Photos; len(p) != 1 || p[0].ID != id || p[0].Caption != "Window" || p[0].Width != 40 || p[0].Height != 80 {
		t.Fatalf("%+v", p)
	}
	body := h.owner.Do("GET", "/api/site/rooms", &h.prop, "").Want(t, 200).Body
	if !strings.Contains(body, `"photos":[],"descriptions":{},"auto":[]`) {
		t.Fatalf("a room with nothing needs empty lists: %s", body)
	}
	// the hotel gallery stores sizes too
	h.add(t, upload("gallery", "", base64.StdEncoding.EncodeToString(pngOf(t, image.NewNRGBA(image.Rect(0, 0, 30, 20))))))
	h.owner.Do("GET", "/api/site", &h.prop, "").Want(t, 200, `"width":30,"height":20`)
}

func TestARoomHoldsSixPhotosAndTheGalleryLimitIsItsOwn(t *testing.T) {
	h := newHotel(t)
	deluxe, twin := h.roomType(t, h.prop, "Deluxe"), h.roomType(t, h.prop, "Twin")
	for range 6 {
		h.add(t, roomUpload(deluxe, "", png))
		h.add(t, roomUpload(twin, "", png))
	}
	h.owner.Do("POST", "/api/site/photos", &h.prop, roomUpload(deluxe, "", png)).Want(t, 409, "too_many_room_photos")
	for range 12 {
		h.add(t, upload("gallery", "", png))
	}
	h.owner.Do("POST", "/api/site/photos", &h.prop, upload("gallery", "", png)).Want(t, 409, "too_many_photos")
	if got := h.get(t); len(got.Photos) != 12 {
		t.Fatalf("room photos are in the gallery: %d", len(got.Photos))
	}
}

func TestARoomPhotoNeedsARoomOfThisPropertyAndTheOwner(t *testing.T) {
	h := newHotel(t)
	mine, theirs := h.roomType(t, h.prop, "Deluxe"), h.roomType(t, h.w.A2, "Deluxe")
	for _, id := range []string{theirs, uuid.NewString()} {
		h.owner.Do("POST", "/api/site/photos", &h.prop, roomUpload(id, "", png)).Want(t, 404)
	}
	h.owner.Do("POST", "/api/site/photos", &h.prop, upload("room", "", png)).Want(t, 400)
	h.owner.Do("POST", "/api/site/photos", &h.prop, fmt.Sprintf(`{"kind":"gallery","roomTypeId":%q,"caption":"","data":%q}`, mine, png)).Want(t, 400)
	h.mgr.Do("POST", "/api/site/photos", &h.prop, roomUpload(mine, "", png)).Want(t, 403)
	for _, p := range []*testkit.Person{h.mgr, h.desk} {
		p.Do("GET", "/api/site/rooms", &h.prop, "").Want(t, 403)
	}
	if got := h.rooms(t); len(got) != 1 || len(got[0].Photos) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestAPictureWithTooManyPixelsIsRefused(t *testing.T) {
	h := newHotel(t)
	bomb := base64.StdEncoding.EncodeToString(pngClaiming(20000, 20000))
	for _, body := range []string{upload("gallery", "", bomb), upload("logo", "", bomb), roomUpload(h.roomType(t, h.prop, "Deluxe"), "", bomb)} {
		h.owner.Do("POST", "/api/site/photos", &h.prop, body).Want(t, 413, "too_large")
	}
}

func TestShowFirstAndTheOtherPhotoRoutesWorkForRooms(t *testing.T) {
	h := newHotel(t)
	deluxe, twin := h.roomType(t, h.prop, "Deluxe"), h.roomType(t, h.prop, "Twin")
	h.add(t, upload("gallery", "Pool", png))
	lobby := h.add(t, upload("gallery", "Lobby", png))
	first, second := h.add(t, roomUpload(deluxe, "a", png)), h.add(t, roomUpload(deluxe, "b", png))
	h.add(t, roomUpload(twin, "c", png))
	other := h.add(t, roomUpload(twin, "d", png))
	cover := func(id string) {
		h.owner.Do("PUT", "/api/site/photos/"+id+"/cover", &h.prop, "").Want(t, 204)
	}
	cover(lobby)
	cover(other)
	cover(second)
	rooms := h.rooms(t)
	if rooms[0].Photos[0].ID != second || rooms[1].Photos[0].ID != other {
		t.Fatalf("each room keeps its own first photo: %+v", rooms)
	}
	if g := h.get(t).Photos; g[0].ID != lobby || !g[0].Cover {
		t.Fatalf("the hotel cover changed: %+v", g)
	}
	cover(first)
	if got := h.rooms(t)[0].Photos[0].ID; got != first {
		t.Fatalf("a new first photo replaces the old one: %s", got)
	}
	h.owner.Do("PUT", "/api/site/photos/"+first, &h.prop, `{"caption":"The bed"}`).Want(t, 204)
	if got := h.rooms(t)[0].Photos[0].Caption; got != "The bed" {
		t.Fatalf("caption %q", got)
	}
	h.owner.Do("DELETE", "/api/site/photos/"+first, &h.prop, "").Want(t, 204)
	if got := h.rooms(t)[0].Photos; len(got) != 1 || got[0].ID != second {
		t.Fatalf("%+v", got)
	}
	var audited int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from audit_log where action = 'site.photo_added' and after->>'roomTypeId' = $1`, deluxe).Scan(&audited)
	}))
	if audited != 2 {
		t.Fatalf("%d room uploads audited", audited)
	}
}

func TestRemovingARoomTypeRemovesItsPhotosAndTexts(t *testing.T) {
	h := newHotel(t)
	deluxe := h.roomType(t, h.prop, "Deluxe")
	h.add(t, roomUpload(deluxe, "", png))
	h.owner.Do("PUT", "/api/site/rooms/"+deluxe+"/texts/en", &h.prop, `{"body":"Quiet."}`).Want(t, 204)
	// the app role may not delete room types, so the table owner does
	owner, err := pgx.Connect(testkit.Ctx, testdb.MigratorURL(h.w.Pool))
	testkit.Must(t, err)
	defer owner.Close(testkit.Ctx)
	testkit.Must(t, pgx.BeginFunc(testkit.Ctx, owner, func(tx pgx.Tx) error {
		if _, err := tx.Exec(testkit.Ctx, `select set_config('app.org_id', $1, true)`, h.w.OrgA.String()); err != nil {
			return err
		}
		tag, err := tx.Exec(testkit.Ctx, `delete from room_type where id = $1`, deluxe)
		if err == nil && tag.RowsAffected() != 1 {
			err = fmt.Errorf("%d room types deleted", tag.RowsAffected())
		}
		return err
	}))
	if n := h.sql(t, `select from property_photo`) + h.sql(t, `select from room_type_text`); n != 0 {
		t.Fatalf("%d rows left", n)
	}
}

func TestTheRoomContentMigrationRollsBackWithRoomPhotosStored(t *testing.T) {
	h := newHotel(t)
	h.add(t, roomUpload(h.roomType(t, h.prop, "Deluxe"), "", png))
	h.add(t, upload("gallery", "", png))
	file, err := migrations.FS.ReadFile("0510_room_content.sql")
	testkit.Must(t, err)
	up, down, _ := strings.Cut(string(file), "-- +goose Down")
	owner, err := pgx.Connect(testkit.Ctx, testdb.MigratorURL(h.w.Pool))
	testkit.Must(t, err)
	defer owner.Close(testkit.Ctx)
	for _, part := range []string{down, up} {
		_, err := owner.Exec(testkit.Ctx, part)
		testkit.Must(t, err)
	}
	if n := h.sql(t, `select from property_photo`); n != 1 {
		t.Fatalf("%d photos left, want the gallery photo", n)
	}
}

func TestARoomDescriptionIsKeptPerLanguage(t *testing.T) {
	h := newHotel(t)
	deluxe, theirs := h.roomType(t, h.prop, "Deluxe"), h.roomType(t, h.w.A2, "Deluxe")
	put := func(id, locale, body string, want int, contains ...string) {
		t.Helper()
		h.owner.Do("PUT", "/api/site/rooms/"+id+"/texts/"+locale, &h.prop, fmt.Sprintf(`{"body":%q}`, body)).Want(t, want, contains...)
	}
	put(deluxe, "en", "  A quiet room.  ", 204)
	put(deluxe, "zh-Hans", strings.Repeat("静", 300), 204)
	put(deluxe, "en", strings.Repeat("a", 301), 400, "too_long")
	put(deluxe, "vi", "x", 400)
	put(theirs, "en", "x", 404)
	put("not-an-id", "en", "x", 404)
	h.mgr.Do("PUT", "/api/site/rooms/"+deluxe+"/texts/en", &h.prop, `{"body":"x"}`).Want(t, 403)
	if got := h.rooms(t)[0].Descriptions; len(got) != 2 || got["en"] != "A quiet room." {
		t.Fatalf("%v", got)
	}
	put(deluxe, "en", " ", 204)
	if got := h.rooms(t)[0].Descriptions; len(got) != 1 {
		t.Fatalf("an empty text stayed: %v", got)
	}
	var audited int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from audit_log where action = 'site.room_text_changed' and after->>'roomTypeId' = $1`, deluxe).Scan(&audited)
	}))
	if audited != 3 {
		t.Fatalf("%d text changes audited", audited)
	}
}

func TestTranslatingARoomFillsOnlyTheEmptyLanguages(t *testing.T) {
	fake := translate.NewFake()
	h := newHotelWith(t, fake)
	deluxe, theirs := h.roomType(t, h.prop, "Deluxe"), h.roomType(t, h.w.A2, "Deluxe")
	put := func(locale, body string) {
		h.owner.Do("PUT", "/api/site/rooms/"+deluxe+"/texts/"+locale, &h.prop, fmt.Sprintf(`{"body":%q}`, body)).Want(t, 204)
	}
	to := "/api/site/rooms/" + deluxe + "/translate"
	h.owner.Do("POST", to, &h.prop, `{"from":"en"}`).Want(t, 400, "nothing_to_translate")
	put("en", "A quiet room.")
	put("fr", "Notre chambre")
	h.mgr.Do("POST", to, &h.prop, `{"from":"en"}`).Want(t, 403)
	h.owner.Do("POST", to, &h.prop, `{"from":"vi"}`).Want(t, 400)
	h.owner.Do("POST", "/api/site/rooms/"+theirs+"/translate", &h.prop, `{"from":"en"}`).Want(t, 404)
	h.owner.Do("POST", to, &h.prop, `{"from":"en"}`).Want(t, 200, `"created":8`)
	got := h.rooms(t)[0]
	if got.Descriptions["es"] != "[es] A quiet room." || got.Descriptions["fr"] != "Notre chambre" || len(got.Auto) != 8 {
		t.Fatalf("%+v", got)
	}
	calls := fake.Calls
	h.owner.Do("POST", to, &h.prop, `{"from":"en"}`).Want(t, 200, `"created":0`)
	if fake.Calls != calls {
		t.Fatal("the service was asked again for texts that are already there")
	}
	put("es", "Una habitación tranquila.")
	if got := h.rooms(t)[0]; len(got.Auto) != 7 {
		t.Fatalf("an edited draft is still marked: %v", got.Auto)
	}
}

func TestRoomTranslationNeedsAServiceAndOneFailureSavesNothing(t *testing.T) {
	h := newHotel(t)
	deluxe := h.roomType(t, h.prop, "Deluxe")
	h.owner.Do("POST", "/api/site/rooms/"+deluxe+"/translate", &h.prop, `{"from":"en"}`).Want(t, 503, "translation_off")

	fake := translate.NewFake()
	h = newHotelWith(t, fake)
	deluxe = h.roomType(t, h.prop, "Deluxe")
	h.owner.Do("PUT", "/api/site/rooms/"+deluxe+"/texts/en", &h.prop, `{"body":"A quiet room."}`).Want(t, 204)
	fake.Fail = true
	h.owner.Do("POST", "/api/site/rooms/"+deluxe+"/translate", &h.prop, `{"from":"en"}`).Want(t, 502, "translation_failed")
	if got := h.rooms(t)[0].Descriptions; len(got) != 1 {
		t.Fatalf("a failed translation left texts behind: %v", got)
	}
}
