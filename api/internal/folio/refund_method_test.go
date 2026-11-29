package folio_test

import (
	"encoding/json"
	"testing"
)

// A refund goes back the way the money came: the folio shows the payment's method on it.
func TestRefundCarriesThePaymentMethod(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	f := h.folio(h.desk, res)
	r := h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"bank_transfer","amount":20000}`).Want(t, 201)
	p := idOf(t, r)
	h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":3000,"reason":"wrong amount"}`).Want(t, 201, `"status":"done"`)
	var v struct {
		Payments []struct {
			Refunds []struct {
				Method string `json:"method"`
			} `json:"refunds"`
		} `json:"payments"`
	}
	b := h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200)
	must(t, json.Unmarshal([]byte(b.Body), &v))
	if len(v.Payments) != 1 || len(v.Payments[0].Refunds) != 1 || v.Payments[0].Refunds[0].Method != "bank_transfer" {
		t.Fatalf("refund method = %+v", v)
	}
}
