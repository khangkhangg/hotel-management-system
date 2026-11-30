package folio_test

import "testing"

// The stay panel sends a refund above the desk limit to a manager. The answer names who approves, the folio does
// not move until then, and only that role can decide.
func TestRefundAboveLimitNeedsManager(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	f := h.folio(h.desk, res).FolioID
	p := pay(t, h, f, 20000)
	r := h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":9000,"reason":"guest unhappy"}`).Want(t, 201, `"status":"pending"`, `"approver":"manager"`)
	if v := h.folio(h.desk, res); v.Refunded != 0 || v.Balance != 0 {
		t.Fatalf("a waiting refund moved the folio: %+v", v)
	}
	id := idOf(t, r)
	h.desk.Do("POST", "/api/refunds/"+id+"/approve", &h.prop, "").Want(t, 403)
	h.mgr.Do("POST", "/api/refunds/"+id+"/approve", &h.prop, "").Want(t, 204)
}
