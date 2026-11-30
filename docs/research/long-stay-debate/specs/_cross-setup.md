# Shared patterns: setup, prices, manager and housekeeping long stay

1. One Setup tab, "Long stay", one page, three stacked Sections (Rules, Meter prices, Tax on long stays), each with a count. Evidence: `TabBar.svelte` is a scrolling Segmented (overflow-x auto, 6.5rem minimum per tab). The owner has 15 Setup tabs, the manager 10, Revenue 3. Own tabs add 3, and a second Segmented under the tab row would be two identical selectors.
2. Where a rule lives (R14). Hotel level (Setup, Long stay): min and max nights, cancellation (free until N days, late cancel cost), deposit return days, what the deposit covers, part-period price, notice, grace, late fee, who waives, who records readings, plan approval. Per plan (Prices > Rate plans): deposit amount, cleaning fee and cadence, rent due, billing basis, monthly extras. Each value shows "Pack default" or "Changed".
3. Country pack: chosen once in Hotel rules. A country with no pack uses the Generic pack and nothing is blocked (R13).
4. Rule screens are row tables with Rule, Value, Pack default. Each group has one Edit that opens a panel of at most 6 fields (design-system Form 1). Every save shows its effect with counts. Issued bills never change.
5. Role gates use the real words: "You cannot open Setup. Setup is open to the owner and manager. Ask the owner for access." with a Go to button. Seen for Revenue at /setup/rules. Front desk at /setup gets "owner, manager and revenue". Revenue opens Setup and has 3 tabs. A manager who may not change a row gets "Ask the owner", enabled, with the reason.
6. Roles by setting. Waive a late fee: owner by default (R2, R15). Record a reading: housekeeping, manager, owner, all ticked by default (R7). Front desk can see readings, not record them. All-in rooms have no meters.
7. Decisions use a Dialog or a side panel, never a Popover (not in `web/src/lib/ui`, R17). A dialog names the effect and its choices.
8. Boards: label the day when it is not Wed 25 Nov, for example "Friday 27 November" (R16). Test widths 375, 744, 1280. The 390 frame stays for phone boards.
9. Words: "All-in rate", "Itemized bills", "Monthly bill", "Monthly rent", "Late fee", "Damage charge", "Move in", "Move out", "Meter reading", "Tax on long stays". Never tenant, lease, folio, apartment.
10. Board currency is USD. The real app shows VND.
