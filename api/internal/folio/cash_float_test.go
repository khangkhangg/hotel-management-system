package folio_test

import (
	"encoding/json"
	"testing"
)

// The tin starts the day with a float, so expected cash is the float plus the cash taken.
func TestExpectedCashIncludesTheFloat(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	h.mgr.Do("PUT", "/api/cash-float", &h.prop, `{"amount":20000}`).Want(t, 204)
	h.desk.Do("PUT", "/api/cash-float", &h.prop, `{"amount":1}`).Want(t, 403)
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":5000}`).Want(t, 201)
	var v struct {
		ExpectedCash int64 `json:"expectedCash"`
		Float        int64 `json:"float"`
	}
	r := h.desk.Do("GET", "/api/end-of-day?day="+today(h), &h.prop, "").Want(t, 200)
	must(t, json.Unmarshal([]byte(r.Body), &v))
	if v.ExpectedCash != 25000 || v.Float != 20000 {
		t.Fatalf("end of day = %+v", v)
	}
}

// The Setup screen shows the saved float, so it can be read back as well as set.
func TestTheCashFloatCanBeReadBack(t *testing.T) {
	h := newHotel(t)
	var v struct{ Amount int64 }
	must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/cash-float", &h.prop, "").Want(t, 200).Body), &v))
	if v.Amount != 0 {
		t.Fatalf("a new hotel starts with no float: %+v", v)
	}
	h.mgr.Do("PUT", "/api/cash-float", &h.prop, `{"amount":20000}`).Want(t, 204)
	must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/cash-float", &h.prop, "").Want(t, 200).Body), &v))
	if v.Amount != 20000 {
		t.Fatalf("the saved float: %+v", v)
	}
	h.desk.Do("GET", "/api/cash-float", &h.prop, "").Want(t, 403)
}
