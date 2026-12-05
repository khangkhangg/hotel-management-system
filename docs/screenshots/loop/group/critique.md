# All properties (/group), role owner (others see the no-access screen), pass 1

Looked at in Neo at 390 and 1280 (inline, not saved). No sideways page scroll, no control under 44 px.

First impression: four large figures answer "how is the group today" at once. Right for the owner.
Hierarchy: title, one section per currency, tiles, then the compare table. Weakest points: the heading "All properties, VND" repeats the page title; "Paid in" has no comparison (DS Always 8); the table is 5 columns on a phone and Leaving and Paid in sit off screen.

| Finding | Verdict |
| --- | --- |
| Compare table lost the property name when it scrolled on a phone (DS Avoid 10 asks for a fixed first column) | FIX: sticky first column |
| Table box used radius 8 px, cards use 16 px (DS radius) | FIX: card radius token |
| Heading repeats the page title | SKIP: it names the currency, needed with several currencies |
| Paid in has no previous period | SKIP: needs new API data, not a polish fix |
| Rows are not links to a property | SKIP: owner switches the property in the sidebar, new feature |

Element log: page header and note (ok); currency heading (ok); tiles Rooms, In house, Arriving, Leaving, Paid in with notes (ok, text 14 px+); compare region (tabindex 0, labelled, ok); property row header (FIX); numbers right aligned, tabular (ok); loading and error via LoadState (ok); no-access screen for front desk (ok, names who to ask).

After: Neo 1280 unchanged layout. Test: group-page-loop.spec.ts; chain.spec.ts passes.

## Pass 2
Nothing new at 390 or 1280.

## Round 2 (w8-s2), owner at 390, manager (no access) at 320/744/1280 in vi
Heading "All properties, VND" repeated the page title: now "Total in VND" (en). Comparison table scrolls in its own box on a phone, property name stays in view: ok. Not covered: 744 and 1280 as owner by eye, a chain with more than one property.

## ELEMENT LOG (round 2)
- Title and note | context | ok | - |
- Section heading "All properties, VND" | repeated the title | FIX "Total in VND" | - |
- Tiles (rooms, in house, arriving, leaving, paid in) | totals | ok | - |
- Compare properties table in its scroll box, sticky first column | compare | ok | - |
- No-access for manager in vi | explain | ok at 320/744/1280 | - |
