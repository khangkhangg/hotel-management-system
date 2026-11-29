package folio_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"hotelpms/api/internal/testkit"
)

type shiftRow struct {
	Shift    string `json:"shift"`
	Opening  int64  `json:"opening"`
	Expected int64  `json:"expected"`
	Counted  int64  `json:"counted"`
}

// The count is blind (the answer shows only the saved row) and each shift opens with the last count.
func TestShiftCountsHandOverFromTheLastCount(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	cash := func(n int) {
		h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, fmt.Sprintf(`{"method":"cash","amount":%d}`, n)).Want(t, 201)
	}
	count := func(shift string, n int, note string) testkit.Reply {
		return h.desk.Do("POST", "/api/end-of-day/shift-count", &h.prop, fmt.Sprintf(`{"day":%q,"shift":%q,"counted":%d,"note":%q}`, today(h), shift, n, note))
	}
	h.mgr.Do("PUT", "/api/cash-float", &h.prop, `{"amount":20000}`).Want(t, 204)
	cash(5000)
	var a, b shiftRow
	must(t, json.Unmarshal([]byte(count("06:00", 25000, "").Want(t, 201).Body), &a))
	if a.Opening != 20000 || a.Expected != 25000 {
		t.Fatalf("first = %+v", a)
	}
	cash(3000)
	count("14:00", 27000, "").Want(t, 400)
	count("06:00", 25000, "").Want(t, 409)
	must(t, json.Unmarshal([]byte(count("14:00", 27500, "Tip jar added").Want(t, 201).Body), &b))
	if b.Opening != 25000 || b.Expected != 28000 {
		t.Fatalf("second = %+v", b)
	}
	var list []shiftRow
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/end-of-day/shift-counts", &h.prop, "").Want(t, 200).Body), &list))
	if len(list) != 2 {
		t.Fatalf("history = %+v", list)
	}
}
