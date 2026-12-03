package rules

import "testing"

// Only ISO 3166-1 countries and territories may be chosen, not codes like EU or UN.
func TestPacksAreRealCountries(t *testing.T) {
	if got := len(packs); got != 249 {
		t.Fatalf("want 249 ISO 3166-1 entries, got %d", got)
	}
	for _, c := range []string{"FQ", "NT", "PC", "EU", "UN", "AC", "CP", "DG", "CQ", "XK", "UK", "EZ", "TA", "ZZ"} {
		if isCountry(c) {
			t.Errorf("%s is not an ISO 3166-1 country", c)
		}
	}
	for _, c := range []string{"VN", "US", "GB", "CW", "AX", "BL", "SS"} {
		if !isCountry(c) {
			t.Errorf("%s should be a country", c)
		}
	}
}
