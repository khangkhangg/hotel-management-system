// Command server runs the Hotel PMS API. "server setup" creates the first organization and owner invite instead.
package main

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/activity"
	"hotelpms/api/internal/alerts"
	"hotelpms/api/internal/app"
	"hotelpms/api/internal/automation"
	"hotelpms/api/internal/channels"
	"hotelpms/api/internal/config"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demo"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/guestcare"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/notify"
	"hotelpms/api/internal/password"
	"hotelpms/api/internal/payments"
	"hotelpms/api/internal/platform"
	"hotelpms/api/internal/pricingengine"
	"hotelpms/api/internal/session"
	"hotelpms/api/internal/translate"
	"hotelpms/api/internal/workitems"
)

// logMailer prints emails instead of sending them, for a machine with no SMTP server set up.
type logMailer struct{}

func (logMailer) Send(_ context.Context, m mail.Message) error {
	log.Printf("email (SMTP_URL is not set, so it was not sent) to %s: %s\n%s", m.To, m.Subject, m.Text)
	return nil
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.MigrateURL != "" {
		if err := db.Migrate(ctx, cfg.MigrateURL); err != nil {
			log.Fatalf("migrate: %v", err)
		}
	}
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if len(os.Args) > 1 && os.Args[1] == "setup" {
		if err := runSetup(ctx, pool, os.Args[2:], cfg.BaseURL, time.Now(), os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}

	var sender mail.Sender = logMailer{}
	if cfg.SMTPURL != "" {
		if sender, err = mail.NewSMTP(cfg.SMTPURL, cfg.SMTPFrom); err != nil {
			log.Fatal(err)
		}
	}
	// The public demo hotel: no mail to its people, its own seed and nightly reset, and blocks on what could harm others.
	var demoGuard func(http.Handler) http.Handler
	if cfg.DemoMode {
		sender = demo.GuardMail(sender, pool)
		demoGuard = demo.Guard(pool)
		if err := demo.Seed(ctx, pool, time.Now()); err != nil {
			log.Printf("demo: seed: %v", err)
		}
		go demo.Run(ctx, pool, time.Now)
	}
	hub, err := notify.NewHub(pool)
	if err != nil {
		log.Fatal(err)
	}
	defer hub.Close()

	var cardOrg uuid.UUID
	var card payments.Provider // nil leaves card payment off until the owner's Stripe keys are configured
	// One online payment provider at a time: Stripe, else VNPay, else MoMo, whichever has its keys set.
	switch {
	case cfg.StripeSecretKey != "" && cfg.StripeWebhookKey != "":
		card = payments.NewStripe(cfg.StripeSecretKey, cfg.StripeWebhookKey, "")
		if cardOrg, err = uuid.Parse(cfg.StripeOrgID); err != nil {
			log.Fatal("STRIPE_ORGANIZATION_ID must be the id of the organization that owns the Stripe account")
		}
	case cfg.VNPayTmnCode != "" && cfg.VNPayHashSecret != "":
		card = payments.NewVNPay(cfg.VNPayTmnCode, cfg.VNPayHashSecret, cfg.VNPayURL)
		if cardOrg, err = uuid.Parse(cfg.PaymentOrgID); err != nil {
			log.Fatal("PAYMENT_ORGANIZATION_ID must be the id of the organization that owns the VNPay account")
		}
	case cfg.MoMoPartnerCode != "" && cfg.MoMoSecretKey != "":
		m := payments.NewMoMo(cfg.MoMoPartnerCode, cfg.MoMoAccessKey, cfg.MoMoSecretKey, cfg.MoMoURL)
		m.IPNURL = strings.TrimRight(cfg.BaseURL, "/") + "/api/webhooks/momo"
		card = m
		if cardOrg, err = uuid.Parse(cfg.PaymentOrgID); err != nil {
			log.Fatal("PAYMENT_ORGANIZATION_ID must be the id of the organization that owns the MoMo account")
		}
	}
	var tr translate.Translator // nil leaves automatic translation off
	if cfg.TranslateURL != "" {
		tr = translate.NewLibre(cfg.TranslateURL, cfg.TranslateKey, nil)
	}
	var google httpx.Mount
	if cfg.GoogleClientID != "" {
		google = app.GoogleFor(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.BaseURL)
	}
	deps := httpx.Deps{Pool: pool, Mail: sender, Now: time.Now, CookieSecure: cfg.CookieSecure, BaseURL: cfg.BaseURL,
		SuperAdminEmails: cfg.SuperAdminEmails, Demo: cfg.DemoMode, Guard: demoGuard, TrustedProxies: cfg.TrustedProxies, Passwords: password.NewRangeChecker(&http.Client{Timeout: 5 * time.Second})}

	platform.SetSweepers(map[string]time.Duration{"notify": 30 * time.Second, "alerts": time.Minute, "workitems": time.Minute, "automation": time.Minute,
		"longstay bills": time.Hour, "guest bookings": time.Minute, "guest care": 15 * time.Minute, "pricing engine": time.Hour,
		"long stay stayovers": time.Hour, "channels": 15 * time.Minute, "calendar imports": 15 * time.Minute, "meals": time.Minute, "activity nightly": 24 * time.Hour,
		"session purge": time.Hour}, time.Now())

	go notify.RunSweeper(ctx, pool, sender, 30*time.Second)
	go alerts.RunSweeper(ctx, pool, time.Minute)
	go workitems.RunSweeper(ctx, pool, time.Minute)
	go automation.RunSweeper(ctx, pool, time.Minute)
	go longstay.RunSweeper(ctx, pool, time.Hour)
	go guestbooking.RunSweeper(ctx, pool, time.Minute)
	go guestcare.RunSweeper(ctx, pool, sender, cfg.BaseURL, 15*time.Minute)
	go pricingengine.RunSweeper(ctx, pool, time.Hour)
	go longstay.RunStayoverSweeper(ctx, pool, time.Hour)
	go channels.RunSweeper(ctx, pool, channels.Real(os.Getenv), 15*time.Minute)
	go channels.RunImportSweeper(ctx, pool, channels.SafeFetch, 15*time.Minute)
	go meals.RunSweeper(ctx, pool, time.Minute)
	go activity.RunNightly(ctx, pool)
	go purgeSessions(ctx, pool)

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	// No WriteTimeout: the notification stream is a response that stays open.
	srv := &http.Server{Addr: addr, Handler: httpx.NewRouter(deps, append(app.Mounts(hub, google, card, cardOrg, tr), demo.Mount)...), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	log.Printf("listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// purgeSessions removes expired sessions every hour. Lookup never deletes them, so this is what keeps the table small.
func purgeSessions(ctx context.Context, pool *pgxpool.Pool) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("session purge")
			err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
				_, err := session.Purge(ctx, tx, time.Now())
				return err
			})
			if err != nil {
				log.Printf("purge sessions: %v", err)
			}
		}
	}
}
