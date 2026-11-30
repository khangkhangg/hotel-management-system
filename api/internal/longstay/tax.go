package longstay

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// TaxRule changes a tax after Threshold nights or months of one stay.
type TaxRule struct {
	ID         string  `json:"id"`
	Country    string  `json:"country"`
	Region     string  `json:"region"` // "" is the whole country
	TaxName    string  `json:"taxName"`
	Threshold  int     `json:"threshold"`
	Unit       string  `json:"unit"`   // nights or months
	Effect     string  `json:"effect"` // exempt, reduced or cap_nights
	Agreement  bool    `json:"agreement"`
	Refund     bool    `json:"refund"`
	Active     bool    `json:"active"`
	ActiveFrom *string `json:"activeFrom"`
	Source     string  `json:"source"`
	Note       string  `json:"note"`
	Verified   bool    `json:"verified"`
	Seeded     bool    `json:"seeded"`
	Changed    bool    `json:"changed"` // a seeded row the hotel edited
}

type terms struct {
	country, region, taxName, unit, effect string
	threshold                              int
	agreement, refund                      bool
}

func (r TaxRule) terms() terms {
	return terms{r.Country, r.Region, r.TaxName, r.Unit, r.Effect, r.Threshold, r.Agreement, r.Refund}
}

// allTaxRules is every seeded row with the organization's changes, then the rows it added itself.
func allTaxRules(ctx context.Context, tx pgx.Tx) ([]TaxRule, error) {
	out := slices.Clone(seed.TaxRules)
	for i := range out {
		out[i].Seeded = true
	}
	rows, err := tx.Query(ctx, `select id::text, seed_key, country, region, tax_name, threshold, unit, effect, agreement, refund, active_from::text
		from long_stay_tax_rule order by country, region, tax_name, id`)
	if err != nil {
		return nil, err
	}
	var r TaxRule
	var key *string
	_, err = pgx.ForEachRow(rows, []any{&r.ID, &key, &r.Country, &r.Region, &r.TaxName, &r.Threshold, &r.Unit, &r.Effect, &r.Agreement, &r.Refund, &r.ActiveFrom}, func() error {
		row := r
		row.Active = row.ActiveFrom != nil
		if key == nil {
			out = append(out, row)
			return nil
		}
		if i := slices.IndexFunc(out, func(s TaxRule) bool { return s.ID == *key }); i >= 0 {
			from := seed.TaxRules[i]
			row.ID, row.Source, row.Note, row.Seeded, row.Changed = from.ID, from.Source, from.Note, true, row.terms() != from.terms()
			out[i] = row
		}
		return nil
	})
	return out, err
}

// TaxRules returns the rules for a place, on or off: the region's own rows first, then the country-wide ones.
func TaxRules(ctx context.Context, tx pgx.Tx, country, region string) ([]TaxRule, error) {
	all, err := allTaxRules(ctx, tx)
	if err != nil {
		return nil, err
	}
	out := slices.DeleteFunc(all, func(r TaxRule) bool {
		return r.Country != country || (r.Region != "" && !strings.EqualFold(r.Region, region))
	})
	slices.SortStableFunc(out, func(a, b TaxRule) int { return len(b.Region) - len(a.Region) })
	return out, nil
}
