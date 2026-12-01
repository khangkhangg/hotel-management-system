package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

type orderGuest struct {
	*offerGuest
	set       string // the "Dinner set" package, 18.00 an order
	code, res string // Mai's stay, Dec 5 to Dec 7
	token     string
}

func newOrderGuest(t *testing.T, on bool, more string) *orderGuest {
	t.Helper()
	h := &orderGuest{offerGuest: newOfferGuest(t, false)}
	h.set = h.post("/api/meals/packages", `{"name":"Dinner set","category":"dining","priceModel":"order","price":1800,"active":true,"mealSlot":"dinner"`+more+
		`,"parts":[`+choice(h.bass, 1, true)+","+choice(h.pho, 1, false)+`]}`)
	if on {
		h.owner.Do("PUT", "/api/meals/settings", h.prop, `{"onlineOrders":true}`).Want(t, 204)
	}
	h.code, h.res, h.token = h.stayFor(t, "mai@hotel.com")
	return h
}

func (h *orderGuest) stayFor(t *testing.T, email string) (code, res, token string) {
	t.Helper()
	var m made
	body := strings.Replace(h.booking("hotel", "2026-12-05", "2026-12-07"), "mai@hotel.com", email, 1)
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 201).Body), &m))
	return m.Code, h.row(t, `select id::text from reservation where code = $1`, m.Code), h.link(t, m.Code, email)
}

type guestMealsView struct {
	On     bool
	Orders []struct {
		ID, Date, Status string
		Amount           int64
		CanCancel        bool
	}
	Menu []struct {
		PackageID string
		Days      []struct{ Date, State string }
	}
}

func (h *orderGuest) view(t *testing.T, token string) (v guestMealsView, body string) {
	t.Helper()
	body = h.w.Anon("GET", "/api/manage/"+token+"/meals", "").Want(t, 200).Body
	testkit.Must(t, json.Unmarshal([]byte(body), &v))
	return v, body
}

func (h *orderGuest) order(t *testing.T, token, date string, n int, key string, status int) string {
	t.Helper()
	return h.w.Anon("POST", "/api/manage/"+token+"/meals",
		fmt.Sprintf(`{"packageId":%q,"date":%q,"quantity":%d,"dishIds":[%q],"key":%q}`, h.set, date, n, h.bass, key)).Want(t, status).Body
}

// billed is the orders of the set and what they put on the bills.
func (h *orderGuest) billed(t *testing.T) string {
	t.Helper()
	return h.row(t, `select coalesce(string_agg(o.status || ' ' || o.portions, ', ' order by o.created_at, o.id), '') || ' / ' ||
		(select coalesce(sum(quantity * unit_price), 0) from folio_line where kind = 'extra')::text from meal_order o`)
}

func (h *orderGuest) want(t *testing.T, billed string) {
	t.Helper()
	if got := h.billed(t); got != billed {
		t.Fatalf("orders: got %q, want %q", got, billed)
	}
}

func TestGuestsCannotOrderUntilTheHotelTurnsItOn(t *testing.T) {
	h := newOrderGuest(t, false, "")
	if v, body := h.view(t, h.token); v.On || strings.Contains(body, "Dinner set") {
		t.Fatalf("offered while off: %s", body)
	}
	h.order(t, h.token, "2026-12-05", 1, "k1", 409)
	h.want(t, " / 0")
}

func TestAGuestLinkShowsOnlyItsOwnStaysMeals(t *testing.T) {
	h := newOrderGuest(t, true, "")
	h.order(t, h.token, "2026-12-05", 1, "k1", 201)
	mine, body := h.view(t, h.token)
	if len(mine.Orders) != 1 || mine.Orders[0].Amount != 1800 || !mine.Orders[0].CanCancel {
		t.Fatalf("own orders: %s", body)
	}
	for _, secret := range []string{"cost", "margin", "mai@hotel.com", "Mai Pham"} {
		if strings.Contains(body, secret) {
			t.Errorf("guest reply has %q: %s", secret, body)
		}
	}
	_, _, other := h.stayFor(t, "li@hotel.com")
	if theirs, body := h.view(t, other); len(theirs.Orders) != 0 {
		t.Fatalf("another stay sees the order: %s", body)
	}
	h.w.Anon("POST", "/api/manage/"+other+"/meals/"+mine.Orders[0].ID+"/cancel", "").Want(t, 404)
	h.w.Anon("GET", "/api/manage/"+h.w.OrgA.String()+".wrong/meals", "").Want(t, 404)
	h.want(t, "ordered 1 / 1800")
}

