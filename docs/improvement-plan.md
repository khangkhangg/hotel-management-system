# Improvement plan: from 30 screens to a hotel day

Status: proposal, 2026-11-25. Inputs: `docs/target-model.md` (what we build), `docs/journeys.md` (what a person does, with pain points and click budgets), `docs/mockups/` (what it looks like), `docs/research/` (why). This is a large change. The plan keeps the product shippable after every phase.

## 1. Goal and how we know we got there

Goal: a small hotel's day runs from one Today screen, one Stay panel and the Calendar, with a job finished inside its click budget.

Measures (all in tests, not opinions):

| Measure | Today | After phase 2 | After phase 6 |
| --- | --- | --- | --- |
| Check in, room to give and money to take (F3, F4) | 5 to 6 clicks | 2 | 2 |
| Walk-in (F5) | 10 to 14 | 4 | 4 |
| Find a booking by name or phone (F6) | 3 | 2 | 2 |
| Screens a front desk person opens to start the shift (F1) | 4 | 1 | 1 |
| Screens in the owner and manager menus | 23 to 26 | 23 to 26 | 5 |
| Housekeeping jobs possible on a phone without signal (H7) | no | partly | yes |
| Journeys with an end-to-end test that fails over budget | 0 of about 60 | 15 | 40 |

## 2. Ground rules for every phase

1. **A journey comes first.** Each task names the journey IDs it serves and the click budget. The end-to-end test with the budget assertion is written first and must fail first.
2. **Strict TDD** for code: test first, watch it fail, mutation-check key rules (already the project rule).
3. **Look in Neo as the persona** with real data before a screen counts as done: the role signed in, the mockup beside it, the four design questions, the design-system rule table, ai-design-check and a copy review. Phone and tablet checked by eye, not skipped. The audit skill stays the gate.
4. **Strangler, not rewrite.** New screens are built beside the old ones, the role's home is switched when the new one passes its journeys, then the old screen is deleted. No phase leaves two homes for one job.
5. **A demo hotel with data.** One seed with messages, payments, in-house guests, dirty rooms, channels, reviews, so every screen is judged populated.
6. **Nothing is pushed or merged without your say-so.** Each phase ends as a branch with a summary.

## 3. Phases

Sizes: S about 2 to 3 days of work, M about a week, L two weeks or more. Counts are for one builder working with tests and Neo checks; the build is sequential because later phases use earlier parts.

### Phase 0: agree the target (this week, no code)

Review `target-model.md`, `journeys.md` and the mockups with you. Decide the open questions in section 5. Output: a signed-off target and the order below.

### Phase 1: foundations that make every later screen cheap (M)

| Task | Journeys | Pain points |
| --- | --- | --- |
| Global search: `GET /api/search?q=` over guests, bookings, rooms; header box; `/` shortcut; open the Stay panel by id | F6 | FP2 |
| Stay panel as one component, opened by id from anywhere (calendar, Arrivals, Guests, Messages, Payments, alerts); footer button that follows the stay and chains assign, pay, check in | F2, F3, F4, F9 | FP1, FP10 |
| Undo toast for cancel, no-show, move, room status, refund request (a short server-side reversal window where needed) | F7, F12, F13 | FP8 |
| Pattern rule enforced: details in the side panel, decisions in a dialog; remove the inline `<details>` forms | all | XP3 |
| Journey test harness: a helper that counts clicks and asserts a budget; first tests for F2, F3, F4, F6 | X3 | XP1 |
| Demo hotel seed with populated states | all | XP2 |
| Keyboard: `/`, `n`, `Esc`, `Ctrl+Enter`, `?` help sheet | F5, F6 | |

Exit: F3, F4, F6 pass their budgets in e2e. The old Arrivals and Guests still work.

### Phase 2: Today and the phone (L)

