# Per-room calendar import (G4)

## Spec finding
No spec names "G4 per-room import" for channels (`G4` in `docs/journeys.md` is the Inbox adapters row). The API already does the work: `POST /api/channel/ical-imports` takes `roomId` (migration 0780) and the list returns `roomNumber`. Only the screen is missing: `IcalImport.svelte` can pick a room type only.

## Ruling (smallest version)
- An iCal feed carries only booked nights. So "import rooms, rates, calendar" is ruled as calendar only. Rooms and rates come from a channel connection, not from iCal.
- No new endpoint, no migration. The existing screen at `/setup/channels` gets a "Link to" choice: a whole room type, or one single room of it.
- Rooms listed in the choice come from `/api/channel/ical` (already loaded by the page).

## Screen
Section "Calendars from booking sites" on `/setup/channels`.
- Choice "Link to": one group per room type holding "Any room of <type>" and one option per room ("Room 101, <type>"). Types with one room show one option only.
- List rows name the target: "Room 101, <type>" or the type name.
- Names and links wrap, never push the page sideways. Layout uses logical properties, so right-to-left works.

## States
| State | Behaviour |
|---|---|
| Loading | "Loading calendars" until the first read ends |
| Empty | "No calendars yet" with the reason to add one |
| Error | Alert with the server text, form still usable |
| No access | 403 shows "You cannot open calendar imports", no form |
| Phone 390 / 1280 | one column, no sideways scroll |
| Long names | wrap |
| Right-to-left | `dir="rtl"` page has no sideways scroll |

## Not built
Rates and rooms import; editing a link's target after creation (remove and add again); showing which nights closed.

## Tests
- vitest: target list and value parsing, component states.
- Playwright journey: add a calendar for one room, see it listed by room, axe, no sideways scroll at 390 and 1280, right to left.
