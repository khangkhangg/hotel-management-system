# Response to SetupCritique (designer, 2026-11-30)

Rulings applied: R7, R12 to R17 and the corrected facts file (Room 305 has no meters, the missing reading is Room 210 water, rent is due on the first day of each period). Totals: 48 ACCEPT, 0 REJECT, 3 COUNTER, 12 KEEP agreed (the critic's verdict was KEEP, nothing to change).

## Prices-Plans
#1 ACCEPT. Title is now "Prices > Rate plans".
#2 ACCEPT. A Status column (Draft, Active, Stopped) is added. A long-stay row shows "Free cancel until 7 days before, then first month" in the Cancellation cell and "Edit" instead of "Set rates".
#3 ACCEPT. The card reads "Rent 1,500.00. With the required extras 1,540.00 a month, against 2,400.00 for 30 nights at today's 80.00." No percent for Itemized. All-in keeps "33% less" because nothing compulsory is added except the one-time cleaning fee, which the card also names.
#4 ACCEPT. Deposit is a Segmented (Amount, Months of rent). Cleaning is a Segmented (Every N days, On request with a price per visit).
#5 COUNTER. R14 puts cancellation at hotel level, so the plan does not hold its own. Terms shows it as one read-only line from the hotel rules ("Free cancel until 7 days before move in, then the first month"), so a plan can be sold and the guest page can show it.
#6 ACCEPT. Hotel rule row "New plans need owner approval" (default On). Owner Today "Needs you" gets a row "Plan waiting: Monthly itemized". Backend listed.
#7 ACCEPT. Revenue sees the meter line as text, "Set by the owner or manager", no link.
#8 ACCEPT. Lines stay, are marked "Not used by All-in", and Save warns.
#9 ACCEPT. Status Stopped with a Dialog: "Stop selling Monthly itemized? 2 booked stays keep their terms." [Stop selling] [Keep selling].
#10 KEEP agreed.

## Setup-MeterPrices
#1 ACCEPT. Start date defaults to today. A past date is allowed only when no issued bill uses a later reading date. Otherwise it is refused and names the count ("2 issued bills would change").
#2 ACCEPT. One line under the table: "A reading is priced at the price on the day it is read." The effect line names the bills it changes.
#3 ACCEPT. Show up to 3 earlier prices, fold from 4 ("17 more").
#4 ACCEPT. Left out now says "Other meters: later". Two rows stay in release 1.
#5 ACCEPT. The local-rule line shows only when the hotel's country pack has a note for it (Vietnam).
#6 ACCEPT. Real wording quoted. Seen: Revenue at /setup/rules gets "You cannot open Setup. Setup is open to the owner and manager. Ask the owner for access." with "Go to Prices". Front desk at /setup gets the longer sentence. Long stay tab is Not verified, proposed as the same.
#7 KEEP agreed.

## Setup-LongStayRules
#1 ACCEPT R7. Default is housekeeping, manager and owner ticked. Front desk shows "Can see readings, cannot record them". The no-reader board is the "owner narrowed it" state.
#2 ACCEPT R13. A "Generic pack" (safe defaults, no tax rows) is the start for any country. Save is never disabled for lack of a pack.
#3 ACCEPT R14. Deposit amount, cleaning fee and cadence, rent due and billing basis move to the plan editor, each with "Pack default" or "Changed". They leave this screen.
#4 ACCEPT. New rows: "Free cancel until N days before move in" (7), "Late cancel costs" (First month, Whole stay, Nothing), "Deposit returned within N days after move out" (7), "Deposit covers" (text).
#5 ACCEPT. Values carry the tag "Proposal". Non-facts packs say "Not checked yet".
#6 KEEP agreed, reason text "Revenue has not decided" added.
#7 KEEP agreed. Tax uses the same pattern (see Tax #6).
#8 KEEP agreed.
#9 ACCEPT. See Meter prices #6.

## Setup-TaxByNights (now "Tax on long stays")
#1 ACCEPT. New model: unit (nights or months), "tax applies to the first N", effect (Exempt, Reduced, Cap nights), "Refund earlier tax" (Yes, No), and a per-stay agreement. Washington 30 nights, written agreement waives from day 1. New York 90 nights, refund Yes. Florida 6 months. UK 28 nights, Reduced (room loses VAT, other charges keep it). Cap nights is kept as a label for per-night fees (Barcelona 7, Dubai 30), though the engine is the same as Exempt.
#2 ACCEPT. The "None known" rows are cut. One quiet line lists the places with no rule found.
#3 ACCEPT. A "Written agreement on file" checkbox with a date goes on the stay. The Move in spec is another designer's, so it is a question for the lead.
#4 ACCEPT. The panel has 6 fields (design-system Form 1). Source and note are read-only for seeded rows.
#5 ACCEPT. Status column dropped. The Switch says On or Off. "Active from" shows only on active rows.
#6 ACCEPT. Edit in place, badge "Changed from seed", quiet "Use seeded values". Overlaps: the more specific place wins. Two active rows with the same place and tax: Switch asks in a Dialog.
#7 ACCEPT. One note above the table.
#8 KEEP agreed.
#9 ACCEPT. The effect line uses the row's own tax name. "VAT" in Hotel rules stays "VAT".

## Manager-Today
#1 ACCEPT. Long-stay rows are listed after "Suggested for you".
#2 ACCEPT R15. A late bill is a Stuck today row with "Ask the owner". The owner sees the request in Decisions and has Waive.
#3 ACCEPT R16. Today's board (Wed 25 Nov) has no Marco refund. A second board is labelled "Friday 27 November".
#4 ACCEPT. The missing reading is Room 210 water.
#5 ACCEPT R17. A Dialog "Waive the 25.00 late fee for Hugo Tran?" with [Waive 25.00] [Keep the fee].
#6 ACCEPT. New board owner/long-stay-today-waive-ask.html.
#7 KEEP agreed.
#8 ACCEPT. Show 5 rows, then "35 more late bills" opening Money > Statements filtered to Late.
#9 KEEP agreed.

## Housekeeping-Rooms
#1 ACCEPT. See Rules #1.
#2 ACCEPT. Reading cards only for Itemized rooms (101, 210, 102). 305 and 308 get stay-over cleans only.
#3 ACCEPT. Lower reading: "Lower than 41.8. Send to the manager." Manager and owner get "Meter was replaced" with the old final and the new first reading.
#4 ACCEPT. Card "Clean on request, Room 101". Done posts the 15.00 visit. Tuan sees no money.
#5 ACCEPT. At 1280 the new kinds are rows in the same table, with counts in the headings. Tested at 375.
#6 ACCEPT. Group by kind (Move in, Readings, Cleans), floor inside.
#7 ACCEPT. A newer online reading shows "Mai recorded 44.2 on 24 Nov. Review your reading."
#8 ACCEPT. A German board takes a comma ("41,8").
#9 ACCEPT. A room with Do not disturb or Refused service shows the badge, no Start and no overdue.
#10 KEEP. #11 KEEP.

## _cross-setup
#1 COUNTER. Verified: the tab row is a scrolling Segmented, owner has 15 tabs, manager 10, Revenue 3. Own tabs add 3 to those. A Segmented under it is two identical selectors. Decision: one tab "Long stay", one page, three stacked Sections with counts, no second switch.
#2 ACCEPT. See Meter prices #6.
#3 ACCEPT R7.
#4 ACCEPT R17. "Popover" is replaced by Dialog and side panel everywhere.
#5 COUNTER. Test widths 375, 744 and 1280 (design-system 2). The existing 390 frame stays as the board frame.
#6 ACCEPT. "Tax by nights" becomes "Tax on long stays".
#7 KEEP. #8 KEEP.

## Questions for the lead
1. Written agreement on file: does the Move in spec add the checkbox and date? Option A: yes, there. Option B: on the stay panel Notes tab. Recommend A.
2. Tax rows by region: the Property record may have no region field (Not verified). Option A: add region to Property. Option B: country rows only, region rows shown to all. Recommend A.
3. "New plans need owner approval" default On: keep, or drop approval in release 1? Recommend keep.
4. Keep "Cap nights" as a separate effect? Recommend keep, one word per law.
