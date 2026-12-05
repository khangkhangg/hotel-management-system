# Prices critique (section 3), branch w8-s3, round 2

Method: Neo (BrowserOS) own tab at w8-s3.localhost:5813, CDP width override (width+15 for the scrollbar, clientWidth read back as 320/390/744/1280), Riverside demo, owner role for every screen; revenue, front desk, housekeeping, manager at 390/744 earlier with Playwright shots. vi at 320.
Neo was taken over by the person mid-pass (the tool said so), so I stopped using it. Not done in Neo: second and third full pass, de, forced-RTL read, offline state, three-dot row menus, every role in Neo. The staff app has no ar (picker offers en, vi, es, pt, zh-Hans; the locale list is dictionaries in `web/messages`).
Commits: 1a2cf8af, a4983b02, 5448aefc, 95fc85ca, 04d12792, 8b83d723 (+ test and spec edits in them).

## Rates (/prices/rates)
- Tab group switch (Set prices, Automatic, Results) | picks group | ok, current group marked | -
- Tab links (Rates, Rate plans, Promo codes) | page in group | ok, current marked, deep link opens right group | -
- Page header, note | title | ok | -
- Review/Check button | goes to suggestions | BUG: said "Review 74" while the page listed 0 until the engine ran | FIX: button shows the queue count, or "Check n suggested prices" which opens the page and runs the engine once | 04d12792
- Set rates button | bulk panel | ok | -
- View switch Grid/List, Select Fridays and Saturdays | ok | -
- Grid at 744/1280 | nights by price | BUG: 7 or 14 nights did not fit, last column cut, no scroll cue | FIX: shows the nights that fit (4 at 744, 8 at 1280) | 04d12792
- Previous/Next n nights | paging | label follows the count | ok | -
- Cell, new dot | price, booked, suggestion | ok | -
- Phone list week headings | fold by week | BUG "1 nights" | FIX weekOne key | a4983b02
- Phone Previous/Next 30 nights stacked with big gaps | SKIP, 44 px touch rows by design
- Night panel (390, opened in Neo) | edit one night | ok, footer buttons in reach, floor/ceiling text clear | -
- Esc closes panel | ok (dialog closed on Escape) | -
- Sticky Review bar on phone | overlaps the last rows above the bottom bar | SKIP, scrolls clear
## Rate plans (/prices/plans, /prices/plans/long-stay)
- Table on phone | plans | BUG: cancellation rule hidden on a phone | FIX shown | 8b83d723
- Long name (1000 and 60 chars) | BUG: accepted, toast ran off screen, row pushed Set rates out | FIX maxlength 60, td and toast wrap anywhere | 8b83d723
- New rate plan panel | create | ok after fix, Create stays disabled until a name | -
- Long-stay plan save with data | BUG: no confirmation after save | FIX toast "Saved." | 8b83d723
- Name wrap in long-stay row | ok
## Suggestions (/prices/suggestions, /limits)
- Count line, Limits button | BUG: link looked like a heading | FIX secondary button | a4983b02
- Room type select | narrow a long list | FIX added (All room types (n), each room and plan with count) | 04d12792
- Inside your limits (0) card | empty card | SKIP, tells the reason
- Phone rows | BUG: values had no names | FIX labelled | a4983b02
- Effect column | price change times rooms left | ok (negative on a cut)
- Empty queue | says why, Check prices now | ok
- Limits floor above ceiling | field error under the field | ok (verified in Neo)
- Limits save | saved note | ok
## Yield (/prices/yield)
- New rule panel | save | ok; From after To shows a field error, but the neighbour field sat lower | FIX FormGrid aligns to start while a field has an error | 8b83d723
- Weekday boxes | lone "Sun" row | FIX 4-column grid | a4983b02
- Rule text dates "From 2026-12-20" | FIX "From Dec 20 to Dec 28" | 8b83d723
- Save toast "The rule is added." with Undo | ok
- Phone suggested row: effect text crowded between title and Review | SKIP
## Promo codes
- New code panel | code 300 chars and percent 150 show field errors | ok
- Weekday grid | FIX as above
- Phone table | already labelled by its cells | ok (blanket labelling doubled them, reverted)
## Sales (/prices/sales) and Sources (/prices/sources)
- Phone tables | BUG values without names | FIX labelled, Share named | a4983b02, 1a2cf8af
- Line chart | BUG text scaled to 40%, points 24 px | FIX drawn at real width, 44 px points, axis labels hidden when they would touch | 1a2cf8af, a4983b02
- Sources details panel | ok
- Add channel panel | ok
- "Needs 2 periods", "Week of Nov 30" in a month report | SKIP, data
- Chart point targets measure 40 to 44 px | set r=23
## No access
- Revenue on /prices/sales | BUG wrong screen name | FIX names the tab | 5448aefc
- Front desk, housekeeping | ok

## Open
- Per-plan floor and ceiling: owner decision.
- Native date picker popup cannot be read in a screenshot.

## Neo pass (by eye, Neo only, session round 3)

Suggestions (/prices/suggestions)
- Row three-dot menu (safe table, 76 rows) | opens Edit price and Ignore, drawn on a fixed layer, not clipped, opens above the button and covers part of the header row | ok | Esc closes it and the page stays | SKIP (by design)
- Apply while offline | BUG: two identical banners, and wording blamed our side for a lost connection | FIX one banner, "No connection. Check your internet and try again." | test first
- Page header apply button, es at 320 | BUG: label was wider than the phone (327 vs 305) | FIX wraps inside the width | PageHeader.svelte, checked in Neo (305 = 305)
- Room type select, es at 320 | text cut with an ellipsis | ok

Yield (/prices/yield)
- New rule panel | BUG: section title "Rule" sat over a field labelled "Rule" | FIX title is "What the rule does" | test first
- Date fields (From, To) | native date inputs, 219 px wide, 44 px high, inside the panel, no min or max | ok | the popup itself is the browser's and cannot be read, only the field
- Forced dir=rtl | panel opens on the left, columns and chevrons mirror, nothing overflows | ok

Languages
- vi, es, zh at 390 on all 8 Prices screens | no raw keys, no sideways scroll | ok
- Language picker | English, Tieng Viet, Espanol, Chinese, Portuguese; no ar, no de | ok (staff app has none)
