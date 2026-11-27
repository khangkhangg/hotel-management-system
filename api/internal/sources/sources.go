// Package sources reports where revenue came from: each booking site, seller and own channel, with its share,
// nights, what the hotel keeps after commission, and how often its guests cancel (spec Sources.md). Owners and
// managers read it.
package sources

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// Row is one booking read from the database: where it came from, what it is worth and when the guest arrives.
type Row struct {
	Source, Status, Campaign, Referrer string
	Total, Nights                      int64
	Arrival                            time.Time
}

type channel struct {
	Name, Kind   string
	CommissionBP int64
}

type Point struct {
	Period  string `json:"period"`
	Revenue int64  `json:"revenue"`
	Share   int64  `json:"share"`
}

type Compare struct {
	Revenue int64 `json:"revenue"`
	Share   int64 `json:"share"`
	Nights  int64 `json:"nights"`
}

// Source is one line of the report. Shares and rates are basis points (10000 is 100 percent).
type Source struct {
	Key          string   `json:"key"`
	Label        string   `json:"label"`
	Kind         string   `json:"kind"` // own, booking_site or seller
	Revenue      int64    `json:"revenue"`
	Share        int64    `json:"share"`
	Nights       int64    `json:"nights"`
	Keep         int64    `json:"keep"`
	KeepPerNight int64    `json:"keepPerNight"`
	CancelRate   int64    `json:"cancelRate"`
	Compare      *Compare `json:"compare,omitempty"`
	Series       []Point  `json:"series"`
}

type Campaign struct {
	Label    string `json:"label"`
	Source   string `json:"source"`
	Revenue  int64  `json:"revenue"`
	Nights   int64  `json:"nights"`
	Bookings int64  `json:"bookings"`
}

