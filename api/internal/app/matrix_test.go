package app_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/app"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/notify"
	"hotelpms/api/internal/payments"
	"hotelpms/api/internal/testkit"
)

// route is one endpoint and the permission that opens it. A person with any of the permissions may use it.
type route struct {
	method, path string
	any          []access.Permission
}

var nobody = uuid.Nil.String()

// matrix lists a route from each area. The full set of roles is tried on each one, so a role that gains or loses access
// by accident shows up here as a failing line with the role and the route in it.
var matrix = []route{
	// reservations and guests
	{"GET", "/api/reservations", []access.Permission{access.ReservationsView}},
	{"POST", "/api/reservations", []access.Permission{access.ReservationsEdit}},
	{"GET", "/api/guests", []access.Permission{access.ReservationsView}},
	{"POST", "/api/guests/" + nobody + "/forget", []access.Permission{access.GuestsManage}},
	{"POST", "/api/guests/" + nobody + "/merge", []access.Permission{access.GuestsManage}},
	{"GET", "/api/cancel-risk", []access.Permission{access.ReservationsView}},
	{"GET", "/api/messages", []access.Permission{access.ReservationsView}},
	{"GET", "/api/reservations/" + nobody + "/messages", []access.Permission{access.ReservationsView}},
	{"POST", "/api/reservations/" + nobody + "/messages", []access.Permission{access.ReservationsEdit}},
	{"GET", "/api/waitlist", []access.Permission{access.ReservationsView}},
	// money
	{"GET", "/api/payments", []access.Permission{access.PaymentsTake}},
	{"POST", "/api/payments/" + nobody + "/refunds", []access.Permission{access.RefundsRequest}},
	{"POST", "/api/refunds/" + nobody + "/approve", []access.Permission{access.RefundsApprove}},
	{"GET", "/api/refund-limits", []access.Permission{access.RefundsRequest}},
	{"PUT", "/api/refund-limits", []access.Permission{access.PaymentsConfigure}},
	{"GET", "/api/checkout-rules", []access.Permission{access.RefundsApprove}},
	{"PUT", "/api/checkout-rules", []access.Permission{access.RefundsApprove}},
	{"POST", "/api/reservations/" + nobody + "/waive-late-fee", []access.Permission{access.RefundsApprove}},
	{"GET", "/api/payment-types", []access.Permission{access.PaymentsConfigure}},
	{"GET", "/api/invoices", []access.Permission{access.PaymentsTake}},
	{"GET", "/api/folios/" + nobody + "/invoice", []access.Permission{access.PaymentsTake}},
	{"POST", "/api/invoices/" + nobody + "/void", []access.Permission{access.RefundsApprove}},
	{"PUT", "/api/invoice-settings", []access.Permission{access.PaymentsConfigure}},
	{"GET", "/api/rules", []access.Permission{access.UsersManage}},
	{"GET", "/api/rules/requests", []access.Permission{access.UsersManage}},
	{"POST", "/api/rules/requests", []access.Permission{access.UsersManage}},
	{"PUT", "/api/rules/requests/00000000-0000-0000-0000-000000000000", []access.Permission{access.PaymentsConfigure}},
	{"PUT", "/api/site/photos/00000000-0000-0000-0000-000000000000", []access.Permission{access.BrandingConfigure}},
	{"PUT", "/api/site/photos/00000000-0000-0000-0000-000000000000/cover", []access.Permission{access.BrandingConfigure}},
	{"PUT", "/api/rules", []access.Permission{access.PaymentsConfigure}},
	{"GET", "/api/payouts?from=2026-11-01&to=2026-11-30", []access.Permission{access.ReportsView}},
	{"GET", "/api/reports/reservations.csv?from=2026-11-01&to=2026-11-30", []access.Permission{access.ReportsView}},
	{"GET", "/api/reports/summary?period=month&compare=last_year", []access.Permission{access.ReportsRevenueView}},
	{"GET", "/api/reports/trend?step=month", []access.Permission{access.ReportsRevenueView}},
	{"GET", "/api/forecast", []access.Permission{access.ReportsRevenueView}},
	// rates, yield and pricing
	{"GET", "/api/yield-rules", []access.Permission{access.RatesEdit}},
	{"POST", "/api/yield-rules", []access.Permission{access.RatesEdit}},
	{"POST", "/api/channel/yield-preview", []access.Permission{access.ChannelsManage}},
	{"GET", "/api/promo-codes", []access.Permission{access.RatesEdit}},
	{"GET", "/api/price-suggestions", []access.Permission{access.RatesEdit}},
	{"POST", "/api/price-suggestions/apply", []access.Permission{access.RatesEdit}},
	{"GET", "/api/price-limits", []access.Permission{access.RatesEdit}},
	{"PATCH", "/api/rate-plans/" + nobody, []access.Permission{access.RatesEdit}},
	{"GET", "/api/competitor-rates?from=2026-11-01&to=2026-11-30", []access.Permission{access.RatesEdit}},
	{"GET", "/api/overbooking-hints", []access.Permission{access.RatesEdit}},
	// meals
	{"GET", "/api/meals/settings", []access.Permission{access.MealsSetup}},
	{"PUT", "/api/meals/settings", []access.Permission{access.MealsSetup}},
	{"GET", "/api/meals/dishes", []access.Permission{access.DishesView}},
	{"POST", "/api/meals/dishes", []access.Permission{access.DishesEdit}},
	{"PATCH", "/api/meals/dishes/" + nobody, []access.Permission{access.DishesEdit}},
	{"GET", "/api/meals/dishes/" + nobody + "/photo", []access.Permission{access.DishesView}},
	{"POST", "/api/meals/dishes/" + nobody + "/photo", []access.Permission{access.DishesEdit}},
	{"GET", "/api/meals/ingredients", []access.Permission{access.DishesView}},
	{"POST", "/api/meals/ingredients", []access.Permission{access.DishesEdit}},
	{"PATCH", "/api/meals/ingredients/" + nobody, []access.Permission{access.DishesEdit}},
	{"GET", "/api/meals/packages", []access.Permission{access.OrdersView}},
	{"POST", "/api/meals/packages", []access.Permission{access.MealsSetup}},
	{"PUT", "/api/meals/packages/" + nobody, []access.Permission{access.MealsSetup}},
	{"GET", "/api/meals/packages/" + nobody + "/photo", []access.Permission{access.OrdersView}},
	{"POST", "/api/meals/packages/" + nobody + "/photo", []access.Permission{access.MealsSetup}},
	{"GET", "/api/meals/plan-packages", []access.Permission{access.MealsSetup}},
	{"PUT", "/api/meals/plan-packages", []access.Permission{access.MealsSetup}},
	{"GET", "/api/reservations/" + nobody + "/meals", []access.Permission{access.OrdersView}},
	{"POST", "/api/reservations/" + nobody + "/meals", []access.Permission{access.OrdersEdit}},
	{"POST", "/api/reservations/" + nobody + "/meals/charge", []access.Permission{access.OrdersEdit}},
	{"PUT", "/api/reservations/" + nobody + "/diet", []access.Permission{access.OrdersEdit}},
	{"GET", "/api/meals/orders", []access.Permission{access.OrdersView}},
	{"POST", "/api/meals/orders/" + nobody + "/cancel", []access.Permission{access.OrdersEdit}},
	{"PUT", "/api/meals/orders/" + nobody + "/dish", []access.Permission{access.OrdersEdit}},
	{"POST", "/api/meals/orders/" + nobody + "/accept", []access.Permission{access.OrdersEdit}},
	{"POST", "/api/meals/orders/" + nobody + "/decline", []access.Permission{access.OrdersEdit}},
	{"GET", "/api/meals/today", []access.Permission{access.OrdersView}},
	{"POST", "/api/meals/occasions/done", []access.Permission{access.OrdersEdit}},
	{"GET", "/api/meals/setups", []access.Permission{access.HousekeepingView}},
	{"GET", "/api/meals/offers", []access.Permission{access.OrdersView}},
	{"POST", "/api/meals/offers", []access.Permission{access.MealsSetup}},
	{"PUT", "/api/meals/offers/" + nobody, []access.Permission{access.MealsSetup}},
	{"GET", "/api/meals/offers/" + nobody + "/photo", []access.Permission{access.OrdersView}},
	{"POST", "/api/meals/offers/" + nobody + "/photo", []access.Permission{access.MealsSetup}},
	{"GET", "/api/meals/kitchen", []access.Permission{access.KitchenView}},
	{"POST", "/api/meals/serve", []access.Permission{access.KitchenView}},
	{"POST", "/api/meals/no-show", []access.Permission{access.KitchenView}},
	{"POST", "/api/meals/undo", []access.Permission{access.KitchenView}},
	{"POST", "/api/meals/close", []access.Permission{access.KitchenClose}},
	{"GET", "/api/meals/history", []access.Permission{access.KitchenView}},
	{"GET", "/api/meals/reports?from=2026-11-01&to=2026-11-30", []access.Permission{access.BudgetView}},
	{"GET", "/api/meals/reports.csv?from=2026-11-01&to=2026-11-30", []access.Permission{access.BudgetView}},
	{"GET", "/api/meals/buy", []access.Permission{access.BuyingUse}},
	{"GET", "/api/meals/food-report?month=2026-11", []access.Permission{access.BudgetView}},
	{"GET", "/api/meals/budget", []access.Permission{access.BudgetView}},
	{"PUT", "/api/meals/budget", []access.Permission{access.BudgetEdit}},
	{"POST", "/api/meals/purchases", []access.Permission{access.BuyingUse}},
	{"POST", "/api/meals/purchases/" + nobody + "/photo", []access.Permission{access.BuyingUse}},
	{"GET", "/api/meals/approvals", []access.Permission{access.FoodApprove}},
	{"POST", "/api/meals/approvals/buy-list", []access.Permission{access.BuyingUse}},
	{"POST", "/api/meals/approvals/" + nobody + "/approve", []access.Permission{access.FoodApprove}},
	{"POST", "/api/meals/approvals/" + nobody + "/reject", []access.Permission{access.FoodApprove}},
	{"POST", "/api/meals/approvals/" + nobody + "/told", []access.Permission{access.OrdersEdit}},
	// channels
	{"GET", "/api/channel", []access.Permission{access.ChannelsManage}},
	{"POST", "/api/channel/sync", []access.Permission{access.ChannelsManage}},
	{"GET", "/api/channel/parity", []access.Permission{access.ChannelsManage}},
	{"GET", "/api/channel/providers", []access.Permission{access.ChannelsManage}},
	{"GET", "/api/channel/log", []access.Permission{access.ChannelsManage}},
	{"POST", "/api/channel/log/again?id=00000000-0000-0000-0000-000000000000", []access.Permission{access.ChannelsManage}},
	// sales channels: price rules and commission per seller
	{"POST", "/api/pricing/engine/run", []access.Permission{access.RatesEdit}},
	{"POST", "/api/pricing/engine/" + nobody + "/ask-owner", []access.Permission{access.RatesEdit}},
	{"GET", "/api/pricing/seasons", []access.Permission{access.RatesEdit}},
	{"POST", "/api/pricing/seasons", []access.Permission{access.RatesApprove}},
	{"DELETE", "/api/pricing/seasons/" + nobody, []access.Permission{access.RatesApprove}},
	{"GET", "/api/sales-channels", []access.Permission{access.SalesChannelsManage}},
	{"POST", "/api/sales-channels", []access.Permission{access.SalesChannelsManage}},
	{"GET", "/api/sales-channels/quote?base=1000", []access.Permission{access.SalesChannelsManage}},
	{"PUT", "/api/sales-channels/" + nobody, []access.Permission{access.SalesChannelsManage}},
	{"DELETE", "/api/sales-channels/" + nobody, []access.Permission{access.SalesChannelsManage}},
	// profit: owner only
	{"GET", "/api/profit/setup", []access.Permission{access.ProfitManage}},
	{"PUT", "/api/profit/setup", []access.Permission{access.ProfitManage}},
	{"GET", "/api/profit/report?from=2026-11-01&to=2026-11-30", []access.Permission{access.ProfitManage}},
	{"GET", "/api/profit/forecast", []access.Permission{access.ProfitManage}},
	// staff schedule: planning is for owners and managers, every member reads their own published week
	{"GET", "/api/schedule/week?start=2026-11-30", []access.Permission{access.ScheduleManage}},
	{"POST", "/api/schedule/shifts", []access.Permission{access.ScheduleManage}},
	{"GET", "/api/schedule/leave", []access.Permission{access.ScheduleManage}},
	{"POST", "/api/schedule/leave/" + nobody + "/approve", []access.Permission{access.ScheduleManage}},
	{"GET", "/api/schedule/mine?start=2026-11-30", access.AllPermissions},
	// the guest site and what guests say
	{"GET", "/api/site", []access.Permission{access.BrandingConfigure}},
	{"PUT", "/api/site/brand", []access.Permission{access.BrandingConfigure}},
	{"PUT", "/api/site/amenities", []access.Permission{access.BrandingConfigure}},
	{"POST", "/api/site/photos", []access.Permission{access.BrandingConfigure}},
	{"GET", "/api/reviews", []access.Permission{access.RefundsApprove}},
	{"POST", "/api/reviews/" + nobody + "/hide", []access.Permission{access.RefundsApprove}},
	{"POST", "/api/reviews/" + nobody + "/report", []access.Permission{access.RefundsApprove}},
	{"GET", "/api/risk", []access.Permission{access.RefundsApprove}},
	{"POST", "/api/risk/" + nobody + "/approve", []access.Permission{access.RefundsApprove}},
	{"POST", "/api/risk/" + nobody + "/ask", []access.Permission{access.RefundsApprove}},
	// housekeeping
	{"GET", "/api/lost-items", []access.Permission{access.HousekeepingView}},
	{"POST", "/api/lost-items", []access.Permission{access.LostFoundEdit}},
	{"PUT", "/api/lost-items/" + nobody, []access.Permission{access.LostFoundEdit}},
	{"GET", "/api/housekeeping/holds?date=2026-11-23", []access.Permission{access.HousekeepingView}},
	{"PUT", "/api/housekeeping/holds/" + nobody, []access.Permission{access.HousekeepingUpdate}},
	{"POST", "/api/rooms/" + nobody + "/inspection", []access.Permission{access.HousekeepingUpdate}},
	// automatic actions
	{"GET", "/api/automations", []access.Permission{access.UsersManage}},
	{"PUT", "/api/automations/no_show", []access.Permission{access.UsersManage}},
	{"GET", "/api/messages/automatic", []access.Permission{access.ReservationsEdit}},
	{"PUT", "/api/messages/automatic/room_ready", []access.Permission{access.UsersManage}},
	{"GET", "/api/messages/templates", []access.Permission{access.ReservationsEdit}},
	{"POST", "/api/messages/templates", []access.Permission{access.UsersManage}},
	{"PUT", "/api/messages/templates/" + nobody + "/texts/en", []access.Permission{access.UsersManage}},
	{"GET", "/api/messages/sent", []access.Permission{access.ReservationsEdit}},
	// extras: the catalog is for the people who sell them as well as those who manage them
	{"POST", "/api/extras", []access.Permission{access.ExtrasManage}},
	{"POST", "/api/reservations/" + nobody + "/extras", []access.Permission{access.ReservationsEdit, access.PaymentsTake}},
	{"GET", "/api/reservations/" + nobody + "/recurring-charges", []access.Permission{access.ReservationsView}},
	{"POST", "/api/reservations/" + nobody + "/recurring-charges", []access.Permission{access.PaymentsTake}},
	{"DELETE", "/api/reservations/" + nobody + "/recurring-charges/" + nobody, []access.Permission{access.PaymentsTake}},
	{"POST", "/api/late-fee-waivers/" + nobody + "/withdraw", []access.Permission{access.PaymentsTake}},
}

