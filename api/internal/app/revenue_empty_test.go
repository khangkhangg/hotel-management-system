package app_test

import (
	"regexp"
	"strings"
	"testing"
)

// A hotel with no rooms, guests, channels, reviews or payments is what a new owner sees on day one.
// Every screen of owner, manager and revenue reads its data from a GET route, so none may crash on empty tables.
func TestEmptyHotelOpensEveryReadingScreenForOwnerManagerAndRevenueWithoutAServerError(t *testing.T) {
	w := everything(t)
	param := regexp.MustCompile(`\{[^}]+\}`)
	ranges := []string{"", "?from=2026-12-31&to=2026-01-01", "?from=2026-01-01&to=2026-01-01", "?from=nope&to=nope", "?days=0", "?q=%00", "?period=month&compare=last_year"}
	tried := 0
	for _, role := range []string{"owner", "manager", "revenue"} {
		var property = &w.A1
		if role == "owner" {
			property = nil
		}
		person := w.Member(w.OrgA, property, role)
		for _, path := range routePaths(t) {
			if strings.Contains(path, "stream") || strings.HasPrefix(path, "/api/public") || strings.Contains(path, "webhooks") {
				continue
			}
			for _, q := range ranges {
				url := param.ReplaceAllString(path, nobody) + q
				if got := person.Do("GET", url, &w.A1, ""); got.Status >= 500 {
					t.Errorf("%s got %d on GET %s: %s", role, got.Status, url, got.Body)
				}
				tried++
			}
		}
	}
	if tried < 1000 {
		t.Fatalf("only %d requests were tried", tried)
	}
}

// A pasted text can carry a NUL character, which the database cannot store. Every route that takes text answers
// "check the text" (400) or accepts it, never "something failed on our side".
func TestTextWithAnInvisibleNulCharacterNeverCrashesAWritingRoute(t *testing.T) {
	w := everything(t)
	owner := w.Member(w.OrgA, nil, "owner")
	param := regexp.MustCompile(`\{[^}]+\}`)
	body := `{"name":"a\u0000b","note":"a\u0000b","email":"a@b.c\u0000","description":"a\u0000b","reason":"a\u0000b","text":"a\u0000b","code":"a\u0000b","title":"a\u0000b"}`
	for _, path := range routePaths(t) {
		if strings.Contains(path, "stream") || strings.HasPrefix(path, "/api/public") || strings.Contains(path, "webhooks") {
			continue
		}
		for _, method := range []string{"POST", "PUT", "PATCH"} {
			url := param.ReplaceAllString(path, nobody)
			if got := owner.Do(method, url, &w.A1, body); got.Status >= 500 {
				t.Errorf("%s %s got %d: %s", method, path, got.Status, got.Body)
			}
		}
	}
}
