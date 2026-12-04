package guestbooking_test

import (
	"fmt"
	"testing"
)

// TestGuestOrdersTheWayGuestsReallyTap sends odd and late guest orders from the manage page and fails on any 5xx.
func TestGuestOrdersTheWayGuestsReallyTap(t *testing.T) {
	h := newOrderGuest(t, true, "")
	send := func(name, token, body string) {
		t.Helper()
		if r := h.w.Anon("POST", "/api/manage/"+token+"/meals", body); r.Status >= 500 {
			t.Errorf("%s: %d %s", name, r.Status, r.Body)
		}
	}
	pkg := func(date string, n int, dishes, key string) string {
		return fmt.Sprintf(`{"packageId":%q,"date":%q,"quantity":%d,"dishIds":%s,"key":%q}`, h.set, date, n, dishes, key)
	}
	bass := fmt.Sprintf(`[%q]`, h.bass)
	for name, body := range map[string]string{
		"a past date":               pkg("2026-11-01", 1, bass, "k1"),
		"the day after the stay":    pkg("2026-12-07", 1, bass, "k2"),
		"zero portions":             pkg("2026-12-06", 0, bass, "k3"),
		"negative portions":         pkg("2026-12-06", -2, bass, "k4"),
		"a thousand portions":       pkg("2026-12-06", 1000, bass, "k5"),
		"no dish chosen":            pkg("2026-12-06", 1, "[]", "k6"),
		"a null dish list":          pkg("2026-12-06", 1, "null", "k7"),
		"two dishes for one":        pkg("2026-12-06", 1, fmt.Sprintf(`[%q,%q]`, h.bass, h.pho), "k8"),
		"a dish id that is no uuid": pkg("2026-12-06", 1, `["x"]`, "k9"),
		"a missing key":             pkg("2026-12-06", 1, bass, ""),
		"a key of 500 letters":      pkg("2026-12-06", 1, bass, string(make([]byte, 500))),
		"a bad date":                pkg("tomorrow", 1, bass, "k10"),
		"an empty body":             `{}`,
		"not json":                  `hello`,
	} {
		send(name, h.token, body)
	}
	send("the same key on another date", h.token, pkg("2026-12-06", 1, bass, "same"))
	send("the same key on another date again", h.token, pkg("2026-12-05", 1, bass, "same"))
	send("a wrong token", "no-such-token", pkg("2026-12-06", 1, bass, "k11"))
	for _, p := range []string{"/api/manage/no-such-token/meals", "/api/manage/" + h.token + "/meals/00000000-0000-0000-0000-000000000000/cancel", "/api/manage/" + h.token + "/meals/x/cancel"} {
		method := "GET"
		if p[len(p)-6:] == "cancel" {
			method = "POST"
		}
		if r := h.w.Anon(method, p, ""); r.Status >= 500 {
			t.Errorf("%s %s: %d %s", method, p, r.Status, r.Body)
		}
	}
	h.view(t, h.token)
}
