# Wave 2 Screens Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the real Svelte screens, and the API behind them, for the 638 wave 2 boards (39 families), so each role's day runs on screens that match the boards.

**Architecture:** One unit per group of families, each on its own branch and worktree, merged one at a time into `milestone-2-core-pms`. The shell lands first because every screen sits inside it. A unit adds its own Go package or extends an existing one, its own migrations (a reserved range from `0240`), its own routes, and a Playwright spec. Each unit starts by writing a gap table (board state against what the app does today), so no work is guessed.

**Tech Stack:** Go API, PostgreSQL with FORCE row level security, SvelteKit with Svelte 5, Playwright, vitest, svelte-check.

**Spec:** `docs/specs/build-plan-v3.md` (section "Wave 2 designs"), `docs/design-system.md`, `docs/design-rules.md`, `docs/personas.md`, `docs/target-model.md`. The boards are published on two canvases (Part 1: Activity to Mini-site, 328 boards; Part 2: New booking to Today, 310 boards) and zipped into `docs/mockups/wave2-boards.zip` by Task 0. The demo hotel numbers come from the wave 2 facts file, copied by Task 0 to `docs/specs/wave2-facts.md`. Where a board and the facts file disagree, the facts file wins.

## Global Constraints

- Money is an integer in the currency's smallest unit. Times are UTC in storage; a hotel day is a date in the property's time zone.
- Every table has `organization_id` and FORCE row level security. Every write goes through `audit.Record` in its own transaction.
- Every message shown to a person has a key in `web/messages/en.json`. No literal colour, px, font family or duration in components; layer 2 tokens only (`tokens.test.ts`).
- Staff screens ship in English; guest pages in nine languages (decision of 2026-11-27).
- Forms and details open in a 480 px side panel; decisions in a dialog; at most two actions in a popover; no hover-only function.
- Pay rates per person are never in a manager's response, export or audit view (test returns 403).
- Phone 390, tablet 744, desktop 1280 (and 1133 for the shell header). Nothing scrolls sideways at 320, 390 or 744. Controls are at least 44 px on phone and guest pages. Text may grow 40% without a sideways scroll.
- Logical CSS properties only; every screen is checked right to left.
- Migrations: wave 2 units use `0240` upward, ten numbers per unit, as set in each task. Goose `Up` and `Down`.
- Strict TDD: the failing test comes first, watched failing for the right reason; key rules are mutation-checked.
- Nothing is pushed, merged to `main`, or deployed without the owner's yes.

## Review Focus

1. A queued offline action (clean room, clock in, note) replays twice after the phone reconnects: it must apply once. Pinned in Task 5.
2. A role sees data above its role (manager sees pay, housekeeping sees guest contact, desk sees another hotel). Pinned in Tasks 1, 5, 8 and the row-level-security matrix test.
3. The chained Stay panel button fails halfway (room assigned, payment fails): the panel shows the real state and the next step, never a hidden retry. Pinned in Task 3.
4. Two people edit the same rate, stay or roster row: the second save shows who changed it and keeps the second person's typing. Pinned in Task 4.
5. Long names, 12-digit amounts, right-to-left and German-length text on every screen. Pinned in Task 10 sweeps.

---

### Task 0: Foundations for the wave

**Files:**
- Create: `docs/mockups/wave2-boards.zip`, `docs/specs/wave2-facts.md`, `docs/specs/wave2/README.md` (board index per family with canvas page names)
- Modify: `docs/specs/build-plan-v3.md` (add the wave 2 unit table and migration ranges)
- Modify: `api/cmd/e2e/main.go` (remove `demoRoster`), `api/internal/duty`, `api/internal/schedule` (one leave source)

**Interfaces:**
- Produces: `leave.Source` in `api/internal/duty` that `schedule` reads, so a duty leave and a schedule leave are one record. Later tasks that show leave (Staff, Today, Rooms) read only this.

- [ ] **Step 1:** Zip `scratchpad/mock2/build2/project/*.dc.html` plus `canvas.json` into the zip; copy the facts, addenda and rulings into `wave2-facts.md`; write the README index (family, count, canvas page, owning task).
- [ ] **Step 2: Write the failing test** `TestLeaveIsOneRecord` in `api/internal/schedule/leave_test.go`: a leave approved in the schedule shows in the duty roster, and one entered through duty shows in the schedule.
- [ ] **Step 3:** Run it and see it fail ("two tables").
- [ ] **Step 4:** Implement the single leave source; delete `demoRoster`; the e2e demo reads the seed.
- [ ] **Step 5:** Run `go vet ./...`, `go test ./internal/... ./internal/app/`, `npx vitest run`, `npx svelte-check`, the full Playwright suite once. Expected: all green; record counts in the ledger. This is the baseline for every later task.
- [ ] **Step 6:** Restart the demo servers on 8350 and 5350. Commit.

