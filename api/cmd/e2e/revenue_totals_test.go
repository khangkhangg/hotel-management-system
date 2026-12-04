package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/reports"
	"hotelpms/api/internal/testkit"
)

// jsonOf reads the reply body as JSON into a map.
func jsonOf(t *testing.T, body string) map[string]any {
	t.Helper()
	var m map[string]any
	testkit.Must(t, json.Unmarshal([]byte(body), &m))
	return m
}

// A stay with an airport pickup on it, a cash payment and a part refund. The folio, the bookings list and the
// spreadsheet export must show one total, because the desk reads the list and the owner reads the export.
func TestAStayWithAnExtraAndARefundShowsOneTotalOnFolioBookingsListAndExport(t *testing.T) {
	w, owner := emptyHotel(t, reports.Mount)
	var types, plans []map[string]any
	testkit.Must(t, json.Unmarshal([]byte(owner.Do("GET", "/api/room-types", &w.A1, "").Want(t, 200).Body), &types))
	testkit.Must(t, json.Unmarshal([]byte(owner.Do("GET", "/api/rate-plans", &w.A1, "").Want(t, 200).Body), &plans))
	book := owner.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(`{"guest":{"name":"Total Probe","email":"tp@example.com","phone":"+84 90 000 0000"},
		"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-24","to":"2026-11-26","adults":2,"children":0}]}`, types[0]["id"], plans[0]["id"])).Want(t, 201)
	id := jsonOf(t, book.Body)["id"].(string)
	folio := jsonOf(t, owner.Do("GET", "/api/reservations/"+id+"/folio", &w.A1, "").Want(t, 200).Body)
	owner.Do("POST", "/api/folios/"+folio["folioId"].(string)+"/lines", &w.A1, `{"kind":"extra","description":"Airport pickup","quantity":2,"unitPrice":25000}`).Want(t, 201)
	owner.Do("POST", "/api/folios/"+folio["folioId"].(string)+"/payments", &w.A1, `{"method":"cash","amount":30000}`).Want(t, 201)
	folio = jsonOf(t, owner.Do("GET", "/api/reservations/"+id+"/folio", &w.A1, "").Want(t, 200).Body)
	pay := folio["payments"].([]any)[0].(map[string]any)["id"].(string)
	owner.Do("POST", "/api/payments/"+pay+"/refunds", &w.A1, `{"amount":10000,"reason":"Pickup cancelled"}`).Want(t, 201)

	folio = jsonOf(t, owner.Do("GET", "/api/reservations/"+id+"/folio", &w.A1, "").Want(t, 200).Body)
	total, balance := int64(folio["total"].(float64)), int64(folio["balance"].(float64))
	if total != 24000+50000 || balance != total-20000 {
		t.Fatalf("folio total %d balance %d, want 74000 and 54000", total, balance)
	}

	var list []map[string]any
	testkit.Must(t, json.Unmarshal([]byte(owner.Do("GET", "/api/reservations?q=Total%20Probe", &w.A1, "").Want(t, 200).Body), &list))
	if got := int64(list[0]["total"].(float64)); got != total {
		t.Errorf("bookings list shows total %d, the folio says %d", got, total)
	}

	rows, err := csv.NewReader(strings.NewReader(owner.Do("GET", "/api/reports/reservations.csv?from=2026-11-20&to=2026-11-30", &w.A1, "").Want(t, 200).Body)).ReadAll()
	testkit.Must(t, err)
	var exported []string
	for _, r := range rows {
		if len(r) > 6 && r[2] == "Total Probe" {
			exported = r
		}
	}
	if exported == nil {
		t.Fatalf("the export has no row for the stay: %v", rows)
	}
	if exported[6] != "740.00" || exported[7] != "200.00" {
		t.Errorf("export shows total %s paid %s, want 740.00 and 200.00", exported[6], exported[7])
	}
}
