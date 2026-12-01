package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

type offerGuest struct {
	*hotel
	t                     *testing.T
	eggs, pho, bass       string
	brekky, dinner, offer string
}

// newOfferGuest sells an "Anniversary night": the room at 100.00 plus 65.00, with dinner on arrival and a breakfast of eggs or pho.
func newOfferGuest(t *testing.T, online bool) *offerGuest {
	t.Helper()
	h := &offerGuest{hotel: newHotel(t, 3), t: t}
	i := h.post("/api/meals/ingredients", `{"name":"Stock","kind":"food","unit":"each","packSize":1000,"unitCost":446,"grade":"A","qualityNote":""}`)
	dish := func(name, allergens string) string {
		return h.post("/api/meals/dishes", fmt.Sprintf(`{"name":%q,"allergens":[%s],"allergensRecorded":true,"lines":[{"ingredientId":%q,"quantity":1000}]}`, name, allergens, i))
	}
	h.eggs, h.pho, h.bass = dish("Eggs and bread", `"eggs","gluten"`), dish("Pho bo", ""), dish("Sea bass", `"fish"`)
	h.brekky = h.post("/api/meals/packages", `{"name":"Breakfast","category":"breakfast","priceModel":"included","active":true,"mealSlot":"breakfast","parts":[`+
		choice(h.eggs, 1, true)+","+choice(h.pho, 1, false)+`]}`)
	h.dinner = h.post("/api/meals/packages", `{"name":"Anniversary dinner","category":"anniversary","priceModel":"included","active":true,"mealSlot":"dinner","noticeHours":48,"parts":[`+
		`{"dishId":"`+h.bass+`","quantity":2,"day":"arrival","priceShare":50},{"name":"Small cake","cost":900,"quantity":1,"day":"arrival","priceShare":50}]}`)
	h.offer = h.post("/api/meals/offers", fmt.Sprintf(`{"name":"Anniversary night","ratePlanIds":[%q],"addedPrice":6500,"priceModel":"stay","minNights":1,"onSale":true,"items":[{"packageId":%q,"day":"arrival","time":"19:00"},{"packageId":%q,"day":"every"}]}`, h.rp, h.dinner, h.brekky))
	if online {
		h.owner.Do("PUT", "/api/meals/settings", h.prop, `{"onlineOffers":true}`).Want(t, 204)
	}
	return h
}

func choice(dish string, quantity int, def bool) string {
	return fmt.Sprintf(`{"dishId":%q,"quantity":%d,"day":"chosen","choice":1,"isDefault":%t,"priceShare":100}`, dish, quantity, def)
}

func (h *offerGuest) post(url, body string) string {
	h.t.Helper()
	return idOf(h.t, h.owner.Do("POST", url, h.prop, body).Want(h.t, 201))
}

// stay is a public booking of the offer for the night of Dec 5, with more room and booking fields.
func (h *offerGuest) stay(room, more string) string {
	return fmt.Sprintf(`{"guest":{"name":"Mai Pham","email":"mai@hotel.com","phone":"+84 90 111 2222","locale":"en"},"paymentKind":"hotel","rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-05","to":"2026-12-06","adults":2,"children":0,"offerId":%q%s}]%s}`,
		h.rt, h.rp, h.offer, room, more)
}

func (h *offerGuest) quote(body string) testkit.Reply {
	return h.w.Anon("POST", "/api/public/a1/quote", body)
}

// plain is the quote of the room alone, which lists the offers beside it.
func (h *offerGuest) plain() string {
	h.t.Helper()
	return h.quote(strings.Replace(h.stay("", ""), `,"offerId":"`+h.offer+`"`, "", 1)).Want(h.t, 200).Body
}

func (h *offerGuest) book(room, more string, status int) string {
	h.t.Helper()
	return h.w.Anon("POST", "/api/public/a1/bookings", h.stay(room, more)).Want(h.t, status).Body
}

func picks(pkg, date, dish string, portions int) string {
	return fmt.Sprintf(`,"picks":[{"packageId":%q,"date":%q,"dishes":[{"dishId":%q,"portions":%d}]}]`, pkg, date, dish, portions)
}

func (h *offerGuest) orders() string {
	h.t.Helper()
	return h.row(h.t, `select coalesce(string_agg(d.name || ' ' || o.date || ' ' || o.portions || ' ' || o.source, ', ' order by o.date), '') from meal_order o join dish d on d.id = o.dish_id where o.status = 'ordered'`)
}

func (h *offerGuest) nothingBooked() {
	h.t.Helper()
	if got := h.row(h.t, `select count(*)::text from reservation`); got != "0" {
		h.t.Fatalf("%s bookings were made", got)
	}
}

func TestGuestsSeeNoOfferUntilTheHotelTurnsThemOn(t *testing.T) {
	h := newOfferGuest(t, false)
	if body := h.plain(); strings.Contains(body, "Anniversary") {
		t.Fatalf("offer shown while off: %s", body)
	}
	h.quote(h.stay("", "")).Want(t, 409)
	h.book("", "", 409)
	h.nothingBooked()
}

