package pricing_test

import (
	"testing"

	"hotelpms/api/internal/pricing"
)

// Confidence counts the evidence behind a suggestion: occupancy that moved the price, and how many competitor prices back it.
func TestConfidenceCountsTheEvidenceBehindASuggestion(t *testing.T) {
	cases := []struct {
		name    string
		in      pricing.Input
		samples int
		want    string
	}{
		{"busy night and three competitor prices", pricing.Input{Occupancy: 0.9, DaysAhead: 5}, 3, "high"},
		{"busy night and one competitor price", pricing.Input{Occupancy: 0.9, DaysAhead: 5}, 1, "medium"},
		{"busy night alone", pricing.Input{Occupancy: 0.9, DaysAhead: 5}, 0, "low"},
		{"three competitor prices alone", pricing.Input{Occupancy: 0.5, DaysAhead: 5}, 3, "medium"},
		{"one competitor price alone", pricing.Input{Occupancy: 0.5, DaysAhead: 5}, 1, "low"},
		{"quiet night far ahead does not count", pricing.Input{Occupancy: 0.1, DaysAhead: 60}, 0, "low"},
	}
	for _, c := range cases {
		if got := pricing.Confidence(c.in, c.samples); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
