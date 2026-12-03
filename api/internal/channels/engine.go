package channels

import (
	"net/http"
	"sort"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// Profile describes one way to connect, so the setup screen is drawn from it and a new provider needs no new screen.
type Profile struct {
	ID          string   `json:"id"`
	Mode        string   `json:"mode"` // channel_manager or direct
	Name        string   `json:"name"`
	Recommended bool     `json:"recommended"`
	Fields      []string `json:"fields"`      // which inputs the owner fills in: hotelId, baseUrl, secret
	Steps       []string `json:"steps"`       // plain-language things to do on the other side first
	Reaches     []string `json:"reaches"`     // the booking sites this connection serves
	Verified    bool     `json:"verified"`    // false until it has been run against the provider's own test system
	SecretHint  string   `json:"secretHint"`  // how the secret is written
	Bookings    bool     `json:"bookings"`    // false when the provider only shows prices and sends guests to your site
	Access      string   `json:"access"`      // self_serve when an owner can connect today, partner when the vendor must approve this system first
	Connectable bool     `json:"connectable"` // whether this system can save a connection to it now
	Markets     []string `json:"markets"`     // where hotels use it: ALL, EU or a country code
	Kind        string   `json:"kind"`        // ota, channel_manager, metasearch or calendar
	Connect     string   `json:"connect"`     // api: connects now. via_manager: through a channel manager. ical: calendar link. ask: not yet
	Commission  string   `json:"commission"`  // a typical range from vendor pages, not a quote
}

// baseProfiles are the providers this system has an adapter for, or the plain JSON connection.
func baseProfiles() []Profile {
	return []Profile{
		{ID: "channex", Mode: "channel_manager", Name: "Channex", Recommended: true, Fields: []string{"hotelId", "secret", "baseUrl"}, Bookings: true,
			Reaches: []string{"Booking.com", "Expedia", "Agoda", "Airbnb"}, Verified: true, SecretHint: "The API key from your Channex profile.",
			Steps: []string{"Make a free Channex account and add your hotel there.", "In Channex, connect your Booking.com, Expedia or Agoda listings to that hotel.", "Create an API key in your Channex profile, and ask your server administrator to save it as a server setting.", "Copy the hotel's Channex property id into the hotel code box below."}},
		{ID: "agoda", Mode: "direct", Name: "Agoda", Fields: []string{"hotelId", "secret", "baseUrl"}, Reaches: []string{"Agoda"}, Bookings: true,
			SecretHint: "Written as clientId:clientSecret, from the API access page of the Agoda YCS portal.",
			Steps:      []string{"Apply as a connectivity partner at Agoda (the partner questionnaire on developer.agoda.com). Agoda tests with 2 or 3 live hotels before it certifies you.", "Ask Agoda to switch your hotel to channel manager mode, or email agoda.chain.support@agoda.com with the hotel id.", "In the YCS portal, open API access, create a client id and secret, and allow this server's address.", "Ask your server administrator to save clientId:clientSecret as a server setting, and put your Agoda hotel id in the hotel code box."}},
		{ID: "booking_com", Mode: "direct", Name: "Booking.com", Fields: []string{"hotelId", "secret", "baseUrl"}, Reaches: []string{"Booking.com"}, Bookings: true,
			SecretHint: "Written as user:password for a machine account from the Connectivity Portal, or a current token.",
			Steps:      []string{"Ask Booking.com Connectivity Support to certify your system as a connectivity provider for Rates and Availability and for Reservations. They run test requests with you.", "Create a machine account for this system in the Connectivity Portal (connect.booking.com).", "Ask your server administrator to save the machine account as a server setting, and put your Booking.com hotel id in the hotel code box."}},
		{ID: "expedia", Mode: "direct", Name: "Expedia", Fields: []string{"hotelId", "secret", "baseUrl"}, Reaches: []string{"Expedia", "Hotels.com", "Vrbo"}, Bookings: true,
			SecretHint: "Written as username:password of your Expedia QuickConnect login.",
			Steps:      []string{"Expedia does not take direct connections from a single hotel. The company running this system applies at developers.expediagroup.com/supply/lodging as a connectivity provider (PCI review, licence agreement, test, go live).", "Once approved, Expedia gives the QuickConnect login for your hotel.", "Ask your server administrator to save username:password as a server setting, and put your Expedia hotel id in the hotel code box."}},
		{ID: "google", Mode: "direct", Name: "Google Hotels", Fields: []string{"hotelId", "secret", "baseUrl"}, Reaches: []string{"Google Search", "Google Maps"}, Bookings: false,
			SecretHint: "Optional: the partner key from your Hotel Center account settings.",
			Steps:      []string{"Open a Hotel Center account (hotelcenter.google.com) and add your hotel, with its landing page. Google tells you the hotel id you use here.", "Ask Google for Hotel Prices (ARI push) access through your account manager, and allow this server's address under price settings.", "Guests who click a price on Google arrive on your own booking site, so no bookings come back through this connection."}},
		{ID: "cm_generic", Mode: "channel_manager", Name: "Another channel manager (JSON connection)", Fields: []string{"hotelId", "baseUrl", "secret"}, Bookings: true,
			Reaches: []string{}, Verified: false, SecretHint: "A bearer token.",
			Steps: []string{"Ask your channel manager for a connector that speaks this system's JSON format, or ask us for the format sheet."}},
	}
}

// Profiles lists what owners can connect to, most useful first: the open channel managers, then the direct
// connections, then the channel managers that must approve this system, then the plain JSON connection.
func Profiles() []Profile {
	base := baseProfiles()
	out := []Profile{base[0], beds24Profile()}
	out = append(out, base[1:len(base)-1]...)
	out = append(out, partnerProfiles()...)
	out = append(out, listings()...)
	out = append(out, base[len(base)-1])
	for i := range out {
		p := &out[i]
		for _, id := range modes[p.Mode] {
			p.Connectable = p.Connectable || id == p.ID
		}
		if p.Access == "" {
			p.Access = "partner"
		}
		if p.Connectable {
			p.Access = "self_serve"
		}
		if p.Kind == "" {
			p.Kind = "ota"
			if p.Mode == "channel_manager" {
				p.Kind = "channel_manager"
			}
			if p.ID == "google" {
				p.Kind = "metasearch"
			}
		}
		if p.Connect == "" {
			p.Connect = "ask"
			if p.Connectable {
				p.Connect = "api"
			}
		}
		p.Markets = markets[p.ID]
	}
	return out
}

// markets says where hotels use each provider. Notes come from the vendors' own pages and from review sites.
// listing is a booking site this system cannot connect to by itself. The steps say how a hotel reaches it today.
func listing(id, name, kind, connect, commission string) Profile {
	p := Profile{ID: id, Mode: "direct", Name: name, Kind: kind, Connect: connect, Commission: commission, Access: "none", Bookings: true, Fields: []string{}, Reaches: []string{}}
	if connect == "via_manager" {
		p.Steps = []string{"List your hotel on " + name + ".", "Ask a channel manager that serves your country to connect " + name + " to your hotel.", "Connect this system to that channel manager."}
	} else {
		p.Steps = []string{"This system cannot connect to " + name + " yet.", "Ask " + name + " whether it works with a channel manager, then connect through that channel manager.", "Until then, change rooms and prices in their own extranet."}
	}
	return p
}

// listings are the booking sites and the calendar link. Commissions are typical ranges, so check them with each vendor.
func listings() []Profile {
	trav := listing("traveloka", "Traveloka", "ota", "via_manager", "about 15% to 20%")
	trav.Steps = append(trav.Steps, "A direct connection to Traveloka is planned.")
	air := listing("airbnb", "Airbnb", "ota", "via_manager", "about 3% to 15%")
	air.Steps = append([]string{"Start with the calendar link: below, make a calendar link for each room and paste it into Airbnb's calendar import, then add Airbnb's own calendar link here. It shares nights only, no rates."}, air.Steps...)
	ical := Profile{ID: "ical", Mode: "direct", Name: "Calendar link (iCal)", Kind: "calendar", Connect: "ical", Access: "none", Fields: []string{}, Reaches: []string{},
		Steps: []string{"Make a calendar link for each room type.", "Paste the link into the booking site's calendar import.", "The link shares sold out nights only, no rates. Bookings made there do not come back by calendar yet, so block those nights by hand."}}
	return []Profile{trav, air, ical,
		listing("trip_com", "Trip.com", "ota", "via_manager", "about 15% to 18%"),
		listing("mytour", "Mytour", "ota", "ask", "about 15% to 20%"),
		listing("ivivu", "iVIVU", "ota", "ask", "about 15% to 20%"),
		listing("tiket", "Tiket.com", "ota", "ask", "about 10% to 15%"),
		listing("grab", "Grab", "ota", "ask", "about 15% to 20%"),
		listing("klook", "Klook", "ota", "ask", "about 15% to 20%"),
		listing("makemytrip", "MakeMyTrip-Goibibo", "ota", "via_manager", "about 15% to 20%"),
		listing("cleartrip", "Cleartrip", "ota", "via_manager", "about 15% to 20%"),
		listing("yatra", "Yatra", "ota", "via_manager", "about 15% to 20%"),
		listing("despegar", "Despegar-Decolar", "ota", "via_manager", "about 15% to 20%"),
		listing("rakuten", "Rakuten Travel", "ota", "via_manager", "about 8% to 12%"),
		listing("jalan", "Jalan", "ota", "via_manager", "about 8% to 10%"),
		listing("yanolja", "Yanolja", "ota", "ask", "about 10% to 15%"),
		listing("goodchoice", "Goodchoice", "ota", "ask", "about 10% to 15%"),
		listing("fliggy", "Fliggy", "ota", "ask", "about 10% to 15%"),
		listing("meituan", "Meituan", "ota", "ask", "about 8% to 12%"),
		listing("tripadvisor", "Tripadvisor", "metasearch", "ask", "pay per click or about 12% to 15%"),
		listing("trivago", "Trivago", "metasearch", "ask", "pay per click"),
		listing("hostelworld", "Hostelworld", "ota", "ask", "about 15% to 20%"),
		listing("hrs", "HRS", "ota", "ask", "about 12% to 15%"),
		listing("vrbo", "Vrbo", "ota", "via_manager", "about 8% plus a payment fee"),
	}
}

var markets = map[string][]string{
	"traveloka": {"VN", "TH", "SG", "ID"}, "airbnb": {"ALL"}, "ical": {"ALL"}, "trip_com": {"ALL"}, "mytour": {"VN"}, "ivivu": {"VN"},
	"tiket": {"ID"}, "grab": {"SG", "TH", "VN", "ID"}, "klook": {"ALL"}, "makemytrip": {"IN"}, "cleartrip": {"IN"}, "yatra": {"IN"},
	"despegar": {"MX", "BR"}, "rakuten": {"JP"}, "jalan": {"JP"}, "yanolja": {"KR", "VN"}, "goodchoice": {"KR"}, "fliggy": {"CN"}, "meituan": {"CN"},
	"tripadvisor": {"ALL"}, "trivago": {"ALL"}, "hostelworld": {"ALL"}, "hrs": {"EU"}, "vrbo": {"US", "EU", "MX"},
	"rentalsunited": {"ALL"}, "sabeeapp": {"ALL"}, "hostaway": {"ALL"}, "guesty": {"ALL"}, "aiosell": {"IN"}, "roomraccoon": {"EU"},
	"littlehotelier": {"ALL"}, "ratetiger": {"ALL"}, "yanoljacloud": {"KR", "VN"},
	"channex": {"ALL"}, "beds24": {"ALL"}, "cm_generic": {"ALL"}, "booking_com": {"ALL"}, "expedia": {"ALL"}, "google": {"ALL"},
	"agoda":      {"VN", "TH", "SG", "JP", "TW"},
	"siteminder": {"VN", "SG", "TH", "TW", "JP", "MX", "US", "EU"},
	"staah":      {"VN", "SG", "TH"},
	"ezee":       {"VN", "TH", "SG"},
	"rategain":   {"SG", "US", "EU"},
	"cloudbeds":  {"US", "MX", "EU"},
	"omnibees":   {"MX", "EU"},
	"tllincoln":  {"JP"},
	"neppan":     {"JP"},
	"mirai":      {"EU"},
	"hotellink":  {"VN"},
	"roiback":    {"EU"},
	"wubook":     {"EU"},
}

func beds24Profile() Profile {
	return Profile{ID: "beds24", Mode: "channel_manager", Name: "Beds24", Fields: []string{"hotelId", "secret", "baseUrl"}, Bookings: true,
		Reaches: []string{"Booking.com", "Expedia", "Airbnb", "Agoda"}, SecretHint: "A long life token made from an invite code in Beds24.",
		Steps: []string{"Make a Beds24 account, add your property and connect your booking sites there.",
			"In Beds24, open Settings, Apps and Integrations, then API, and make an invite code with the bookings and inventory scopes.",
			"Ask your server administrator to turn the invite code into a long life token (Beds24 documents this under authentication) and save it as a server setting.",
			"Put the Beds24 property id in the hotel code box below."}}
}

// hotelLink adds the sign-up step. Hotel Link has a form for hotels, but publishes no connection for a property system.
func hotelLink(p Profile) Profile {
	p.Steps = append([]string{"Hotels open a Hotel Link channel manager account with the form at hotellinksolutions.com/sign-up. It has local support in Vietnam."}, p.Steps...)
	return p
}

// partnerProfiles are channel managers that take a property management system only after their own approval.
func partnerProfiles() []Profile {
	one := func(id, name string, reaches ...string) Profile {
		return Profile{ID: id, Mode: "channel_manager", Name: name, Bookings: true, Reaches: reaches, Fields: []string{},
			Steps: []string{"Ask " + name + " how a property management system joins its partner program. Expect a certification and a test account.",
				"The company running this system applies. Until " + name + " approves it, connect through Channex or Beds24, or directly to the booking sites.",
				"Once approved, your server administrator switches the connection on and it appears here."}}
	}
	return []Profile{
		hotelLink(one("hotellink", "Hotel Link")),
		one("siteminder", "SiteMinder", "Booking.com", "Expedia", "Agoda", "Airbnb"),
		one("staah", "STAAH", "Booking.com", "Expedia", "Agoda"),
		one("ezee", "eZee Centrix (Yanolja Cloud Solution)", "Booking.com", "Expedia", "Agoda"),
		one("rategain", "RateGain", "Booking.com", "Expedia", "Agoda"),
		one("cloudbeds", "Cloudbeds", "Booking.com", "Expedia", "Airbnb"),
		one("omnibees", "Omnibees"),
		one("tllincoln", "TL-Lincoln"),
		one("neppan", "Neppan"),
		one("mirai", "Mirai"),
		one("roiback", "Roiback"),
		one("wubook", "WuBook"),
		one("rentalsunited", "Rentals United", "Airbnb", "Booking.com", "Vrbo"),
		one("sabeeapp", "SabeeApp", "Booking.com", "Expedia", "Trip.com"),
		one("hostaway", "Hostaway", "Airbnb", "Booking.com", "Vrbo"),
		one("guesty", "Guesty", "Airbnb", "Booking.com", "Vrbo"),
		one("aiosell", "Aiosell", "MakeMyTrip", "Booking.com", "Agoda"),
		one("roomraccoon", "RoomRaccoon", "Booking.com", "Expedia", "Airbnb"),
		one("littlehotelier", "Little Hotelier", "Booking.com", "Expedia", "Airbnb"),
		one("ratetiger", "RateTiger", "Booking.com", "Expedia", "Agoda"),
		one("yanoljacloud", "Yanolja Cloud", "Booking.com", "Agoda", "Yanolja"),
	}
}

func (h *handler) providers(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, Profiles())
}

