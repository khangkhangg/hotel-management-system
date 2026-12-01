// Package meals is dishes, meal orders, counts, closing, buying and food approvals.
package meals

import (
	"net/http"

	"hotelpms/api/internal/httpx"
)

type handler struct{ httpx.Deps }

// Mount adds the meals routes, one h.mountX(mux) line for each area.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	h.mountSettings(mux)
	h.mountDishes(mux)
	h.mountPackages(mux)
	h.mountOffers(mux)
	h.mountOrders(mux)
	h.mountDiet(mux)
	h.mountList(mux)
	h.mountOccasions(mux)
	h.mountKitchen(mux)
	h.mountServe(mux)
	h.mountBuy(mux)
	h.mountPurchases(mux)
	h.mountBudget(mux)
	h.mountApprovals(mux)
	h.mountReports(mux)
	h.mountFoodReport(mux)
}
