package booking

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type freeRoom struct {
	ID     uuid.UUID `json:"id"`
	Number string    `json:"number"`
}

// freeRooms lists the rooms Assign would accept for a booking's next room without an override:
// the booked type, clean or inspected, held by no other stay and blocked by no maintenance on those nights.
func (h *handler) freeRooms(w http.ResponseWriter, r *http.Request) {
	a, ok := property(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var rr *uuid.UUID
	if v := r.URL.Query().Get("reservationRoomId"); v != "" {
		u, err := uuid.Parse(v)
		if err != nil {
			bad(w, "bad_request", "That room of the booking is not valid.")
			return
		}
		rr = &u
	}
	out := []freeRoom{}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var typeID uuid.UUID
		var from, to time.Time
		if err := tx.QueryRow(r.Context(),
			`select rr.room_type_id, lower(rr.stay), upper(rr.stay) from reservation_room rr join reservation r on r.id = rr.reservation_id
			 where rr.reservation_id = $1 and r.property_id = $2 and rr.active and ($3::uuid is null or rr.id = $3)
			 order by rr.room_id is not null, lower(rr.stay), rr.id limit 1`, id, a.PropertyID, rr).Scan(&typeID, &from, &to); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(),
			`select r.id, r.number from room r where r.property_id = $1 and r.room_type_id = $2 and r.status in ('clean', 'inspect')
			 and not exists (select 1 from reservation_room x where x.room_id = r.id and x.active and x.stay && daterange($3, $4, '[)'))
			 and not exists (select 1 from maintenance_ticket t where t.room_id = r.id and t.status <> 'done' and t.blocks_from is not null and t.blocks_from < $4 and t.blocks_to > $3)
			 order by r.status = 'inspect', r.number`, a.PropertyID, typeID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var f freeRoom
			if err := rows.Scan(&f.ID, &f.Number); err != nil {
				return err
			}
			out = append(out, f)
		}
		return rows.Err()
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}
