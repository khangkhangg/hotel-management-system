// Command e2e runs the API against a fresh throwaway database with a fake mail sender, for the browser tests.
// It adds /api/test/* routes that read the emails the fake sender "sent". Never deploy it.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/alerts"
	"hotelpms/api/internal/app"
	"hotelpms/api/internal/automation"
	"hotelpms/api/internal/channels"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
	"hotelpms/api/internal/demo"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/notify"
	"hotelpms/api/internal/password"
	"hotelpms/api/internal/payments"
	"hotelpms/api/internal/session"
	"hotelpms/api/internal/staff"
	"hotelpms/api/internal/suggest"
	"hotelpms/api/internal/tenant"
	"hotelpms/api/internal/translate"
)

const (
	hotelPassword = "twelve chars ok"
	baseURL       = "http://127.0.0.1:5173"
)

var (
	codeRE = regexp.MustCompile(`\b\d{6}\b`)
	linkRE = regexp.MustCompile(baseURL + `(/(?:invite|reset)/[A-Za-z0-9_-]+|/book/[a-z0-9-]+/manage\?token=[A-Za-z0-9._-]+)`)
)

func main() {
	_ = os.Setenv("INVOICE_ALLOW_PRIVATE", "1") // the browser test's stand-in endpoint is on localhost
	if os.Getenv("SECRETS_KEY") == "" {
		_ = os.Setenv("SECRETS_KEY", "e2e-only-key") // seals invoice provider secrets in the throwaway database
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	// KEEP_DB=<name> runs a permanent server on a named database that is seeded once and never dropped.
	var (
		pool          *pgxpool.Pool
		org, property uuid.UUID
		err           error
	)
	if keep := os.Getenv("KEEP_DB"); keep != "" {
		var created bool
		if pool, created, err = testdb.Open(ctx, keep); err != nil {
			log.Fatal(err)
		}
		defer pool.Close()
		if created {
			org, property = seed(ctx, pool)
			seedHotel(ctx, pool, org, property)
		} else if org, property, err = testdb.IDs(ctx, keep); err != nil {
			log.Fatal(err)
		}
	} else {
		var cleanup func()
		if pool, cleanup, err = testdb.Create(ctx); err != nil {
			log.Fatal(err)
		}
		defer cleanup()
		org, property = seed(ctx, pool)
		seedHotel(ctx, pool, org, property)
	}
	if err := alerts.Run(ctx, pool, time.Now()); err != nil {
		log.Fatal(err)
	}
	sender := mail.NewFake()
	hub, err := notify.NewHub(pool)
	if err != nil {
		log.Fatal(err)
	}
	defer hub.Close()
	deps := httpx.Deps{Pool: pool, Mail: sender, Now: time.Now, BaseURL: baseURL, SuperAdminEmails: strings.Split(os.Getenv("SUPERADMIN_EMAILS"), ",")}

	// E2E_DEMO=1 turns the public demo hotel on, so the six role buttons can be driven in a browser.
	if os.Getenv("E2E_DEMO") == "1" {
		if err := demo.Seed(ctx, pool, time.Now()); err != nil {
			log.Fatal(err)
		}
		deps.Demo, deps.Guard = true, demo.Guard(pool)
	}
	go guestbooking.RunSweeper(ctx, pool, 2*time.Second)
	go automation.RunSweeper(ctx, pool, 2*time.Second)
	go longstay.RunSweeper(ctx, pool, 2*time.Second)
	go alerts.RunSweeper(ctx, pool, 2*time.Second) // the browser tests do not wait a minute for an alert
	mux := http.NewServeMux()
	mux.Handle("/", ownBookingAddress(httpx.NewRouter(deps, append(app.Mounts(hub, nil, payments.NewFake(), uuid.Nil, translate.NewFake()), demo.Mount)...)))
	mux.HandleFunc("/api/test/last-code", lastMatch(sender, codeRE, 0))
	mux.HandleFunc("/api/test/last-link", lastMatch(sender, linkRE, 1))
	// An OTA hands over one booking: the real import code runs, with this in-memory channel as the other side.
	// The test connects the property to provider "fake" and maps a rate plan to R1 and P1 first.
	ota := channels.NewFake()
	mux.HandleFunc("/api/test/ota-booking", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		ota.Inbox = []channels.Booking{{ExternalID: q.Get("id"), Status: "new", GuestName: q.Get("guest"), Email: strings.ReplaceAll(strings.ToLower(q.Get("guest")), " ", ".") + "@example.com", Arrival: q.Get("from"), Departure: q.Get("to"), ExternalRoomID: "R1", ExternalRateID: "P1", Adults: 2}}
		res, err := channels.Sync(r.Context(), pool, channels.Fixed(ota), org, property, time.Now())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_ = json.NewEncoder(w).Encode(res)
	})
	mux.HandleFunc("/api/test/owner-invite", func(w http.ResponseWriter, r *http.Request) {
		var token string
		err := db.WithOrg(r.Context(), pool, org, func(tx pgx.Tx) (e error) {
			token, e = staff.NewOwnerInvite(r.Context(), tx, org, r.URL.Query().Get("email"), time.Now())
			return
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"path": "/invite/" + token, "propertyId": property})
	})
	// Asks the demo hotel's newest booking to reconfirm and returns the guest's page: ?cancelled=1 cancels the booking first.
	mux.HandleFunc("/api/test/reconfirm", func(w http.ResponseWriter, r *http.Request) {
		raw := make([]byte, 32)
		_, _ = rand.Read(raw)
		token := hex.EncodeToString(raw)
		hash := sha256.Sum256([]byte(token))
		err := db.WithOrg(r.Context(), pool, org, func(tx pgx.Tx) error {
			var res uuid.UUID
			if e := tx.QueryRow(r.Context(), `select id from reservation where property_id = $1 and status <> 'cancelled' order by created_at desc limit 1`, property).Scan(&res); e != nil {
				return e
			}
			if r.URL.Query().Get("cancelled") != "" {
				if _, e := tx.Exec(r.Context(), `update reservation set status = 'cancelled', cancelled_at = now() where id = $1`, res); e != nil {
					return e
				}
			}
			if _, e := tx.Exec(r.Context(), `delete from reconfirm where reservation_id = $1`, res); e != nil {
				return e
			}
			_, e := tx.Exec(r.Context(), `insert into reconfirm (reservation_id, organization_id, property_id, token_hash, sent_at) values ($1, $2, $3, $4, now())`, res, org, property, hash[:])
			return e
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"path": "/reconfirm/" + org.String() + "/" + token})
	})
	// Adds one open suggestion to the demo hotel: ?title=&effect=<minor units>&risk=safe|check.
	mux.HandleFunc("/api/test/suggestion", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		effect, _ := strconv.ParseInt(q.Get("effect"), 10, 64)
		err := db.WithOrg(r.Context(), pool, org, func(tx pgx.Tx) error {
			_, e := suggest.Add(r.Context(), tx, org, suggest.Input{PropertyID: property, Kind: "price", Target: "Deluxe, 24 Dec", Title: q.Get("title"),
				Change: testChange(q), ExpectedEffect: effect, Risk: q.Get("risk"), Confidence: "high",
				ExpiresAt: time.Now().Add(24 * time.Hour), Reason: []suggest.Reason{{Label: "Occupancy", Value: "92 percent", Note: "Same night last year: 71 percent"}}})
			return e
		})
		reply(w, err)
	})

	// Test helpers: sign a person in without the code step, expire their sessions, send them a notification.
	mux.HandleFunc("/api/test/login", func(w http.ResponseWriter, r *http.Request) {
		err := db.WithoutOrg(r.Context(), pool, func(tx pgx.Tx) error {
			u, err := account.ByEmail(r.Context(), tx, r.URL.Query().Get("email"))
			if err != nil {
				return err
			}
			s, err := session.Create(r.Context(), tx, u.ID, session.StageFull, "e2e", time.Now())
			if err != nil {
				return err
			}
			if err := session.SetOrganization(r.Context(), tx, s.ID, org); err != nil {
				return err
			}
			session.SetCookie(w, s.ID, false)
			return nil
		})
		reply(w, err)
	})
	// ?clear=1 takes the 24 months of history out again; without it they are put in.
	mux.HandleFunc("/api/test/history", func(w http.ResponseWriter, r *http.Request) {
		var owner uuid.UUID
		err := db.WithoutOrg(r.Context(), pool, func(tx pgx.Tx) error {
			u, err := account.ByEmail(r.Context(), tx, "owner@hotel.com")
			owner = u.ID
			return err
		})
		if err == nil && r.URL.Query().Get("clear") == "1" {
			err = clearHistory(r.Context(), pool, org, property, owner, hotelNow())
		} else if err == nil {
			err = seedHistory(r.Context(), pool, org, property, owner, hotelNow())
		}
		reply(w, err)
	})
	mux.HandleFunc("/api/test/expire-session", func(w http.ResponseWriter, r *http.Request) {
		err := db.WithoutOrg(r.Context(), pool, func(tx pgx.Tx) error {
			u, err := account.ByEmail(r.Context(), tx, r.URL.Query().Get("email"))
			if err != nil {
				return err
			}
			return session.EndAll(r.Context(), tx, u.ID)
		})
		reply(w, err)
	})
	// A spec cannot wait 4 weeks for counted meals, so this writes n counted closes of one dish on the weekdays before ?date.
	mux.HandleFunc("/api/test/counted-closes", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		reply(w, db.WithOrg(r.Context(), pool, org, func(tx pgx.Tx) error {
			u, err := account.ByEmail(r.Context(), tx, "owner@hotel.com")
			if err != nil {
				return err
			}
			atoi := func(v string) int { n, _ := strconv.Atoi(v); return n }
			for i := 1; i <= atoi(q.Get("n")); i++ {
				if _, err := tx.Exec(r.Context(), `insert into meal_close (organization_id, property_id, date, slot, kind, walk_ins, closed_by, closed_at)
					values ($1, $2, $3::date - $4::int, $5, 'counted', $7, $6, now()) on conflict do nothing`, org, property, q.Get("date"), 7*i, q.Get("slot"), u.ID, atoi(q.Get("walkIns"))); err != nil {
					return err
				}
				if _, err := tx.Exec(r.Context(), `insert into meal_close_dish (organization_id, property_id, date, slot, dish_id, included, ordered, served)
					values ($1, $2, $3::date - $4::int, $5, $6, $7, 0, $8)`, org, property, q.Get("date"), 7*i, q.Get("slot"), q.Get("dish"), atoi(q.Get("included")), atoi(q.Get("eaten"))); err != nil {
					return err
				}
			}
			return nil
		}))
	})
	// Guests may book 5 times in 10 minutes from one address, and a whole run books more, so a spec that books clears the count first.
	mux.HandleFunc("/api/test/clear-limits", func(w http.ResponseWriter, r *http.Request) {
		reply(w, db.WithoutOrg(r.Context(), pool, func(tx pgx.Tx) error {
			_, err := tx.Exec(r.Context(), `delete from rate_hit`)
			return err
		}))
	})
	mux.HandleFunc("/api/test/notify", func(w http.ResponseWriter, r *http.Request) {
		var id uuid.UUID
		err := db.WithoutOrg(r.Context(), pool, func(tx pgx.Tx) error {
			u, err := account.ByEmail(r.Context(), tx, r.URL.Query().Get("email"))
			id = u.ID
			return err
		})
		if err == nil {
			err = db.WithOrg(r.Context(), pool, org, func(tx pgx.Tx) error {
				return notify.Send(r.Context(), tx, notify.Input{OrgID: org, PropertyID: property, ToUser: &id, Level: notify.ActionNeeded,
					Key: "e2e:" + uuid.NewString(), Title: "Refund needs approval", Body: "A refund of $40 is waiting.", Now: time.Now()})
			})
		}
		reply(w, err)
	})
	// E2E_API_PORT lets several copies run side by side, each with its own throwaway database.
	port := os.Getenv("E2E_API_PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { <-ctx.Done(); _ = srv.Close() }()
	log.Printf("e2e API on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// All browser tests share 127.0.0.1, so without this the limit of 5 bookings in 10 minutes fails later specs.
func ownBookingAddress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/public/") && strings.HasSuffix(r.URL.Path, "/bookings") {
			r.RemoteAddr = uuid.NewString()
		}
		next.ServeHTTP(w, r)
	})
}

