package demoseed_test

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demoseed"
	"hotelpms/api/internal/testkit"
	"hotelpms/api/migrations"
)

var ctx = context.Background()

func count(t *testing.T, w *testkit.World, org uuid.UUID, q string) int {
	t.Helper()
	var n int
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error { return tx.QueryRow(ctx, q).Scan(&n) }))
	return n
}

func TestRiversideHotelHasEverythingAVisitorShouldSee(t *testing.T) {
	w := testkit.New(t)
	org, property, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	c := func(q string) int { return count(t, w, org, q) }
	for q, min := range map[string]int{
		`select count(*) from hotel_rules where country = 'VN'`:                                                                              1,
		`select count(*) from room_type`:                                                                                                     3,
		`select count(*) from room`:                                                                                                          24,
		`select count(*) from rate_plan where name not like 'Monthly%' and name <> 'Flexible'`:                                               3,
		`select count(*) from extra where active`:                                                                                            5,
		`select count(*) from reservation where code not like 'HIST%'`:                                                                       40,
		`select count(*) from reservation where status = 'checked_in'`:                                                                       4,
		`select count(*) from reservation where status = 'confirmed'`:                                                                        8,
		`select count(*) from app_user where last_sign_in_at is not null and email like '%@riverside.invalid'`:                               5,
		`select count(*) from profit_pay_rate`:                                                                                               3,
		`select count(*) from reservation where status = 'checked_out'`:                                                                      5,
		`select count(*) from reservation_room rr join rate_plan p on p.id = rr.rate_plan_id join long_stay_plan l on l.rate_plan_id = p.id`: 3,
		`select count(*) from review`:                                                                                                        3,
		`select count(*) from maintenance_ticket`:                                                                                            1,
		`select count(*) from lost_item`:                                                                                                     1,
		`select count(*) from dish`:                                                                                                          5,
		`select count(*) from property_photo where kind = 'room'`:                                                                            3,
		`select count(*) from property_photo where kind = 'gallery'`:                                                                         3,
		`select count(*) from property_text where field = 'policies'`:                                                                        1,
		`select count(*) from channel_connection where enabled and provider = 'fake'`:                                                        1,
		`select count(*) from kiosk_settings where wifi_name <> '' and key_text <> ''`:                                                       1,
		`select count(*) from property_brand where theme = 'elegant'`:                                                                        1,
		`select count(distinct role) from membership`:                                                                                        6,
		`select count(*) from property where currency = 'VND' and time_zone = 'Asia/Ho_Chi_Minh' and slug = 'hotel-riverside-da-nang'`:       1,
	} {
		if n := c(q); n < min {
			t.Errorf("%s: %d, want at least %d", q, n, min)
		}
	}
	_ = property
	// Guests are made up and cannot be reached.
	if n := c(`select count(*) from guest where email <> '' and email !~ '(example\.(com|test)|invalid)$'`); n != 0 {
		t.Errorf("%d demo guests have an address that could be real", n)
	}
	if n := c(`select count(*) from room_type where name in ('Deluxe', 'Suite', 'Standard')`); n != 0 {
		t.Errorf("room types still carry the test names")
	}
}

func TestRiversideRunsTwiceWithoutChangingAnything(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	q := `select (select count(*) from reservation) + (select count(*) from room) + (select count(*) from extra) + (select count(*) from guest)`
	before := count(t, w, org, q)
	_, _, err = demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	if after := count(t, w, org, q); after != before {
		t.Errorf("second run changed the row count from %d to %d", before, after)
	}
}

