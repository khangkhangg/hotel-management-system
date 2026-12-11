# Hotel PMS

Hotel PMS is a property management system for hotels. Staff run bookings, rooms, money and guest requests in it, and guests book rooms on the hotel's own booking page.

## What it does

- Front desk work includes a per-role Today list, a calendar with drag to book and move, group bookings, a stay panel, guest records and an inbox for messages and reviews.
- Rooms and staff screens cover housekeeping (with offline support on phones), issues, lost and found, shifts, schedules, time off and a staff kiosk at the desk.
- Prices include rate plans, promo codes, yield rules, price suggestions, forecasts and shared plans for hotel chains.
- Money screens cover payments, refunds, cash counts, end-of-day close, invoices, payouts, reports and profit.
- Guests get a booking page in 10 languages, where they can book, check in online, change their stay, send messages and leave reviews.

### Guest booking page themes

The owner picks one of 6 looks for the booking page in Setup > Branding, with a live preview: Elegant, Modern, Retreat, Simple, Busy or Tech. Every theme has the same features, so a new guest sees the same steps in any of them. Rooms can have photos and descriptions, which the owner edits in Setup and which are translated for guests.

The top bar has a "View guest site" icon that opens the booking page. The sidebar uses one hairline icon style, and each menu item has its own icon.

Self check-in gives each guest a welcome screen. Each guest has one registration record. ID photos are deleted 30 days after check-out, and the owner can change that number in settings.

A lobby tablet can also check guests in on its own. The owner turns it on in Setup > Self check-in and pairs a tablet with an 8 digit code. A guest finds the booking with its code and last name, adds the people who are not registered yet, signs with a finger and sees the room, key and Wi-Fi. The desk still confirms each check-in and hands over the key. The tablet keeps nothing in the browser, and clears itself after 60 quiet seconds.

These pictures are design mockups from the design canvas (`docs/research/booking-themes`), not screenshots of the running app. The built pages follow them.

| Theme | Desktop | Phone |
|---|---|---|
| Elegant | ![Elegant on desktop](docs/screenshots/elegant-desktop.png) | ![Elegant on a phone](docs/screenshots/elegant-phone.png) |
| Modern | ![Modern on desktop](docs/screenshots/modern-desktop.png) | ![Modern on a phone](docs/screenshots/modern-phone.png) |
| Retreat | ![Retreat on desktop](docs/screenshots/retreat-desktop.png) | ![Retreat on a phone](docs/screenshots/retreat-phone.png) |
| Simple | ![Simple on desktop](docs/screenshots/simple-desktop.png) | ![Simple on a phone](docs/screenshots/simple-phone.png) |
| Busy | ![Busy on desktop](docs/screenshots/busy-desktop.png) | ![Busy on a phone](docs/screenshots/busy-phone.png) |
| Tech | ![Tech on desktop](docs/screenshots/tech-desktop.png) | ![Tech on a phone](docs/screenshots/tech-phone.png) |

Self check-in welcome screen (Elegant):

![Self check-in welcome screen](docs/screenshots/self-check-in-welcome.png)

Long stays run from 28 to 365 nights with monthly bills, deposits, meter readings, recurring charges, late fees, notice to leave and stay-over cleaning. Their rules are settings that start from a country pack.

Meals and room packages let a hotel sell meals and offers at the desk or online. The kitchen gets order counts, an offline cook view and a buy list, and managers get purchases, budgets, approvals and a food report. Dietary needs are recorded, but the screens make no allergy safety claim.

Staff roles are owner, manager, front desk, revenue, housekeeping and kitchen. Each role gets its own menu, and one account can work with several properties. Sign-in takes a password or Google, then a code sent by email.

### Outside services

The server has code for these services, and each needs your own account and settings:

| Area | Services |
|---|---|
| Online payment (one per server) | Stripe, VNPay or MoMo |
| Sales channels | Channex, Beds24, Agoda, Booking.com, Expedia, Google, or a generic channel manager |
| E-invoices | SePay eInvoice, a custom endpoint, or manual entry |
| Email and translation | SMTP and LibreTranslate |

## Stack

- The API is written in Go (version in `api/go.mod`).
- Data is in PostgreSQL (CI uses 16), with row-level security to keep organizations apart. Migrations run with goose.
- The web app uses SvelteKit, Svelte 5 and TypeScript on Node 22.
- Tests use Go's test tool, Vitest and Playwright.

## Run it locally

You need Go, Node 22 and a local PostgreSQL server.

### Demo hotel

This is the quickest way to try the app. The server makes a temporary database with sample data, uses fake email and payment services, and never belongs on a public machine.

1. Set `PGHOST`, `PGPORT`, `PGUSER` and `PGPASSWORD` for a PostgreSQL superuser. The defaults are `127.0.0.1`, `5432` and `postgres` with no password.
2. Start the API, which listens on port 8080:

   ```bash
   cd api
   HOTEL_DEMO=1 go run ./cmd/e2e
   ```

