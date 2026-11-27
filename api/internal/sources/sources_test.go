package sources_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/sources"
	"hotelpms/api/internal/testkit"
)

type row struct {
	Label        string `json:"label"`
	Kind         string `json:"kind"`
	Revenue      int64  `json:"revenue"`
	Share        int64  `json:"share"`
	Nights       int64  `json:"nights"`
	Keep         int64  `json:"keep"`
	KeepPerNight int64  `json:"keepPerNight"`
	CancelRate   int64  `json:"cancelRate"`
	Compare      *struct {
		Revenue int64 `json:"revenue"`
		Share   int64 `json:"share"`
		Nights  int64 `json:"nights"`
	} `json:"compare"`
	Series []struct {
		Period  string `json:"period"`
		Revenue int64  `json:"revenue"`
		Share   int64  `json:"share"`
	} `json:"series"`
}

type report struct {
	Total struct {
		Revenue, Nights, Keep int64
	} `json:"total"`
	Sources []row `json:"sources"`
	Groups  struct {
		Own, BookingSites, Sellers int64
	} `json:"groups"`
	Periods   []string `json:"periods"`
	Campaigns []struct {
		Label   string `json:"label"`
		Revenue int64  `json:"revenue"`
	} `json:"campaigns"`
}

// seed writes one reservation with one stay of nights nights and no room, as an import would leave it.
func seed(t *testing.T, w *testkit.World, org, prop uuid.UUID, rt uuid.UUID, source, status string, total int64, arrive string, nights int, campaign string) {
	t.Helper()
	a, err := time.Parse("2006-01-02", arrive)
	testkit.Must(t, err)
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, org, func(tx pgx.Tx) error {
		g, r := uuid.New(), uuid.New()
		if _, err := tx.Exec(testkit.Ctx, `insert into guest (id, organization_id, name, created_at) values ($1, $2, 'G', $3)`, g, org, w.Now); err != nil {
			return err
		}
		if _, err := tx.Exec(testkit.Ctx, `insert into reservation (id, organization_id, property_id, code, guest_id, source_channel, status, total, currency, created_at, utm_campaign)
			values ($1, $2, $3, $4, $5, $6, $7, $8, 'VND', $9, $10)`, r, org, prop, r.String()[:8], g, source, status, total, w.Now, campaign); err != nil {
			return err
		}
		_, err := tx.Exec(testkit.Ctx, `insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults, active)
			values ($1, $2, $3, $4, $4, daterange($5::date, $6::date), 2, $7)`, uuid.New(), org, r, rt, a, a.AddDate(0, 0, nights), status != "cancelled")
		return err
	}))
}

func roomType(t *testing.T, w *testkit.World, org, prop uuid.UUID) uuid.UUID {
	id := uuid.New()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, org, func(tx pgx.Tx) error {
		if _, err := tx.Exec(testkit.Ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, extra_adult_price, extra_child_price, created_at)
			values ($1, $2, $3, 'Deluxe', 2, 3, 0, 0, $4)`, id, org, prop, w.Now); err != nil {
			return err
		}
		// the plan reuses the room type's id so one value stands for both
		_, err := tx.Exec(testkit.Ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, free_cancel_until_days, late_cancel_penalty, created_at)
			values ($1, $2, $3, $1, 'Flexible', 2, 'first_night', $4)`, id, org, prop, w.Now)
		return err
	}))
	return id
}