### Task 1: App shell and sign in

**Boards:** Shell (38), Sign-in (12), Sign-up (6), Reset (5), Invite (7), Setup-checklist shell states are Task 8.
**Files:** Modify `web/src/routes/(app)/+layout.svelte`, `web/src/lib/nav.ts`, `nav.test.ts`, `web/src/routes/(auth)/*`, `web/src/lib/ui/` (Header, SideRail, BottomBar, ShiftChip, OfflineChip). Migration `0240_shell.sql` (per-user last hotel, invite use state) if the gap table needs it.

**Interfaces:**
- Produces: `<AppShell role device>` slots used by all later screens; `nav.ts` returns a menu for `(role, width)`; `offline` store (`queued`, `online`) used by Tasks 5 and 6.

- [ ] **Step 1:** Write the gap table in `docs/specs/wave2/shell.md` from the Shell and auth boards (states, roles, widths).
- [ ] **Step 2: Write failing tests:** `nav.test.ts` (menu per role and width: owner and manager five items, desk four, housekeeping phone bottom bar with Today, Issues, Lost and found, Menu); `shell.spec.ts` (rail at 744 and 1133, header at 390 shows the offline chip in place of the shift chip, right-to-left mirrors, session-expired and signed-out-on-shared-device states); `auth.spec.ts` (every sign-in, sign-up, reset and invite state, with no sideways scroll at 320).
- [ ] **Step 3:** Run them; see them fail (missing states).
- [ ] **Step 4:** Implement the shell, header controls and auth states; add messages.
- [ ] **Step 5:** Run unit, svelte-check, Playwright for shell and auth. Expected: green.
- [ ] **Step 6:** Look at each state at 1280, 744, 390 in Neo, as the role, beside the board; send screenshots; fix differences. Append the audit to `docs/ux-audit.md`. Commit.

### Task 2: Stay panel and New booking

**Boards:** Stay-* (20), New-booking (7). **Migrations** `0250` to `0259`.
**Files:** Modify the Stay panel component under `web/src/lib/stay/`, `api/internal/booking`, `api/internal/folio`; create `web/src/routes/(app)/bookings/new/`.

**Interfaces:**
- Consumes: shell slots (Task 1).
- Produces: `openStay(id)` and the panel footer chain (assign, pay, check in) that every list opens.

- [ ] **Step 1:** Gap table `docs/specs/wave2/stay.md` (tabs Booking and Money, states: loading, error, offline, no room, group, cancel with fee, change, move offer, money card, cash, extra, invoice error, paid, refund and refund by manager, registration).
- [ ] **Step 2: Write failing tests:** Go `TestChainStopsAtFailedPayment` (room assigned, payment fails: stay reads "room assigned, money not taken", next step is Take payment); `TestRefundAboveLimitNeedsManager`; Playwright journeys F3, F4, F5, F6 with the click budget helper (2, 2, 4, 2 clicks) and one spec per state group.
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run all suites for the area. **Step 6:** Neo check as Lan (front desk) at 1280, 744, 390; audit entry; commit.

### Task 3: Today and Calendar

**Boards:** Today-* (desk, hk, manager, owner, rev; about 55), Calendar (29). **Migrations** `0260` to `0269`.
**Files:** Modify `web/src/routes/(app)/today/`, `calendar/`; `api/internal/alerts`, `api/internal/workitems` (ranked list already exists), `api/internal/forecast` for the revenue strip.

- [ ] **Step 1:** Gap table `docs/specs/wave2/today-calendar.md`; list decisions each Today variant must show first (from `personas.md`).
- [ ] **Step 2: Write failing tests:** Playwright per role (desk, housekeeping, manager, owner, revenue): the first block on screen is the role's decision; empty, loading, error, offline, long-list, right-to-left; calendar states (block, clash, held, group, stop-sell, move confirm, filters, phone sheet, tablet panel, loading, empty). Unit test that the owner Today never lists a desk chore.
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run. **Step 6:** Neo check per role and width; commit.

### Task 4: Rooms, Issues, Lost and found, Inspection

**Boards:** Rooms (33), Issues (15), Lost (15), Inspection (10). **Migrations** `0270` to `0279`.

