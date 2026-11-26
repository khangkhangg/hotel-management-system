package housekeeping_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const pngHeader = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"

func TestAProblemCanCarryOnePhotoThatIsSniffedAndCapped(t *testing.T) {
	h := newHotel(t, 1)
	ticket := idOf(t, h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Bedside lamp broken"}`, h.roomID("101"))).Want(t, 201))
	idOf(t, h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Tap drips"}`, h.roomID("101"))).Want(t, 201))
	path := "/api/maintenance-tickets/" + ticket + "/photo"

	h.keeper.Do("GET", path, &h.prop, "").Want(t, 404)
	h.keeper.Do("POST", path, &h.prop, "not an image at all").Want(t, 400, "bad_photo")
	h.keeper.Do("POST", path, &h.prop, pngHeader+strings.Repeat("x", 2<<20)).Want(t, 413, "photo_too_big")
	h.keeper.Do("POST", path, &h.prop, pngHeader+"data").Want(t, 204)
	if got := h.mgr.Do("GET", path, &h.prop, "").Want(t, 200).Body; got != pngHeader+"data" {
		t.Fatalf("the photo came back changed: %q", got)
	}
	h.w.Anon("GET", path, "").Want(t, 401)

	var list []struct {
		ID       string
		HasPhoto bool
	}
	must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200).Body), &list))
	if len(list) != 2 {
		t.Fatalf("%d tickets", len(list))
	}
	for _, x := range list {
		if x.HasPhoto != (x.ID == ticket) {
			t.Fatalf("ticket %s hasPhoto=%v, only %s has a photo", x.ID, x.HasPhoto, ticket)
		}
	}
}
