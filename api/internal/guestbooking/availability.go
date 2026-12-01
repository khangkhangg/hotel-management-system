package guestbooking

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/promo"
	"hotelpms/api/internal/rooms"
)

const (
	maxAvailabilityPlans  = 20
	maxAvailabilityOffers = 5
)

// availability quotes every rate plan for one stay, so the rooms step needs one call. A plan without a price is null.
func (h *handler) availability(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "availability", 30, time.Minute) {
		return
	}
	in, ok := readQuote(w, r)
	if !ok {
		return
	}
	type plan struct{ ID, RoomType uuid.UUID }
	var plans []plan
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		long := false
		if sellerName(r.Context(), tx, prop, in.Seller) == "" {
			limits, err := onlineLongStay(r.Context(), tx, prop)
			if err != nil {
				return err
			}
			long = limits != nil
		}
		rows, err := tx.Query(r.Context(), `select id, room_type_id from rate_plan p where property_id = $1 and ($2 or not exists (select 1 from long_stay_plan l where l.rate_plan_id = p.id)) order by name limit $3`, prop, long, maxAvailabilityPlans)
		if err != nil {
			return err
		}
		plans, err = pgx.CollectRows(rows, pgx.RowToStructByPos[plan])
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	out := map[uuid.UUID]*quoteOut{}
	asked := in.Rooms
	for _, p := range plans {
		in.Rooms = slices.Clone(asked)
		for i := range in.Rooms {
			in.Rooms[i].RoomTypeID, in.Rooms[i].RatePlanID = p.RoomType, p.ID
		}
		q, err := h.priceQuote(r.Context(), org, prop, in)
		switch {
		case err == nil:
			q.Offers = q.Offers[:min(len(q.Offers), maxAvailabilityOffers)]
			out[p.ID] = &q
		case errors.Is(err, promo.ErrInvalid):
			bookingError(w, err)
			return
		case errors.Is(err, rooms.ErrNoRate) || refused(err):
			out[p.ID] = nil
		default:
			httpx.InternalError(w, err)
			return
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"plans": out})
}