func channel(t *testing.T, w *testkit.World, name, kind string, bp int) {
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into sales_channel (id, organization_id, property_id, name, kind, commission_bp) values ($1, $2, $3, $4, $5, $6)`,
			uuid.New(), w.OrgA, w.A1, name, kind, bp)
		return err
	}))
}

func world(t *testing.T) *testkit.World {
	w := testkit.New(t, sources.Mount)
	rt := roomType(t, w, w.OrgA, w.A1)
	channel(t, w, "Booking.com", "booking_site", 1800)
	channel(t, w, "Saigon Tours", "tour_agency", 1200)
	seed(t, w, w.OrgA, w.A1, rt, "website", "confirmed", 1_000_000, "2026-10-15", 2, "")
	seed(t, w, w.OrgA, w.A1, rt, "website", "confirmed", 2_000_000, "2026-11-10", 4, "welcome10")
	seed(t, w, w.OrgA, w.A1, rt, "booking_com", "confirmed", 4_000_000, "2026-11-12", 3, "")
	seed(t, w, w.OrgA, w.A1, rt, "booking_com", "cancelled", 500_000, "2026-11-14", 1, "")
	seed(t, w, w.OrgA, w.A1, rt, "direct", "confirmed", 600_000, "2026-11-20", 2, "")
	seed(t, w, w.OrgA, w.A1, rt, "saigon_tours", "confirmed", 1_000_000, "2026-11-18", 2, "")
	return w
}

func get(t *testing.T, p *testkit.Person, prop *uuid.UUID, q string) report {
	t.Helper()
	r := p.Do("GET", "/api/sources?"+q, prop, "").Want(t, 200)
	var out report
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	return out
}

func byLabel(rs []row, label string) row {
	for _, r := range rs {
		if r.Label == label {
			return r
		}
	}
	return row{}
}

func TestOnlyOwnersAndManagersReadSources(t *testing.T) {
	w := world(t)
	for _, role := range []string{"front_desk", "housekeeping", "revenue"} {
		w.Member(w.OrgA, &w.A1, role).Do("GET", "/api/sources", &w.A1, "").Want(t, 403)
	}
	w.Member(w.OrgA, nil, "owner").Do("GET", "/api/sources", &w.A1, "").Want(t, 200)
	w.Member(w.OrgA, &w.A1, "manager").Do("GET", "/api/sources", &w.A1, "").Want(t, 200)
	w.Anon("GET", "/api/sources", "").Want(t, 401)
}

func TestRevenueSharesNightsKeepAndCancelRateBySource(t *testing.T) {
	w := world(t)
	o := w.Member(w.OrgA, nil, "owner")
	rep := get(t, o, &w.A1, "from=2026-10-01&to=2026-11-23&by=month")

	if rep.Total.Revenue != 8_600_000 || rep.Total.Nights != 13 {
		t.Fatalf("total %+v, want 8600000 and 13 nights (cancelled stays do not count)", rep.Total)
	}
	if got := rep.Sources[0].Label + "," + rep.Sources[1].Label; got != "Booking.com,Own website" {
		t.Fatalf("order %q, want biggest revenue first", got)
	}
	b := byLabel(rep.Sources, "Booking.com")
	if b.Kind != "booking_site" || b.Revenue != 4_000_000 || b.Share != 4651 || b.Nights != 3 {
		t.Errorf("booking.com %+v", b)
	}
	if b.Keep != 3_280_000 || b.KeepPerNight != 1_093_333 {
		t.Errorf("booking.com keeps %d (%d a night), want 18%% commission taken off", b.Keep, b.KeepPerNight)
	}
	if b.CancelRate != 5000 {
		t.Errorf("booking.com cancel rate %d, want 5000 (1 of 2)", b.CancelRate)
	}
	if s := byLabel(rep.Sources, "Saigon Tours"); s.Kind != "seller" || s.Keep != 880_000 {
		t.Errorf("seller %+v", s)
	}
	if d := byLabel(rep.Sources, "Front desk"); d.Kind != "own" || d.Keep != 600_000 {
		t.Errorf("front desk %+v", d)
	}
	if g := rep.Groups; g.Own != 4186 || g.BookingSites != 4651 || g.Sellers != 1163 {
		t.Errorf("groups %+v", g)
	}
}

func TestSeriesByMonthAndByWeekAndTheCampaignList(t *testing.T) {
	w := world(t)
	o := w.Member(w.OrgA, nil, "owner")
	m := byLabel(get(t, o, &w.A1, "from=2026-10-01&to=2026-11-23&by=month").Sources, "Own website")
	if len(m.Series) != 2 || m.Series[0].Period != "2026-10" || m.Series[0].Share != 10000 || m.Series[1].Share != 2632 {
		t.Errorf("month series %+v", m.Series)
	}
	wk := get(t, o, &w.A1, "from=2026-11-02&to=2026-11-23&by=week")
	if len(wk.Periods) != 4 || wk.Periods[0] != "2026-11-02" {
		t.Errorf("weeks %v, want 4 weeks starting on Monday 2 Nov", wk.Periods)
	}
	c := get(t, o, &w.A1, "from=2026-10-01&to=2026-11-23").Campaigns
	if len(c) != 1 || c[0].Label != "welcome10" || c[0].Revenue != 2_000_000 {
		t.Errorf("campaigns %+v", c)
	}
}

func TestCompareWithThePreviousPeriodAndLastYear(t *testing.T) {
	w := world(t)
	o := w.Member(w.OrgA, nil, "owner")
	prev := byLabel(get(t, o, &w.A1, "from=2026-11-01&to=2026-11-23&compare=previous").Sources, "Own website")
	if prev.Compare == nil || prev.Compare.Revenue != 1_000_000 || prev.Compare.Share != 10000 {
		t.Errorf("previous %+v", prev.Compare)
	}
	if b := byLabel(get(t, o, &w.A1, "from=2026-11-01&to=2026-11-23&compare=previous").Sources, "Booking.com"); b.Compare == nil || b.Compare.Revenue != 0 {
		t.Errorf("a source with no earlier sales compares with zero, got %+v", b.Compare)
	}
	if ly := byLabel(get(t, o, &w.A1, "from=2026-11-01&to=2026-11-23&compare=last_year").Sources, "Own website"); ly.Compare == nil || ly.Compare.Revenue != 0 {
		t.Errorf("last year %+v", ly.Compare)
	}
	if off := byLabel(get(t, o, &w.A1, "from=2026-11-01&to=2026-11-23").Sources, "Own website"); off.Compare != nil {
		t.Errorf("compare off still sent %+v", off.Compare)
	}
}

func TestTheServerRefusesBadPeriods(t *testing.T) {
	w := world(t)
	o := w.Member(w.OrgA, nil, "owner")
	for _, q := range []string{"from=nonsense&to=2026-11-23", "from=2026-11-23&to=2026-11-01", "from=2024-01-01&to=2026-11-23", "from=2026-11-01&to=2026-11-23&compare=x", "from=2026-11-01&to=2026-11-23&by=day"} {
		if r := o.Do("GET", "/api/sources?"+q, &w.A1, ""); r.Status != 400 {
			t.Errorf("%s: status %d, want 400", q, r.Status)
		}
	}
}

func TestAnotherOrganizationSeesNoneOfTheSales(t *testing.T) {
	w := world(t)
	b := w.Member(w.OrgB, nil, "owner")
	if rep := get(t, b, &w.B1, "from=2026-10-01&to=2026-11-23"); len(rep.Sources) != 0 || rep.Total.Revenue != 0 {
		t.Errorf("org B reads %+v", rep)
	}
	w.Member(w.OrgA, nil, "owner").Do("GET", "/api/sources?from=2026-10-01&to=2026-11-23", &w.B1, "").Want(t, 403)
}