// lastMatch answers with the first (or group) match of re in the latest email sent to ?email=.
func lastMatch(sender *mail.Fake, re *regexp.Regexp, group int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		to := strings.ToLower(r.URL.Query().Get("email"))
		sent := sender.Sent()
		for i := len(sent) - 1; i >= 0; i-- {
			if strings.ToLower(sent[i].To) != to {
				continue
			}
			if m := re.FindStringSubmatch(sent[i].Text); m != nil {
				_, _ = w.Write([]byte(m[group]))
				return
			}
		}
		http.Error(w, "no matching email", http.StatusNotFound)
	}
}

// seed creates one Vietnamese hotel (VND) with front desk people, a manager and an owner, all with the same password.
func seed(ctx context.Context, pool *pgxpool.Pool) (org, property uuid.UUID) {
	hash, err := password.Hash(hotelPassword)
	if err != nil {
		log.Fatal(err)
	}
	must := func(err error) {
		if err != nil {
			log.Fatal(err)
		}
	}
	must(db.WithoutOrg(ctx, pool, func(tx pgx.Tx) (e error) { org, e = tenant.CreateOrganization(ctx, tx, "Sample Hotel"); return }))
	must(db.WithOrg(ctx, pool, org, func(tx pgx.Tx) (e error) {
		property, e = tenant.CreateProperty(ctx, tx, org, tenant.PropertyInput{Name: "Main hotel", Slug: "main-hotel", TimeZone: "Asia/Ho_Chi_Minh", Currency: "VND", DefaultLocale: "en"})
		return
	}))
	for _, p := range []struct{ email, name, role string }{
		{"mai@hotel.com", "Mai Pham", "manager"},
		{"daniel@hotel.com", "Daniel Tran", "front_desk"},
		{"lan@hotel.com", "Lan Vo", "front_desk"},
		{"tuan@hotel.com", "Tuan Le", "housekeeping"}, {"hoa@hotel.com", "Hoa Dang", "housekeeping"},
		{"rita@hotel.com", "Rita Ho", "revenue"},
		{"minh@hotel.com", "Minh Hoang", "front_desk"}, {"bao@hotel.com", "Bao Tran", "housekeeping"},
		{"kitchen@hotel.com", "Kitchen", "kitchen"},
		{"owner@hotel.com", "Linh Nguyen", "owner"},
	} {
		var id uuid.UUID
		must(db.WithoutOrg(ctx, pool, func(tx pgx.Tx) (e error) {
			if id, e = account.Create(ctx, tx, p.email, p.name); e != nil {
				return
			}
			return account.SetPassword(ctx, tx, id, hash)
		}))
		var prop *uuid.UUID
		if p.role != "owner" {
			prop = &property
		}
		must(db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error { return tenant.AddMembership(ctx, tx, org, id, prop, p.role) }))
	}

	must(seedDuty(ctx, pool, org, property, time.Now()))

	// A person whose access was taken away: signed in, but with no membership.
	must(db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		id, err := account.Create(ctx, tx, "nobody@hotel.com", "No Access")
		if err != nil {
			return err
		}
		return account.SetPassword(ctx, tx, id, hash)
	}))

	// One person who works in two organizations, so sign-in has to ask which one.
	var second, secondProperty, multi uuid.UUID
	must(db.WithoutOrg(ctx, pool, func(tx pgx.Tx) (e error) { second, e = tenant.CreateOrganization(ctx, tx, "Second Hotel"); return }))
	must(db.WithOrg(ctx, pool, second, func(tx pgx.Tx) (e error) {
		secondProperty, e = tenant.CreateProperty(ctx, tx, second, tenant.PropertyInput{Name: "Harbour house", Slug: "harbour-house", TimeZone: "UTC", Currency: "USD", DefaultLocale: "en"})
		return
	}))
	must(db.WithoutOrg(ctx, pool, func(tx pgx.Tx) (e error) {
		if multi, e = account.Create(ctx, tx, "multi@hotel.com", "Minh Do"); e != nil {
			return
		}
		return account.SetPassword(ctx, tx, multi, hash)
	}))
	must(db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error { return tenant.AddMembership(ctx, tx, org, multi, &property, "front_desk") }))
	must(db.WithOrg(ctx, pool, second, func(tx pgx.Tx) error { return tenant.AddMembership(ctx, tx, second, multi, &secondProperty, "manager") }))
	return org, property
}

func reply(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// testChange is the change a test suggestion carries: amounts when the query gives them (from, to, limit), else two labels.
func testChange(q url.Values) map[string]any {
	from, e1 := strconv.ParseInt(q.Get("from"), 10, 64)
	to, e2 := strconv.ParseInt(q.Get("to"), 10, 64)
	if e1 != nil || e2 != nil {
		return map[string]any{"from": "$100", "to": "$120"}
	}
	return map[string]any{"from": from, "to": to, "wanted": to, "limit": q.Get("limit"), "left": 3}
}
