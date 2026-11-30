package folio_test

import "testing"

func TestARequesterCanWithdrawAWaitingRefundButNobodyElseAndNotADoneOne(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	f := h.folio(h.desk, res).FolioID
	p := pay(t, h, f, 20000)
	done := idOf(t, h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":3000,"reason":"wrong amount"}`).Want(t, 201, `"status":"done"`))
	h.desk.Do("POST", "/api/refunds/"+done+"/withdraw", &h.prop, "").Want(t, 409, "already_decided")
	waiting := idOf(t, h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":9000,"reason":"guest unhappy"}`).Want(t, 201, `"status":"pending"`))
	h.mgr.Do("POST", "/api/refunds/"+waiting+"/withdraw", &h.prop, "").Want(t, 409, "not_yours")
	h.desk.Do("POST", "/api/refunds/"+waiting+"/withdraw", &h.prop, "").Want(t, 204)
	if v := h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200, `"status":"withdrawn"`); v.Body == "" {
		t.Fatal("the withdrawn request is not listed as withdrawn")
	}
	// It can no longer be approved, and the share it held is free again.
	h.mgr.Do("POST", "/api/refunds/"+waiting+"/approve", &h.prop, "").Want(t, 409, "already_decided")
	h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":17000,"reason":"again"}`).Want(t, 201, `"status":"pending"`)
}
