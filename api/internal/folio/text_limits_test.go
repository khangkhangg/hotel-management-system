package folio_test

import (
	"fmt"
	"strings"
	"testing"
)

func TestDeskNotesAndReasonsCountCharactersNotBytes(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	long := func(n int) string { return strings.Repeat("ệ", n) } // 3 bytes each
	check := func(what string, limit int, do func(text string) int) {
		t.Helper()
		if s := do(long(limit)); s == 400 {
			t.Errorf("%s: %d characters was refused", what, limit)
		}
		if s := do(long(limit + 1)); s != 400 {
			t.Errorf("%s: %d characters: status %d, want 400", what, limit+1, s)
		}
	}
	check("payment note", 500, func(x string) int {
		return h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, fmt.Sprintf(`{"method":"cash","amount":100,"note":%q}`, x)).Status
	})
	check("shift count note", 500, func(x string) int {
		return h.desk.Do("POST", "/api/end-of-day/shift-count", &h.prop, fmt.Sprintf(`{"day":%q,"shift":"am-01","counted":0,"note":%q}`, today(h), x)).Status
	})
	check("close day note", 500, func(x string) int {
		return h.desk.Do("POST", "/api/end-of-day/close", &h.prop, fmt.Sprintf(`{"day":%q,"counted":0,"note":%q}`, today(h), x)).Status
	})
	check("reopen reason", 500, func(x string) int {
		return h.mgr.Do("POST", "/api/end-of-day/reopen", &h.prop, fmt.Sprintf(`{"day":%q,"reason":%q}`, today(h), x)).Status
	})
}
