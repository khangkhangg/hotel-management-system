package channelpricing_test

import (
	"testing"

	"hotelpms/api/internal/channelpricing"
)

func TestResolveRoundsEachCurrencyInItsSmallestUnit(t *testing.T) {
	for _, c := range []struct {
		name              string
		base              int64
		rule              channelpricing.Rule
		guest, comm, kept int64
	}{
		{"VND has no minor unit", 1000000, channelpricing.Rule{Kind: "percent", Value: 1200, CommissionBP: 1800}, 1120000, 201600, 918400},
		{"USD in cents rounds 13826.4 down and 2488.68 up", 12345, channelpricing.Rule{Kind: "percent", Value: 1200, CommissionBP: 1800}, 13826, 2489, 11337},
		{"KWD in fils rounds 37499.625 up", 33333, channelpricing.Rule{Kind: "percent", Value: 1250, CommissionBP: 1800}, 37500, 6750, 30750},
		{"net rate: the hotel keeps its base after commission", 8200, channelpricing.Rule{Kind: "net", CommissionBP: 1800}, 10000, 1800, 8200},
		{"no rule and no commission leaves the price alone", 5000, channelpricing.Rule{Kind: "percent"}, 5000, 0, 5000},
	} {
		got := channelpricing.Resolve(c.base, c.rule)
		if got.Guest != c.guest || got.Commission != c.comm || got.Kept != c.kept || got.Base != c.base {
			t.Errorf("%s: got %+v, want guest %d commission %d kept %d", c.name, got, c.guest, c.comm, c.kept)
		}
	}
}

func TestAStaysTotalIsTheSumOfItsNights(t *testing.T) {
	r := channelpricing.Rule{Kind: "percent", Value: 1234, CommissionBP: 1850}
	bases := []int64{10001, 10003, 10007}
	nights, total := channelpricing.Stay(bases, r)
	var g, c, k int64
	for i, base := range bases {
		if nights[i] != channelpricing.Resolve(base, r) {
			t.Fatalf("night %d is not priced by its own date: %+v", i, nights[i])
		}
		g, c, k = g+nights[i].Guest, c+nights[i].Commission, k+nights[i].Kept
	}
	if total.Guest != g || total.Commission != c || total.Kept != k || total.Guest-total.Commission != total.Kept {
		t.Errorf("total %+v does not equal the sum of nights guest %d commission %d kept %d", total, g, c, k)
	}
}

func TestValidateRejectsWhatCannotBeSold(t *testing.T) {
	ok := channelpricing.Channel{Name: "Booking.com", Kind: "booking_site", PriceRuleKind: "percent", PriceRuleValue: 1200, CommissionBP: 1800, ValidFrom: "2026-12-01", ValidTo: "2026-12-31"}
	if err := channelpricing.Validate(ok); err != nil {
		t.Fatalf("a good channel was refused: %v", err)
	}
	minusOne := -1
	for name, mod := range map[string]func(*channelpricing.Channel){
		"blank name":               func(c *channelpricing.Channel) { c.Name = "   " },
		"unknown kind":             func(c *channelpricing.Channel) { c.Kind = "barter" },
		"unknown rule kind":        func(c *channelpricing.Channel) { c.PriceRuleKind = "fixed" },
		"negative rule":            func(c *channelpricing.Channel) { c.PriceRuleValue = -1 },
		"rule over 100%":           func(c *channelpricing.Channel) { c.PriceRuleValue = 10001 },
		"negative commission":      func(c *channelpricing.Channel) { c.CommissionBP = -1 },
		"commission over 100%":     func(c *channelpricing.Channel) { c.CommissionBP = 10001 },
		"net with 100% commission": func(c *channelpricing.Channel) { c.PriceRuleKind, c.CommissionBP = "net", 10000 },
		"bad date":                 func(c *channelpricing.Channel) { c.ValidFrom = "01/12/2026" },
		"impossible date":          func(c *channelpricing.Channel) { c.ValidTo = "2026-02-30" },
		"ends before it starts":    func(c *channelpricing.Channel) { c.ValidFrom, c.ValidTo = "2026-12-31", "2026-12-01" },
		"negative allotment":       func(c *channelpricing.Channel) { c.AllotmentPerNight = &minusOne },
	} {
		c := ok
		mod(&c)
		if channelpricing.Validate(c) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
