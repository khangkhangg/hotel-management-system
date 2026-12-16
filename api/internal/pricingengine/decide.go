// Package pricingengine reads bookings, sold-out nights, rival prices, the owner's limits and
// seasons, and writes price suggestions into suggest. Rules come first and every reason is
// readable. Nothing changes a price until a person approves it.
package pricingengine

import (
	"fmt"

	"hotelpms/api/internal/money"
	"hotelpms/api/internal/suggest"
)

// Input is one rate plan on one night.
type Input struct {
	Current        int64
	Total, Taken   int     // rooms of the type, and how many are sold or blocked
	DaysAhead      int     // days from today to the night
	Recent, Usual  float64 // bookings for this night made in the last 7 days, and in a usual 7 days
	SoldOut        int     // of the last 4 same weekdays, how many sold out
	Weekday        string
	Rival          *int64 // median rival price for the night
	Season         *int64 // owner's season percent for the night
	SeasonName     string
	Floor, Ceiling *int64
	Lowest         *int64 // the plan's lowest price: nothing takes a night under it
	Currency       string
}

// Part is one step of the build-up from today's price to the wanted price.
type Part struct {
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
}

// Result is a proposal. Price is what is offered (held at a limit when needed), Wanted is
// what the rules asked for.
type Result struct {
	Price, Wanted int64
	Parts         []Part
	Reasons       []suggest.Reason
	Effect        int64
	Risk          string // safe or check
	Confidence    string // high, medium or low
	Limit         string // why a person must decide, empty when safe
}

const stepPercent = 15 // one night may not move more than this without a person

func step(currency string) int64 {
	if currency == "VND" || currency == "IDR" {
		return 1000
	}
	return 100
}

func pct(cur int64, p int, st int64) int64 {
	x := cur * int64(p) / 100
	if x >= 0 {
		return (x + st/2) / st * st
	}
	return -((-x + st/2) / st * st)
}

// Decide says what price to suggest, or false when the night should be left alone.
func Decide(in Input) (Result, bool) {
	left := int64(in.Total - in.Taken)
	if in.Current <= 0 || left <= 0 {
		return Result{}, false
	}
	st := step(in.Currency)
	m := func(v int64) string { return money.Short(v, in.Currency) }
	var r Result
	signals := 0
	add := func(label string, amount int64, reason suggest.Reason) {
		if amount != 0 {
			r.Parts = append(r.Parts, Part{label, amount})
			r.Reasons = append(r.Reasons, reason)
		}
	}
	if in.Season != nil {
		add(in.SeasonName, pct(in.Current, int(*in.Season), st), suggest.Reason{Label: "Season", Value: in.SeasonName, Note: fmt.Sprintf("your rule adds %d percent", *in.Season)})
	} else {
		pickup := 0
		switch {
		case in.Recent >= 3 && in.Recent >= 2*in.Usual:
			pickup = 8
		case in.Recent >= 3 && in.Recent >= 1.5*in.Usual:
			pickup = 4
		case in.Usual >= 3 && in.Recent <= in.Usual/2:
			pickup = -4
		}
		if pickup != 0 {
			signals++
			add("Recent bookings", pct(in.Current, pickup, st), suggest.Reason{Label: "Recent bookings", Value: fmt.Sprintf("%.0f in the last 7 days", in.Recent), Note: fmt.Sprintf("usually %.0f", in.Usual)})
		}
		if in.SoldOut >= 3 {
			signals++
			add("Sold-out "+in.Weekday+"s", pct(in.Current, 3, st), suggest.Reason{Label: "Same weekday", Value: fmt.Sprintf("%d of the last 4 %ss sold out", in.SoldOut, in.Weekday)})
		}
		if in.DaysAhead <= 3 && in.Taken*2 <= in.Total && pickup <= 0 {
			signals++
			add("Last-minute gap", pct(in.Current, -5, st), suggest.Reason{Label: "Lead time", Value: leadTime(in.DaysAhead), Note: fmt.Sprintf("%d of %d rooms still free", in.Total-in.Taken, in.Total)})
		}
		if in.Rival != nil && *in.Rival > 0 {
			gap := (*in.Rival - in.Current) * 3 / 10
			if c := in.Current * 5 / 100; gap > c {
				gap = c
			} else if gap < -c {
				gap = -c
			}
			gap = pct(gap, 100, st)
			if gap != 0 {
				add("Rivals", gap, suggest.Reason{Label: "Rivals", Value: "charge " + m(*in.Rival)})
			}
		}
	}
	var sum int64
	for _, p := range r.Parts {
		sum += p.Amount
	}
	if sum == 0 || sum*100 > -in.Current*2 && sum*100 < in.Current*2 {
		return Result{}, false
	}
	r.Wanted = in.Current + sum
	r.Price = r.Wanted
	r.Risk = "safe"
	switch {
	case in.Season != nil:
		r.Confidence = "high"
	case signals >= 2:
		r.Confidence = "high"
	case signals == 1:
		r.Confidence = "medium"
	default:
		r.Confidence = "low"
	}
	held := func(to int64, why string) {
		r.Price, r.Risk, r.Confidence, r.Limit = to, "check", "low", why
	}
	switch {
	case in.Lowest != nil && r.Wanted < *in.Lowest && (in.Floor == nil || *in.Floor <= *in.Lowest):
		held(*in.Lowest, "Held at the lowest price")
	case in.Ceiling != nil && r.Wanted > *in.Ceiling:
		held(*in.Ceiling, "Above ceiling "+m(*in.Ceiling))
	case in.Season != nil:
		if in.Ceiling == nil {
			r.Risk, r.Limit = "check", "No ceiling set"
		}
	case in.Floor != nil && r.Wanted < *in.Floor:
		held(*in.Floor, "Below floor "+m(*in.Floor))
	case in.Floor == nil && in.Ceiling == nil:
		r.Risk, r.Limit = "check", "No floor or ceiling set"
	case sum < 0 && -sum*100 > in.Current*stepPercent || sum > 0 && sum*100 > in.Current*stepPercent:
		r.Risk, r.Limit = "check", fmt.Sprintf("More than %d percent in one night", stepPercent)
	}
	if r.Price == in.Current {
		return Result{}, false
	}
	r.Effect = left * (r.Price - in.Current)
	if r.Price != r.Wanted {
		r.Reasons = append(r.Reasons, suggest.Reason{Label: "Limit", Value: r.Limit, Note: "wanted " + m(r.Wanted)})
	}
	return r, true
}

func leadTime(days int) string {
	switch days {
	case 0:
		return "tonight"
	case 1:
		return "1 day out"
	}
	return fmt.Sprintf("%d days out", days)
}
