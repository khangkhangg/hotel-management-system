package pricingengine

import (
	"testing"
	"time"
)

func TestASuggestionRunsOutAtTheHotelsOwnMidnight(t *testing.T) {
	night := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC)
	for zone, want := range map[string]string{"Asia/Ho_Chi_Minh": "2026-12-04 17:00", "America/Bogota": "2026-12-05 05:00", "UTC": "2026-12-05 00:00"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := nightExpires(night, loc, now).UTC().Format("2006-01-02 15:04"); got != want {
			t.Errorf("%s: expires %s UTC, want %s", zone, got, want)
		}
	}
	if got := nightExpires(night, time.UTC, now.Add(-5*24*time.Hour)); !got.Equal(now.Add(-5 * 24 * time.Hour).Add(36 * time.Hour)) {
		t.Errorf("a far night still waits at most 36 hours, got %s", got)
	}
}