// test builds the adapter from the saved connection and asks it to check its own credentials. A failed test is a
// normal answer, not an error: the screen shows the reason.
func (h *handler) test(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var l loaded
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error { return loadConnection(r.Context(), tx, a.PropertyID, &l, false) })
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "Save the connection first.")
		return
	}
	ad, err := h.factory(l.conn)
	if err != nil {
		httpx.JSON(w, http.StatusOK, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	t, can := ad.(Tester)
	if !can {
		httpx.JSON(w, http.StatusOK, map[string]any{"ok": true, "message": "This provider has no test call, so nothing was checked."})
		return
	}
	if err := t.Test(r.Context()); err != nil {
		httpx.JSON(w, http.StatusOK, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

// LocalRate is one of the property's rate plans, with the room type it belongs to.
type LocalRate struct{ PlanID, RoomName, PlanName string }

// Suggestion pairs a local rate plan with a room and rate on the other side.
type Suggestion struct {
	PlanID string  `json:"planId"`
	RoomID string  `json:"roomId"`
	RateID string  `json:"rateId"`
	Score  float64 `json:"score"`
}

func (h *handler) remote(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var l loaded
	var local []LocalRate
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := loadConnection(r.Context(), tx, a.PropertyID, &l, false); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select p.id, t.name, p.name from rate_plan p join room_type t on t.id = p.room_type_id where p.property_id = $1 and not exists (select 1 from long_stay_plan l where l.rate_plan_id = p.id) order by t.name, p.name`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x LocalRate
			if err := rows.Scan(&x.PlanID, &x.RoomName, &x.PlanName); err != nil {
				return err
			}
			local = append(local, x)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "Save the connection first.")
		return
	}
	ad, err := h.factory(l.conn)
	if err != nil {
		httpx.Error(w, http.StatusConflict, "provider_unavailable", err.Error())
		return
	}
	lister, can := ad.(Lister)
	if !can {
		httpx.JSON(w, http.StatusOK, map[string]any{"remote": []RemoteRate{}, "suggestions": []Suggestion{}, "listed": false})
		return
	}
	remote, err := lister.Remote(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "provider_error", err.Error())
		return
	}
	if remote == nil {
		remote = []RemoteRate{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"remote": remote, "suggestions": Suggest(local, remote), "listed": true})
}

var filler = map[string]bool{"room": true, "rate": true, "the": true, "and": true, "with": true, "for": true, "a": true, "of": true, "plan": true}

func tokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, f := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if !filler[f] {
			out[f] = true
		}
	}
	return out
}

// overlap is how much of the shorter name is found in the other, from 0 to 1. A short name such as "Deluxe"
// matches "Deluxe Double Room" fully, because everything it says is there.
func overlap(a, b string) float64 {
	x, y := tokens(a), tokens(b)
	if len(x) == 0 || len(y) == 0 {
		return 0
	}
	hit := 0
	for t := range x {
		if y[t] {
			hit++
		}
	}
	return float64(hit) / float64(min(len(x), len(y)))
}

// norm joins "non-refundable" and "non refundable" the same way.
func norm(s string) string { return strings.NewReplacer("-", "", " ", "").Replace(strings.ToLower(s)) }

func rateScore(a, b string) float64 {
	if norm(a) == norm(b) {
		return 1
	}
	return overlap(a, b)
}

// minScore is how close a match must be to be offered. Below it, the owner picks by hand.
const minScore = 0.5

// Suggest pairs rate plans with the other side's rates by how alike their room and rate names are. Each remote
// rate and each plan is used once, best match first. It only suggests: the owner accepts or changes each one.
func Suggest(local []LocalRate, remote []RemoteRate) []Suggestion {
	type cand struct {
		plan, rem int
		score     float64
	}
	var cands []cand
	for i, l := range local {
		for j, r := range remote {
			room, rate := overlap(l.RoomName, r.RoomName), rateScore(l.PlanName, r.RateName)
			if room == 0 || rate == 0 {
				continue
			}
			if s := (room + rate) / 2; s >= minScore {
				cands = append(cands, cand{i, j, s})
			}
		}
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
	usedPlan, usedRem := map[int]bool{}, map[int]bool{}
	out := []Suggestion{}
	for _, c := range cands {
		if usedPlan[c.plan] || usedRem[c.rem] {
			continue
		}
		usedPlan[c.plan], usedRem[c.rem] = true, true
		out = append(out, Suggestion{PlanID: local[c.plan].PlanID, RoomID: remote[c.rem].RoomID, RateID: remote[c.rem].RateID, Score: c.score})
	}
	return out
}