func TestOrderingAfterCutoffIsRefused(t *testing.T) {
	h := newOrderGuest(t, true, "")
	h.order(t, h.token, "2026-12-05", 1, "k1", 201)
	first, _ := h.view(t, h.token)
	h.w.Advance(time.Date(2026, 12, 5, 16, 0, 0, 0, time.UTC).Sub(h.w.Now)) // past 15:00 in the hotel
	token := h.link(t, h.code, "mai@hotel.com")
	if body := h.order(t, token, "2026-12-05", 1, "k2", 409); !strings.Contains(body, "ordering_closed") {
		t.Fatalf("reply: %s", body)
	}
	h.order(t, token, "2026-12-07", 1, "k3", 400) // no dinner on the day of leaving
	h.w.Anon("POST", "/api/manage/"+token+"/meals/"+first.Orders[0].ID+"/cancel", "").Want(t, 409)
	v, body := h.view(t, token)
	if v.Orders[0].CanCancel || len(v.Menu) != 1 || v.Menu[0].Days[0].State != "closed" || v.Menu[0].Days[1].State != "open" {
		t.Fatalf("after the cut-off: %s", body)
	}
	h.want(t, "ordered 1 / 1800")
}

func TestARepeatTapMakesOneOrder(t *testing.T) {
	h := newOrderGuest(t, true, `,"dailyLimit":2`)
	h.order(t, h.token, "2026-12-05", 2, "k1", 201)
	h.order(t, h.token, "2026-12-05", 2, "k1", 201) // the limit is full by now, but this is the same order
	h.want(t, "ordered 2 / 3600")
}

func TestAGuestCancelsBeforeTheCutoff(t *testing.T) {
	h := newOrderGuest(t, true, "")
	h.order(t, h.token, "2026-12-05", 2, "k1", 201)
	v, _ := h.view(t, h.token)
	for range 2 {
		h.w.Anon("POST", "/api/manage/"+h.token+"/meals/"+v.Orders[0].ID+"/cancel", "").Want(t, 204)
	}
	h.want(t, "cancelled 2 / 0")
}

func TestSoldOutOverrideNeedsAReason(t *testing.T) {
	h := newOrderGuest(t, true, `,"dailyLimit":1`)
	h.order(t, h.token, "2026-12-05", 1, "k1", 201)
	_, res, other := h.stayFor(t, "li@hotel.com")
	if v, body := h.view(t, other); v.Menu[0].Days[0].State != "sold_out" {
		t.Fatalf("menu: %s", body)
	}
	if body := h.order(t, other, "2026-12-05", 1, "k2", 409); !strings.Contains(body, "sold_out") {
		t.Fatalf("reply: %s", body)
	}
	staff := func(reason string, status int) {
		h.mgr.Do("POST", "/api/reservations/"+res+"/meals", h.prop, fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":["2026-12-05"],"portions":1,"dishes":[{"dishId":%q,"portions":1}],"lateReason":%q,"key":"s"}`,
			h.set, h.bass, reason)).Want(t, status)
	}
	staff("", 400)
	h.want(t, "ordered 1 / 1800")
	staff("The chef has 1 more", 201)
	h.want(t, "ordered 1, ordered 1 / 3600")
	if late := h.row(t, `select string_agg(late_reason, '') from meal_order`); late != "" {
		t.Errorf("a sold-out reason marked the order late: %q", late)
	}
}

func TestAGuestRequestIsNotCookedOrChargedUntilAccepted(t *testing.T) {
	h := newOrderGuest(t, true, `,"needsApproval":true`)
	if body := h.order(t, h.token, "2026-12-05", 1, "k1", 201); !strings.Contains(body, `"requested":true`) {
		t.Fatalf("reply: %s", body)
	}
	h.want(t, "waiting 1 / 0")
	if v, body := h.view(t, h.token); v.Orders[0].Status != "requested" || v.Orders[0].Amount != 1800 {
		t.Fatalf("guest sees: %s", body)
	}

	// A stay cancelled and brought back leaves the request unanswered, not ordered.
	for _, status := range []string{"cancelled", "confirmed"} {
		testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
			var id [16]byte
			if err := tx.QueryRow(testkit.Ctx, `update reservation set status = $2 where code = $1 returning id`, h.code, status).Scan(&id); err != nil {
				return err
			}
			return meals.OnStayChanged(testkit.Ctx, tx, id, h.w.Now)
		}))
	}
	h.want(t, "waiting 1 / 0")

	list := h.mgr.Do("GET", "/api/meals/orders", h.prop, "").Want(t, 200).Body
	var got struct {
		NeedsYou []struct {
			Kind, OrderID string
			CanAnswer     bool
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(list), &got))
	if len(got.NeedsYou) == 0 || got.NeedsYou[0].Kind != "request" || !got.NeedsYou[0].CanAnswer {
		t.Fatalf("needs you: %s", list)
	}
	url := "/api/meals/orders/" + got.NeedsYou[0].OrderID + "/accept"
	desk := h.w.Member(h.w.OrgA, h.prop, string(access.FrontDesk))
	desk.Do("POST", url, h.prop, `{}`).Want(t, 403)
	sent := len(h.w.Mail.Sent())
	h.mgr.Do("POST", url, h.prop, `{}`).Want(t, 204)
	h.want(t, "ordered 1 / 1800")
	if mails := h.w.Mail.Sent(); len(mails) != sent+1 || mails[sent].To != "mai@hotel.com" || !strings.Contains(mails[sent].Text, "accepted") {
		t.Fatalf("mail: %+v", mails[sent:])
	}
	h.mgr.Do("POST", url, h.prop, `{}`).Want(t, 409)
}

