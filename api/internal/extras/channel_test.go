package extras_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/testkit"
)

// channel makes a seller and returns its id.
func (h *hotel) channel(t *testing.T, name, kind string, commissionBP int) string {
	t.Helper()
	return id(t, h.owner.Do("POST", "/api/sales-channels", &h.prop,
		fmt.Sprintf(`{"name":%q,"kind":%q,"priceRuleKind":"percent","priceRuleValue":0,"commissionBp":%d,"active":true}`, name, kind, commissionBP)).Want(t, 201))
}

// source sets where a stay came from.
func (h *hotel) source(t *testing.T, res, src string) {
	t.Helper()
	err := db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update reservation set source_channel = $1 where id = $2`, src, res)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

type extraRow struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Price   int64  `json:"price"`
	Cost    *int64 `json:"cost"`
	Margin  *int64 `json:"marginPct"`
	CostSet bool   `json:"costSet"`
	Prices  []struct {
		ChannelID string `json:"channelId"`
		Price     *int64 `json:"price"`
		Sold      bool   `json:"sold"`
	} `json:"prices"`
}

func (h *hotel) list(t *testing.T, p *testkit.Person, q string) []extraRow {
	t.Helper()
	var out []extraRow
	testkit.Must(t, json.Unmarshal([]byte(p.Do("GET", "/api/extras"+q, &h.prop, "").Want(t, 200).Body), &out))
	return out
}

func find(rows []extraRow, name string) *extraRow {
	for i := range rows {
		if rows[i].Name == name {
			return &rows[i]
		}
	}
	return nil
}

func folioLines(t *testing.T, h *hotel, res string) map[string]int64 {
	t.Helper()
	var f struct {
		Lines []struct {
			Description string
			Quantity    int
			UnitPrice   int64
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200).Body), &f))
	got := map[string]int64{}
	for _, l := range f.Lines {
		got[l.Description] = l.UnitPrice * int64(l.Quantity)
	}
	return got
}

func TestPricePerChannelBlankUsesBaseAndNotSoldIsHidden(t *testing.T) {
	h := newHotel(t)
	bk := h.channel(t, "Booking.com", "booking_site", 1500)
	tours := h.channel(t, "Saigon Tours", "tour_agency", 1200)
	h.owner.Do("POST", "/api/extras", &h.prop, fmt.Sprintf(
		`{"name":"Airport pickup","kind":"service","unit":"each","price":300000,"cost":180000,"channelPrices":[{"channelId":%q,"sold":false},{"channelId":%q,"price":250000}]}`, bk, tours)).Want(t, 201)
	h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Breakfast","kind":"service","unit":"per_person_night","price":150000}`).Want(t, 201)

	o := find(h.list(t, h.owner, ""), "Airport pickup")
	if o == nil || o.Cost == nil || *o.Cost != 180000 || o.Margin == nil || *o.Margin != 40 || len(o.Prices) != 2 {
		t.Fatalf("owner row %+v", o)
	}
	d := find(h.list(t, h.desk, ""), "Airport pickup")
	if d == nil || d.Cost != nil || d.Margin != nil || len(d.Prices) != 2 {
		t.Fatalf("desk must see prices but never cost or margin: %+v", d)
	}
	if find(h.list(t, h.desk, "?source=Booking.com"), "Airport pickup") != nil {
		t.Fatal("not sold on Booking.com must be hidden from its desk list")
	}
	if x := find(h.list(t, h.desk, "?source=Saigon+Tours"), "Airport pickup"); x == nil || x.Price != 250000 {
		t.Fatalf("seller price %+v", x)
	}
	if x := find(h.list(t, h.desk, "?source=Booking.com"), "Breakfast"); x == nil || x.Price != 150000 {
		t.Fatalf("blank must use the base price %+v", x)
	}
	if x := find(h.list(t, h.desk, "?source=direct"), "Airport pickup"); x == nil || x.Price != 300000 {
		t.Fatalf("a source with no seller uses the base price %+v", x)
	}
	h.owner.Do("POST", "/api/extras", &h.prop, fmt.Sprintf(`{"name":"Bad","kind":"service","unit":"each","price":1000,"channelPrices":[{"channelId":%q,"price":0}]}`, uuid.New())).Want(t, 400)
}

func TestTheFolioKeepsThePriceChargedAtTheMomentOfSale(t *testing.T) {
	h := newHotel(t)
	tours := h.channel(t, "Saigon Tours", "tour_agency", 1200)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, fmt.Sprintf(
		`{"name":"City tour","kind":"tour","unit":"each","price":400000,"channelPrices":[{"channelId":%q,"price":340000}]}`, tours)).Want(t, 201))
	res := h.book(t)
	h.source(t, res, "Saigon Tours")
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, x)).Want(t, 201)
	h.owner.Do("PATCH", "/api/extras/"+x, &h.prop, fmt.Sprintf(`{"price":500000,"channelPrices":[{"channelId":%q,"price":450000}]}`, tours)).Want(t, 200)
	if got := folioLines(t, h, res)["City tour"]; got != 340000 {
		t.Fatalf("old line repriced to %d", got)
	}
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, x)).Want(t, 201)
	if got := folioLines(t, h, res)["City tour"]; got != 340000 && got != 450000 {
		t.Fatalf("new line %d", got)
	}
	h.owner.Do("PATCH", "/api/extras/"+x, &h.prop, fmt.Sprintf(`{"channelPrices":[{"channelId":%q,"sold":false}]}`, tours)).Want(t, 200)
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, x)).Want(t, 400)
}