| Task | Journeys | Pain points |
| --- | --- | --- |
| Today for front desk, then manager, then owner (reusing Arrivals logic, alerts, payments owed); row actions finish in one click | F1, F2, F9, M1, M2, O1 | FP3, MP1 |
| One-step walk-in ("Book and check in") with automatic room type and price | F5 | FP4 |
| Housekeeping: My rooms on a phone (assignment UI over the existing `assigned_to`), arrival-first order, one-tap states, report a problem in two taps with a photo | H1 to H4 | HP1, HP4, HP5 |
| Manager: assign or send a room to a person from Today and from a Rooms board | M3, M5 | MP2 |
| Tablet and phone layouts for Today and the Stay panel (day list on tablet instead of drag) | F7 | FP11 |

Exit: each role's home is Today (or My rooms). Overview and Arrivals are removed from the menus and then deleted.

### Phase 3: money and prices as places to work (M to L)

| Task | Journeys | Pain points |
| --- | --- | --- |
| End of day: per-method totals, who took what, counted cash against expected, close and lock; manager review and approve | F14, M6 | FP5, MP6 |
| Late check-out action with fee preview; cancel with fee preview in the panel menu | F10, F12 | FP7 |
| Prices rates grid with selection and side-panel edit, effect line first | R2, R4 | RP3 |
| Suggestions with guard rails (min and max) and "apply the checked" | R3 | RP2 |
| Channel row shows the error and a Fix action | R5 | RP4 |

Exit: a front desk day can be closed in the app; Rita changes a weekend in three clicks.

### Phase 4: Inbox and automation (L)

| Task | Journeys | Pain points |
| --- | --- | --- |
| Inbox: guest messages, reviews, alerts needing a reply, with templates; Create issue and Offer refund inside a thread | F11, M4 | FP6, MP3 |
| Switchable automatic actions: no-show after the cut-off, room-ready message, review request after check-out; every one shows in the stay history and can be undone | F13, O1 | OP4 |
| Housekeeping offline cache with queued taps; do-not-disturb, refused service, inspection checklist | H3, H5, H7 | HP2, HP3 |
| Guest: change-dates request that becomes a desk task; one-tap star review email | G2, G5 | GP2, GP4 |

Exit: a guest message, a no-show and a review request each happen with no menu hunting.

### Phase 5: compliance and reports (L, needs outside parties)

| Task | Journeys | Pain points |
| --- | --- | --- |
| Guest registration with passport capture, stay registration record and export for the local police registration; online check-in for the guest | F15, G3 | FP9, GP1 |
| VAT e-invoice through a provider, printed invoice, reprint | O2 | OP5 |
| Weekly numbers: occupancy, ADR, RevPAR, pickup for 14 nights; exports | M7 | MP5 |

Exit: a foreign guest can be registered and a tax invoice issued. Needs your decision on the provider and on the registration format (section 5).

### Phase 6: merge the navigation (M)

Prices (tabs), Setup (checklist with progress, Staff and Activity inside), Inbox, Money, Rooms. Menus of four or five items per role. A language pass with a glossary. Delete the merged screens.

| Task | Journeys | Pain points |
| --- | --- | --- |
| Prices with tabs; Setup checklist and sample data | O5, O6, X1 | OP1, OP2, OP3, RP1 |
| Menus per role; remove old screens | all | OP1, MP4 |
| Glossary and wording | all | XP4 |

Exit: owner and manager have five menu items. The route list has no orphan screens.

### Phase 7: hardening (S to M)

Every journey has a test; phone and tablet checked by eye for each role; accessibility and performance pass; empty, loading and error states from `mockups/shared/states.html` everywhere; a pass of all nine languages.

### Phase 8: later (not scheduled)

Derived rates and packages, split folios and city ledger, group blocks with a rooming list, door-lock integration, Zalo and WhatsApp channels, a native mobile app, forecast and pickup.

## 4. Order and dependencies

```
0 agree  ->  1 foundations  ->  2 Today and phone  ->  3 money and prices
                                        |                      |
                                        v                      v
                                4 Inbox and automation  ->  6 merge navigation  ->  7 hardening
                                5 compliance (parallel with 3 and 4, needs decisions)
```