func TestRiversideLeavesOtherOrganizationsAlone(t *testing.T) {
	w := testkit.New(t)
	q := `select (select count(*) from property) + (select count(*) from membership) + (select count(*) from room_type)`
	before := count(t, w, w.OrgA, q)
	_, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	if after := count(t, w, w.OrgA, q); after != before {
		t.Errorf("another organization changed: %d to %d", before, after)
	}
	var n int
	testkit.Must(t, db.WithoutOrg(ctx, w.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from app_user where email not like '%@riverside.invalid' and email like '%hotel.com'`).Scan(&n)
	}))
	if n != 0 {
		t.Errorf("%d users with the e2e domain were made", n)
	}
}

func TestRiversideHasLogoAndContactDetails(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	for q, want := range map[string]int{
		`select count(*) from property_photo where kind = 'logo'`:                         1,
		`select count(*) from property where contact_phone <> '' and contact_email <> ''`: 1,
	} {
		if n := count(t, w, org, q); n != want {
			t.Errorf("%s: %d, want %d", q, n, want)
		}
	}
}

// The policy page says check-out by 11 am, so the confirmation and the late fee must use 11:00 too.
func TestRiversideCheckOutTimeMatchesItsPolicyText(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	q := `select count(*) from property where check_out_time = '11:00' and to_char(checkout_cutoff, 'HH24:MI') = '11:00'`
	if n := count(t, w, org, q); n != 1 {
		t.Errorf("check-out time is not 11:00 everywhere")
	}
}

// Real pictures put in demoseed/photos replace the drawn ones, one for one.
func TestRiversideUsesPhotosFromTheFolderWhenThereAreAny(t *testing.T) {
	var jpg bytes.Buffer
	testkit.Must(t, jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 120, 80)), nil))
	defer demoseed.SetStock(fstest.MapFS{"photos/room-deluxe.jpg": {Data: jpg.Bytes()}})()
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	if n := count(t, w, org, `select count(*) from property_photo where kind = 'room'`); n != 3 {
		t.Errorf("room photos: %d, want 3", n)
	}
	if n := count(t, w, org, `select count(*) from property_photo where kind = 'room' and width = 120 and height = 80`); n != 1 {
		t.Errorf("rooms with the supplied picture: %d, want 1", n)
	}
}

// An imported stay with no room that is over, or still running, must not wait to be checked in.
func TestImportedStaysWithNoRoomAreNeverOfferedCheckIn(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	n := count(t, w, org, `select count(*) from reservation r join reservation_room rr on rr.reservation_id = r.id
		where r.code like 'SRC-%' and r.status in ('confirmed', 'pending') and rr.room_id is null and lower(rr.stay) < current_date + 1`)
	if n != 0 {
		t.Errorf("%d imported stays with no room are over or running but still wait for check-in", n)
	}
}

// The history earns its monthly amounts, but a room night in it must still cost what a room costs, or ADR on the reports is absurd.
func TestHistoryNightsCostWhatARoomCosts(t *testing.T) {
	w := testkit.New(t)
	org, property, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	var avg, top int
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(avg(n.price), 0)::bigint, coalesce(max(n.price), 0)::bigint from reservation_night n
			join reservation_room rr on rr.id = n.reservation_room_id join reservation r on r.id = rr.reservation_id where r.code like 'HIST%' and r.property_id = $1`, property).Scan(&avg, &top)
	}))
	if avg > 2_500_000 || top > 4_000_000 {
		t.Errorf("history nights cost %d on average and up to %d, want a normal room rate under 2.5m", avg, top)
	}
}

// The kitchen opens on a hotel with meals to cook, so its list and buy list are not empty on the demo.
func TestRiversideKitchenHasMealsToCook(t *testing.T) {
	w := testkit.New(t)
	org, property, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	if n := count(t, w, org, `select count(*) from meal_order where property_id = '`+property.String()+`' `); n < 3 {
		t.Errorf("%d meal orders, want at least 3", n)
	}
}

// One person must not be credited with every payment of the demo day.
func TestRiversidePaymentsAreTakenByMoreThanOnePerson(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	var n int
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(distinct taken_by) from payment`).Scan(&n)
	}))
	if n < 2 {
		t.Fatalf("all payments were taken by %d person", n)
	}
}

// The reports add up room nights, so a seeded stay without them is an occupied room that earns nothing there.
func TestEverySeededStayHasItsNightsPriced(t *testing.T) {
	w := testkit.New(t)
	org, property, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	var bare, top int
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) filter (where (select count(*) from reservation_night n where n.reservation_room_id = rr.id) = 0),
			coalesce(max((select max(n.price) from reservation_night n where n.reservation_room_id = rr.id)), 0)
			from reservation_room rr join reservation r on r.id = rr.reservation_id where r.code like 'SRC-%' and rr.active and r.property_id = $1`, property).Scan(&bare, &top)
	}))
	if bare != 0 || top > 4_000_000 {
		t.Errorf("%d imported stays have no night prices; the dearest night is %d", bare, top)
	}
}

