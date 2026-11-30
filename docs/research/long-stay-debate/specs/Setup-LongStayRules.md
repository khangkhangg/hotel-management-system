# Setup > Long stay > Rules (a Section of the Long stay tab)

1. Who and decision. Owner or manager, desktop (R4). Decision: the hotel-level rules every long stay follows. Revenue and front desk get the real denial ("Setup is open to the owner and manager"). A manager who may not change a row uses the Hotel rules "Ask the owner" panel.

2. First screenful. The country pack on top, linked to Setup > Hotel rules where the country is set. A country with no pack shows "Generic pack: safe defaults, no tax rules, not checked yet" and everything below still works and saves (R13). Then 3 groups, each a table of Rule, Value, Pack default.

3. Hotel-level rules (R14), each group with one quiet "Edit" opening a side panel of at most 5 fields.
- Stay: minimum nights 28, maximum nights 365, notice days 30, part-period price (Rent divided by 30 times nights, Not priced; reason: "Revenue has not decided").
- Cancel and deposit: free cancel until N days before move in (7), late cancel costs (First month, Whole stay, Nothing), deposit returned within N days after move out (7), deposit covers (text, "Unpaid bills and damage").
- Late and people: grace days 5, late fee flat 25.00 (its own line on the bill, R10), who may waive a late fee (default Owner, R2), who may record meter readings (3 checkboxes, all ticked: housekeeping, manager, owner; text "Front desk can see readings, not record them", R7), "New plans need owner approval" (default On).
- Not here (R14, per plan): deposit amount, cleaning fee and cadence, rent due, billing basis, monthly extras. They sit in Prices > Rate plans, each with "Pack default" or "Changed".
A value that differs from the pack shows "Pack default: 28" and a "Changed" badge.

4. Controls. Short number fields, Segmented for 2 to 3 choices, a Select for who may waive, text for "deposit covers". Defaults are the pack's. The footer names the group ("Save late rules").

5. Interactions. The panel shows the effect: "New plans start with 21 nights minimum. 2 plans and 3 booked stays keep theirs." "Use pack default" resets one value. Changing the country in Hotel rules asks in a Dialog "Use the Brazil pack? 4 values you changed stay." [Use the pack] [Keep mine]. The saved group is marked.

6. STATE BOARDS (owner/).
- setup-long-stay-rules.html (default)
- setup-long-stay-rules-panel.html (Late and people open)
- setup-long-stay-rules-changed.html
- setup-long-stay-rules-generic.html (Generic pack)
- setup-long-stay-rules-error.html (maximum below minimum)
- setup-long-stay-rules-noaccess.html (front desk)
- setup-long-stay-rules-manager.html (waive row read-only, "Ask the owner")
- setup-long-stay-rules-tablet.html, -phone.html, -long.html (German), -rtl.html

7. Edge cases. Readers narrowed to manager only: housekeeping boards show the "owner narrowed it" state. Values from packs other than the facts file say "Not checked yet".

8. Data. Defaults from long-stay-facts, tagged "Proposal" (28, 365, 30 days notice, 7 and 7, 5 days grace, 25.00).

9. Change versus today. Hotel rules (country, VAT) and Check-out rules (2 fields) are single forms. We add row tables with panels in one Long stay tab.

10. Rejected. (a) One 13-field form with one Save: no pack default per rule. (b) Per-plan copies of all rules: a hotel could not set defaults.

11. Backend needed. A hotel long-stay settings row with pack source and overrides, a pack table with a Generic row, role checks for waiving and readings, and an approval setting.