- [ ] **Step 1:** Gap table `docs/specs/wave2/rooms-issues.md`.
- [ ] **Step 2: Write failing tests:** Go `TestHousekeeperNeverSeesGuestContact`; `TestSecondSaveKeepsTypingAndNamesEditor` (Review Focus 4) for room status and issue edits; Playwright for manager Rooms (move panel, room panel, sick, limit, no plan, 360 view), phone Rooms states (all done, offline, refused sync, sent back, found, request, cleaning, guest in), Issues (hold, stop tonight, escalated, clash), Lost log and police, Inspection sheet and send back.
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run. **Step 6:** Neo check as Tuan (housekeeping) on phone and Mai (manager) on desktop; commit.

### Task 5: Inbox, Messages, Reviews, Risk, Reconfirm (and the offline queue)

**Boards:** Inbox (30), Messages (14), Reviews (12), Risk (10), Reconfirm (9). **Migrations** `0280` to `0289`.

**Interfaces:**
- Produces: `offline.queue(action)` with an idempotency key per action, applied once by the API (`Idempotency-Key` header stored in `idempotency_key` table).

- [ ] **Step 1:** Gap table `docs/specs/wave2/inbox.md`.
- [ ] **Step 2: Write failing tests:** Go `TestReplayedOfflineActionAppliesOnce` (Review Focus 1); `TestClaimBySecondSenderIsRefused`; Playwright for Inbox (claim, give, snooze, close, taken by other, wrote again, to manager, template edit, sending, error) and Reviews (reply, report, blocked private), Risk (ask to confirm, cancel dialog), Reconfirm (all 390 states).
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run. **Step 6:** Neo check; commit.

### Task 6: Guests, Guest profile, Group, Registration

**Boards:** Guests (13), Guest-profile (13), Group (15), Registration (16). **Migrations** `0290` to `0299`.

- [ ] **Step 1:** Gap table `docs/specs/wave2/guests.md`, including the country rules for Registration (Vietnam, India, Brazil, Mexico, Saudi Arabia, plus a pluggable default).
- [ ] **Step 2: Write failing tests:** Go `TestForgetGuestKeepsLegalRecords`, `TestMergeKeepsBothHistories`, `TestRegistrationRequiresNationalityBeforeSent` (a sent registration must have a nationality); Playwright per state (search, code search, forget on and off, merge, note, housekeeping task), group (upload errors, link expired, release item, revenue), registration per country.
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run. **Step 6:** Neo check; commit.

### Task 7: Money (Payments, Payouts, End of day, Invoices, Invoicing, Invoice print)

**Boards:** Payments (14), Payouts (9), End-of-day (15), Invoices (19), Invoicing (14), Invoice-print (2). **Migrations** `0300` to `0309`.

- [ ] **Step 1:** Gap table `docs/specs/wave2/money.md`; settle the tab order (Payments, End of day, Invoices) and update the Activity decision to match.
- [ ] **Step 2: Write failing tests:** Go `TestEndOfDayTotalsEqualPayments` (the Today total equals the Payments total for the same range); `TestCashCountDifferenceNeedsReason`; `TestInvoiceReissueKeepsOriginal`; Playwright for payment take, match, refund, expired, noaccess, takeover, reopen, invoice fix, refused, panel states.
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run. **Step 6:** Neo check as Lan and Mai; commit.

### Task 8: Setup (Checklist, Hotel rules, Branding, Staff, Connections, Sync log, Activity, Rate plans, Site content, Mini-site)

**Boards:** about 140. **Migrations** `0310` to `0329`.

- [ ] **Step 1:** Gap table `docs/specs/wave2/setup.md`.
- [ ] **Step 2: Write failing tests:** Go `TestManagerResponseNeverHasPay` (403 for pay, in Staff, roster and export); `TestRulesCountryNeedsVerifiedPack`; Playwright for every Setup page in loading, empty, error, no-access, panel and right-to-left states; Staff role-change, deactivate and sign-out dialogs; Connections steps 1 to 4 and not-updating.
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run. **Step 6:** Neo check as Mai (owner) at 1280, 744, 390; commit.

### Task 9: Guest pages (Book online, Manage booking, Mini-site)

**Boards:** Book (27), Manage (18), Mini-site guest states. **Migrations** `0330` to `0339`.

