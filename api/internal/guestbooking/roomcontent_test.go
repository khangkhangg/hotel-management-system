package guestbooking_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// widePicture is a 900x600 JPEG.
func widePicture(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	testkit.Must(t, jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 900, 600)), nil))
	return b.Bytes()
}

func (h *hotel) photo(t *testing.T, kind, roomType string, raw []byte) string {
	t.Helper()
	extra := ""
	if roomType != "" {
		extra = fmt.Sprintf(`"roomTypeId":%q,`, roomType)
	}
	return idOf(t, h.owner.Do("POST", "/api/site/photos", h.prop, fmt.Sprintf(`{"kind":%q,%s"caption":"","data":%q}`, kind, extra, base64.StdEncoding.EncodeToString(raw))).Want(t, 201))
}

func (h *hotel) get(t *testing.T, path string) (int, http.Header, []byte) {
	t.Helper()
	res, err := http.Get(h.w.Srv.URL + path)
	testkit.Must(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	testkit.Must(t, err)
	return res.StatusCode, res.Header, body
}

func (h *hotel) affected(t *testing.T, query string, args ...any) (n int64) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		tag, err := tx.Exec(testkit.Ctx, query, args...)
		n = tag.RowsAffected()
		return err
	}))
	return n
}

func width(t *testing.T, raw []byte) int {
	t.Helper()
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	testkit.Must(t, err)
	return cfg.Width
}

func TestThePublicPageShowsRoomPhotosAndDescriptions(t *testing.T) {
	h := newHotel(t, 1)
	id := h.photo(t, "room", h.rt, widePicture(t))
	h.owner.Do("PUT", "/api/site/rooms/"+h.rt+"/texts/fr", h.prop, `{"body":"Une chambre calme."}`).Want(t, 204)
	h.affected(t, `insert into room_type_text (organization_id, property_id, room_type_id, locale, body, auto) values ($1, $2, $3, 'es', 'Tranquila.', true)`, h.w.OrgA, h.w.A1, h.rt)
	body := h.w.Anon("GET", "/api/public/a1", "").Want(t, 200,
		`"photos":[{"id":"`+id+`","caption":"","width":900,"height":600}],"descriptions":{"es":"Tranquila.","fr":"Une chambre calme."},"autoDescriptions":["es"]`).Body
	if strings.Count(body, id) != 1 {
		t.Fatalf("a room photo is in the hotel gallery too: %s", body)
	}
	pool := h.photo(t, "gallery", "", widePicture(t))
	h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `{"id":"`+pool+`","caption":"","cover":false,"width":900,"height":600}`)
}

func TestASizedPhotoIsMadeOnceAndThenRead(t *testing.T) {
	h := newHotel(t, 1)
	raw := widePicture(t)
	url := "/api/public/a1/photos/" + h.photo(t, "gallery", "", raw)

	status, head, small := h.get(t, url+"?w=400")
	if status != 200 || width(t, small) != 400 || head.Get("Content-Type") != "image/jpeg" || head.Get("Cache-Control") != "public, max-age=86400" || head.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%d %v", status, head)
	}
	if n := h.affected(t, `update property_photo_size set data = 'saved' where width = 400`); n != 1 {
		t.Fatalf("%d copies saved", n)
	}
	if _, _, again := h.get(t, url+"?w=400"); string(again) != "saved" {
		t.Fatal("the second call did not read the saved row")
	}
	for _, q := range []string{"", "?w=9999", "?w=abc", "?w=1600"} { // 1600 is wider than the picture
		if status, _, got := h.get(t, url+q); status != 200 || !bytes.Equal(got, raw) {
			t.Fatalf("%q did not return the original: %d, %d bytes", q, status, len(got))
		}
	}
	if n := h.affected(t, `select from property_photo_size`); n != 1 {
		t.Fatalf("%d rows", n)
	}
}

func TestAWidePhotoGetsCopiesUpTo2400WithoutTouchingTheOriginal(t *testing.T) {
	h := newHotel(t, 1)
	var b bytes.Buffer
	testkit.Must(t, jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 3000, 1500)), nil))
	raw := b.Bytes()
	id := h.photo(t, "gallery", "", raw)
	for _, w := range []int{1600, 2400} {
		status, _, small := h.get(t, fmt.Sprintf("/api/public/a1/photos/%s?w=%d", id, w))
		if status != 200 || width(t, small) != w {
			t.Fatalf("w=%d gave %d, %d wide", w, status, width(t, small))
		}
	}
	if _, _, original := h.get(t, "/api/public/a1/photos/"+id); !bytes.Equal(original, raw) {
		t.Fatal("the stored original changed")
	}
}

func TestAPhotoStoredBeforeSizesGetsItsSizeOnFirstUse(t *testing.T) {
	h := newHotel(t, 1)
	id := h.photo(t, "gallery", "", widePicture(t))
	h.affected(t, `update property_photo set width = 0, height = 0`)
	h.get(t, "/api/public/a1/photos/"+id+"?w=400")
	h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `"width":900,"height":600`)
}

func TestLogosAndUnreadablePhotosAreServedAsTheyAre(t *testing.T) {
	h := newHotel(t, 1)
	// A logo within the stored size (64 to 512 px) is served as uploaded; a bigger one is shrunk to PNG.
	var small bytes.Buffer
	testkit.Must(t, jpeg.Encode(&small, image.NewGray(image.Rect(0, 0, 400, 300)), nil))
	raw := small.Bytes()
	broken := raw[:len(raw)/2]
	for _, c := range []struct {
		id   string
		want []byte
	}{{h.photo(t, "logo", "", raw), raw}, {h.photo(t, "gallery", "", broken), broken}} {
		status, head, got := h.get(t, "/api/public/a1/photos/"+c.id+"?w=400")
		if status != 200 || !bytes.Equal(got, c.want) || head.Get("Content-Type") != "image/jpeg" {
			t.Fatalf("%d, %d bytes, %v", status, len(got), head)
		}
	}
	if n := h.affected(t, `select from property_photo_size`); n != 0 {
		t.Fatalf("%d copies saved", n)
	}
}

func TestASizedPhotoCannotBeReadThroughAnotherHotelsAddress(t *testing.T) {
	h := newHotel(t, 1)
	id := h.photo(t, "gallery", "", widePicture(t))
	for range 2 { // before a copy is saved, and after
		h.w.Anon("GET", "/api/public/a2/photos/"+id+"?w=400", "").Want(t, 404)
		h.w.Anon("GET", "/api/public/b1/photos/"+id+"?w=400", "").Want(t, 404)
		h.w.Anon("GET", "/api/public/a1/photos/"+id+"?w=400", "").Want(t, 200)
	}
}
