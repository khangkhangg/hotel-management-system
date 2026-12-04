package invoices_test

import (
	"fmt"
	"hotelpms/api/internal/invoices"
	"strings"
	"testing"
)

func TestVoidReasonAndSellerNamesCountCharactersNotBytes(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	inv := h.issue(t, f)
	void := func(n int) int {
		return h.mgr.Do("POST", "/api/invoices/"+inv.ID+"/void", &h.prop, fmt.Sprintf(`{"reason":%q}`, strings.Repeat("é", n))).Status
	}
	if s := void(301); s != 400 {
		t.Fatalf("301 characters: status %d, want 400", s)
	}
	if s := void(300); s != 204 { // 600 bytes
		t.Fatalf("300 characters (600 bytes): status %d, want 204", s)
	}
	seller := func(name, addr int) int {
		return h.owner.Do("PUT", "/api/invoice-settings", &h.prop, fmt.Sprintf(`{"legalName":%q,"taxCode":"0312345678","address":%q,"vatPercent":8}`, strings.Repeat("好", name), strings.Repeat("好", addr))).Status
	}
	if s := seller(200, 300); s != 204 {
		t.Fatalf("200 + 300 characters: status %d, want 204", s)
	}
	if s := seller(201, 1); s != 400 {
		t.Fatalf("name 201: status %d, want 400", s)
	}
	if s := seller(1, 301); s != 400 {
		t.Fatalf("address 301: status %d, want 400", s)
	}
}