func TestAcceptingOverTheDailyLimitNeedsAReason(t *testing.T) {
	h := newOrderGuest(t, true, `,"needsApproval":true,"dailyLimit":1`)
	h.order(t, h.token, "2026-12-05", 1, "k1", 201)
	h.mgr.Do("POST", "/api/reservations/"+h.res+"/meals", h.prop, fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":["2026-12-05"],"portions":1,"dishes":[{"dishId":%q,"portions":1}],"lateReason":"Regular","key":"s"}`, h.set, h.bass)).Want(t, 201)
	list := h.mgr.Do("GET", "/api/meals/orders?from=2026-12-05", h.prop, "").Want(t, 200).Body
	if !strings.Contains(list, `"soldOut":true`) {
		t.Fatalf("needs you: %s", list)
	}
	url := "/api/meals/orders/" + h.row(t, `select id::text from meal_order where status = 'waiting'`) + "/accept"
	h.mgr.Do("POST", url, h.prop, `{}`).Want(t, 409)
	h.mgr.Do("POST", url, h.prop, `{"reason":"The chef has 1 more"}`).Want(t, 204)
}

func TestDecliningARequestNeedsAReason(t *testing.T) {
	h := newOrderGuest(t, true, `,"needsApproval":true`)
	h.order(t, h.token, "2026-12-05", 1, "k1", 201)
	url := "/api/meals/orders/" + h.row(t, `select id::text from meal_order`) + "/decline"
	h.owner.Do("PUT", "/api/meals/settings", h.prop, `{"deskAcceptsRequests":true}`).Want(t, 204)
	desk := h.w.Member(h.w.OrgA, h.prop, string(access.FrontDesk))
	desk.Do("POST", url, h.prop, `{"reason":" "}`).Want(t, 400)
	desk.Do("POST", url, h.prop, `{"reason":"No fish today"}`).Want(t, 204)
	h.want(t, "cancelled 1 / 0")
	if v, body := h.view(t, h.token); v.Orders[0].Status != "declined" || strings.Contains(body, "No fish") {
		t.Fatalf("guest sees: %s", body)
	}
}

func TestALargeGuestOrderGoesToReception(t *testing.T) {
	h := newOrderGuest(t, true, "")
	h.order(t, h.token, "2026-12-05", 10, "k1", 201)
	h.order(t, h.token, "2026-12-06", 10, "k2", 201)
	if body := h.order(t, h.token, "2026-12-06", 1, "k3", 409); !strings.Contains(body, "ask_reception") {
		t.Fatalf("reply: %s", body)
	}
	h.want(t, "ordered 10, ordered 10 / 36000")
}

func TestGuestsReadDishNamesInTheirLanguage(t *testing.T) {
	h := newOrderGuest(t, true, "")
	h.mgr.Do("PATCH", "/api/meals/dishes/"+h.bass, h.prop, `{"names":{"fr":"Bar grillé","vi":""}}`).Want(t, 204)
	for lang, want := range map[string]string{"fr": "Bar grillé", "es": "Sea bass"} {
		if body := h.w.Anon("GET", "/api/manage/"+h.token+"/meals?lang="+lang, "").Want(t, 200).Body; !strings.Contains(body, want) {
			t.Errorf("%s: %s", lang, body)
		}
	}
	h.mgr.Do("PATCH", "/api/meals/dishes/"+h.bass, h.prop, `{"names":{"not a language":"x"}}`).Want(t, 400)
}
