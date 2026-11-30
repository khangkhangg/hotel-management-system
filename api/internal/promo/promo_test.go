package promo_test

import (
	"testing"

	"hotelpms/api/internal/promo"
)

func TestOnlyACodeThatCostsMoreThanItEarnsAfterTenUsesIsSuggestedForPausing(t *testing.T) {
	row := func(code string, used int, gain int64, active bool) promo.Row {
		return promo.Row{Code: promo.Code{Code: code, Used: used, Active: active}, Gain: gain}
	}
	got := promo.Suggest([]promo.Row{
		row("WELCOME", 61, -1900, true), // loses money
		row("SPRING15", 22, 6800, true), // earns
		row("NEW", 4, -500, true),       // too early to judge
		row("OLD", 40, -900, false),     // already paused
	})
	if len(got) != 1 || got[0].Code != "WELCOME" || got[0].Kind != "pause" {
		t.Fatalf("%+v", got)
	}
}

func TestADiscountNeverTakesMoreThanThePrice(t *testing.T) {
	if promo.Discount("percent", 10, 20000) != 2000 || promo.Discount("amount", 5000, 3000) != 3000 {
		t.Fatal("wrong discount")
	}
}
