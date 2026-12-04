package app_test

import (
	"fmt"
	"hotelpms/api/internal/testkit"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Every staff address of the kitchen, housekeeping, desk and team areas, asked as each role of a brand-new hotel
// (no rooms, dishes, guests or shifts) with an id nobody has. The answer may be a refusal or an empty list, never a crash.
func TestOpsAddressesNeverCrashInAnEmptyHotel(t *testing.T) {
	w := everything(t)
	param := regexp.MustCompile(`\{[^}]+\}`)
	areas := []string{"/api/meals", "/api/rooms", "/api/housekeeping", "/api/issues", "/api/lost", "/api/duty", "/api/schedule", "/api/staff", "/api/colleagues", "/api/room-"}
	for _, role := range []string{"owner", "manager", "front_desk", "housekeeping", "kitchen"} {
		var home *uuid.UUID // an owner belongs to the whole organization
		if role != "owner" {
			home = &w.A1
		}
		p := w.Member(w.OrgA, home, role)
		for _, path := range routePaths(t) {
			ok := false
			for _, a := range areas {
				ok = ok || strings.HasPrefix(path, a)
			}
			if !ok {
				continue
			}
			url := param.ReplaceAllString(path, nobody)
			for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
				if got := p.Do(method, url, &w.A1, `{}`).Status; got >= 500 {
					t.Errorf("%s got %d on %s %s", role, got, method, url)
				}
			}
		}
	}
}

// Staff type whatever they like into names and notes: a NUL byte pasted from a spreadsheet, right-to-left text,
// emoji, and very long names. The answer is saved or refused with a message, never a crash.
func TestOddTextInOpsFormsIsSavedOrRefusedNeverACrash(t *testing.T) {
	w := everything(t)
	owner := w.Member(w.OrgA, nil, "owner")
	hk := w.Member(w.OrgA, &w.A1, "housekeeping")
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	id := func(r testkit.Reply) string {
		return regexp.MustCompile(`"id":"([^"]+)"`).FindStringSubmatch(r.Body)[1]
	}
	rt := id(owner.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	room := id(owner.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, rt)).Want(t, 201))
	texts := map[string]string{
		"nul":        "Broken\u0000lamp",
		"rtl":        "مصباح مكسور بجانب السرير \u202e abc",
		"emoji":      "Lamp 💡 broken 🛏️",
		"long":       strings.Repeat("Nguyễn Thị Minh Khai ", 120),
		"vietnamese": strings.Repeat("Đèn ngủ bị hỏng, ổ cắm bị cháy. ", 40),
		"blank":      "   ",
	}
	for name, text := range texts {
		for _, c := range []struct {
			p      *testkit.Person
			method string
			path   string
			body   string
		}{
			{hk, "POST", "/api/maintenance-tickets", fmt.Sprintf(`{"roomId":%q,"description":%q}`, room, text)},
			{hk, "POST", "/api/lost-items", fmt.Sprintf(`{"description":%q,"location":%q,"foundOn":"2026-11-23"}`, text, text)},
			{owner, "POST", "/api/room-types", fmt.Sprintf(`{"name":%q,"baseGuests":2,"maxGuests":3,"beds":%q}`, text+"x", text)},
			{owner, "POST", "/api/rooms", fmt.Sprintf(`{"roomTypeId":%q,"number":%q,"floor":1}`, rt, text)},
			{cook, "POST", "/api/meals/dishes", fmt.Sprintf(`{"name":%q,"allergens":[],"allergensRecorded":true}`, text)},
			{cook, "POST", "/api/meals/ingredients", fmt.Sprintf(`{"name":%q,"unit":"kg"}`, text)},
		} {
			// the text is already JSON-escaped for the NUL, so it goes in as written
			body := strings.ReplaceAll(c.body, `\u0000`, `\u0000`)
			if got := c.p.Do(c.method, c.path, &w.A1, body).Status; got >= 500 {
				t.Errorf("%s text: %s %s answered %d", name, c.method, c.path, got)
			}
		}
	}
}
