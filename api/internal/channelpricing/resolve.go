package channelpricing

import (
	"errors"
	"strings"
	"time"
)

// Rule kinds. A percent rule puts Value basis points on the base price. A net rule sells at the
// price that leaves the hotel its base price after the channel's commission.
const (
	Percent = "percent"
	Net     = "net"
)

// Rule is what one channel does to a night's base price. Value and CommissionBP are basis points.
type Rule struct {
	Kind                string
	Value, CommissionBP int64
}

// Night is one night through one channel, in the property's smallest currency unit.
type Night struct {
	Base       int64 `json:"base"`
	Guest      int64 `json:"guest"`
	Commission int64 `json:"commission"`
	Kept       int64 `json:"kept"`
}

// div rounds n/d to the nearest whole unit, halves up.
func div(n, d int64) int64 { return (2*n + d) / (2 * d) }

// Resolve prices one night. The guest price and the commission are each rounded to a whole
// smallest unit, and what the hotel keeps is the difference, so the three always add up.
func Resolve(base int64, r Rule) Night {
	guest := div(base*(10000+r.Value), 10000)
	if r.Kind == Net {
		guest = div(base*10000, 10000-r.CommissionBP)
	}
	c := div(guest*r.CommissionBP, 10000)
	return Night{Base: base, Guest: guest, Commission: c, Kept: guest - c}
}

// Stay prices each night by its own base price. The total is the sum of the nights, never a
// separate rounding.
func Stay(bases []int64, r Rule) ([]Night, Night) {
	var total Night
	nights := make([]Night, len(bases))
	for i, b := range bases {
		n := Resolve(b, r)
		nights[i] = n
		total.Base, total.Guest, total.Commission, total.Kept = total.Base+n.Base, total.Guest+n.Guest, total.Commission+n.Commission, total.Kept+n.Kept
	}
	return nights, total
}

func checkRule(r Rule) error {
	switch {
	case r.Kind != Percent && r.Kind != Net:
		return errors.New("unknown price rule")
	case r.Value < 0 || r.Value > 10000:
		return errors.New("the price rule must be between 0% and 100%")
	case r.CommissionBP < 0 || r.CommissionBP > 10000:
		return errors.New("the commission must be between 0% and 100%")
	case r.Kind == Net && r.CommissionBP == 10000:
		return errors.New("a net rate cannot have 100% commission")
	}
	return nil
}

// Validate says why a channel cannot be saved.
func Validate(c Channel) error {
	switch c.Kind {
	case "direct", "booking_site", "tour_agency", "corporate", "other":
	default:
		return errors.New("unknown kind")
	}
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("a name is needed")
	}
	if err := checkRule(Rule{c.PriceRuleKind, c.PriceRuleValue, c.CommissionBP}); err != nil {
		return err
	}
	if c.AllotmentPerNight != nil && *c.AllotmentPerNight < 0 {
		return errors.New("the allotment cannot be negative")
	}
	from, to := time.Time{}, time.Time{}
	for _, d := range []struct {
		s string
		t *time.Time
	}{{c.ValidFrom, &from}, {c.ValidTo, &to}} {
		if d.s == "" {
			continue
		}
		t, err := time.Parse("2006-01-02", d.s)
		if err != nil {
			return errors.New("dates are written like 2026-12-31")
		}
		*d.t = t
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return errors.New("the end is before the start")
	}
	return nil
}
