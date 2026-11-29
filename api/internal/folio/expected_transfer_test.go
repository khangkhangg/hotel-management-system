package folio_test

import (
	"encoding/json"
	"fmt"
	"testing"
)

type waitingTransfer struct {
	Reference string `json:"reference"`
	Status    string `json:"status"`
	Amount    int64  `json:"amount"`
}

func transfers(t *testing.T, h *hotel) []waitingTransfer {
	var v []waitingTransfer
	r := h.desk.Do("GET", "/api/expected-transfers", &h.prop, "").Want(t, 200)
	must(t, json.Unmarshal([]byte(r.Body), &v))
	return v
}

// A bank transfer payment whose note holds the reference settles the expected transfer.
func TestBankTransferMatchesByReference(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	f := h.folio(h.desk, res)
	h.desk.Do("POST", "/api/reservations/"+res+"/expected-transfer", &h.prop, fmt.Sprintf(`{"amount":10000,"reference":"BK-4821","due":"%s"}`, today(h))).Want(t, 201)
	h.desk.Do("POST", "/api/reservations/"+res+"/expected-transfer", &h.prop, `{"amount":0,"reference":"x","due":"2026-12-01"}`).Want(t, 400)
	if v := transfers(t, h); len(v) != 1 || v[0].Status != "waiting" {
		t.Fatalf("before = %+v", v)
	}
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"bank_transfer","amount":10000,"note":"bk-9999"}`).Want(t, 201)
	if v := transfers(t, h); v[0].Status != "waiting" {
		t.Fatalf("a wrong reference matched: %+v", v)
	}
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"bank_transfer","amount":10000,"note":"Ref BK-4821 "}`).Want(t, 201)
	if v := transfers(t, h); v[0].Status != "matched" {
		t.Fatalf("after = %+v", v)
	}
}