3. In a second terminal, start the web app:

   ```bash
   cd web
   npm ci
   npm run dev -- --host 127.0.0.1 --port 5173 --strictPort
   ```

4. Sign in through `http://127.0.0.1:5173/api/test/login?email=...` with one of the sample accounts in [docs/demo-hotel.md](docs/demo-hotel.md).

The commands above are for bash. In PowerShell, set `$env:HOTEL_DEMO = "1"` and then run `go run ./cmd/e2e`.

### Real server

1. Create 2 database roles and a database as a PostgreSQL superuser. The role names must be `migrator` and `app`:

   ```sql
   create role migrator login password 'choose-one';
   create role app login password 'choose-another';
   create database hotel_pms owner migrator;
   ```

2. Set these variables:

   ```bash
   export MIGRATE_DATABASE_URL='postgres://migrator:choose-one@127.0.0.1:5432/hotel_pms'
   export DATABASE_URL='postgres://app:choose-another@127.0.0.1:5432/hotel_pms'
   export BASE_URL='http://127.0.0.1:5173'
   export COOKIE_SECURE=false   # only for plain HTTP on your own machine
   ```

3. Create the first organization, property and owner. The command runs the migrations and prints an invite link:

   ```bash
   cd api
   go run ./cmd/server setup --org "My Company" --property "My Hotel" \
     --timezone Asia/Ho_Chi_Minh --currency VND --owner-email "$OWNER_EMAIL"
   ```

4. Start the API with `go run ./cmd/server`, and the web app as in step 3 of the demo.

Without `SMTP_URL`, emails (including sign-in codes) are printed in the API log.

For a production web build, run `npm run build` in `web`. The web server reads `API_ORIGIN` to reach the API.

### Optional settings

| Purpose | Variables |
|---|---|
| Server | `LISTEN_ADDR`, `TRUSTED_PROXIES` |
| Email | `SMTP_URL`, `SMTP_FROM` |
| Google sign-in | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` |
| Stripe | `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_ORGANIZATION_ID` |
| VNPay | `VNPAY_TMN_CODE`, `VNPAY_HASH_SECRET`, `VNPAY_URL`, `PAYMENT_ORGANIZATION_ID` |
| MoMo | `MOMO_PARTNER_CODE`, `MOMO_ACCESS_KEY`, `MOMO_SECRET_KEY`, `MOMO_URL`, `PAYMENT_ORGANIZATION_ID` |
| Translation | `LIBRETRANSLATE_URL`, `LIBRETRANSLATE_API_KEY` |
| Stored e-invoice secrets | `SECRETS_KEY` |

Channel secrets are also read from the environment, under the variable name entered for each connection.

## Test it

| Check | Folder | Command |
|---|---|---|
| Go vet and tests (needs the PostgreSQL superuser variables) | `api` | `go vet ./...` and `go test ./...` |
| Type check | `web` | `npm run check` |
| Unit and component tests | `web` | `npm test` |
| Browser tests | `web` | `npm run test:e2e` |
| Design check | repository root | `npx --yes @enmera/ai-design-check web/src` |

Browser tests start their own API and web server on ports 8080 and 5173. They use the installed Microsoft Edge, or Chrome with `E2E_BROWSER=chrome`. Some specs are skipped unless `HOTEL_DEMO=1` is set. `npm run test:demo` in `web` runs the specs gated on `HOTEL_DEMO=1`, then the ones gated on `E2E_DEMO=1`, each with its own server because the two seeds clash when set together. Add Playwright arguments after `--`.

## Project layout

| Path | Contents |
|---|---|
| `api/cmd/server` | The API server and the `setup` command |
| `api/cmd/e2e` | The test and demo server |
| `api/internal` | Go packages, mostly one per feature |
| `api/migrations` | Database migrations |
| `web/src/routes` | Staff screens, sign-in and the guest booking page |
| `web/src/lib` | Components and shared code, with menus in `nav.ts` |
| `web/messages` | Screen text and guest translations |
| `web/e2e` | Browser tests |
| `docs` | Specs, plans, research, mockups and the design system |
| `scripts` | Helper scripts for running local copies |

The scripts in `scripts` load a `.superpowers/env.sh` file that is not in the repository, so they need that file on your machine.

Start with [docs/target-model.md](docs/target-model.md) for the product shape and [docs/design-system.md](docs/design-system.md) for screen rules. Some documents in `docs` are proposals, so check the code before relying on them.

## Unfinished

- WhatsApp is not sent to guests, and the server has no Zalo sender, so messages go by email or the booking page chat.
- There are no door lock links, native mobile app, split folios or city ledger.
- Staff screens are mainly in English.
