# Build plan v3: smart pricing, sources, profit, duty and schedule

Status: 2026-11-27. Design: the Smart Prices canvas (74 boards) and the written specs and facts it was built from (kept outside the repo in the session scratchpad, copied into `docs/design/` when the wave is merged). Earlier plans: [smart-pricing-plan.md](smart-pricing-plan.md), [team-duty-triage-rooms.md](team-duty-triage-rooms.md), [suggestion-engines.md](suggestion-engines.md).

## Already built and merged on `milestone-2-core-pms`

- Booking page keeps where the guest came from (source, medium, campaign, referrer host) on `reservation`.
- Channels and sellers: `sales_channel`, price rules, commission, ladder, `/prices/sales`.
- Suggestion record, approvals API and the Approvals tab: `suggest` package.
- E-invoicing provider setup (owner), private address block, one SePay reference per stay.

## Rules for every unit

- Strict test-first. Watch each test fail for the right reason before writing the code. Report test counts.
- Each unit is one git worktree and one branch named `unit/<name>`. One commit per logical step, final message ends with `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Nothing is pushed.
- A unit touches only its own packages, routes and migrations. Shared hot files (`web/src/lib/nav.ts`, `web/messages/en.json`, `api/internal/app/app.go`, `docs/ux-audit.md`, `api/internal/access/roles.go`) get small additive edits only; conflicts are resolved at merge time by the coordinator.
- Migration numbers are reserved per unit (below) so branches never collide. Goose Up and Down, row level security forced, `organization_id` on every table, money as integer minor units.
- Web screens follow the design: boards and specs named in each unit. Shared components and layer 2 tokens only, icons from `Icon.svelte`, no emoji. Forms and details open in a 480 px side panel, never on the page. Strings in `web/messages/en.json` with `<area>.*` keys.
- Each unit adds Go tests (rules, permissions by role, row level security between two organizations, edge cases from the test scenarios), vitest for pure logic, one Playwright journey with axe and no sideways scroll at 375 and 744, and an entry in `docs/ux-audit.md` by design-system rule number.
- Definition of done: `go vet ./...`, `go test` of the unit's packages and `./internal/app/`, vitest, svelte-check 0 errors, the unit's Playwright spec, and a look at 1280 and 390 wide in Neo with screenshots compared to the board.

## Units (build in parallel; no unit waits for another)

| Unit | Scope | Migrations | Design source |
| --- | --- | --- | --- |
| rates | Rates screen: price grid by room type and 14 nights, 30-night list, set-rates panel, night panel, phone and tablet; merges the old Grid and Rates tabs | none | Rates boards, specs/Rates.md |
| pricing-engine | Pricing engine v2 writes real suggestions into `suggest` (pickup, weekday, lead time, rivals, limits, 15 percent step rule, effect and reasons), Suggestions page with apply bar and undo | 0150 to 0159 | Suggestions boards, specs/Suggestions.md |
| sources | Revenue by source API (by month and week, share, nights, keep per night, cancel rate), Revenue sources screen, Channels trend and status | 0160 to 0169 | Sources, Channels boards |
| forecast-reports | Monthly revenue and occupancy forecast with range and accuracy, the Reports screen (period, compare, trend, what to change) | 0170 to 0179 | Reports boards |
| profit | Pay rates (owner only), room and extra costs, fixed costs, staff cost target, profit report and forecast, Profit screen and costs setup | 0180 to 0189 | Profit boards |
| duty | Shifts clock-in, break, clock-out, auto close, kiosk PIN, handover note, Employee phone and kiosk screens | 0190 to 0199 | Employee boards |
| schedule | Planned shifts, open shifts, need from forecast, cover check, leave requests with effect, publish, Schedule and Time off screens | 0200 to 0209 | Schedule boards |
| team-now | Work items owner and claim, due time, priority, ranking, suggested owner, escalation, Team Now screen | 0210 to 0219 | Team boards |
| extras-channel | Extra price and cost per channel, hide per channel, packages in rate plans, folio price at time of sale, Extras screen | 0220 to 0229 | Extras boards |
| promo-yield | Codes tied to source or seller, caps, scheduled status, usage records, Promo screen; yield rule backtest and rule panel, Yield screen | 0230 to 0239 | Promo, Yield boards |

## Wave 2 designs: 638 boards, built by `docs/superpowers/plans/2026-11-28-wave-2-screens.md`

The boards are in `docs/mockups/wave2-boards.zip`, indexed in `docs/specs/wave2/README.md`. Demo numbers come from `docs/specs/wave2-facts.md`. Each unit writes its gap table first, then tests, then code. Migrations start at 0240, ten numbers per unit.

| Unit | Scope | Migrations | Boards |
| --- | --- | --- | --- |
| 0 base | One leave record owned by duty; real duty roster in the e2e demo | none | none |
| 1 shell | App shell, sign-in, sign-up, reset, invite | 0240 to 0249 | Shell, Sign-in, Sign-up, Reset, Invite |
| 2 stay | Stay panel and New booking | 0250 to 0259 | Stay, New booking |
| 3 today | Today and Calendar | 0260 to 0269 | Today, Calendar |
| 4 rooms | Rooms, Issues, Lost and found, Inspection | 0270 to 0279 | Rooms, Issues, Lost, Inspection |
| 5 inbox | Inbox, Messages, Reviews, Risk, Reconfirm, offline queue | 0280 to 0289 | Inbox, Messages, Reviews, Risk, Reconfirm |
| 6 guests | Guests, Guest profile, Group, Registration | 0290 to 0299 | Guests, Guest profile, Group, Registration |
| 7 money | Payments, Payouts, End of day, Invoices, Invoicing, Invoice print | 0300 to 0309 | Money boards |
| 8 setup | Checklist, Hotel rules, Branding, Staff, Connections, Sync log, Activity, Rate plans, Site content, Mini-site | 0310 to 0329 | Setup boards |
| 9 guest pages | Book online, Manage booking, Mini-site guest states | 0330 to 0339 | Book, Manage, Mini-site |
| 10 hardening | Sweeps, wave 1 board refresh, closing audit | none | all |
## Merge order and risks

1. Merge units one at a time into `milestone-2-core-pms`, running the full Go and web suites after each.
2. Hot files conflict textually, not logically: resolve and keep both sides.
3. Units that read the same tables (`reservation`, `sales_channel`, `suggest`) must not change their columns; extensions go through new tables or new migrations in the unit's own range.
4. Nothing is pushed or deployed without the owner's say-so.