// A placeholder name reads as broken data on the screens, in every language.
func TestImportedStaysHaveGuestNames(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	if n := count(t, w, org, `select count(*) from guest where name = 'Imported guest'`); n != 0 {
		t.Errorf("%d guests are called Imported guest", n)
	}
}

// Demo hotels seeded before the sample names keep the placeholder, so a migration names them.
// It runs as the owner with no organization set, as goose runs it, so forced row security applies.
func TestOldPlaceholderGuestsGetSampleNames(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	sql, err := migrations.FS.ReadFile("0991_placeholder_guest_names_again.sql")
	testkit.Must(t, err)
	up, _, _ := strings.Cut(string(sql), "-- +goose Down")
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		for _, q := range []string{
			`update guest set name = 'Imported guest' where id in (select guest_id from reservation where code like 'SRC-%')`,
			`insert into guest (id, organization_id, name, created_at) values (gen_random_uuid(), current_setting('app.org_id')::uuid, 'Imported guest', now())`,
		} {
			if _, err := tx.Exec(ctx, q); err != nil {
				return err
			}
		}
		return nil
	}))
	cfg := w.Pool.Config().ConnConfig.Copy()
	cfg.User, cfg.Password = "migrator", "test-only-password"
	owner, err := pgx.ConnectConfig(ctx, cfg)
	testkit.Must(t, err)
	defer owner.Close(ctx)
	_, err = owner.Exec(ctx, up)
	testkit.Must(t, err)
	if n := count(t, w, org, `select count(*) from guest where name = 'Imported guest'`); n != 1 {
		t.Errorf("%d guests are still called Imported guest, want only the one with no seeded stay", n)
	}
}

// The stay page shows the meal hours, so they agree with the hotel description.
func TestRiversideBreakfastEndsWhenTheDescriptionSays(t *testing.T) {
	w := testkit.New(t)
	org, property, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	var ends string
	testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select ends from meal_slot where property_id = $1 and slot = 'breakfast'`, property).Scan(&ends)
	}))
	if ends != "10:30" {
		t.Fatalf("breakfast ends %s, want 10:30", ends)
	}
}

// Today lists departures by date and the calendar lists them by room, so the two agree only if the seed keeps both true.
func TestTodaysDeparturesAreTheGuestsWhoCheckedOutOfARoomToday(t *testing.T) {
	for _, d := range []int{1, 2, 10, 13} { // the first of a month, early in it, a day after a source arrival, and an ordinary day
		now := time.Date(2026, 12, d, 5, 0, 0, 0, time.UTC)
		w := testkit.New(t)
		org, _, err := demoseed.Riverside(ctx, w.Pool, now)
		testkit.Must(t, err)
		var roomless, gone, listed int
		testkit.Must(t, db.WithOrg(ctx, w.Pool, org, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select count(*) filter (where rr.room_id is null and upper(rr.stay) = $1::date and r.status = 'checked_out'),
				count(*) filter (where rr.room_id is not null and (r.checked_out_at at time zone 'Asia/Ho_Chi_Minh')::date = $1::date),
				count(*) filter (where rr.room_id is not null and (r.checked_out_at at time zone 'Asia/Ho_Chi_Minh')::date = $1::date and upper(rr.stay) = $1::date)
				from reservation_room rr join reservation r on r.id = rr.reservation_id where rr.active`, now.Format("2006-01-02")).Scan(&roomless, &gone, &listed)
		}))
		if roomless != 0 {
			t.Errorf("day %d: %d stays with no room are listed as leaving today", d, roomless)
		}
		if gone != 3 || listed != gone {
			t.Errorf("day %d: %d rooms checked out today and %d of them are due out today, want 3 and 3", d, gone, listed)
		}
	}
}

// The guest list reads as fake when a few names fill it.
func TestImportedGuestNamesDoNotRepeat(t *testing.T) {
	w := testkit.New(t)
	org, _, err := demoseed.Riverside(ctx, w.Pool, w.Now)
	testkit.Must(t, err)
	if n := count(t, w, org, `select count(*) - count(distinct g.name) from guest g join reservation r on r.guest_id = g.id where r.code like 'SRC-%'`); n != 0 {
		t.Errorf("%d imported stays reuse another stay's guest name", n)
	}
}
