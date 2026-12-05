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