Phase 1 is the gate: search, the Stay panel and the click-budget tests are used by everything after it.

## 5. Decisions needed from you

1. Is Today the right home for all three of front desk, manager and owner, or does the owner keep a reporting home?
2. Zalo and WhatsApp in Phase 4 or Phase 8?
3. VAT e-invoice: which provider? Local registration format: which authority and file?
4. Housekeeping offline: a progressive web app is enough, or is a native app a requirement?
5. Do we remove the old screens as soon as each is replaced, or keep them behind a flag for one release?
6. Is a demo hotel seed for client demos acceptable to ship in the product?

### Decisions taken on 2026-11-27 (the owner asked for best decisions, reverse any of them)

1. Today is the home for front desk, manager and owner. The owner reaches Overview from More.
2. Zalo and WhatsApp stay in Phase 8.
3. VAT e-invoice: the app keeps a provider-neutral interface and one manual provider (staff issue the legal invoice in VNPT, Viettel or MISA and record its number and series). A real adapter is added when the hotel picks a provider and has credentials. Registration: the Vietnamese temporary residence declaration of foreign guests, as a stay registration record and a CSV export.
4. Housekeeping offline: a progressive web app is enough.
5. Old screens are removed when the new one passes its journeys (done in Phase 6).
6. The demo hotel seed ships behind HOTEL_DEMO only, never on by default.
7. Staff screens stay English until a native Vietnamese reviewer checks a translation; guest pages stay in nine languages.

## 6. Risks

| Risk | Effect | Mitigation |
| --- | --- | --- |
| Scope: this is most of the front end | The work drags and the app is in between | Strangler approach, one home switched per phase, each phase shippable |
| The Stay panel chain hides a failure (payment fails after the room is assigned) | Half-done state | Each step reports its own result; the footer button shows the next step, never a hidden retry |
| Automatic actions surprise staff | Loss of trust | Every automation is switchable, shown in the history, and undoable |
| Compliance needs outside parties | Phase 5 slips | Start the provider and format decisions in phase 0 |
| Pixel polish returns as the main work | Same unhappiness | The gate is the journey test, not the screenshot |
| Test data has no messages, channels or payments | Unseen bugs in populated states | Demo seed in phase 1 |

## 7. What does not change

The API shape and the data model stay; Phase 1 adds a search route and an undo window, Phase 3 an end-of-day table and `taken_by` use, Phase 5 registration and invoice records. The design tokens and shared components stay. The existing audit, accessibility and token tests stay. Every old screen keeps working until the new one that replaces it passes its journeys.

## 8. Progress (2026-11-25)

| Phase | Done | Not done |
| --- | --- | --- |
| 1 Foundations | Global search (`/`), chained Stay panel footer, Undo for cancel, no-show, stay change and waiting refund, click-budget helper with journeys F3, F4, F5, F6, F7, F11b, F12, M3, demo hotel (`docs/demo-hotel.md`), design audits rounds 6 to 8 | Pattern rule (inline `<details>` forms still exist), keyboard help sheet and `n`, Undo for room status on the Rooms screen (exists), Undo for a calendar move (exists) |
| 2 Today and the phone | Today for the front desk, manager and owner (home after sign-in; decisions first for manager and owner), calendar board first, one-step walk-in, wrong arrival badge fixed, rooms screen without duplicates, assign a room to a housekeeper, housekeeper sees own rooms first | Tablet day list, housekeeping photo report, deleting the Arrivals and Overview screens (both still reachable from the menu), a manager-specific Today (stuck items, rooms and people) |

## E-invoice providers (2026-11-27)

Decision: each property chooses Manual, SePay eInvoice or Custom endpoint in Setup, E-invoicing (owner only). Secrets are sealed with SECRETS_KEY. More providers are one adapter each: implement Issue, Void and Check in api/internal/invoices and add a kind in providers.go. Country rules stay pluggable (goal: build for many markets, not only Vietnam).