- [ ] **Step 1:** Gap table `docs/specs/wave2/guest-pages.md`.
- [ ] **Step 2: Write failing tests:** Playwright at 320, 390, 744 and 1280 in nine languages for each state (hold ended, last room gone, price lines with Tet, two rooms, seller link, card and transfer confirmation, offline); axe on each; Go `TestHoldExpiryReleasesInventoryOnce`.
- [ ] **Step 3:** Run, see fail. **Step 4:** Implement. **Step 5:** Run. **Step 6:** Neo check on a real phone width in two languages; commit.

### Task 10: Hardening and wave 1 refresh

- [ ] **Step 1: Write failing sweeps:** `states.spec.ts` and `navigation.spec.ts` list every wave 2 screen; a sweep checks 40% longer text, right-to-left, no sideways scroll at 320, 390, 744, and 44 px controls on phone and guest pages.
- [ ] **Step 2:** Run, fix each failure at its source; run axe on every screen state.
- [ ] **Step 3:** Update wave 1 boards that the shell changes (Reports, Prices, Team, Employee, Schedule, Extras, Promo) and republish their canvas.
- [ ] **Step 4:** Run the full Go, vitest, svelte-check and Playwright suites; run `npx @enmera/ai-design-check` on changed files; write the closing audit and the not-done list; request the whole-branch review.

---

## Order and merging

Task 0, then Task 1, then Tasks 2 to 9. After Task 1 and Task 2 land, Tasks 3 to 9 can build in parallel, each in its own worktree, because they touch different routes and own their migrations. Merge one unit at a time, run the full suites after each, and resolve hot files (`app.go`, `nav.ts`, `en.json`) by keeping both sides. Task 10 runs last.

## Decisions I made (reverse any)

1. The 638 boards stay on the canvases; a zip and an index go into the repo, not 638 loose files.
2. Where the facts file and a board disagree, the facts file wins and the board is fixed.
3. One leave record, owned by duty, read by schedule (Task 0).
4. Each unit writes its gap table first; the plan does not guess API signatures the boards do not fix.
5. Wave 1 board refresh is in Task 10, not in each unit.

## Open for you

- Sample numbers: Tet dates (5 to 9 Feb 2027) are fixed by the facts file; say if you want other markets' holidays in the demo.
- Native Vietnamese review of staff copy is still pending, so staff screens stay English.

## Open for you: long stay (proposed, not scheduled)

Long-term stay is not part of Wave 2. Research, the proposal and 17 audited boards are in `docs/research/long-stay-proposal.md`, `long-stay-facts.md`, `long-stay-codebase-fit.md` and `docs/mockups/index.html` (section Long stay). Build waits for these 13 decisions. The default is what the boards show.

| # | Decision | Default on the boards |
| --- | --- | --- |
| 1 | The tax rule for a stay over 30 nights, per country. **Decided by the owner on 2026-11-30:** seed it per country (research list, each row marked unverified until an accountant confirms), and let the owner or manager manage it | Seeded country rules, owner and manager edit |
| 2 | Who reads the meters. **Decided:** housekeeping, manager or owner (front desk does not) | A setting: which roles may record a reading |
| 3 | Who may waive a late fee. **Decided:** owner | A setting: which role may waive |
| 4 | Whether Revenue sees guest names on bills | No |
| 5 | Notice period and what a deposit covers | 30 days. Unpaid bills and damage |
| 6 | Move in and Move out, or Check in and Check out | Move in and Move out for long stays |
| 7 | Rent in advance or in arrears | Rent in advance, meters in arrears |
| 8 | Billing from the arrival day or by calendar month | All-in: from arrival. Itemized: calendar month |
| 9 | Whether stepped electricity prices are needed | Flat price now, steps later |
| 10 | One room per stay, or a company renting several | One room in the first release |
| 11 | Whether long stays appear on booking sites | Off in the first release |
| 12 | Card hold for the deposit, or bank transfer and cash first | Bank transfer or cash first |
| 13 | Price of a last part period (for example 2 nights after 3 full months) | Rent divided by 30 times the nights. Shown as "Not priced" until decided |

**Rule for all 13 (decided by the owner):** every long-stay rule is a setting, not code, because the product serves many countries and regions. Each hotel starts from a country pack (defaults for its market) and the owner or manager can change a value. Rules to make settings: minimum and maximum nights, deposit, cleaning fee and cadence, due timing, grace days, late fee, who waives it, notice days, part-period price, who reads meters, tariffs, tax rules by nights, billing basis. The boards must show where each rule is set.

Build order when approved: 10 slices in `long-stay-codebase-fit.md` section 7. Slice 1, lifting the 60 night limit, ships alone. Migrations start at 0330.
