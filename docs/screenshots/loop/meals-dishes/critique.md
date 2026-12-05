# Dishes (/meals/dishes), roles Kitchen, Owner, Manager (with cost), Front desk (no cost)

Look in Neo at 390 and 1280 (clientWidth 375/1280 after scrollbar, no overflow), list, New dish page and Pho bo edit page.

## Overall
Plain, correct list with search and a full-page dish form. Strong on cost per portion. Weak on the phone Save bar and the silent disabled Save.

## First impression
Title, one-line note ("Cost per portion at today's ingredient prices."), dark New dish button, white table card. Clear.

## Usability
Kitchen can add, edit, switch in use, set allergens and read cost. Row click opens the edit page. Save was disabled with no reason on an empty name (Avoid 11): confirmed. On a phone the Save bar scrolled away below the fold at 900 px (Form rule 6): confirmed with measurements (button bottom 935 vs viewport 900).

## Hierarchy
List: name bold, allergens, ingredient count, cost right aligned. On phone: name and cost on one line, allergens below, rows 97 px each, a little loose but readable. Form: crumb, photo and name, collapsible translations, ingredients card, allergens card, summary and Save.

## Consistency
Shared DataTable, SearchBox, Section, Button, Switch. Money right aligned with the hotel currency. No raw colours.

## Accessibility
Phone controls all at least 44 px except checkboxes (20 px box, label is the target, ok). Desktop name buttons are 20 px high inside 52 px rows but the whole row opens the dish; shared DataTable, SKIP.

## Words
"None of these" in rows and as a checkbox: fine as a checkbox; in the row it is a plain fact next to a column called Allergens. SKIP, taste. Test rows ("Banh mi test", "Audit congee") are demo data, not a defect.

## What works
Cost per portion per ingredient with price per kg, grade badge, the effect line "4 ingredients, 52,500 a portion", full page form.

## Findings
| # | Finding | Decision | Result |
| 1 | Save disabled with no reason | FIX | Footer says "Add a name to save." until a name is typed. Test in dishes/page.test.ts |
| 2 | Save bar not sticky on a phone | FIX | Footer sticks above the bottom bar under 640 px. Measured 836 vs bar 844 |
| 3 | 36 px name buttons at 744 | SKIP | Shared DataTable, whole row is the target |
| 4 | Hide test rows | SKIP | Demo data, no feature to hide |
| 5 | Dish selling price and margin | SKIP | New feature (needs price model), scope creep here |
| 6 | Phone rows 97 px | SKIP | Within the list rule (2 lines), no information lost |

## Element log
- Title and note | ok
- New dish button (owner, manager, kitchen; hidden for front desk) | ok
- Section title "5 dishes" count | ok
- Search dishes box | ok, empty result state "No dish matches" exists in code
- Table headers Dish, Allergens, Ingredients, Cost per portion (cost hidden for front desk) | ok
- Row (open edit page) | ok
- Empty state "first dish" | in code, not seen (list is seeded)
- New dish page: crumb Dishes, Add photo (file button), Name, In use switch, Names guests read (10 languages, collapsed), Ingredients card with Add ingredient, Allergens card with 9 boxes + None of these + "not recorded" notice, professional disclaimer, summary line, Cancel, Save dish | FIX 1 and 2
- Ingredient row: name, note, quantity field with unit label, grade, cost, price per kg, remove X | ok
- Add ingredient dialog (find, pack size, unit cost) | covered by an existing unit test, not opened in this pass
- Toast after save, Undo on remove | ok in tests

## After
Neo at 390: Save dish bottom at 836, above the bottom bar; footer reads "0 ingredients, 0 a portion Add a name to save." vitest dishes 10 tests and tokens test green.

## Round 2 (w8-s5), look-first pass
Seeded demo (HOTEL_DEMO=1) plus 4 stays with Lunch and Dinner orders and 3 extras. Roles: owner, manager, front desk, kitchen where they have access. Widths 390, 744, 1280, 320; vi and RTL on the main screens. No sideways page scroll at any width.

### Element log (round 2)
| element | purpose | finding | FIX/SKIP | fixed in |
|---|---|---|---|---|
| page tab bar (Today, Orders, Dishes, Buy) | switches Meals screens | at 390 and 320 the 4th tab (Buy) was cut off at the edge, 21 px wide links at 320 | FIX | TabBar: 5 rem per tab, wrap as links at 320, links 44 px wide |
| allergen label "None of these" in list and form | says the dish has no allergens | read like a menu option | FIX | now "No allergens" (en) |
| dish list rows | open the dish page | name buttons 20 px wide on tablet | FIX | DataTable row opener 44 px wide under 1024 px |
| dish form page | edit ingredients and allergens | fine at 1280; native file text and details arrow kept as design system parts | OK | |

### Neo pass
Sweep at 320, 390, 744, 1280 for owner, manager, front desk, kitchen (list and /meals/dishes/new): no overflow, no control under 44 px, no clipped text. A 60-char dish name wraps. The server refuses a 1000-char dish name, so that case cannot be created. vi and RTL fine.

### Neo, dish edit page (390)
Photo button, translations (12 languages in two columns), ingredients, allergens all fit. The note under each ingredient name sat 16 px left of the name (button padding): FIX, note now indented to match.
