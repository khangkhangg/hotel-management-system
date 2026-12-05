# Buy (/meals/buy), roles Kitchen, Manager, Owner (front desk has no access)

Look in Neo at 390 and 1280 (no overflow), list, Pick dates, Record purchase panel. Seeded 48 portions over 7 days.

## Overall
Useful market list: need, on shelf, buy, cost, total. It explains too little about why Buy is bigger than Need.

## First impression
Title, three actions (Print, Share, dark Record purchase), range switch, then "Expected total 3,600,000" in bold. Right: the cook cares about the total and the list.

## Usability
Shelf stock can be typed (audit said no way: wrong, the field exists and is named "Ingredient on shelf, kg"). Buy rounds up to pack size with no explanation (confirmed). Record purchase Save was off with no reason when no buyer was picked (confirmed, Avoid 11).

## Hierarchy
Good on desktop: sticky-less but short. On a phone each ingredient becomes a card of 4 lines (name and buy amount, grade, shelf field, cost); long (9 items about 1,800 px) but scannable. Need is hidden on a phone (column priority extra); the Buy amount has no label on the phone. Row tap opens the line detail with "Need x, buy y".

## Consistency
Shared DataTable, Segmented, SidePanel, Field, Button. Money in hotel currency, right aligned.

## Accessibility
Phone: all controls 44 px. Desktop: range switch 36 px (compact rule). Shelf fields have names with the ingredient and unit.

## Words
"Need", "Buy", "On shelf" are plain. Record purchase paid fields show raw digits (200000) without separators: SKIP, number input.

## What works
Total, covers line ("Covers 48 of 48 portions"), grade badges, Share, held lines and approval states in code.

## Findings
| # | Finding | Decision | Result |
| 1 | Pack rounding unexplained | FIX | Muted line under the total: "Buy is rounded up to whole packs, so it can be more than Need." Test added |
| 2 | Record purchase Save off with no reason | FIX | "Pick who bought to save." beside Save until a buyer is chosen. Test added |
| 3 | Expected total 787,500 vs dish cost for 2 portions | SKIP | Audit compares different things (pack purchase vs cost per portion); explained by finding 1 |
| 4 | On shelf has no way to fill | SKIP | Wrong, the field exists on every row |
| 5 | Phone hides Need and Buy has no label | SKIP | Shared DataTable priority rule; the tap detail shows both and finding 1 names the relation |
| 6 | Paid fields show raw digits | SKIP | Number input; formatting needs a shared money input |

## Element log
- Title Buy | ok
- Print, Share, Record purchase buttons | ok (Share copies the list, toast "Buy list copied")
- Range segmented Next 7 days, Pick dates | ok; Pick dates opens two date fields and Show
- Covers line, Expected total, pack note | FIX 1
- Table Ingredient, Grade badge, Need, On shelf field, Buy, Cost | ok; sorted by name
- Row name button | opens line detail (price per unit, pack, used in) | not opened in this pass
- Record purchase side panel: Bought by (Hoa, Minh), per line checkbox, bought amount, paid, receipt photo, total paid, Cancel, Save purchase | FIX 2
- Empty state "Nothing to buy" | in code
- Approval states (waiting, rejected, approved, send) | in code, not triggered here
- No access for front desk | per audit ok

## After
Neo at 390: note shows under the total, no overflow, controls at least 44 px. vitest buy, record purchase, tokens green.

## Round 2 (w8-s5), look-first pass
Seeded demo (HOTEL_DEMO=1) plus 4 stays with Lunch and Dinner orders and 3 extras. Roles: owner, manager, front desk, kitchen where they have access. Widths 390, 744, 1280, 320; vi and RTL on the main screens. No sideways page scroll at any width.

### Element log (round 2)
| element | purpose | finding | FIX/SKIP | fixed in |
|---|---|---|---|---|
| page tab bar (Today, Orders, Dishes, Buy) | switches Meals screens | at 390 and 320 the 4th tab (Buy) was cut off at the edge, 21 px wide links at 320 | FIX | TabBar: 5 rem per tab, wrap as links at 320, links 44 px wide |
| "On shelf" box | stock already held | empty box, no hint | FIX | placeholder 0 |
| Need column on a phone | what the kitchen needs | hidden under 640 px, Buy shows the rounded pack | SKIP | design choice, the line under the total explains rounding |
| Print / Share / Record purchase | list actions | fine, wrap tidily at 390 | OK | |

### Neo pass
Sweep as above for owner, manager, kitchen: clean. "On shelf" shows the 0 hint.
