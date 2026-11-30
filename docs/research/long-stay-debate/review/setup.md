# Review log: setup family (reviewer pass)

Format: board | fault | rule or fact | fix.

- All tablet boards | controls under 44px (nav, btn, chip, tabs, crumb, seg) | 44px rule | ls-setup.css tablet rules; seg no longer stacks
- rules-noaccess, tax-noaccess (front desk) | sidebar not the real front desk menu | R44, nav.ts | real menu groups
- plans-noaccess (housekeeping) | sidebar and button not real | R5 | real menu, "Go to Rooms"
- tax-* (all) | "Not checked yet" | R3 | "Unverified" plus "Check with a local professional", source line, name labelled Example (German and Arabic too)
- tax-* | Washington wording | facts-setup | "Waives tax from day 1 if made before the stay"
- tax-* switch rows | no Active from text | spec | "Active from: not on yet" on Off rows
- tax-switch-dialog, tax-overlap, rules-pack-dialog | dialog primary not filled; second filled button behind scrim | one filled per view | dialog primary filled, page button quiet
- tax-changed (new) | Changed from seed and Use seeded values missing | spec | built, Texas 30 to 45 nights, seed value shown
- rules-* | no per-plan line | R14, R43 | line pointing to Prices > Rate plans (German and Arabic as sample translations)
- rules-generic | tax summary said 7 seeded rows | R13 | "No tax rows in the Generic pack", count 0
- rules-pack-dialog | text said values are replaced; Save greyed | spec, R13 | "4 values you changed stay", Brazil labelled Example, Save enabled
- rules-pack-none (new) | no Generic pack choice for a no-pack country | R13 | dialog with Use the Generic pack, Save enabled
- rules-cancel-panel (new) | no panel for bank hold | R39 | 544px panel: free cancel, late cancel, deposit return, covers, bank hold (pack default 3, not after the day before move in)
- meters-error | Hugo named, count 2 | facts | 1 issued bill, Ana Reyes December
- meters-* | guest name in example; no all-in line | R12, R24 | "Example:" prefix, "All-in rooms have no meters" (German and Arabic as sample translations)
- meters-earlier (new) | no earlier prices | spec | 3 earlier prices plus "17 more", labelled Example
- plans-one (new) | 1-plan edge case missing | spec | list with one long stay plan
- plans editors | billing basis and rent due had no pack default | R14 | hint added
- specs/Setup-TaxByNights.md | "Other places (4)" | ruling | now (3)

Open: none from this pass. Checked: sideways scroll 0 of 53 boards, small controls 0, emoji 0. ai-design-check (static): 0 findings before, 0 after.