func TestPackageShowsOnePriceToTheGuestAndThePartsOnTheFolio(t *testing.T) {
	h := newHotel(t)
	tours := h.channel(t, "Saigon Tours", "tour_agency", 1200)
	bf := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Breakfast","kind":"service","unit":"each","price":150000,"cost":60000}`).Want(t, 201))
	ap := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Airport pickup","kind":"service","unit":"each","price":300000,"cost":180000}`).Want(t, 201))
	body := fmt.Sprintf(`{"name":"Saigon Tours plan","channelId":%q,"nights":2,"roomPrice":3700000,"guestPrice":4400000,"items":[{"extraId":%q,"quantity":2},{"extraId":%q,"quantity":1}]}`, tours, bf, ap)
	h.desk.Do("POST", "/api/extras/packages", &h.prop, body).Want(t, 403)
	pk := id(t, h.owner.Do("POST", "/api/extras/packages", &h.prop, body).Want(t, 201))
	h.owner.Do("POST", "/api/extras/packages", &h.prop, strings.Replace(body, `"guestPrice":4400000`, `"guestPrice":3000000`, 1)).Want(t, 400)

	var p struct {
		GuestPrice int64 `json:"guestPrice"`
		Effect     struct{ Commission, Cost, Kept int64 }
		Parts      []struct {
			Name  string
			Price int64
			Cost  int64
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/extras/packages/"+pk, &h.prop, "").Want(t, 200).Body), &p))
	// 12% of 4.4m, cost 2*60k + 180k, kept is what is left
	if p.Effect.Commission != 528000 || p.Effect.Cost != 300000 || p.Effect.Kept != 4400000-528000-300000 || len(p.Parts) != 2 {
		t.Fatalf("effect %+v", p)
	}
	h.desk.Do("GET", "/api/extras/packages/"+pk, &h.prop, "").Want(t, 403)

	res := h.book(t)
	h.desk.Do("POST", "/api/reservations/"+res+"/package", &h.prop, fmt.Sprintf(`{"packageId":%q}`, pk)).Want(t, 201)
	var sum int64
	for d, v := range folioLines(t, h, res) {
		if strings.Contains(d, "Saigon Tours plan") {
			sum += v
		}
	}
	if sum != 4400000-3700000 {
		t.Fatalf("parts add up to %d, want the extras share of the package price", sum)
	}
	// the report shows each part's cost
	var rep struct {
		Cost int64
	}
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/extras/overview?from=2026-11-01&to=2026-11-30", &h.prop, "").Want(t, 200).Body), &rep))
	if rep.Cost != 300000 {
		t.Fatalf("report cost %d", rep.Cost)
	}
}

func TestRevenueBySourceAndWhoMaySeeIt(t *testing.T) {
	h := newHotel(t)
	h.channel(t, "Booking.com", "booking_site", 1500)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Late check-out","kind":"service","unit":"each","price":200000,"cost":50000}`).Want(t, 201))
	a, b := h.book(t), h.book(t)
	h.source(t, a, "Booking.com")
	h.desk.Do("POST", "/api/reservations/"+a+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, x)).Want(t, 201)
	h.desk.Do("POST", "/api/reservations/"+b+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":2}`, x)).Want(t, 201)

	var o struct {
		Revenue, Cost, Commission, Kept int64
		Sources                         []struct {
			Source  string
			Revenue int64
			Stays   int
			WithAny int `json:"staysWithExtras"`
		}
		Extras []struct {
			Name    string
			Sold    int
			Revenue int64
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/extras/overview?from=2026-11-01&to=2026-11-30", &h.prop, "").Want(t, 200).Body), &o))
	if o.Revenue != 600000 || o.Cost != 150000 || o.Commission != 30000 || o.Kept != 420000 || len(o.Sources) != 2 || len(o.Extras) != 1 || o.Extras[0].Sold != 3 {
		t.Fatalf("overview %+v", o)
	}
	h.desk.Do("GET", "/api/extras/overview", &h.prop, "").Want(t, 403)
	h.other.Do("GET", "/api/extras/overview", &h.prop, "").Want(t, 403)

	var rows []extras.SourceRevenue
	err := db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) (e error) {
		rows, e = extras.RevenueBySource(testkit.Ctx, tx, h.prop, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
		return e
	})
	if err != nil || len(rows) != 2 {
		t.Fatalf("RevenueBySource %v %v", rows, err)
	}
}

func TestACostOfZeroIsKeptApartFromNoCost(t *testing.T) {
	h := newHotel(t)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Late checkout","kind":"service","unit":"each","price":100000,"cost":0,"costSet":true}`).Want(t, 201))
	h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Towel","kind":"product","unit":"each","price":100000,"cost":0}`).Want(t, 201)
	h.owner.Do("POST", "/api/extras", &h.prop, `{"name":"Bad","kind":"product","unit":"each","price":100000,"cost":-1,"costSet":true}`).Want(t, 400)
	rows := h.list(t, h.owner, "")
	if a, b := find(rows, "Late checkout"), find(rows, "Towel"); !a.CostSet || b.CostSet {
		t.Fatalf("set %v, blank %v", a.CostSet, b.CostSet)
	}
	h.owner.Do("PATCH", "/api/extras/"+x, &h.prop, `{"active":false}`).Want(t, 200)
	if a := find(h.list(t, h.owner, "?all=1"), "Late checkout"); !a.CostSet {
		t.Fatal("switching off must keep the cost")
	}
	h.owner.Do("PATCH", "/api/extras/"+x, &h.prop, `{"cost":0,"costSet":false}`).Want(t, 200)
	if a := find(h.list(t, h.owner, "?all=1"), "Late checkout"); a.CostSet {
		t.Fatal("clearing the box must unset the cost")
	}
}
