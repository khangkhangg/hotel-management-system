package guestbooking_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/testkit"
)

// Card online cannot be offered while the server has no payment provider keys.
func TestCardCannotBeOfferedWithoutProviderKeys(t *testing.T) {
	w := testkit.New(t, guestbooking.Mount(nil, uuid.Nil))
	owner := w.Member(w.OrgA, nil, "owner")
	var got []struct {
		Kind      string `json:"kind"`
		Available bool   `json:"available"`
	}
	r := owner.Do("GET", "/api/payment-types", &w.A1, "").Want(t, 200)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &got))
	for _, k := range got {
		if k.Available != (k.Kind != "card") {
			t.Errorf("%s available = %v", k.Kind, k.Available)
		}
	}
	owner.Do("PUT", "/api/payment-types/card", &w.A1, `{"enabled":true,"holdHours":24}`).Want(t, 409, "card_unavailable")
	owner.Do("PUT", "/api/payment-types/hotel", &w.A1, `{"enabled":true,"holdHours":24}`).Want(t, 204)
	owner.Do("PUT", "/api/payment-types/card", &w.A1, `{"enabled":false,"holdHours":24}`).Want(t, 204) // switching it off always works
}
