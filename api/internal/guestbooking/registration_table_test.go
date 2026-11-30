package guestbooking

import (
	"slices"
	"testing"
)

// These tables apply once their country pack is checked.
func TestCountryFormTables(t *testing.T) {
	in, br, mx := rulesFor("IN"), rulesFor("BR"), rulesFor("MX")
	if !slices.Contains(in.Required, "visaExpiry") || slices.Contains(br.Fields, "visaType") || !slices.Contains(br.Required, "purposeOfStay") ||
		slices.Contains(mx.Documents, "id_card") || !slices.Contains(rulesFor("SA").Required, "portOfEntry") {
		t.Fatalf("IN %+v BR %+v MX %+v", in, br, mx)
	}
}
