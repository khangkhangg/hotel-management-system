package meals

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// Slot is when one meal runs. CutoffHours is how long before it ordering closes; nil is midnight before.
type Slot struct {
	Slot        string `json:"slot"`
	From        string `json:"from"`
	To          string `json:"to"`
	CutoffHours *int   `json:"cutoffHours"`
}

// Rules is what a hotel's meals follow: its country pack with its own changes over it.
type Rules struct {
	Slots               []Slot   `json:"slots"`
	LateChargePercent   int      `json:"lateChargePercent"`
	MarketDays          []int    `json:"marketDays"` // 0 is Sunday, as in time.Weekday
	ChildrenBreakfast   bool     `json:"childrenBreakfast"`
	DeskAcceptsRequests bool     `json:"deskAcceptsRequests"`
	OnlineOffers        bool     `json:"onlineOffers"` // guests book room offers on the website
	OnlineOrders        bool     `json:"onlineOrders"` // guests order meals on their manage page
	ShowUpPercent        int      `json:"showUpPercent"`      // how much of the included portions get eaten before 4 meals are counted, 0 is 100
	SpareMarginPercent   int      `json:"spareMarginPercent"` // extra cooked on top of what is expected
	ForecastWalkIns      bool     `json:"forecastWalkIns"`    // the booked list adds the usual walk-ins
	KitchenSeesCost     bool     `json:"kitchenSeesCost"`
	Allergens           []string `json:"allergens"`
	KitchenNames        []string `json:"kitchenNames"` // who can be picked as the buyer
}

// Packs are data: a country gets one by being added to packs.json under its code.
//
//go:embed packs.json
var packsJSON []byte

var packs = func() (p map[string]json.RawMessage) {
	if err := json.Unmarshal(packsJSON, &p); err != nil {
		panic(err)
	}
	return p
}()

const genericPack = "Generic"

type stored struct {
	pack      string
	saved     bool
	overrides map[string]json.RawMessage
	slots     []Slot
}

func load(ctx context.Context, tx pgx.Tx, property uuid.UUID) (s stored, err error) {
	var country string
	var raw []byte
	err = tx.QueryRow(ctx, `select coalesce((select country from hotel_rules where property_id = $1), ''),
		(select overrides from meal_settings where property_id = $1)`, property).Scan(&country, &raw)
	if err != nil {
		return s, err
	}
	s.pack, s.saved, s.overrides = country, raw != nil, map[string]json.RawMessage{}
	if packs[s.pack] == nil {
		s.pack = genericPack
	}
	if s.saved {
		if err = json.Unmarshal(raw, &s.overrides); err != nil {
			return s, err
		}
	}
	rows, err := tx.Query(ctx, `select slot, starts, ends, cutoff_hours from meal_slot where property_id = $1`, property)
	if err != nil {
		return s, err
	}
	s.slots, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Slot])
	return s, err
}

// rules lays the hotel's changes over its pack.
func (s stored) rules() (r Rules, err error) {
	if err = json.Unmarshal(packs[s.pack], &r); err != nil {
		return r, err
	}
	raw, err := json.Marshal(s.overrides)
	if err != nil {
		return r, err
	}
	if err = json.Unmarshal(raw, &r); err != nil {
		return r, err
	}
	for _, own := range s.slots {
		if i := slices.IndexFunc(r.Slots, func(x Slot) bool { return x.Slot == own.Slot }); i >= 0 {
			r.Slots[i] = own
		}
	}
	return r, nil
}

// Settings returns the meal rules a property follows now.
func Settings(ctx context.Context, tx pgx.Tx, property uuid.UUID) (Rules, error) {
	s, err := load(ctx, tx, property)
	if err != nil {
		return Rules{}, err
	}
	return s.rules()
}

func (h *handler) mountSettings(mux *http.ServeMux) {
	setup := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.MealsSetup)(f))
	}
	mux.HandleFunc("/api/meals/settings", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: setup(h.getSettings), http.MethodPut: setup(h.putSettings),
	}))
}