func TestEveryRoleIsAllowedOrRefusedOnEachRouteExactlyAsThePermissionTableSays(t *testing.T) {
	w := testkit.NewWith(t, func(w *testkit.World) []httpx.Mount {
		hub, err := notify.NewHub(w.Pool)
		testkit.Must(t, err)
		t.Cleanup(hub.Close)
		return app.Mounts(hub, nil, payments.NewFake(), w.OrgA, nil)
	})
	people := map[access.Role]*testkit.Person{}
	for _, role := range access.AllRoles {
		if role == access.Owner {
			people[role] = w.Member(w.OrgA, nil, string(role))
			continue
		}
		people[role] = w.Member(w.OrgA, &w.A1, string(role))
	}
	for _, r := range matrix {
		for _, role := range access.AllRoles {
			want := false
			for _, p := range r.any {
				want = want || access.Can(role, p)
			}
			got := people[role].Do(r.method, r.path, &w.A1, `{}`).Status
			switch {
			case !want && got != 403:
				t.Errorf("%s %s as %s: status %d, want 403", r.method, r.path, role, got)
			case want && (got == 403 || got == 401):
				t.Errorf("%s %s as %s: status %d, but the role has %v", r.method, r.path, role, got, r.any)
			}
		}
	}
	// Someone who is not signed in is turned away from all of them.
	for _, r := range matrix {
		if got := w.Anon(r.method, r.path, `{}`).Status; got != 401 && got != 403 {
			t.Errorf("%s %s without a session: status %d", r.method, r.path, got)
		}
	}
	t.Log(fmt.Sprintf("%d routes, %d roles", len(matrix), len(access.AllRoles)))
}

func TestAPersonFromAnotherOrganizationGetsNothingFromAnyRoute(t *testing.T) {
	w := testkit.NewWith(t, func(w *testkit.World) []httpx.Mount {
		hub, err := notify.NewHub(w.Pool)
		testkit.Must(t, err)
		t.Cleanup(hub.Close)
		return app.Mounts(hub, nil, payments.NewFake(), w.OrgA, nil)
	})
	stranger := w.Member(w.OrgB, nil, "owner")
	for _, r := range matrix {
		got := stranger.Do(r.method, r.path, &w.A1, `{}`).Status
		if got == 200 || got == 201 || got == 204 {
			t.Errorf("%s %s: an owner of another organization got status %d on this organization's property", r.method, r.path, got)
		}
	}
}
