package pricingengine_test

import (
	"strings"
	"testing"

	"hotelpms/api/internal/pricingengine"
)

func p(n int64) *int64 { return &n }

// A Deluxe night at 1.85m with 3 of 10 rooms left, limits 1.5m to 3m, nothing unusual.
func base() pricingengine.Input {
	return pricingengine.Input{Current: 1850000, Total: 10, Taken: 7, DaysAhead: 10, Recent: 3, Usual: 3,
		Floor: p(1500000), Ceiling: p(3000000), Currency: "VND", Weekday: "Friday"}
}

func TestDecide(t *testing.T) {
	hot := func(i *pricingengine.Input) { i.Recent, i.Usual, i.SoldOut = 14, 9, 4 }
	cases := []struct {
		name   string
		mod    func(*pricingengine.Input)
		want   int64 // 0 means no suggestion
		risk   string
		conf   string
		limit  string
		effect int64
	}{
		{"fast pickup and sold-out weekdays raise safely", hot, 1980000, "safe", "high", "", 390000},
		{"nothing special means no suggestion", func(i *pricingengine.Input) {}, 0, "", "", "", 0},
		{"a slow night close in is cut", func(i *pricingengine.Input) {
			i.DaysAhead, i.Taken, i.Current, i.Floor = 2, 3, 1200000, p(1000000)
		}, 1140000, "safe", "medium", "", -420000},
		{"the ceiling holds the price and a person decides", func(i *pricingengine.Input) { hot(i); i.Ceiling = p(1900000) }, 1900000, "check", "low", "Above ceiling", 150000},
		{"the floor holds a cut", func(i *pricingengine.Input) {
			i.DaysAhead, i.Taken, i.Current, i.Floor = 2, 3, 1200000, p(1190000)
		}, 1190000, "check", "low", "Below floor", -70000},
		{"the lowest price of the plan holds a cut", func(i *pricingengine.Input) {
			i.DaysAhead, i.Taken, i.Current, i.Floor, i.Lowest = 2, 3, 1200000, p(1000000), p(1190000)
		}, 1190000, "check", "low", "Held at the lowest price", -70000},
		{"the higher of the floor and the lowest price wins", func(i *pricingengine.Input) {
			i.DaysAhead, i.Taken, i.Current, i.Floor, i.Lowest = 2, 3, 1200000, p(1190000), p(1100000)
		}, 1190000, "check", "low", "Below floor", -70000},
		{"a season cannot take the price under the lowest price", func(i *pricingengine.Input) {
			i.Season, i.SeasonName, i.Current, i.Lowest = p(-30), "Low season", 1850000, p(1600000)
		}, 1600000, "check", "low", "Held at the lowest price", -750000},
		{"no limits set needs a person", func(i *pricingengine.Input) { hot(i); i.Floor, i.Ceiling = nil, nil }, 1980000, "check", "high", "No floor or ceiling", 390000},
		{"a sold out night is left alone", func(i *pricingengine.Input) { hot(i); i.Taken = 10 }, 0, "", "", "", 0},
		{"more than 15 percent in one night needs a person", func(i *pricingengine.Input) {
			i.Current, i.Floor, i.Ceiling = 1000000, p(500000), p(9000000)
			i.Recent, i.Usual, i.SoldOut, i.Rival = 20, 5, 4, p(5000000)
		}, 1160000, "check", "high", "15 percent", 480000},
		{"a season is checked against the ceiling only", func(i *pricingengine.Input) { i.Season, i.SeasonName = p(18), "Tet" }, 2183000, "safe", "high", "", 999000},
		{"a season over the ceiling is held", func(i *pricingengine.Input) { i.Season, i.Ceiling = p(18), p(2000000) }, 2000000, "check", "low", "Above ceiling", 450000},
	}
	for _, c := range cases {
		in := base()
		c.mod(&in)
		r, ok := pricingengine.Decide(in)
		if c.want == 0 {
			if ok {
				t.Errorf("%s: want no suggestion, got %+v", c.name, r)
			}
			continue
		}
		if !ok || r.Price != c.want || r.Risk != c.risk || r.Confidence != c.conf || !strings.Contains(r.Limit, c.limit) || r.Effect != c.effect {
			t.Errorf("%s: got ok=%v %+v", c.name, ok, r)
			continue
		}
		sum := in.Current
		for _, part := range r.Parts {
			sum += part.Amount
		}
		if sum != r.Wanted {
			t.Errorf("%s: build-up reaches %d, wanted %d", c.name, sum, r.Wanted)
		}
		if len(r.Reasons) == 0 {
			t.Errorf("%s: no reason lines", c.name)
		}
	}
}

func TestLeadTimeReadsAsPlainWords(t *testing.T) {
	for days, want := range map[int]string{0: "tonight", 1: "1 day out", 3: "3 days out"} {
		in := base()
		in.DaysAhead, in.Taken, in.Current, in.Floor = days, 2, 1200000, p(1000000)
		r, ok := pricingengine.Decide(in)
		if !ok {
			t.Fatalf("%d days: no suggestion", days)
		}
		got := ""
		for _, x := range r.Reasons {
			if x.Label == "Lead time" {
				got = x.Value
			}
		}
		if got != want {
			t.Errorf("%d days: lead time %q, want %q", days, got, want)
		}
	}
}
