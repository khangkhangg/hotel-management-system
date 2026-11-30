// Package meals is dishes, meal orders, counts, closing, buying and food approvals.
package meals

import (
	"net/http"

	"hotelpms/api/internal/httpx"
)

// Mount adds the meals routes, one h.mountX(mux) line for each area.
func Mount(mux *http.ServeMux, d httpx.Deps) {}
