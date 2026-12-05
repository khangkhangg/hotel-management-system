# Profit (owner only) - critique, pass 1

Looked at in Neo at 390 with seeded costs. Manager and staff see the no-access page.

## Element log
element | what it is for | finding or ok | FIX/SKIP | fixed in
Profit tiles | month figures at a glance | estimate figure touched its tile edge at 390 | FIX | profit: one-column auto-fit grid
Month table, profit cell | profit per month | vague "No data" when no staff hours | FIX | profit: "Needs staff hours"
Edit costs panel | change pay rates and fixed costs | long "Remove <name>" button pushed the panel 9 px sideways at 390 | FIX | profit: short "Remove" label, name kept for screen readers
Add a fixed cost | add a monthly cost | ok | - | -
Save costs | save | ok | - | -
Manager no-access page | wording "You cannot open Money" | odd, shared with other Money pages | SKIP | w7-staff owns the no-access copy
/api/profit/forecast | forecast | slow (13 s) on a loaded shared machine | SKIP | needs EXPLAIN on a populated DB

## Round 2 (w8-s4)
Added costs through the UI to see a full page.
| Element | What for | Finding | FIX/SKIP | Fixed in |
|---|---|---|---|---|
| Period segmented | pick period | ok | ok | |
| No-access for manager | role | said "You cannot open Money" while Money tabs are open | FIX names Profit (nav.test) | nav.ts |
| Edit costs panel | costs | first field half width (FormGrid with one field) | FIX | profit page |
| Statement rows (phone) | lines | 87 px per row, a lone "0%" line | FIX share column hidden below 1024 | profit page |
| Tiles | totals | 2 + 1 at 744 | FIX | |
| Profit by month | forecast | ok | ok | |
Not done: Export, fixed-costs add and remove.

## Neo pass (owner checklist, 2026-12-06)
- Costs panel: money fields grouped with the sign, percent fields with the % sign. The 11 pay-rate fields fold under one line with a count.
- Months that need staff hours: the row no longer repeats the words, one line with a count sits under the table.
- Table rows on a phone are shorter (less padding).
- Forecast timing: /api/profit/forecast took 0.1 s (1 month), 0.2 s (6) and 0.34 s (24) on a quiet database, so the 13 s seen earlier was contention from other agents. No EXPLAIN run, nothing to fix.
