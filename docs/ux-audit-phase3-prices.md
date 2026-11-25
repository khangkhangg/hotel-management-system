# UX audit, phase 3 prices (revenue)

Scope: the price grid with a side panel, price suggestions with guard rails, and the booking-site row with a Fix action. Journeys R2, R3, R4, R5. Pains RP2, RP3, RP4. Persona: Rita, revenue manager.

Screens: `/rates/grid` (Grid and Suggestions views) and `/channels` (status row on top). Screenshots are in `docs/audit-shots/phase3-prices/`.

## What was built

| Need | Where | How |
|---|---|---|
| Prices as a grid (R2, R4, RP3) | `web/src/routes/(app)/rates/grid/+page.svelte`, `web/src/lib/prices/grid.ts`, `GET/PUT /api/price-grid` in `api/internal/pricing/grid.go` | Rows are room types, columns are 14 nights. Drag, click, Shift and Ctrl select. The panel opens from "Edit prices" |
| Effect first | same page, panel | First line reads "4 nights x Deluxe: $120 to $140, +$120 revenue at current bookings" and updates as the price is typed |
| Suggestions with guard rails (R3, RP2) | same page, Suggestions view; `held`, `sold`, `floor`, `ceiling` added to `/api/price-suggestions` | Each line shows its reason and a "Held at your maximum $130" badge. "Apply the checked (n)" applies many. Limits are listed above the table |
| Channel row with Fix (R5, RP4) | `web/src/lib/prices/ChannelRow.svelte`, `GET /api/channel/status` in `api/internal/channels/status.go` | Shows the error text from the sync log and one Fix button chosen from the error (credentials, room matching, prices, try again) |

No migration was needed, so 0060 to 0069 are unused. The status comes from the existing `sync_log`.

## Four design questions

1. Value. Rita sets a weekend price in 4 steps and sees the money effect before saving, which she could not do on the old Rates screen. Suggestions can be applied in one go with the guard rails visible. A failed booking-site update names its cause and the screen that mends it.
2. Friendly. Plain words ("Held at your maximum $130", "Fix prices"). The panel says what is wrong when a price is beyond a limit and why Save is off. Error text is shown as the booking site wrote it, with a plain sentence saying changes are waiting.
3. Space. The grid scrolls inside its own box with a sticky name column and sticky dates, so the page never scrolls sideways. At 390 px the box shows 3 nights and scrolls. Suggestions are one line per run of nights, so a quiet month is a few lines.
4. Intuitive. Selection works like a sheet (drag, Shift, Ctrl). Touch users tap cells one by one. "Fri and Sat of Deluxe" selects weekends in one tap. One room type at a time, so one price never lands on rooms that sell at very different prices (this was found in Neo, see below).

## Seen in Neo and fixed

| Seen | Fix |
|---|---|
| Selecting "Fri and Sat" across all room types showed "-$520" because Suite sells at $300 and the price typed was $140 | Selection is now one room type at a time. Another row starts a new selection |
| Panel started with the old price filled in, so the effect read "$120 to $120, no change" | Panel starts empty and the first line asks for a price |
| Section heading and field label both said "Price per night" | Heading is "New price" |
| Table did not fill its box (empty column at the right) | Table is 100 percent wide |
| "1 nights" and "Nov 28 to Nov 28" in suggestion lines | Single-night lines read "Nov 28 · Deluxe (1 night)" |
| "no limit to no limit" in the limits line | "Suite: no minimum or maximum" |
| `tokens.test.ts` found literal `9rem`, `2px` and z-index numbers | New tokens `--price-name-col`, `--price-day-col`, `--layer-sticky`, `--layer-corner` |

## Rule table (docs/design-system.md, by number)

| Rule | Result |
|---|---|
| Form 3.6 Save bar names the action, shows saving, disabled only with a reason shown | Pass. "Save 4 nights"; when no price, the reason "Type a price to save." sits beside the button |
| Form 3.7 A change to prices shows its effect before saving | Pass. Effect line is first in the panel; suggestions show an effect line above the table |
| Form 3.8 Unsaved changes ask first | Pass. Panel uses `dirty` |
| Section 4.1 Lead with the one thing the role came to do | Pass. One primary button per view: "Edit prices" on the grid, "Apply the checked (n)" on Suggestions |
| Section 4.2 Shared components and layer 2 tokens | Pass. Button, Segmented, SidePanel, Section, DataTable, Checkbox, StatusBadge. New raw values only as tokens |
| Section 4.3 Label on every group, focus ring, name on every control | Pass. Every cell is a button with a full name ("Deluxe, Nov 27: $120, 5 of 12 sold"). Focus ring on cells and row names |
| Section 4.3 44 px touch target | Pass. Cells and row names are at least 44 px high (`--control-height`) |
| Section 4.4 Hotel currency, one money formatter | Pass. `formatMoney` through `plainMoney`; "$120", "$120.50", sign for change |
| Section 4.6 Logical CSS properties | Pass. `inline-size`, `inset-inline-start`, `border-inline-end` |
| Section 4.7 Headings name their subject, sentence case | Pass |
| Section 4.8 Say what a number is compared with | Pass. "$120 to $140", "at current bookings", "of 12 sold" |
| Section 4.9 Show the reason for every suggestion | Pass. Reason text on every line, plus the held badge |
| Section 4.12 Test at 375, 744, 1280 | Checked at 390 and 744 in Neo (iframes) and 1280 desktop. Not checked in right-to-left |
| Section 4.13 Labels survive 40 percent more length | Not tested for German or Finnish |
| Lists: group long lists, rows 40 or 52 px | Pass for suggestions (DataTable, 52 px rows) |
| 24 px between sections | Pass. `--gap-section` |
| Colour is not the only state | Pass. Selected cells have a border and `aria-pressed`; held and error states have words |
| No em dashes, plain words | Pass in new strings |
| Grids scroll inside their own box | Pass. `.scroll` box with sticky header and name column |

## Tests

- Go: `grid_test.go` (grid shape and sold rooms, edit keeps rules and holds limits, a limit holds a suggestion and says so), `status_test.go` (status and fix kind per error, clears after a good run, off, permission). Each rule was broken once and a test failed.
- Web unit: `web/src/lib/prices/grid.test.ts` (11 tests).
- Playwright: `web/e2e/prices-grid.spec.ts` (4 tests, with an axe check on the panel, suggestions and channels).

## Deferred, and why

- Arrow-key movement inside the grid. Cells are buttons and Tab and Enter work, but arrows do not.
- Percent change in the panel (for example +5 percent). One exact price per night only.
- Several channels in one table. The product has one connection per property, so the "row" is one row.
- A Playwright test for the error row. The e2e demo has no failing channel; the row is covered by the Go test and by Neo with a failing log line added to the demo database.
- Editing the minimum and maximum limits on the new screen. They are still edited on the old Price suggestions screen. The panel says so when a price is out of range.
- Nav entry: the screen is reached by URL under Rates (`/rates/grid`) because `nav.ts` was not to be changed.
