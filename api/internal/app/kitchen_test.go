package app_test

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"hotelpms/api/internal/app"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/notify"
	"hotelpms/api/internal/payments"
	"hotelpms/api/internal/testkit"
)

func everything(t *testing.T) *testkit.World {
	return testkit.NewWith(t, func(w *testkit.World) []httpx.Mount {
		hub, err := notify.NewHub(w.Pool)
		testkit.Must(t, err)
		t.Cleanup(hub.Close)
		return app.Mounts(hub, nil, payments.NewFake(), w.OrgA, nil)
	})
}

// kitchenMay is all a cook's session opens: their own account, their own shift and the kitchen screens.
var kitchenMay = []string{
	"GET /api/me", "PUT /api/me/locale", "GET /api/properties", "GET /api/organizations",
	"POST /api/sign-in/organization", "POST /api/sign-out/everywhere",
	"GET /api/notifications", "GET /api/notifications/stream", "POST /api/notifications/open-all",
	"POST /api/notifications/{id}/open", "GET /api/notification-preferences", "PUT /api/notification-preferences",
	"GET /api/duty/me", "POST /api/duty/start", "POST /api/duty/break/start", "POST /api/duty/break/end",
	"POST /api/duty/end", "POST /api/duty/undo", "POST /api/duty/wrong", "GET /api/duty/week",
	"GET /api/duty/leave", "POST /api/duty/leave", "GET /api/duty/staff/me", "PUT /api/duty/staff/me",
	"GET /api/duty/kiosk", "POST /api/duty/kiosk/clock", "POST /api/duty/kiosk/fix", "POST /api/duty/kiosk/enter", "POST /api/duty/kiosk/leave",
	// every member of staff, about their own shifts only
	"GET /api/schedule/mine", "POST /api/schedule/leave", "POST /api/schedule/swaps", "POST /api/schedule/swaps/{id}/accept",
	// meal counts by room and guest number
	"GET /api/meals/kitchen",
	// ticking, closing and past meals, with the same rooms and dishes
	"POST /api/meals/serve", "POST /api/meals/no-show", "POST /api/meals/undo", "POST /api/meals/close", "GET /api/meals/history",
	// recording what the cook paid at the market
	"POST /api/meals/purchases", "POST /api/meals/purchases/{id}/photo",
	"GET /api/meals/buy", "POST /api/meals/approvals/buy-list",
	// dishes and ingredients, which carry food and cost only
	"GET /api/meals/dishes", "POST /api/meals/dishes", "PATCH /api/meals/dishes/{id}", "GET /api/meals/dishes/{id}/photo",
	"POST /api/meals/dishes/{id}/photo", "GET /api/meals/ingredients", "POST /api/meals/ingredients", "PATCH /api/meals/ingredients/{id}",
}

// routePaths reads every "/api/..." address written in the code, so a new route is tried without being listed here.
func routePaths(t *testing.T) []string {
	address := regexp.MustCompile(`"(?:[A-Z]+ )?(/api/[A-Za-z0-9_{}./-]*[A-Za-z0-9_}])"`)
	found := map[string]bool{}
	code := os.DirFS("..")
	testkit.Must(t, fs.WalkDir(code, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := fs.ReadFile(code, path)
		for _, m := range address.FindAllStringSubmatch(string(src), -1) {
			found[m[1]] = true
		}
		return err
	}))
	var out []string
	for p := range found {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func TestKitchenCanOpenOnlyItsOwnRoutes(t *testing.T) {
	w := everything(t)
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	param := regexp.MustCompile(`\{[^}]+\}`)
	paths := routePaths(t)
	for _, r := range matrix {
		paths = append(paths, strings.ReplaceAll(strings.Split(r.path, "?")[0], nobody, "{id}"))
	}
	tried := 0
	for _, path := range paths {
		for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
			if slices.Contains(kitchenMay, method+" "+path) {
				continue
			}
			url := param.ReplaceAllString(path, nobody)
			// Only routes that turn away a stranger are staff routes. The rest are public or do not exist.
			if got := w.Anon(method, url, `{}`).Status; got != 401 && got != 403 {
				continue
			}
			tried++
			if got := cook.Do(method, url, &w.A1, `{}`).Status; got != 401 && got != 403 {
				t.Errorf("kitchen got %d on %s %s", got, method, path)
			}
		}
	}
	if tried < 200 {
		t.Fatalf("only %d staff routes were found", tried)
	}
	t.Logf("%d staff routes refused the cook", tried)
	for _, path := range []string{"/api/me", "/api/duty/me", "/api/notifications"} {
		cook.Do("GET", path, &w.A1, "").Want(t, 200)
	}
}

func TestKitchenNotificationsAndMeCarryNoGuestData(t *testing.T) {
	w := everything(t)
	owner := w.Member(w.OrgA, nil, "owner")
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	id := func(r testkit.Reply) string {
		return regexp.MustCompile(`"id":"([^"]+)"`).FindStringSubmatch(r.Body)[1]
	}
	rt := id(owner.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	rp := id(owner.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, rt)).Want(t, 201))
	owner.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"205","floor":2}`, rt)).Want(t, 201)
	owner.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2026-12-01","price":123456}`, rp)).Want(t, 200)
	res := id(desk.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
		`{"guest":{"name":"Zelda Quorn","email":"zelda@example.com","phone":"+84 90 765 4321"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-23","to":"2026-11-25","adults":2,"children":0}]}`, rt, rp)).Want(t, 201))

	// Neither a tag by name nor the people picker reaches a cook, because a note can carry anything.
	desk.Do("POST", "/api/reservations/"+res+"/notes", &w.A1, fmt.Sprintf(`{"body":"Zelda Quorn is allergic","mentions":[{"userId":%q}]}`, cook.ID)).Want(t, 400, "cannot_tag")
	if got := desk.Do("GET", "/api/colleagues?q=Person", &w.A1, "").Want(t, 200, desk.ID.String()).Body; strings.Contains(got, cook.ID.String()) {
		t.Errorf("a cook can be picked for a tag: %s", got)
	}

	for _, path := range []string{"/api/me", "/api/properties", "/api/organizations", "/api/notifications", "/api/duty/me", "/api/duty/week", "/api/duty/kiosk", "/api/schedule/mine?start=2026-11-23", "/api/meals/dishes", "/api/meals/ingredients", "/api/meals/kitchen", "/api/meals/buy"} {
		got := cook.Do("GET", path, &w.A1, "").Want(t, 200).Body
		for _, secret := range []string{"Zelda", "Quorn", "example.com", "765 4321", "123456"} {
			if strings.Contains(got, secret) {
				t.Errorf("%s shows the kitchen %q: %s", path, secret, got)
			}
		}
	}
}

func TestAnOwnerCanViewTheAppAsKitchen(t *testing.T) {
	w := everything(t)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("POST", "/api/view-as", &w.A1, `{"role":"kitchen"}`).Want(t, 204)
}
