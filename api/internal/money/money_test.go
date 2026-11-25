package money_test

import (
	"testing"

	"hotelpms/api/internal/money"
)

// These are the cases web/src/lib/booking/money.test.ts checks, so a person reads one format everywhere.
func TestFormat(t *testing.T) {
	for _, c := range []struct {
		minor int64
		cur   string
		want  string
	}{
		{20000, "USD", "$200.00"},
		{5, "USD", "$0.05"},
		{-1500, "USD", "-$15.00"},
		{1234567, "USD", "$12,345.67"},
		{1234567, "EUR", "€12,345.67"},
		{240000, "VND", "₫240,000"},
		{-1500, "VND", "-₫1,500"},
		{123456, "IDR", "IDR 123,456"},
		{1500, "SGD", "SGD 15.00"},
	} {
		if got := money.Format(c.minor, c.cur); got != c.want {
			t.Errorf("Format(%d, %s) = %q, want %q", c.minor, c.cur, got, c.want)
		}
	}
}

func TestNoMinorUnit(t *testing.T) {
	if !money.NoMinorUnit("VND") || money.NoMinorUnit("USD") {
		t.Error("VND has no minor unit and USD does")
	}
}
