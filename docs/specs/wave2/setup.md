# Wave 2 Task 8: Setup gap table

Boards are the Setup family of the wave 2 canvas (about 250 files at 3 widths). This table lists each family against what the app has today. Only the rows marked Done were built in this pass.

| Family (boards) | Route today | Gap | State |
| --- | --- | --- | --- |
| Rates screen: night panel, Set rates panel (Rates journeys R4, R6, R8) | `prices/rates` | Minimum stay for one night, minimum stay and Closed for sale for a block of nights | Done |
| Staff pay never reaches a manager (Staff, roster, export) | `/api/staff/{id}/pay` | No pay figure existed. Added owner-only get and set (403 for others). The Staff list, schedule and exports carry no pay field | Done (API) |
| Setup checklist (11) | `setup` | Loading, error, no-access, all-done and manager states; step panel | Open |
| Hotel rules (22) | none | No page. Needs country pack, cutoff, late, VAT, ask and request panels; `TestRulesCountryNeedsVerifiedPack` | Open |
| Branding (9) | `setup/branding` | Colour and logo panels, too-light colour warning, loading, error, no-access | Open |
| Staff (14) | `setup/staff` | Role change, deactivate and sign-out dialogs; manager invite; empty, error, loading | Open |
| Connections (17) | `setup/channels` | Connect steps 1 to 4, access failed, match, not updating, revenue | Open |
| Sync log (7) | `setup/sync-log` | Empty, failed, unmatched, panel states | Open |
| Activity (14) | `setup/activity` | Filters, detail panel, manager view, error, no-access | Open |
| Rate plans (18) | `prices/plans`, `setup/chain-plans` | Chain plans, contract, stop dialog, phone and tablet layouts | Open |
| Site content (12) | `setup/site-content` | Languages, photos, draft and edit panels, right-to-left | Open |
| Mini-site (10) | `booking-site` | Owner view, legal and photo panels, machine draft, footer, right-to-left | Open |

Migrations used: `0310_staff_pay.sql`.
