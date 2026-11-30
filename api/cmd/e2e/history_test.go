package main

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
)

func TestTheDemoNeverSellsMoreRoomsThanTheHotelHas(t *testing.T) {
	t.Setenv("HOTEL_DEMO", "1")
	ctx := context.Background()
	pool, cleanup, err := testdb.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	org, property := seed(ctx, pool)
	seedHotel(ctx, pool, org, property)

	var over int
	err = db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from (
			select rr.room_type_id, d from reservation_room rr join reservation r on r.id = rr.reservation_id
			cross join generate_series(current_date - 60, current_date + 14, '1 day') d
			where r.property_id = $1 and rr.active and r.status not in ('cancelled', 'no_show') and rr.stay @> d::date
			group by rr.room_type_id, d
			having count(*) > (select count(*) from room where room_type_id = rr.room_type_id)) x`, property).Scan(&over)
	})
	if err != nil || over != 0 {
		t.Fatalf("%d room type nights are oversold, %v", over, err)
	}
}
