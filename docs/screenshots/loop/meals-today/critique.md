# Meals today (/meals) critique, roles Kitchen, Front desk, Manager, Owner

Look done in Neo at w7-s5.localhost:5805 (390, 1280; overflow 0 at 390, 744, 1280) plus Playwright PNGs in this folder. Seeded 8 dinner portions today (rooms 109 to 112, one Fish conflict in 111) and breakfast Dec 6.

## Overall
Calm, one column, big heading with portions. The cook finds the numbers fast. Weak spots: serving ignores allergy state, the day shown is not named, the cook tab and the allergy card compete.

## First impression (2 s)
The eye goes to "Breakfast, 16 portions" and then the Allergies card. Right for a cook. At 22:28 it showed Sun Dec 6 under the title "Meals today" with no word that dinner has ended (audit bug 1: confirmed, it is the server rule "first meal not ended yet").

## Usability
Kitchen can read totals, cook list, allergy card, serve, no-show, part served, close, print, history. Serve on a room with "not asked" guests or an open Fish conflict posted at once (audit bug 2: confirmed, room 111 even had the red "Do not serve" text next to Served 2). No cooked state (missing feature).

## Hierarchy
Heading 20 px, hours caption, allergy card first on Cook, list of dishes with big counts. Good. On phone the date row, meal tabs and Cook/Serve switch stack as three bars before content (about 300 px of chrome).

## Consistency
Buttons, segmented, status badges all shared. Desktop segmented controls are 36 px (compact desktop rule, allowed). Close meal is already a side panel, not a dialog (audit item 7 was wrong).

## Accessibility
Names present (Previous day, Next day, "Served 2" with hidden room name). Tap targets 44 px at 390 and 744. Contrast of caption text muted token OK.

## Words
"None of these" on a dish with no allergens reads as menu option; it is also the checkbox label in the dish editor where it is right. SKIP.

## What works
Allergy card first, undo toast, History, Part served dialog with counts, offline banner.

## Findings and decisions
| # | Finding | Decision | Result |
| 1 | Serve with a guest not asked or an open allergy conflict posts with no check | FIX | Confirm dialog "Serve room N anyway?" names the reason; buttons Keep waiting and Serve anyway. Test in ServeView.test.ts |
| 2 | Page opens on tomorrow after dinner ends with no label | FIX | Quiet "Today" or "Tomorrow" next to the date (reuses meals.orders.range keys). Rolling over stays, because the cook needs the next meal |
| 3 | Booked portions opened on the viewed date, so tonight's portions were missing | FIX | Starts at hotel today. Test added |
| 4 | Cooked state missing | SKIP | New feature plus migration and API; not a defect of this screen, listed for the owner |
| 5 | "Close as booked (estimate)" next to "Save counted" | SKIP | Panel already shows a help line; changing wording needs an owner ruling |
| 6 | "None of these" | SKIP | Right in the form, fine in the row |
| 7 | Close meal and Booked portions are dialogs | SKIP | Both are SidePanel components; verified in code |
| 8 | Desktop 36 px controls | SKIP | Compact desktop is in the design system |

## Element log (Kitchen, desktop unless noted)
- Sidebar Meals today, Dishes, Buy, My shift | navigation | ok
- Header clock chip, bell, avatar | ok
- Page title "Meals today" | names the screen | ok
- Booked portions button | opens side panel of dishes by date | FIX (start day), fixed
- History button | side panel of closed meals | ok
- Meal times button (owner, manager) | side panel | ok
- Previous day, Next day icon buttons | named | ok
- Date label | ok; now plus Today or Tomorrow | FIX, fixed
- Breakfast, Lunch, Dinner segmented | ok
- Cook, Serve segmented | ok
- Heading "Dinner, 8 portions" + hours caption | ok
- Allergies card (conflict badge, not-asked badge, disclaimer) | ok
- To cook list rows (count, dish, included, ordered, allergens) | expand to rooms | ok
- Serve: "0 of 8 served", Waiting section, room rows, badges, Served N, Part served, No-show | FIX confirm, fixed
- Part served dialog (one number field per dish, Save served) | a form in a small dialog, SKIP, it is a quick count
- Serve confirm dialog (title, reason, 2 buttons, close X) | new, read in Neo, ok
- Served section with Undo | ok
- Refresh, Print, Close meal | ok
- Empty state "Nothing to cook for Breakfast" + Next meal line | ok
- Offline banner | not triggered here
- No access (housekeeping, revenue) | ok per audit
- Toast after Serve with Undo | ok

## After
Neo at 1280: date shows "Sat, Dec 5 Today"; Serve confirm dialog reads correctly and covers the page; vitest meals suites 45 and 17 files green.

## Round 2 (w8-s5), look-first pass
Seeded demo (HOTEL_DEMO=1) plus 4 stays with Lunch and Dinner orders and 3 extras. Roles: owner, manager, front desk, kitchen where they have access. Widths 390, 744, 1280, 320; vi and RTL on the main screens. No sideways page scroll at any width.

### Element log (round 2)
| element | purpose | finding | FIX/SKIP | fixed in |
|---|---|---|---|---|
| page tab bar (Today, Orders, Dishes, Buy) | switches Meals screens | at 390 and 320 the 4th tab (Buy) was cut off at the edge, 21 px wide links at 320 | FIX | TabBar: 5 rem per tab, wrap as links at 320, links 44 px wide |
| Booked portions / History / Meal times buttons | open side panels | fine, wrap to two rows at 390 | OK | |
| date stepper, meal chips, Cook / Serve | choose the meal | fine at all widths, vi too | OK | |
| Close meal side panel: 3 number boxes | count served, walk-ins, left over | boxes were empty with no hint | FIX | placeholder 0 on the three boxes |
| Close meal footer: "Save counted" greyed | save | grey with no reason until a count is typed | SKIP | the helper text above already says rooms not ticked stay unrecorded |
| Serve with a guest not asked | allergy safety | already asks a second tap, audit bug 2 is stale | OK | |
| Booked portions panel, History panel, Meal times panel | read lists and settings | fine, not clipped, Esc closes | OK | |
| empty state "Nothing to cook" | says what is next | fine | OK | |

### Neo pass (w8-s5.localhost:5815, CDP width emulation 320/390/744/1280, HOTEL_DEMO=1)
| element | purpose | finding | FIX/SKIP | fixed in |
|---|---|---|---|---|
| Serve anyway confirm dialog | second tap for a guest not asked | clear, 2 buttons, fine at 390 | OK | |
| Part served dialog | one number box | prefilled with the full count; one field in a dialog | SKIP | quick action, not a form |
| Offline banner (API stopped) | kept copy notice | amber banner reads well | OK | |
| Close meal help text | explains the footer | did not say why "Save counted" is grey | FIX | text now says it needs a number per dish, 0 is fine |
| History panel with a closed meal | list of closes | fine | OK | |
| Print preview | print sheet | fine, Back quiet and Print primary | OK | |
| RTL and vi | | tab order mirrors, vi labels fit in 4 tabs | OK | |
| hotel name at 320 (owner) | shell header | "Main h..." cut by ellipsis because of 4 icons | SKIP | shell, section 9 |
| closing Dinner once recorded Breakfast | | seen once, not reproduced in 2 retries | SKIP | in the report |
