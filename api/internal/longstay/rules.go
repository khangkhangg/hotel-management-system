// Package longstay holds the long stay settings: the country pack a hotel starts from, its changes, and the tax rules by length of stay.
package longstay

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
)

// The same limit as booking.MaxNights. This package does not import booking, because booking will import it.
const maxNights = 365

//go:embed packs.json
var packsJSON []byte

// Packs are data: a country gets one by being added to packs.json.
var seed = func() (s struct {
	Packs    map[string]json.RawMessage `json:"packs"`
	TaxRules []TaxRule                  `json:"taxRules"`
	// What a new plan starts with, by pack and fee model.
	PlanDefaults map[string]map[string]PlanTerms `json:"planDefaults"`
}) {
	if err := json.Unmarshal(packsJSON, &s); err != nil {
		panic(err)
	}
	return s
}()

const genericPack = "generic"

// RuleSet is a hotel's long stay rules. Money is in the smallest unit.
type RuleSet struct {
	MinNights          int           `json:"minNights"`
	MaxNights          int           `json:"maxNights"`
	OnlineBooking      bool          `json:"onlineBooking"` // guests book long stays on the website
	NoticeDays         int           `json:"noticeDays"`
	PartPeriodPrice    string        `json:"partPeriodPrice"`
	BillDaysBefore     int           `json:"billDaysBefore"`
	FreeCancelDays     int           `json:"freeCancelDays"`
	LateCancelCost     string        `json:"lateCancelCost"`
	DepositReturnDays  int           `json:"depositReturnDays"`
	DepositCovers      string        `json:"depositCovers"`
	BankHoldDays       int           `json:"bankHoldDays"`
	GraceDays          int           `json:"graceDays"`
	LateFeeFlat        int64         `json:"lateFeeFlat"`
	LateFeePercent     int           `json:"lateFeePercent"`
	WaiveRoles         []access.Role `json:"waiveRoles"`
	ReadingRoles       []access.Role `json:"readingRoles"`
	DepositUseRoles    []access.Role `json:"depositUseRoles"` // for rent and charges on the bill
	DepositDamageRoles []access.Role `json:"depositDamageRoles"`

	Pack    string          `json:"-"` // the country pack, or "generic"
	Changed map[string]bool `json:"-"` // by JSON name; every other value is the pack's
}

type stored struct {
	country   string
	overrides map[string]json.RawMessage
}

func load(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID) (s stored, err error) {
	var raw []byte
	err = tx.QueryRow(ctx, `select coalesce((select country from hotel_rules where property_id = $1), ''),
		coalesce((select overrides from long_stay_rules where property_id = $1), '{}')`, propertyID).Scan(&s.country, &raw)
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(raw, &s.overrides)
}

// merge lays the changes over the country's pack and returns both.
func merge(country string, overrides map[string]json.RawMessage) (values, defaults RuleSet, err error) {
	name := country
	if seed.Packs[name] == nil {
		name = genericPack
	}
	if err = json.Unmarshal(seed.Packs[name], &defaults); err != nil {
		return
	}
	if err = json.Unmarshal(seed.Packs[name], &values); err != nil {
		return
	}
	raw, err := json.Marshal(overrides)
	if err != nil {
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&values); err != nil {
		return
	}
	values.Pack, defaults.Pack, values.Changed = name, name, map[string]bool{}
	for k := range overrides {
		values.Changed[k] = true
	}
	return
}

// Rules returns the long stay rules a property follows now.
func Rules(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID) (RuleSet, error) {
	s, err := load(ctx, tx, propertyID)
	if err != nil {
		return RuleSet{}, err
	}
	values, _, err := merge(s.country, s.overrides)
	return values, err
}

func (r *RuleSet) valid() error {
	r.DepositCovers = strings.TrimSpace(r.DepositCovers)
	days := func(n ...int) bool { return !slices.ContainsFunc(n, func(d int) bool { return d < 0 || d > 365 }) }
	roles := func(got []access.Role, allowed ...access.Role) bool {
		slices.Sort(got)
		return len(got) > 0 && len(slices.Compact(slices.Clone(got))) == len(got) &&
			!slices.ContainsFunc(got, func(role access.Role) bool { return !slices.Contains(allowed, role) })
	}
	switch {
	case r.MinNights < 1 || r.MaxNights < r.MinNights || r.MaxNights > maxNights:
		return errors.New("Nights run from 1 to 365, and the maximum cannot be below the minimum.")
	case !days(r.NoticeDays, r.BillDaysBefore, r.FreeCancelDays, r.DepositReturnDays, r.BankHoldDays, r.GraceDays):
		return errors.New("Days must be from 0 to 365.")
	case r.LateFeeFlat < 0 || r.LateFeePercent < 0 || r.LateFeePercent > 100:
		return errors.New("The late fee cannot be negative, and its percent is at most 100.")
	case r.PartPeriodPrice != "per_30" || !slices.Contains([]string{"first_month", "whole_stay", "nothing"}, r.LateCancelCost):
		return errors.New("Choose one of the listed options.")
	case r.DepositCovers == "" || len(r.DepositCovers) > 200:
		return errors.New("Write what the deposit covers, in 200 characters or fewer.")
	case !roles(r.WaiveRoles, access.Owner, access.Manager, access.FrontDesk):
		return errors.New("Choose who may waive a late fee.")
	case !roles(r.ReadingRoles, access.Owner, access.Manager, access.Housekeeping):
		return errors.New("Choose who may record meter readings. The front desk cannot.")
	case !roles(r.DepositUseRoles, access.Owner, access.Manager, access.FrontDesk) || !roles(r.DepositDamageRoles, access.Owner, access.Manager, access.FrontDesk):
		return errors.New("Choose who may use a deposit.")
	}
	return nil
}
