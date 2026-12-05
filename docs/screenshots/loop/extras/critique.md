# Extras (/extras), roles Owner, Manager (edit), Front desk (read only)

Look in Neo at 390 and 1280 (no overflow), tabs Packages and extras, edit panel. Seeded 2 extras (Airport pickup with cost, Spa massage with no cost). Room offers and Seller packages tabs not opened in this pass (second pass).

## Overall
Rich screen: header line with period and result, tabs, packages table, two stat tiles, one nudge, extras list. Packages (meals) come before extras, so the thing the title names sits at the bottom of the page.

## First impression
Eye goes to the dark "Add extra" button and the one-line summary. The 6-row packages table then dominates. The "Extras (n)" list the front desk came for is below the fold at 1280.

## Usability
Owner and manager add, edit, switch on or off. The edit panel shows the effect before saving ("Folio lines already added keep their price."). Unknown cost showed "Margin 100%" and "0 cost, 100%" (audit bug 4: confirmed in the code, cost 0 was read as known). The nudge printed raw source keys and a lowercased extra name (bug 5: confirmed; "acme_travel"). On a phone each row was 150 px with a lone "..." line (bug 6: confirmed, and it hits every DataTable that has a hidden-label actions column).

## Hierarchy
Heading, summary, tab switch, section card per list. Tiles Revenue and You keep have no period of their own (the period is in the summary line above); acceptable.

## Consistency
Shared Segmented, DataTable, SidePanel, Section, StatTile, MoreMenu. Money shortened (450k, 12.4m) consistently; the edit field shows raw digits.

## Accessibility
Phone controls all at least 44 px (measured 0 small). Desktop name buttons are 20 px inside 52 px rows (whole row opens, shared DataTable), actions button 36 px (compact rule).

## Words
Nudge now reads "acme_travel guests buy extras on 0% of stays, Direct guests on 11%." Channel names stay as typed (a channel called acme_travel is the data). "Cost not set, so no margin." replaces the fake margin.

## What works
Effect before you save, sold lines keep price, per-seller price fields with "Not sold here", empty state with one button and text.

## Findings
| # | Finding | Decision | Result |
| 1 | Margin 100% when cost is empty | FIX | List shows "Not set" and no margin; form says "Cost not set, so no margin." Test added. Limit: the server stores cost 0 for unset, so a truly free extra also reads "Not set" |
| 2 | Nudge raw source key, lowercased extra name | FIX | sourceName() and the extra name as written. Test added. The button still goes to Reports |
| 3 | Phone rows 150 px with lone "..." | FIX | DataTable: row action sits on the first line, empty detail cells are hidden. Rows are now 97 px (69 px with no detail). Test added in ui.test.ts |
| 4 | Offer button goes to Reports, not to an offer form | SKIP | Needs a prefilled room offer flow; reported to the lead |
| 5 | "Switched off" marker missing on phone | SKIP | The off word is in the detail cell, which is empty for live extras and shown for off ones; not reproduced with the seeded extras, check in pass 2 with a switched-off extra |
| 6 | Packages before extras | SKIP | Order is a design decision for the owner |
| 7 | Raw digits in price fields | SKIP | Shared number field |
| 8 | Front desk has no Add extra | SKIP | Role rule in the persona table is about selling on a stay, which exists on the stay panel |
| 9 | 22 small controls at 744 | SKIP | Compact tablet table rule; row is the target |

## Element log
- Title, summary line with period and kept amount | ok
- Add extra (owner, manager) | ok
- Tabs Packages and extras, Room offers, Seller packages | ok (wraps to 2 lines on a phone)
- Packages card: count, New package, table Package, Category, Price, Cost, Margin, row menu | ok
- Row menu "..." (edit, switch off, copy) | not opened this pass
- Tiles Revenue, You keep with percent | ok
- Nudge text and button | FIX 2
- Extras card: count, Find an extra, table Extra, Base price, Other prices, Cost, Margin, Sold, Revenue, actions | FIX 1 and 3
- Empty state "No extras yet" + Add an extra | ok
- Edit panel: Price, Cost to you, margin or no-margin line, Prices by seller (5 sellers, Not sold here boxes), Effect before you save, Cancel, Save | FIX 1
- Add extra panel (same plus Name, kind, unit) | same layout, not shown again
- Room offers and Seller packages tabs | pass 2

## After
Neo at 390: rows 97 and 69 px, 0 controls under 44 px, nudge text fixed, no overflow. Edit panel at 1280 shows "Cost not set, so no margin."

## Round 2 (w8-s5), look-first pass
Seeded demo (HOTEL_DEMO=1) plus 4 stays with Lunch and Dinner orders and 3 extras. Roles: owner, manager, front desk, kitchen where they have access. Widths 390, 744, 1280, 320; vi and RTL on the main screens. No sideways page scroll at any width.

### Element log (round 2)
| element | purpose | finding | FIX/SKIP | fixed in |
|---|---|---|---|---|
| page tab bar (Today, Orders, Dishes, Buy) | switches Meals screens | at 390 and 320 the 4th tab (Buy) was cut off at the edge, 21 px wide links at 320 | FIX | TabBar: 5 rem per tab, wrap as links at 320, links 44 px wide |
| two stat tiles (Revenue, You keep) | totals | repeated the header sentence, empty space at 1280 | FIX | tiles removed |
| nudge "acme_travel guests buy extras..." | where to push extras | raw channel key shown | FIX | key reads "Acme travel" |
| nudge button "Offer ... to guests" | | led to the reports page, no place to make an offer | FIX | button cut |
| Extras table headers and "Not set" cost | | "Base price", "Other prices" and "Not set" broke into two lines at 1280 | FIX | DataTable: end-aligned cells stay on one line from 640 px |
| row menu (three dots) | switch on or off | opens above the row, shows its item, closes with Esc, not clipped at 390 | OK | |
| Add extra panel | create an extra | fine, Esc asks to discard, margin shows 56% with cost | OK | |
| tab labels at 390 | | "Packages and extras" wraps to two lines | SKIP | text fits, no clipping |
| prices typed as 450000 | | no thousands separators in the box | SKIP | needs a shared money input, listed in the report |

### Neo pass (w8-s5.localhost:5815, CDP width emulation 320/390/744/1280, HOTEL_DEMO=1)
| element | purpose | finding | FIX/SKIP | fixed in |
|---|---|---|---|---|
| tab "Packages and extras" | first tab | wrapped to two lines at 390 | FIX | tab now reads "Extras" (en) |
| price, cost, seller price, room and guest price boxes | money | 450000 without separators, no currency mark | FIX | shared liveAmount, groupedAmount and currencySymbol; also in package, offer, purchase and ingredient forms |
| edit panel prefill | | showed 450000 | FIX | prefill grouped, 450,000 |
| New package page at 390 | create | fine | OK | |
| API stopped | | shell error page "The app did not load" with Try again | OK | section 9 |
| 100-char extra name at 320 and 390, vi, RTL | long text | wraps, no overflow | OK | |