func TestGuestOfferResponseHasNoCostOrMargin(t *testing.T) {
	h := newOfferGuest(t, true)
	body := h.plain()
	var q struct {
		Offers []struct {
			Total int64
			Meals []struct {
				Date    string
				Choices []struct {
					Count  int
					Dishes []struct{ Name string }
				}
			}
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(body), &q))
	if len(q.Offers) != 1 || q.Offers[0].Total != 16500 || len(q.Offers[0].Meals) != 2 {
		t.Fatalf("offers: %s", body)
	}
	if b := q.Offers[0].Meals[1]; b.Date != "2026-12-06" || len(b.Choices) != 1 || b.Choices[0].Count != 1 || len(b.Choices[0].Dishes) != 2 {
		t.Fatalf("breakfast: %s", body)
	}
	if !strings.Contains(body, `"fish"`) || !strings.Contains(body, "Small cake") {
		t.Fatalf("allergens and items are missing: %s", body)
	}
	pick := picks(h.brekky, "2026-12-06", h.pho, 1)
	replies := []string{body, h.quote(h.stay(pick, "")).Want(t, 200).Body, h.book(pick, "", 201)}
	for _, reply := range replies {
		for _, secret := range []string{"cost\"", "margin", "unitCost", ":446", ":892", ":900", "Stock", "priceShare", "vatPercent\":8"} {
			if strings.Contains(strings.ToLower(reply), strings.ToLower(secret)) {
				t.Errorf("%q reached a guest: %s", secret, reply)
			}
		}
	}
}

func TestBookingAnOfferCopiesIt(t *testing.T) {
	h := newOfferGuest(t, true)
	if made := h.book(picks(h.brekky, "2026-12-06", h.pho, 1), "", 201); !strings.Contains(made, `"total":16500`) {
		t.Fatalf("booking: %s", made)
	}
	if got := h.row(t, `select count(*)::text from reservation_meal where source = 'offer'`); got != "4" {
		t.Errorf("%s offer meal parts copied, want 4", got)
	}
	if got := h.orders(); got != "Sea bass 2026-12-05 2 offer, Pho bo 2026-12-06 1 guest" {
		t.Errorf("orders: %s", got)
	}
}

func TestAnOccasionChoiceIsTheDishOrdered(t *testing.T) {
	h := newOfferGuest(t, true)
	h.owner.Do("PUT", "/api/meals/packages/"+h.dinner, h.prop, `{"name":"Anniversary dinner","category":"anniversary","priceModel":"included","active":true,"mealSlot":"dinner","parts":[`+
		strings.ReplaceAll(choice(h.bass, 2, true)+","+choice(h.pho, 2, false), `"chosen"`, `"arrival"`)+`]}`).Want(t, 204)
	h.book(picks(h.dinner, "2026-12-05", h.pho, 1), "", 201)
	if got := h.orders(); got != "Pho bo 2026-12-05 2 offer" {
		t.Errorf("orders: %s", got)
	}
}

func TestAWrongChoiceIsRefused(t *testing.T) {
	h := newOfferGuest(t, true)
	for _, pick := range []string{
		picks(h.brekky, "2026-12-06", h.bass, 1),
		picks(h.brekky, "2026-12-06", h.pho, 2),
		picks(h.brekky, "2026-12-09", h.pho, 1),
		picks(h.dinner, "2026-12-05", h.pho, 1),
	} {
		h.book(pick, "", 400)
	}
	h.nothingBooked()
}

func TestASoldOutDishIsRefusedOnSave(t *testing.T) {
	h := newOfferGuest(t, true)
	h.owner.Do("PATCH", "/api/meals/dishes/"+h.pho, h.prop, `{"inUse":false}`).Want(t, 204)
	if body := h.plain(); strings.Contains(body, "Pho bo") {
		t.Errorf("a sold out dish is offered: %s", body)
	}
	if body := h.book(picks(h.brekky, "2026-12-06", h.pho, 1), "", 409); !strings.Contains(body, "dish_sold_out") {
		t.Errorf("reply: %s", body)
	}
	h.nothingBooked()
	h.owner.Do("PATCH", "/api/meals/dishes/"+h.bass, h.prop, `{"inUse":false}`).Want(t, 204)
	if body := h.plain(); strings.Contains(body, "Anniversary") {
		t.Errorf("an offer with its fixed dish sold out is shown: %s", body)
	}
	h.book("", "", 409)
	h.nothingBooked()
}

func TestAGuestCannotSkipTheNoticeWithAReason(t *testing.T) {
	h := newOfferGuest(t, true)
	h.w.Now = h.w.Now.AddDate(0, 0, 11) // Dec 4 at noon, inside the dinner's 48 hours
	if body := h.plain(); strings.Contains(body, "Anniversary") {
		t.Errorf("an offer inside its notice is shown: %s", body)
	}
	h.book(`,"lateReason":"please"`, "", 409)
	h.nothingBooked()
}

func TestAllergyAnswersNeedConsent(t *testing.T) {
	shown := `,"consentText":"I agree. Staff can read them.","consentLang":"fr"`
	h := newOfferGuest(t, true)
	diet := `,"diet":[{"person":1,"allergens":["eggs"]},{"person":2,"allergens":[]}]`
	if body := h.book("", diet, 400); !strings.Contains(body, "consent_needed") {
		t.Errorf("reply: %s", body)
	}
	h.book("", `,"diet":[{"person":3,"allergens":[]}],"consent":true`+shown, 400)
	h.book("", `,"diet":[{"person":1,"allergens":["bees"]}],"consent":true`+shown, 400)
	h.book("", diet+`,"consent":true`, 400) // a tick with no record of what was agreed to
	h.nothingBooked()
	h.book("", diet+`,"consent":true`+shown, 201)
	got := h.row(t, `select string_agg(person || ' ' || status || ' ' || allergens::text || ' ' || (confirmed_by is null), ', ' order by person) from reservation_diet`)
	if got != "1 allergens {eggs} true, 2 none {} true" {
		t.Errorf("diet: %s", got)
	}
	record := h.row(t, `select string_agg(distinct consent_lang || ' | ' || consent_text || ' | ' || (consent_at = confirmed_at), ', ') from reservation_diet`)
	if record != "fr | I agree. Staff can read them. | true" {
		t.Errorf("consent record: %s", record)
	}
}