func (h *handler) getSettings(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var res struct {
		Saved  bool   `json:"saved"`
		Pack   string `json:"pack"`
		Values Rules  `json:"values"`
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		s, err := load(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		res.Saved, res.Pack = s.saved, s.pack
		res.Values, err = s.rules()
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

var clock = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// valid checks only that the values can be read, so no hotel's own rule is refused.
func (r Rules) valid() error {
	for _, s := range r.Slots {
		if !clock.MatchString(s.From) || !clock.MatchString(s.To) || (s.CutoffHours != nil && (*s.CutoffHours < 0 || *s.CutoffHours > 168)) {
			return errors.New("Give each meal a start and an end like 07:00.")
		}
	}
	if r.ShowUpPercent < 0 || r.ShowUpPercent > 100 || r.SpareMarginPercent < 0 || r.SpareMarginPercent > 100 {
		return errors.New("Show-up and spare margin are from 0 to 100 percent.")
	}
	if r.LateChargePercent < 0 || r.LateChargePercent > 100 {
		return errors.New("The charge is from 0 to 100 percent.")
	}
	if slices.ContainsFunc(r.MarketDays, func(d int) bool { return d < 0 || d > 6 }) {
		return errors.New("Choose market days from the week.")
	}
	if len(r.KitchenNames) > 50 || slices.ContainsFunc(r.KitchenNames, func(n string) bool { return n == "" || len(n) > 100 }) {
		return errors.New("Give up to 50 kitchen names, none of them empty.")
	}
	return nil
}

// putSettings takes the values to change. A value equal to the pack's goes back to following the pack.
func (h *handler) putSettings(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in map[string]json.RawMessage
	if !httpx.Decode(w, r, &in) {
		return
	}
	var refused error
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		s, err := load(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		pack, err := stored{pack: s.pack}.rules()
		if err != nil {
			return err
		}
		var slots []Slot
		if raw := in["slots"]; raw != nil {
			if json.Unmarshal(raw, &slots) != nil {
				refused = errors.New("The meal times could not be read.")
				return refused
			}
		}
		delete(in, "slots")
		maps.Copy(s.overrides, in)
		raw, err := json.Marshal(s.overrides)
		if err != nil {
			return err
		}
		values := pack
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if dec.Decode(&values) != nil {
			refused = errors.New("One of the values is not a meal setting.")
			return refused
		}
		for _, slot := range slots {
			if !slices.ContainsFunc(pack.Slots, func(x Slot) bool { return x.Slot == slot.Slot }) {
				refused = errors.New("Meals are breakfast, lunch and dinner.")
				return refused
			}
		}
		for i, name := range values.KitchenNames {
			values.KitchenNames[i] = strings.TrimSpace(name)
		}
		check := values
		check.Slots = slots
		if refused = check.valid(); refused != nil {
			return refused
		}
		now, was := map[string]json.RawMessage{}, map[string]json.RawMessage{}
		for from, to := range map[*Rules]*map[string]json.RawMessage{&values: &now, &pack: &was} {
			b, err := json.Marshal(from)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(b, to); err != nil {
				return err
			}
		}
		keep := map[string]json.RawMessage{}
		for k := range s.overrides {
			if !bytes.Equal(now[k], was[k]) {
				keep[k] = now[k]
			}
		}
		if _, err := tx.Exec(r.Context(), `insert into meal_settings (property_id, organization_id, overrides) values ($1, $2, $3)
			on conflict (property_id) do update set overrides = excluded.overrides`, a.PropertyID, a.OrgID, keep); err != nil {
			return err
		}
		for _, slot := range slots {
			same := slices.ContainsFunc(pack.Slots, func(x Slot) bool {
				return x.Slot == slot.Slot && x.From == slot.From && x.To == slot.To && equalHours(x.CutoffHours, slot.CutoffHours)
			})
			if same {
				_, err = tx.Exec(r.Context(), `delete from meal_slot where property_id = $1 and slot = $2`, a.PropertyID, slot.Slot)
			} else {
				_, err = tx.Exec(r.Context(), `insert into meal_slot (property_id, organization_id, slot, starts, ends, cutoff_hours) values ($1, $2, $3, $4, $5, $6)
					on conflict (property_id, slot) do update set starts = excluded.starts, ends = excluded.ends, cutoff_hours = excluded.cutoff_hours`,
					a.PropertyID, a.OrgID, slot.Slot, slot.From, slot.To, slot.CutoffHours)
			}
			if err != nil {
				return err
			}
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "meal_settings.changed", TargetType: "property", TargetID: a.PropertyID,
			After: map[string]any{"slots": slots, "values": in}})
	})
	switch {
	case refused != nil:
		httpx.Error(w, http.StatusBadRequest, "bad_request", refused.Error())
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func equalHours(a, b *int) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
