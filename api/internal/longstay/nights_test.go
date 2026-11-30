package longstay_test

import (
	"testing"
	"time"

	"hotelpms/api/internal/longstay"
)

func sum(n []int64) (total int64) {
	for _, v := range n {
		total += v
	}
	return total
}

func TestNightPricesAddUpToTheRent(t *testing.T) {
	from := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	nights := func(rent int64, n int) []int64 {
		return longstay.NightPrices(rent, from, from.AddDate(0, 0, n), "per_30")
	}
	three := nights(140000, 90)
	for p := 0; p < 3; p++ {
		period := three[p*30 : p*30+30]
		if sum(period) != 140000 || period[0] != 4667 || period[29] != 4657 {
			t.Fatalf("period %d: sum %d, first %d, last %d", p, sum(period), period[0], period[29])
		}
	}
	// 45 nights are one rent plus rent / 30 * 15, rounded.
	if got := nights(100001, 45); len(got) != 45 || sum(got) != 100001+50001 {
		t.Fatalf("45 nights: %d nights, %d", len(got), sum(got))
	}
	if got := sum(nights(140000, 365)); got != 12*140000+23333 {
		t.Fatalf("365 nights: %d", got)
	}
	// The lowest rent the API accepts never gives a night below zero.
	for n := 28; n <= 365; n++ {
		for _, v := range nights(900, n) {
			if v < 0 {
				t.Fatalf("%d nights: a night of %d", n, v)
			}
		}
	}
}
