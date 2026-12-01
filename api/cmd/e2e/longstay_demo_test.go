package main

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/testkit"
)

func TestTheDemoHotelHasLongStaysToBill(t *testing.T) {
	w, owner := emptyHotel(t)
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	today := time.Date(w.Now.Year(), w.Now.Month(), w.Now.Day(), 0, 0, 0, 0, time.UTC)
	for range 2 { // running it twice changes nothing
		testkit.Must(t, seedLongStay(testkit.Ctx, w.Pool, w.OrgA, w.A1, desk.ID, today))
	}
	var v struct {
		Deposits int64
		Rows     []struct {
			Guest, Status string
			Total         int64
			Lines         []struct{ Description string }
		}
	}
	r := owner.Do("GET", "/api/statements", &w.A1, "").Want(t, http.StatusOK)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &v))
	got, meterBill := []string{}, ""
	for _, x := range v.Rows {
		got = append(got, x.Guest+" "+x.Status)
		if x.Guest == "Park Ji-woo" && x.Status == "open" {
			for _, l := range x.Lines {
				meterBill += l.Description + "|"
			}
		}
		if x.Total < 5_000_000 || x.Total > 30_000_000 {
			t.Errorf("%s has a bill of %d VND", x.Guest, x.Total)
		}
	}
	slices.Sort(got)
	want := []string{"Kenji Mori paid", "Kenji Mori paid", "Park Ji-woo open", "Park Ji-woo paid", "Sophie Martin late", "Sophie Martin paid"}
	if !slices.Equal(got, want) {
		t.Errorf("bills %q, want %q", got, want)
	}
	for _, line := range []string{"Electricity", "Water", "Internet"} {
		if !strings.Contains(meterBill, line) {
			t.Errorf("the open bill has no %s line: %s", line, meterBill)
		}
	}
	if v.Deposits != 11_000_000+11_000_000+8_000_000 {
		t.Errorf("deposits held %d", v.Deposits)
	}
	if n := count(t, w, `select count(*) from long_stay l join reservation r on r.id = l.reservation_id where r.status = 'checked_in'`); n != 3 {
		t.Errorf("%d long stays in the house, want 3", n)
	}
}

func TestTheDemoSeedIncludesTheLongStaysAndTheSweepRuns(t *testing.T) {
	t.Setenv("HOTEL_DEMO", "1")
	ctx := context.Background()
	pool, cleanup, err := testdb.Create(ctx)
	testkit.Must(t, err)
	defer cleanup()
	org, property := seed(ctx, pool)
	seedHotel(ctx, pool, org, property)
	testkit.Must(t, longstay.Sweep(ctx, pool, time.Now()))
	testkit.Must(t, db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select g.name || ' room ' || rm.number || ' month ' || p.seq || ' ' || p.status || ' due ' || p.due_on || ' total ' || coalesce(sum(l.quantity * l.unit_price), 0)
			from billing_period p join reservation r on r.id = p.reservation_id join guest g on g.id = r.guest_id
			join reservation_room rr on rr.reservation_id = r.id join room rm on rm.id = rr.room_id
			left join folio_line l on l.billing_period_id = p.id where p.status <> 'upcoming'
			group by g.name, rm.number, p.seq, p.status, p.due_on order by g.name, p.seq`)
		if err != nil {
			return err
		}
		bills, err := pgx.CollectRows(rows, pgx.RowTo[string])
		t.Log("\n" + strings.Join(bills, "\n"))
		if len(bills) != 6 {
			t.Errorf("%d bills in the demo seed, want 6", len(bills))
		}
		return err
	}))
}
