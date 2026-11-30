package longstay_test

import (
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/testkit"
)

// sweepOn moves the clock to noon of the date and runs the stay-over job.
func (f *flat) sweepOn(t *testing.T, date string) {
	t.Helper()
	d, err := time.Parse("2006-01-02", date)
	testkit.Must(t, err)
	f.w.Now = d.Add(12 * time.Hour)
	testkit.Must(t, longstay.RunStayovers(testkit.Ctx, f.w.Pool, f.w.Now))
}

func (f *flat) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, f.w.Pool, f.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, sql, args...)
		return err
	}))
}

// tasks lists the room's cleaning tasks as "date kind status".
func (f *flat) tasks(t *testing.T) (out []string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, f.w.Pool, f.w.OrgA, func(tx pgx.Tx) error {
		rows, err := tx.Query(testkit.Ctx, `select date::text || ' ' || kind || ' ' || status from housekeeping_task where room_id = $1 order by date, kind`, f.room)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	}))
	return out
}

func (f *flat) wantTasks(t *testing.T, want ...string) {
	t.Helper()
	if got := f.tasks(t); !slices.Equal(got, want) {
		t.Fatalf("tasks = %q, want %q", got, want)
	}
}

// newStayover is an all-in stay of 23 Nov to 7 Jan, cleaned every 7 days, with the guest in the room.
func newStayover(t *testing.T) *flat {
	t.Helper()
	f := newFlat(t, "all_in", true)
	f.desk.Do("POST", "/api/reservations/"+f.res+"/check-in", &f.w.A1, "").Want(t, 204)
	return f
}

func TestALongStayInTheHouseIsCleanedOnItsCadence(t *testing.T) {
	f := newStayover(t)
	f.sweepOn(t, "2026-11-23")
	f.sweepOn(t, "2026-11-29")
	f.wantTasks(t)

	f.sweepOn(t, "2026-11-30")
	f.sweepOn(t, "2026-11-30")
	f.wantTasks(t, "2026-11-30 stayover todo")

	// A cleaned room is not put back on the list by the next run.
	f.exec(t, `update housekeeping_task set status = 'done' where room_id = $1`, f.room)
	f.sweepOn(t, "2026-11-30")
	f.sweepOn(t, "2026-12-06")
	f.wantTasks(t, "2026-11-30 stayover done")
	f.sweepOn(t, "2026-12-07")
	f.wantTasks(t, "2026-11-30 stayover done", "2026-12-07 stayover todo")

	// A day the job missed is caught up, and the next clean counts from there.
	f.sweepOn(t, "2026-12-16")
	f.sweepOn(t, "2026-12-21")
	f.wantTasks(t, "2026-11-30 stayover done", "2026-12-07 stayover todo", "2026-12-16 stayover todo")
}

func TestNoStayOverCleanWithoutAGuestInTheRoomOrACadence(t *testing.T) {
	booked := newFlat(t, "all_in", true)
	booked.sweepOn(t, "2026-11-30")
	booked.wantTasks(t)

	never := newStayover(t)
	never.exec(t, `update long_stay set clean_every_days = 0`)
	never.sweepOn(t, "2026-11-30")
	never.wantTasks(t)

	// 7 Jan is 45 days after arrival and the departure day, which gets the check-out clean instead.
	leaving := newStayover(t)
	leaving.exec(t, `update long_stay set clean_every_days = 45`)
	leaving.sweepOn(t, "2027-01-07")
	leaving.wantTasks(t)
}

func TestAnEarlyCheckOutTurnsTheDaysStayOverCleanIntoTheCheckOutClean(t *testing.T) {
	f := newStayover(t)
	f.sweepOn(t, "2026-11-30")
	desk := f.w.Member(f.w.OrgA, &f.w.A1, "front_desk") // a week on, the first sign-in has expired
	desk.Do("POST", "/api/reservations/"+f.res+"/check-out", &f.w.A1, `{"confirm":true}`).Want(t, 204)
	f.wantTasks(t, "2026-11-30 checkout_clean todo")
}
