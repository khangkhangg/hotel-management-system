# Wave 2 Task 8: Setup gap table

Boards are the Setup family of the wave 2 canvas (about 250 files at 3 widths). This table lists each family against what the app has today. Only the rows marked Done were built in this pass.

| Family (boards) | Route today | Gap | State |
| --- | --- | --- | --- |
| Rates screen: night panel, Set rates panel (Rates journeys R4, R6, R8) | `prices/rates` | Minimum stay for one night, minimum stay and Closed for sale for a block of nights | Done |
| Staff pay never reaches a manager (Staff, roster, export) | `/api/staff/{id}/pay` | No pay figure existed. Added owner-only get and set (403 for others). The Staff list, schedule and exports carry no pay field | Done (API) |
| Setup checklist (11) | `setup` | Loading, error, manager and no-access states already work. Added the all-done line. The boards also group rows into steps with a "What is set" column and a step panel, which needs a grouping decision (see below) | Done: 3 steps (before your first booking, to sell online, optional), a "What is set" column and a step panel |
| Hotel rules (22) | none | No page. Needs country pack, cutoff, late, VAT, ask and request panels; `TestRulesCountryNeedsVerifiedPack` | Open: needs a new API and tables, and the pack list is a product decision |
| Branding (9) | `setup/branding` | Colour and logo panels, too-light colour warning, loading, error, no-access | Done: colour and logo forms open in side panels and Save closes the colour panel. Warning, loading, error and no-access already worked |
| Staff (14) | `setup/staff` | Role change panel added (owner and manager; owner rows are fixed). Deactivate and sign-out dialogs, manager invite, empty, error, loading already worked | Done (role change); phone, right-to-left, long name and German length sweep at 320 and 390 over list, invite panel, role panel and deactivate dialog, no code change needed (11cc6ae) |
| Connections (17) | `setup/channels` | Connect steps 1 to 4, access failed, match, not updating, revenue | Open: not reached in this pass |
| Sync log (7) | `setup/sync-log` | Empty, error, loading work. Boards show a table (time, site, what, why, status), filters, a row panel and "Send again". `sync_log` holds only status, message and time, so site, why and retry need new columns and an endpoint | Open: needs API |
| Activity (14) | `setup/activity` | Filters, detail panel, manager view, error, no-access | Open: not reached in this pass |
| Rate plans (18) | `prices/plans`, `setup/chain-plans` | Chain plans, contract, stop dialog, phone and tablet layouts | Done in part: a plan opens a contract panel (cancellation, fee, meals) with Add to this property. Open: stop dialog, because the API has no way to stop a chain plan |
| Site content (12) | `setup/site-content` | Languages, photos, draft and edit panels, right-to-left | Done in part: removing a photo asks first in a dialog that names the effect. Languages, draft note and right-to-left text already worked. Edit panels not built |
| Mini-site (10) | `booking-site` | Owner view, legal and photo panels, machine draft, footer, right-to-left | Done in part: the owner opens the live booking site from the screen. Open: legal and photo panels, machine draft and footer, because they need new API fields |
| Setup checklist (11) | `setup` | Loading, error, manager and no-access states already work. Added the all-done line. The boards also group rows into steps with a "What is set" column and a step panel, which needs a grouping decision (see below) | Open: grouped rows and step panel not built |
| Hotel rules (22) | `setup/rules` | New owner-only page and `GET/PUT /api/rules` over table `hotel_rules` (tenant columns, FORCE RLS, RLS test). Country pack and VAT done: only Vietnam is verified, other listed countries (IN, BR, MX, SA) are refused with 422 (`TestRulesCountryNeedsVerifiedPack`). Ruling: option A. Cutoff and late fee stay on the Check-out rules page, linked from here. Open: the ask and request panels | Done (country, VAT); ask and request panels open |
| Branding (9) | `setup/branding` | Colour and logo panels, too-light colour warning, loading, error, no-access | Open: not reached in this pass |
| Staff (14) | `setup/staff` | Role change panel added (owner and manager; owner rows are fixed). Deactivate and sign-out dialogs, manager invite, empty, error, loading already worked | Done (role change); phone, right-to-left, long name and German length sweep at 320 and 390 over list, invite panel, role panel and deactivate dialog, no code change needed (11cc6ae) |
| Connections (17) | `setup/channels` | Steps 1 to 4, test, match, access failed and not updating (status row with fix) already worked. Added the "n of 4 steps done" line. The boards' per-step panels are not built | Done (progress line); steps 2 to 4 open in side panels from a step list with Done or To do (ebe8b1f). Ruling: step 1 stays on the page and steps 2 to 4 open in panels - step 1 is the choice that the rest depends on, and panels follow the form rule in design-system.md - cost if wrong: one more click per step for owners who liked the long page |
| Sync log (7) | `setup/sync-log` | Table (time, site, what, why, status), All and Needs you filter, row panel, Send again for failed lines. `sync_log` gained `channel` and `reason` (migration 0315); `POST /api/channel/log/again?id=` re-runs the sync for a failed line (404 other hotel, 409 not failed). Ruling: option A. Sync log tab: owner and manager see it as well as revenue (3e2abc4); the API already allowed all three through channels.manage. Ruling: front desk and housekeeping stay out - they cannot fix a failed sync - cost if wrong: one more permission line | Done |
| Activity (14) | `setup/activity` | Filters, manager view, error and no-access already worked. Added the row panel (who, role, when, what changed, reason, device, place, address, trace). The panel shows nothing the list API did not already return, so no role sees more than before | Done |
| Rate plans (18) | `prices/plans`, `setup/chain-plans` | Chain plans, contract, stop dialog, phone and tablet layouts | Open: not reached in this pass |
| Site content (12) | `setup/site-content` | Languages, photos, draft and edit panels, right-to-left | Open: not reached in this pass |
| Mini-site (10) | `booking-site` | Owner view, legal and photo panels, machine draft, footer, right-to-left | Open: not reached in this pass |

Ruling: role change opens in a side panel, not a dialog - a form with one field belongs in a panel under `design-system.md` (Form rule 1) and dialogs are for decisions only.

Migrations used: `0310_staff_pay.sql`, `0315_sync_log_detail.sql`, `0316_hotel_rules.sql`.

## Options for the open product decisions

Ruling: Setup checklist uses option B with required rows rooms, prices and staff (first booking), payments and site (selling online), and automations optional - the spec recommends B and the owner has not answered.

Setup checklist grouping. Option A keeps 6 flat rows. Option B groups them into the boards' steps (before your first booking, to sell online, optional). Recommendation: B, because the boards count progress per step, but it needs the owner to confirm which rows are required.

Sync log detail. Option A adds `channel`, `reason` and `payload` columns to `sync_log` and a "send again" endpoint. Option B keeps the free-text message and parses it. Recommendation: A, because parsing text breaks when messages change.

Hotel rules country pack. Option A ships one verified pack (Vietnam) and blocks other countries until verified (`TestRulesCountryNeedsVerifiedPack`). Option B ships all packs as drafts. Recommendation: A.
