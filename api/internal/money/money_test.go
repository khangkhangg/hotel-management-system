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

func TestShort(t *testing.T) {
	for _, c := range []struct {
		minor int64
		cur   string
		want  string
	}{
		{887450000, "VND", "₫887.45M"}, {500000, "VND", "₫500K"}, {8874500, "VND", "₫8.87M"}, {3375000, "VND", "₫3.38M"}, {999999, "VND", "₫1M"}, {999999999, "VND", "₫1B"}, {1234567, "USD", "$12.35K"}, {9999, "VND", "₫9,999"},
		{1250000, "USD", "$12.5K"}, {999999, "USD", "$9,999.99"}, {-1500000000, "VND", "-₫1.5B"}, {20000000, "THB", "THB\u00a0200K"},
	} {
		if got := money.Short(c.minor, c.cur); got != c.want {
			t.Errorf("Short(%d, %s) = %q, want %q", c.minor, c.cur, got, c.want)
		}
	}
}
