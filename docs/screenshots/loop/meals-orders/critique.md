# Meal orders (/meals/orders), roles Front desk, Manager, Owner (kitchen has no access)

Look in Neo at 390 and 1280 (no overflow). Seeded: 4 late dinner orders for today in rooms 109 to 112 and a Fish conflict in 111.

## Overall
Good triage screen: "Needs you" first, then the meals by time with status badges. The queue keeps stale items and the phone drops information.

## First impression
Heading "Meal orders", range chips, search, three selects, then a card "Needs you (6)". Right for a front desk person. The three selects wrap onto two rows at 1280 (the "All sources" select sits alone on a second row).

## Usability
Each need has one button "Open stay N". Repeated for the same stay (111 shows three times): acceptable, each is a different cause. Late orders list only the reason, no one says what to do. Items of a closed meal stayed in the queue (audit bug 3: confirmed by reading the server rule; the list code never looked at closed meals).

## Hierarchy
Needs you at the top, then a section per meal time with a table: Room, Guest, Dishes, Source, Status, Entered by. Badges are colour plus word (not colour only).

## Consistency
Shared tabs, Segmented, SearchBox, selects, DataTable, StatusBadge. Money in the hotel currency.

## Accessibility
Phone: all controls at least 44 px. Desktop: tab bar, range chips 36 px (compact rule); the room number buttons are 20 px high at 1280 (shared DataTable name button, whole row opens the panel).

## Words
"Needs you (6)" counts 5 items and one grouped line (the not-asked group), correct. Guest names are shown as typed.

## What works
Late marker with reason and who entered it; status words (Not asked, Allergy conflict); row opens a panel (cancel, swap dish); range chips Today, Tomorrow, 7 days.

## Findings
| # | Finding | Decision | Result |
| 1 | Closed meals stay in "Needs you" | FIX | Server drops allergy, late, room, occasion items of a closed meal; "not asked" stays only while one of the stay's meals is open. Go test TestNeedsYouDropsAMealThatIsClosed |
| 2 | No "Cancelled" status | SKIP | Not verified (audit says not tested); cancelled orders are removed from the list by design |
| 3 | Phone rows drop Source, price and Entered by | SKIP | Mobile list rule (main, one supporting line, status); detail panel has them |
| 4 | Tab bar shows "B" for Buy on a phone | SKIP here, report | Shared TabBar needs 4 x 6.5rem and scrolls inside its box; change touches a shared hot file, listed for the lead |
| 5 | Filter selects wrap to 2 rows | SKIP | Shared filter layout, no overflow |

## Element log
- Tabs Today, Orders, Dishes, Buy (Buy hidden for front desk) | ok, clipped at 390 (finding 4)
- Title "Meal orders" + date | ok
- Range Today, Tomorrow, 7 days | ok
- Search room, guest or dish | ok
- Selects meal times, statuses, sources | ok
- Needs you card: items with Open stay buttons, grouped not-asked line | ok, FIX 1
- Meal time sections with portions line | ok
- Table columns and Late, Not asked, Allergy conflict badges | ok
- Row panel (Cancel order with reason after cutoff, swap dish) | not opened in this pass
- Add meal from the stay panel (cutoff reason, effect line) | per audit ok
- Empty state | in code
- No access for kitchen, housekeeping, revenue | per audit ok

## After
Go suite for the package run (see PROGRESS). Visual: unchanged layout, shorter queue after a close.

## Round 2 (w8-s5), look-first pass
Seeded demo (HOTEL_DEMO=1) plus 4 stays with Lunch and Dinner orders and 3 extras. Roles: owner, manager, front desk, kitchen where they have access. Widths 390, 744, 1280, 320; vi and RTL on the main screens. No sideways page scroll at any width.

### Element log (round 2)
| element | purpose | finding | FIX/SKIP | fixed in |
|---|---|---|---|---|
| page tab bar (Today, Orders, Dishes, Buy) | switches Meals screens | at 390 and 320 the 4th tab (Buy) was cut off at the edge, 21 px wide links at 320 | FIX | TabBar: 5 rem per tab, wrap as links at 320, links 44 px wide |
| room button in each row (158, 159) | opens the order panel | 25 px wide on phone and tablet | FIX | DataTable: row opener at least 44 px wide under 1024 px |
| "Needs you" card | allergy list with Open stay buttons | a stray divider under the last button | FIX | last list row has no divider |
| filters (meal times, statuses, sources), search | narrow the list | fine, wrap tidily at 390 | OK | |
| row side panel with Cancel dish, Open stay, Mark served, No-show | act on one order | fine | OK | |
| Needs you keeps closed meals (audit bug 3) | | needs a server change | SKIP | listed in the final report |

### Neo pass
Sweep as above for owner, manager, front desk: clean. RTL (dir=rtl forced) mirrors filters and rows. Kitchen opens the page with its own no-access message.