type Report struct {
	From    string `json:"from"`
	To      string `json:"to"`
	By      string `json:"by"`
	Compare *struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"compare"`
	Total struct {
		Revenue int64 `json:"revenue"`
		Nights  int64 `json:"nights"`
		Keep    int64 `json:"keep"`
	} `json:"total"`
	Groups struct {
		Own          int64 `json:"own"`
		BookingSites int64 `json:"bookingSites"`
		Sellers      int64 `json:"sellers"`
	} `json:"groups"`
	Periods   []string   `json:"periods"`
	Sources   []Source   `json:"sources"`
	Campaigns []Campaign `json:"campaigns"`
}

var norm = regexp.MustCompile(`[^a-z0-9]+`)

func key(s string) string { return strings.Trim(norm.ReplaceAllString(strings.ToLower(s), "_"), "_") }

// known are the booking sites a channel manager sends, named when the hotel has not set one up as a channel.
var known = map[string]string{"booking_com": "Booking.com", "agoda": "Agoda", "expedia": "Expedia", "google": "Google"}

// resolve turns the text on a reservation into a source: its label, its kind and its commission.
func resolve(src string, chans map[string]channel) (label, kind string, bp int64) {
	k := key(src)
	if c, ok := chans[k]; ok {
		kind = "seller"
		switch c.Kind {
		case "booking_site":
			kind = "booking_site"
		case "direct":
			kind = "own"
		}
		return c.Name, kind, c.CommissionBP
	}
	switch k {
	case "website":
		return "Own website", "own", 0
	case "direct", "":
		return "Front desk", "own", 0
	}
	if n, ok := known[k]; ok {
		return n, "booking_site", 0
	}
	return src, "seller", 0
}

func share(part, whole int64) int64 {
	if whole == 0 {
		return 0
	}
	return (part*10000 + whole/2) / whole
}

func monday(d time.Time) time.Time { return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7)) }

func periodKey(d time.Time, by string) string {
	if by == "week" {
		return monday(d).Format("2006-01-02")
	}
	return d.Format("2006-01")
}

// periodsOf lists every month or week from the first to the last day, so a quiet one still shows.
func periodsOf(from, to time.Time, by string) []string {
	var out []string
	d := from
	if by == "week" {
		d = monday(from)
	} else {
		d = time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	for !d.After(to) {
		out = append(out, periodKey(d, by))
		if by == "week" {
			d = d.AddDate(0, 0, 7)
		} else {
			d = d.AddDate(0, 1, 0)
		}
	}
	return out
}

type tally struct {
	Source
	bookings, cancelled int64
	by                  map[string]int64
}

// Build adds the bookings up by source. Cancelled bookings earn nothing and count only in the cancel rate.
func Build(rows []Row, chans map[string]channel, from, to time.Time, by string) Report {
	var rep Report
	rep.From, rep.To, rep.By = from.Format("2006-01-02"), to.Format("2006-01-02"), by
	rep.Periods = periodsOf(from, to, by)
	rep.Sources, rep.Campaigns = []Source{}, []Campaign{}
	tallies := map[string]*tally{}
	totals := map[string]int64{}
	camps := map[string]*Campaign{}
	for _, r := range rows {
		label, kind, bp := resolve(r.Source, chans)
		t := tallies[label]
		if t == nil {
			t = &tally{by: map[string]int64{}}
			t.Key, t.Label, t.Kind = key(label), label, kind
			tallies[label] = t
		}
		t.bookings++
		if r.Status == "cancelled" || r.Status == "no_show" {
			t.cancelled++
			continue
		}
		t.Revenue += r.Total
		t.Nights += r.Nights
		t.Keep += r.Total - (r.Total*bp+5000)/10000
		p := periodKey(r.Arrival, by)
		t.by[p] += r.Total
		totals[p] += r.Total
		rep.Total.Revenue += r.Total
		rep.Total.Nights += r.Nights
		rep.Total.Keep += r.Total - (r.Total*bp+5000)/10000
		if c := firstOf(r.Campaign, r.Referrer); c != "" {
			a := camps[c]
			if a == nil {
				a = &Campaign{Label: c}
				camps[c] = a
			}
			a.Revenue += r.Total
			a.Nights += r.Nights
			a.Bookings++
		}
	}
	for _, t := range tallies {
		t.Share = share(t.Revenue, rep.Total.Revenue)
		if t.Nights > 0 {
			t.KeepPerNight = t.Keep / t.Nights
		}
		t.CancelRate = share(t.cancelled, t.bookings)
		t.Series = []Point{}
		for _, p := range rep.Periods {
			t.Series = append(t.Series, Point{p, t.by[p], share(t.by[p], totals[p])})
		}
		switch t.Kind {
		case "own":
			rep.Groups.Own += t.Share
		case "booking_site":
			rep.Groups.BookingSites += t.Share
		default:
			rep.Groups.Sellers += t.Share
		}
		rep.Sources = append(rep.Sources, t.Source)
	}
	sort.Slice(rep.Sources, func(i, j int) bool {
		a, b := rep.Sources[i], rep.Sources[j]
		if a.Revenue != b.Revenue {
			return a.Revenue > b.Revenue
		}
		return a.Label < b.Label
	})
	for _, c := range camps {
		rep.Campaigns = append(rep.Campaigns, *c)
	}
	sort.Slice(rep.Campaigns, func(i, j int) bool {
		if rep.Campaigns[i].Revenue != rep.Campaigns[j].Revenue {
			return rep.Campaigns[i].Revenue > rep.Campaigns[j].Revenue
		}
		return rep.Campaigns[i].Label < rep.Campaigns[j].Label
	})
	if len(rep.Campaigns) > 500 {
		rep.Campaigns = rep.Campaigns[:500]
	}
	return rep
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

type handler struct{ httpx.Deps }

// Mount adds the route. Only owners and managers may read it.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	mux.Handle("GET /api/sources", access.Require(d, access.ReportsView)(http.HandlerFunc(h.report)))
}

func bad(w http.ResponseWriter, msg string) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", msg)
}

func (h *handler) load(r *http.Request, a access.Actor, from, to time.Time) ([]Row, map[string]channel, error) {
	var rows []Row
	chans := map[string]channel{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		cs, err := tx.Query(r.Context(), `select name, kind, commission_bp from sales_channel where property_id = $1`, a.PropertyID)
		if err != nil {
			return err
		}
		defer cs.Close()
		for cs.Next() {
			var c channel
			if err := cs.Scan(&c.Name, &c.Kind, &c.CommissionBP); err != nil {
				return err
			}
			chans[key(c.Name)] = c
		}
		if err := cs.Err(); err != nil {
			return err
		}
		// a booking counts on the day its first night starts; its nights are all its stays added up
		rs, err := tx.Query(r.Context(), `select r.source_channel, r.status, r.utm_campaign, r.referrer_host, r.total, a.nights, a.arrival
			from reservation r
			join (select reservation_id, min(lower(stay)) arrival, sum(upper(stay) - lower(stay)) nights from reservation_room group by reservation_id) a on a.reservation_id = r.id
			where r.property_id = $1 and a.arrival between $2 and $3`, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		defer rs.Close()
		for rs.Next() {
			var x Row
			if err := rs.Scan(&x.Source, &x.Status, &x.Campaign, &x.Referrer, &x.Total, &x.Nights, &x.Arrival); err != nil {
				return err
			}
			rows = append(rows, x)
		}
		return rs.Err()
	})
	return rows, chans, err
}

func (h *handler) report(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID.String() == "00000000-0000-0000-0000-000000000000" {
		bad(w, "Choose a property first.")
		return
	}
	q := r.URL.Query()
	now := h.Now()
	from, e1 := time.Parse("2006-01-02", q.Get("from"))
	to, e2 := time.Parse("2006-01-02", q.Get("to"))
	if q.Get("from") == "" && q.Get("to") == "" {
		to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		from, e1, e2 = to.AddDate(0, -3, 0), nil, nil
	}
	by, cmp := q.Get("by"), q.Get("compare")
	if by == "" {
		by = "month"
	}
	if e1 != nil || e2 != nil || to.Before(from) || to.Sub(from) > 400*24*time.Hour {
		bad(w, "Choose a period that starts before it ends and lasts at most 400 days.")
		return
	}
	if (by != "month" && by != "week") || (cmp != "" && cmp != "off" && cmp != "previous" && cmp != "last_year") {
		bad(w, "Choose month or week, and compare with off, previous or last_year.")
		return
	}
	rows, chans, err := h.load(r, a, from, to)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	rep := Build(rows, chans, from, to, by)
	if cmp == "previous" || cmp == "last_year" {
		cf, ct := from.AddDate(-1, 0, 0), to.AddDate(-1, 0, 0)
		if cmp == "previous" {
			ct = from.AddDate(0, 0, -1)
			cf = ct.AddDate(0, 0, -int(to.Sub(from).Hours()/24))
		}
		prows, _, err := h.load(r, a, cf, ct)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
			return
		}
		prev := Build(prows, chans, cf, ct, by)
		rep.Compare = &struct {
			From string `json:"from"`
			To   string `json:"to"`
		}{cf.Format("2006-01-02"), ct.Format("2006-01-02")}
		old := map[string]Source{}
		for _, s := range prev.Sources {
			old[s.Key] = s
		}
		for i, s := range rep.Sources {
			o := old[s.Key]
			rep.Sources[i].Compare = &Compare{o.Revenue, o.Share, o.Nights}
		}
	}
	httpx.JSON(w, http.StatusOK, rep)
}
