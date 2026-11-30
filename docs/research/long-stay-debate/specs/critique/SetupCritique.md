# Critique: setup specs (Prices-Plans, Setup-MeterPrices, Setup-LongStayRules, Setup-TaxByNights, Manager-Today, Housekeeping-Rooms, _cross-setup, FACTS-setup)

Critic, 2026-11-30. Real app checked on the throwaway copy at 127.0.0.1:5401 (owner, mai, lan, rita, tuan) with Playwright and by reading `web/src` (`nav.ts`, `TabBar.svelte`, `setup/rules/+page.svelte`, `lib/ui/`). The seed hotel there is in VND.

Severity: blocker, major, minor. Verdict: KEEP, CHANGE, CUT. Real-app facts I observed are marked "Seen". Things I could not check are marked "Not verified".

## Observed in the real app (used as evidence below)

- Seen: owner has 15 Setup tabs. Manager has 10 (Checklist, Hotel rules, Staff, Activity, Check-out rules, Cash float, Channels, Sync log, Automatic actions, Chain plans). Revenue opens Setup and lands on Channels with 3 tabs (Channels, Sync log, Chain plans).
- Seen: front desk (lan) on `/setup` gets "You cannot open Setup. Setup is open to the owner, manager and revenue. Ask the owner for access." with a "Go to Today" button.
- Seen in `TabBar.svelte`: the tab row is already a `Segmented` that scrolls sideways inside its own box ("the page itself never does"), with a minimum width of 6.5rem per tab.
- Seen: Hotel rules is one country select plus "VAT percent". Manager gets a read-only view with "Ask the owner for a change" and a list "Asks for changes". Save is disabled for a country that is "not checked yet".
- Seen: Rate plans is `/prices/plans`, tab label "Rate plans", columns Name, Room type, Cancellation, Actions ("Set rates"). Rows read "Flexible / Deluxe / Late cancellation: first night".
- Seen: manager Today sections are "Refunds waiting (1)" (Approve, Reject), "Decisions" ("Nothing needs attention"), "Stuck today (2)" (Why, "Send to Tuan Le", "Assign room"), "Suggested for you (3)", "Arriving and leaving (4)", "Rooms and people on shift (4)".
- Seen: housekeeping Rooms is a table at 1280 (Room, Room type, Status, Actions) with "Cleaning today", "To clean (1)", a flat "Other rooms" list, and per row "Details", "Service for room" (Normal, Do not disturb, Refused service) and "Report problem". Card versus row shape at 390 is Not verified by screenshot.
- Seen in `lib/ui/`: Dialog, SidePanel, Segmented, Switch, TabBar, MoreMenu, HoverCard. There is no Popover.

---

## 1. Prices-Plans

1. Spec: "Prices > Plans: long-stay plan editor". The real tab is "Rate plans".
   Objection: wrong name. R5 says real wording wins unless the spec proposes the change and says why.
   Evidence: `nav.ts` tab('plans', 'Rate plans', '/prices/plans'). Seen.
   Alternative: call it "Prices > Rate plans".
   Severity minor. Verdict CHANGE.

2. Spec: "A long-stay plan gets a 'Long stay' badge and a second line 'Monthly 1,400.00, 28 to 365 nights' in the name cell."
   Objection: the real list has columns Name, Room type, Cancellation, Actions. For a long plan the Cancellation cell and the "Set rates" action (nightly prices by date) mean nothing, and the spec does not say what they show. A Draft or Active status has no column either.
   Evidence: Seen on `/prices/plans`. Design-system List 1 (main column, then status, dates, numbers, actions last).
   Alternative: add a Status column (Draft, Active, Stopped). A long-stay row shows its cancellation rule in the Cancellation cell ("Free until 7 days before, then first month") and "Edit" instead of "Set rates".
   Severity major. Verdict CHANGE.

3. Spec: "Guest pays 1,400.00 instead of 2,100.00, 33% less" and, for Itemized, "1,500.00 instead of 2,400.00".
   Objection: for Itemized the saving compares rent only. Ana's real December bill is 1,632.90 against 2,400.00, which is 32%, not 38%. Internet 15.00 and Service fee 25.00 are compulsory, and meters come on top. Also "nights x nightly" does not say which date's nightly price, and Rates change by date and weekday.
   Evidence: long-stay-facts, Ana's bill. Design-system "Always follow" 8 (say what a number is compared with). Personas: Rita sets prices by date.
   Alternative: "Rent only. Internet, service fee and meters are extra. Compared with 30 nights at today's price, 80.00." Add a second line "From 1,540.00 a month with the required extras".
   Severity major. Verdict CHANGE.

4. Spec: "Money - deposit, cleaning fee once, cleaning every N days."
   Objection: facts have a flat All-in deposit of 500.00, which is not one month (1,400.00). Itemized deposit is one month. The cleaning terms also differ by fee model (All-in every 7 days; Itemized on request at 15.00 per visit). A single "every N days" field cannot say "on request, 15.00 a visit".
   Evidence: long-stay-facts two-plan table.
   Alternative: deposit has a Segmented (Amount, Months of rent). Cleaning shows two options: "Included every N days" or "On request, price per visit".
   Severity major. Verdict CHANGE.

5. Spec: no cancellation rule in Terms. "Left out" lists length tiers, derived rates, channels, several rooms.
   Objection: facts say "free until 7 days before move in, then the first month of rent is kept", and RULINGS earlier decisions say a late cancel costs the first month. The real list has a Cancellation column. A long plan with no cancellation field cannot be sold, and the guest booking page must show it (personas: Ana needs the rule).
   Evidence: long-stay-facts "Rules the boards show", RULINGS earlier decisions, the Cancellation column Seen.
   Alternative: add "Free cancel until N days before move in" and "Then keep: first month" to Terms, with the hotel rule underneath.
   Severity major. Verdict CHANGE.

6. Spec: Footer "Revenue sees 'Send to owner' while approval is on" and "A plan status (Draft, Active) with an owner approve action".
   Objection: nothing says where "approval is on" is set. RULINGS R4 wants every rule as a setting with its default. The owner also has no place to see a waiting plan, and personas say the owner's Decisions come first on her Overview.
   Evidence: RULINGS R4, personas section 3 (owner home).
   Alternative: add one row to Hotel long-stay rules "New plans need owner approval" (default On), and one "Plans waiting" row in the owner's Overview. Or cut approval for release 1 and show the owner only a changes feed.
   Severity major. Verdict CHANGE.

7. Spec: Itemized read-only line "Electricity 0.15 per kWh, Water 1.20 per m3, set in Setup > Long stay" that links to Meter prices.
   Objection: Rita cannot open that tab. The spec gives the Long stay tab to owner and manager only.
   Evidence: `nav.ts` tab roles; revenue sees only Channels, Sync log and Chain plans. Seen.
   Alternative: for Revenue show the line as text with no link ("Set by the owner or manager"). Or give Revenue a read-only Meter prices view.
   Severity major. Verdict CHANGE.

8. Spec: "Fee model as Segmented (All-in rate, Itemized bills)".
   Objection: switching fee model with 4 lines already typed hides the lines table. The spec does not say if they are kept.
   Alternative: keep the lines, mark them "Not used by All-in", warn on Save.
   Severity minor. Verdict CHANGE.

9. Spec: "A plan change leaves booked stays alone: 'Stays already booked keep these terms'".
   Objection: none. Good. But there is no way to stop selling a plan. Stays keep old terms, so plans must end.
   Alternative: add "Stop selling" (status Stopped), confirmed by a Dialog with the count of booked stays.
   Severity minor. Verdict KEEP the sentence, add the status.

10. Spec: "Editor sections ... Save is disabled only with the reason shown ('Add a monthly rent')", full page, card beside the form, card above the Save bar under 1024px.
    Evidence: design-system Form 1, 6, 7. Matches.
    Severity none. Verdict KEEP.

## 2. Setup-MeterPrices

1. Spec: "Controls. 'Change price' per row ... new price and starts on (date, default tomorrow) ... A past start date is refused."
   Objection: on a hotel's first day there is no price at all. Priya's first readings are taken today (25 Nov). If the first price may only start tomorrow, any bill priced today has no price. A typo (0.51 for 0.15) can also only be fixed from tomorrow, so a bill issued in between carries the typo.
   Evidence: long-stay-facts (Priya moves in 25 Nov, Ana's bill issued 25 Nov); the empty state "No prices yet. Add the electricity price."
   Alternative: allow a start date in the past when no issued bill uses a later date. The effect line says "0 issued bills change". Refuse only when it would change an issued bill, and name the count.
   Severity major. Verdict CHANGE.

2. Spec: "From 1 Dec, electricity costs 0.18 per kWh. Bills already issued do not change. 1 open bill uses the old price."
   Objection: this does not say how a period that crosses 1 Dec is priced. Ana's next reading covers 25 Nov to 24 Dec. Two prices apply, and the guest will ask which one. Hugo Tran's 24-day late bill shows guests do dispute bills.
   Evidence: long-stay-facts (readings run 25th to 24th, price changes on the 1st).
   Alternative: state one rule on screen: "Use is priced at the price on the day of the reading." Show it as one line under the table. Name the bills it changes in the effect line.
   Severity major. Verdict CHANGE.

3. Spec: "Price history: folded under each row, '1 earlier price'." and Edge "a history of 20 prices (show 3, then '17 more')".
   Objection: the two lines disagree. A fold that hides one item saves nothing. Design-rules 2 says fold repeats.
   Alternative: show all earlier prices up to 3 under the row; fold only from 4 up ("17 more").
   Severity minor. Verdict CHANGE.

4. Spec: "Nothing else, because release 1 has two meters." No add-meter action.
   Objection: R4 says every long-stay rule is configurable. A hotel that bills gas, hot water or cooling cannot. The spec marks it as release 1, which is fair.
   Alternative: keep two rows, and say "Other meters: later" in "Left out".
   Severity minor. Verdict KEEP.

5. Spec: "One line: 'Check the local rule for what you may charge per unit.' Marked unverified (market-2 section 3 ...)".
   Objection: the evidence is Vietnam only (landlords charge about 2 times the official tariff; one decree unconfirmed). Showing it to a US or German hotel is noise. It also reads like legal advice.
   Evidence: long-stay-market-2 section 3.
   Alternative: show the line only when the hotel country pack has a note for it.
   Severity minor. Verdict CHANGE.

6. Spec: "No-access: 'You cannot open Setup. Setup is open to the owner and manager. Ask the owner for access.'"
   Objection: the real sentence is "Setup is open to the owner, manager and revenue." Revenue can open Setup. The spec invents the wording.
   Evidence: Seen as lan on `/setup`.
   Alternative: quote the real sentence for front desk. For tab-level denial (Rita on the Long stay URL) the real app behaviour is Not verified, so write it as proposed.
   Severity major. Verdict CHANGE.

7. Spec: "Whole numbers for VND (3,500 VND per kWh)" and "a currency without decimals stores the unit price as a whole number".
   Verdict KEEP. Good catch for the real hotel (VND).

## 3. Setup-LongStayRules

1. Spec: "People - who may waive a late fee (default Owner). Who may record meter readings (housekeeping, manager, owner; default Owner)." FACTS-setup: "Who records meter readings: Owner by default (R1). The housekeeping boards assume the owner has also allowed housekeeping."
   Objection: R7 is binding and later: "The default for 'who may record a meter reading' is ALL THREE ... It is not owner only. The owner may narrow it." This spec, _cross-setup item 6, FACTS-setup and Housekeeping-Rooms item 8 all build on the superseded default. Housekeeping-Rooms even says "housekeeping sees reading cards only after the owner adds it". With R7 that is wrong from the first day.
   Evidence: RULINGS R1 and R7.
   Alternative: default is three ticked boxes. The housekeeping default board shows reading cards. The no-reader board is the "owner narrowed it" state.
   Severity blocker. Verdict CHANGE.

2. Spec: "A country with no pack: every value reads 'Not set' and Save is disabled with the reason."
   Objection: a hotel in India, Brazil or Mexico cannot sell a long stay at all. R4 says the owner or manager may change the values, and the project goal is global and underserved markets. The real Hotel rules blocks Save for an unchecked country, but that is one VAT number, not 13 rules the hotel cannot run without.
   Evidence: RULINGS R4; memory "Global markets goal"; Seen in the Hotel rules source (disabled={busy || !verified ...}).
   Alternative: a country without a pack starts from the generic proposal values, each marked "Not checked yet", and Save is allowed. Save is blocked only for an empty or invalid number.
   Severity blocker. Verdict CHANGE.

3. Spec: Rules table has one Value column for the whole hotel (Deposit in months of rent 1; cleaning every N days; rent due in advance on day 1; billing basis From arrival or Calendar month).
   Objection: facts have two plans that differ on exactly these four: deposit 500.00 flat versus one month; cleaning every 7 days included versus on request 15.00; due 5 days after the period starts versus the first day in advance; billing every 30 nights versus calendar month. One default cannot match both. Every new plan of one type would start with a "Changed" badge.
   Evidence: long-stay-facts two-plan table.
   Alternative: those four rows get two value columns, "All-in" and "Itemized". The other nine stay one column.
   Severity major. Verdict CHANGE.

4. Spec: 13 rules in 4 sections, no cancellation row, no deposit-return row.
   Objection: R4 lists the rules a hotel must be able to set. Facts add "cancellation: free until 7 days before" and "deposit comes back within 7 days after move out". Open decision 4 ("what a deposit covers") has no row either.
   Evidence: long-stay-facts rules section, R4.
   Alternative: add "Free cancel until N days before move in", "Deposit returned within N days after move out", and "Deposit covers" (text).
   Severity major. Verdict CHANGE.

5. Spec: "pack defaults come from long-stay-facts (28, 365, 30, 5 days grace, 25.00)" and "Vietnam, not checked yet".
   Objection: long-stay-facts calls these "proposal defaults" for Sample Hotel in USD. They are not a Vietnam pack. Showing them as the pack makes them look sourced. Only the label at the top says unchecked.
   Evidence: long-stay-facts heading "Rules the boards show (proposal defaults)".
   Alternative: tag each value "Proposal" and keep "Not checked yet" for the country.
   Severity minor. Verdict CHANGE.

6. Spec: "Part-period price (Rent divided by 30 times nights, Not priced)."
   Objection: none. It follows RULINGS ("Not priced until Revenue decides"). Add the reason text "Revenue has not decided".
   Severity minor. Verdict KEEP.

7. Spec: "Changing the country in Hotel rules asks 'Use the Brazil pack?' 4 values you changed stay."
   Objection: none. Good, and it uses the same "Use pack default" pattern. Note the Tax spec breaks it (see section 4, item 6).
   Verdict KEEP.

8. Spec: "Each section has one quiet 'Edit' button that opens a side panel of at most 4 fields."
   Objection: none. Matches design-system Form 1. Four Save buttons named after the section ("Save stay rules") satisfy Form 6.
   Verdict KEEP.

9. Spec: boards "noaccess (revenue)".
   Objection: see _cross item 2. Revenue can open Setup, so this board shows a screen she never meets.
   Severity major. Verdict CHANGE.

## 4. Setup-TaxByNights

1. Spec: columns "After N nights" and Effect "(Exempt, Reduced, Capped nights, None known)".
   Objection: the model cannot express the researched rules. Washington: exempt from night 1 when a contract is made in advance, taxed for 29 nights otherwise. New York: the operator charges until day 90, then refunds. Florida is 6 months, not nights. UK from day 29: VAT stays only on the non-accommodation part, so "Reduced" is the wrong word. "Capped nights" (Barcelona 7, Dubai 30) behaves the same as "Exempt after N". So there are two redundant effects and three missing behaviours.
   Evidence: long-stay-market-2 section 4 (Washington WAC 458-20-166, NY Rule 20 NYCRR 527.9, Florida 12A-1.061, UK HMRC 7093). The folio engine "stops or caps tax after N nights" cannot un-tax nights already billed.
   Alternative: Effect = "Stops after N nights" or "Room tax removed after N nights (other charges stay taxed)". Add a column "Refund earlier tax" (Yes, No). Add a unit toggle for the count (nights, months). Drop "Capped".
   Severity blocker (a wrong tax result in a bill). Verdict CHANGE.

2. Spec: seeded rows "Berlin, France, Amsterdam, Vietnam VAT: 'None known'" with an Active switch.
   Objection: four of the 12 rows have no rule. Switching one on changes nothing, so the switch lies. The real hotel in the seed is a Vietnam hotel, so its first screen is one row that does nothing.
   Evidence: market-2 section 4 ("Berlin page lists no stay-length rule", "France: no national exemption found", "Amsterdam: long-stay rule not found").
   Alternative: do not seed them. Show one quiet line "No length-of-stay rule found for Berlin, France, Amsterdam, Vietnam. Add one if your accountant says so."
   Severity major. Verdict CUT the four rows.

3. Spec: column "Written agreement (Yes, No, Local)".
   Objection: the agreement is per guest (Texas: written notice from the notice date; Washington: contract made in advance). A rule column cannot know whether this guest has one. The spec has no per-stay field on Move in or the booking, and "Backend needed" does not list it.
   Evidence: market-2 (Texas notice date; Washington contract). Cross-spec gap with Move in.
   Alternative: add a checkbox "Written agreement on file" to the stay (Move in), and list it in "Backend needed".
   Severity major. Verdict CHANGE.

4. Spec: "Row opens the edit panel with 8 fields in 3 labelled groups ... a flagged exception ... because the owner asked for one."
   Objection: RULINGS has no such ask from the owner. Design-system Form 1 says 6 fields or fewer go in a panel, longer goes to a full page. The same package sends the 18-field plan editor to a full page. Inconsistent.
   Evidence: design-system Form 1 and 2; Prices-Plans item 3.
   Alternative: cut to 6: Country and region (one field "Place" with a region box that can be empty), Tax name, After N nights (with unit), Effect, Written agreement, Refund earlier tax. Source and note are read-only text for seeded rows and one field for owner rows. Ask the owner if 7 is acceptable.
   Severity major. Verdict CHANGE.

5. Spec: columns Country and region, Tax, After N nights, Effect, Written agreement, Active from, Status, plus a switch and actions.
   Objection: "Status" and the Active switch say the same thing. "Active from" is blank for every off row, which is all 12 at the start. Design-system badges: max 5 kinds a screen.
   Alternative: drop the Status column; the Switch has a visible word ("On", "Off"). Show "Active from" only for active rows.
   Severity minor. Verdict CHANGE.

6. Spec: "Rows seeded by the product: 'Edit a copy' and keep their original." and "Two active rows for one place and date: the panel warns and blocks Save."
   Objection: editing Texas makes a second Texas row. To use the copy the owner must first switch the original off or hit the overlap block. The Rules section uses "Use pack default" for the same job. Two patterns for one idea.
   Evidence: Setup-LongStayRules item 7; target-model rule 7 (a fact lives in one place).
   Alternative: edit in place, show "Changed from seed" and a quiet "Use seeded values" action (same as Rules).
   Severity major. Verdict CHANGE.

7. Spec: "Each row says 'Unverified, check with a local professional'" (12 times).
   Objection: the same words on every row become noise. Design-rules 2: fold repeats into counts.
   Alternative: one notice above the table; a badge only on a row that is verified (none today).
   Severity minor. Verdict CHANGE.

8. Spec: Competitor read from search summaries (Cloudbeds, Hostaway, Guesty, Mews).
   Objection: the spec admits it could not verify. I could not either. Keep it as "unverified", and do not use it to justify the design.
   Severity minor. Verdict KEEP, with the wording that it is unverified.

9. Spec: default Off for every seeded row, switch asks for "Active from", effect shown first ("Guests staying more than 30 nights stop paying Hotel tax after night 30. 2 booked long stays change.").
   Verdict KEEP. R3 and design-system Form 7 are honoured. Name the tax as the real app does ("VAT" in Hotel rules), not "Hotel tax".

## 5. Manager-Today

1. Spec: "Real Today now: 'Refunds waiting (1)' with Approve and Reject, 'Decisions' (empty line 'Nothing needs attention'), 'Stuck today (2)' with Why and 'Send to Tuan Le'."
   Evidence: Seen as mai. Correct. It leaves out "Suggested for you (3)".
   Verdict KEEP. Say where long-stay rows go relative to "Suggested for you".

2. Spec: Decisions row "Hugo Tran, Room 210. November bill 1,605.40, 24 days late. Late fee 25.00 posted. Buttons Open bill, Waive late fee / Ask the owner."
   Objection: R2 default is that only the owner waives. So by default the manager's Decisions section lists a row the manager cannot decide, for every late bill. Personas say the manager decides refunds and stuck problems. Target-model 4.1 puts "unpaid" under "Stuck today" and Decisions for refunds and risky bookings. Alerts are for decisions, not chores.
   Evidence: RULINGS R2; personas section 1 (Daniel decides); target-model 4.1 (Manager: 1 Decisions, 2 Stuck today (not ready, unpaid, no room)).
   Alternative: a late bill is a "Stuck today" row ("Hugo Tran, 210. November bill 1,605.40, 24 days late") with "Open bill" and the waive control as secondary. "Decisions" stays for what the manager decides. If the owner lets the manager waive, the row may move to Decisions.
   Severity major. Verdict CHANGE.

3. Spec: Refunds waiting "Marco Lindt (204), 1,417.20, Deposit after move out, bill 82.80 applied" shown on 25 Nov, and "Arriving and leaving: Marco Lindt (204) 'Move out Fri'".
   Objection: today is Wed 25 Nov. Marco moves out Fri 27 Nov, so no refund exists on the 25th, and "Arriving and leaving" lists today only. The same date mix appears in Housekeeping ("Read meters, Room 204 move out Fri" on Wednesday).
   Evidence: long-stay-facts (Marco moves out Fri 27 Nov; refund after move out); Seen: real Today says "Mon Nov 30. 4 still to arrive".
   Alternative: use Fri 27 Nov for the Marco rows, or use a refund that exists today. Keep Wed rows for Priya, Hugo, Ana.
   Severity major. Verdict CHANGE.

4. Spec: "Stuck today: 'Room 305, Water reading was due 24 Nov.' Button 'Send to Tuan Le', or 'Record reading'."
   Objection: Room 305 is Tom and Grace, All-in. R7: "All-in rooms have no meters by default." The row cannot exist by default. FACTS-setup says "Readings on All-in rooms are recorded, not billed", which contradicts R7. Facts file also has the 305 meter, so the lead must reconcile (facts versus the later R7).
   Evidence: RULINGS R7; long-stay-facts "Late and missing".
   Alternative: use an Itemized room (Ana 101 water, due 24 Nov). Ask the lead to fix the facts file.
   Severity blocker. Verdict CHANGE.

5. Spec: "Waive opens a popover under the button: 'Waive the 25.00 late fee for Hugo Tran?' [Waive] [Keep]."
   Objection: there is no Popover component in the real UI. Design-system says a decision uses a Dialog that "states the effect and the choices by name". "Waive" and "Keep" do not name the effect.
   Evidence: `lib/ui/` list (Dialog, HoverCard, MoreMenu; no Popover); design-system Dialog.
   Alternative: Dialog "Waive the 25.00 late fee for Hugo Tran?" with "Waive 25.00" and "Keep the fee".
   Severity major. Verdict CHANGE.

6. Spec: "Ask the owner, enabled, with the line 'Only the owner can waive late fees.' It opens an action popover with two buttons, 'Send to owner' and 'Cancel'."
   Objection: the request goes to the owner, but no owner board shows what she receives. The real ask flow (Setup rules) shows asks in a list where she marks them done or declined. Without the owner side, "Send to owner" is a dead end.
   Evidence: Seen: Hotel rules "Asks for changes" list, "Mark done", "Decline". Manager-Today state boards list no owner board.
   Alternative: add `owner/long-stay-today-waive-ask.html`: a row "Waive request: Hugo Tran 25.00, asked by Daniel" with Waive and Keep.
   Severity major. Verdict CHANGE.

7. Spec: "Hidden is wrong here, because the manager must see why."
   Verdict KEEP. Design-system section 7 says to decide hidden versus disabled; this is a clear case.

8. Spec: edge "1 late bill and 40 late bills (group by days late, show 5 then '35 more')".
   Objection: 40 rows in Decisions is a chore list. The same list lives in Money > Statements.
   Alternative: after 5 rows a count row "35 more late bills" that opens Statements filtered to Late.
   Severity minor. Verdict CHANGE.

9. Spec: refund approve toast "cannot be undone, and the toast says why"; waive toast with Undo for 5 seconds.
   Evidence: target-model rule 8; design-system Toast.
   Verdict KEEP.

## 6. Housekeeping-Rooms

1. Spec: "R1 makes the owner the only default reader, so housekeeping sees reading cards only after the owner adds it."
   Objection: contradicts R7 (default is all three). See Rules item 1.
   Severity blocker. Verdict CHANGE.

2. Spec: cards "Read meter, Room 305 water", "Stay-over clean, Room 308 (All-in)", "Read meters, Room 102 move in". FACTS-setup: "Readings on All-in rooms are recorded, not billed."
   Objection: All-in rooms have no meters by default (R7). Tuan would walk to a meter that nobody bills. Four design questions: it has no value.
   Evidence: RULINGS R7; memory "Four design questions".
   Alternative: reading cards only for Itemized rooms (101, 210, 102). 305 and 308 get stay-over cleans only.
   Severity blocker. Verdict CHANGE.

3. Spec: "A reading under the last one is refused: 'Lower than 41.8. Check the number. Ask the manager if the meter was replaced.'"
   Objection: a replaced or rolled-over meter blocks the room. Tuan cannot proceed, and the manager screen has only "Record reading", no "Meter replaced".
   Alternative: the sheet has "Meter was replaced" (manager and owner only; asks for the new start reading and the old final reading). Tuan's message tells him who can do it and sends the room to the manager.
   Severity major. Verdict CHANGE.

4. Spec: nothing for itemized "Cleaning on request, 15.00 per visit".
   Objection: facts include it. There is no card "Clean on request, Room 101" and no rule that the 15.00 posts after Tuan marks it done (he never sees money).
   Alternative: add the card kind "Clean on request" and say the system posts the charge on Done.
   Severity major. Verdict CHANGE.

5. Spec: "At 390px the real screen shows the 3 cards." and "the desktop table has Details, Service, Report problem. We add cards and one folded group."
   Objection: real "Cleaning today" is a table at 1280 with no count in its heading, and each row carries Details, Service for room and Report problem. The new card kinds must fit those rows. Boards use 390; design-system test widths are 375, 744, 1280.
   Evidence: Seen as tuan; design-system section 2 and "Always follow" 12.
   Alternative: build the new kinds as rows in the same table, and test at 375.
   Severity minor. Verdict CHANGE.

6. Spec: edge "40 jobs (group by floor)".
   Objection: personas say order is "arrivals first". Grouping by floor hides that.
   Alternative: group by kind (Move in, Readings, Cleans), sort by floor inside.
   Severity minor. Verdict CHANGE.

7. Spec: "Save with no signal stores the reading on the phone ... 'Saved on this phone. Sends when you are online.'"
   Objection: the "lower than last" check cannot run offline against a reading the manager added online. Two readings for one meter would clash on sync.
   Alternative: on sync, if a newer reading exists, show "Mai recorded 44.2 on 24 Nov. Review your reading" in the room row.
   Severity minor. Verdict CHANGE.

8. Spec: "Number input, 44px, 16px text."
   Objection: the German board needs a comma ("41,8"). Design-system "Always follow" 5 says numbers in the person's locale.
   Alternative: accept comma and point.
   Severity minor. Verdict CHANGE.

9. Spec: existing "Service for room" (Do not disturb, Refused service) is not mentioned.
   Objection: a room that refused service must not show a Todo stay-over clean or a reading task as overdue.
   Severity minor. Verdict CHANGE.

10. Spec: "Showing the cost breaks the no-money rule." "Used" shows quantity only.
    Verdict KEEP. Persona Tuan does not do money.

11. Spec: reading sheet opens as a full phone screen, photo optional with "No photo" noted, "Success toast shows the next job".
    Verdict KEEP.

## 7. _cross-setup

1. Spec: "One new Setup tab 'Long stay' holds a Segmented switch (Rules, Meter prices, Tax by nights). Setup already has 15 tabs, so three tabs would push the row past one line."
   Objection: three claims fail. (a) The row never wraps: `TabBar` scrolls sideways inside its box. (b) Fifteen is the owner only. The manager has 10 and Revenue 3. (c) A Segmented under a Segmented tab row is two identical selector bars, one inside the other. Phone users must scroll one row and tap another, and the back button cannot return to "Tax by nights" without its own URL.
   Evidence: `TabBar.svelte` (overflow-x auto, min width 6.5rem per tab); `nav.ts`; ai-design-check "one selector language"; design-system "Tabs: related content of one thing".
   Alternative: one "Long stay" tab with one page and three Sections (Rules 13 rows, Meter prices 2 rows, Tax 12 or fewer rows), each with a count and an anchor link. No second switch. If the page grows too long, make the three real tabs and accept the sideways scroll.
   Severity major. Verdict CHANGE.

2. Spec: "Role gates use the real wording: 'You cannot open Setup. Setup is open to the owner and manager. Ask the owner for access.'"
   Objection: the real wording says "owner, manager and revenue". Revenue can open Setup and sees 3 tabs. The "noaccess (revenue)" boards show a screen she never gets. What she gets on the Long stay URL is Not verified.
   Evidence: Seen as lan and rita.
   Alternative: front desk boards quote the real sentence. Revenue boards show "no Long stay tab" (tab absent). Mark the URL case as proposed.
   Severity major. Verdict CHANGE.

3. Spec: "Roles by setting: waiving a late fee: owner by default (R2). Recording a meter reading: housekeeping, manager or owner, default owner (R1)."
   Objection: R7 supersedes R1.
   Severity blocker. Verdict CHANGE.

4. Spec: "Popovers show a decision of at most 2 buttons and never cover the row."
   Objection: no Popover exists (see Manager-Today item 5).
   Severity major. Verdict CHANGE to Dialog.

5. Spec: "Boards: each screen has 9 or 10 state boards (at 1280, 744 and 390 px)."
   Objection: design-system test widths are 375, 744, 1280.
   Severity minor. Verdict CHANGE to 375.

6. Spec: tab and Segmented names "Long stay", "Rules", "Meter prices", "Tax by nights".
   Objection: "Tax by nights" reads as a tax charged per night. Design-rules 8: headings name their subject.
   Alternative: "Tax on long stays".
   Severity minor. Verdict CHANGE.

7. Spec: "Rule screens are row tables, not long forms ... Every save shows its effect first with counts ... The country pack is chosen once, in Setup > Hotel rules."
   Evidence: design-system Form 7, DS section "Always follow" 3; the real Hotel rules page holds the country.
   Verdict KEEP.

8. Spec: "Board currency is USD ... the real app shows VND, so a board with 0.15 per kWh is only a stand-in for 3,500 VND per kWh."
   Objection: none. Honest.
   Verdict KEEP.

## What the designer got right

- The real manager Today was read correctly (Refunds waiting, Decisions, Stuck today, "Send to Tuan Le"). Long-stay rows go into existing sections and add none (design-rules 1).
- The "Ask the owner" pattern is reused from the real Hotel rules page, and "hidden is wrong, disabled with a reason" is the right call for the waive control.
- Effects shown before every save with counts; booked stays and issued bills never change; past start dates refused; price history kept; VND stored as whole numbers.
- Housekeeping never sees money; the reading sheet is a full phone screen with a photo and an offline path through the existing queue.
- Seeded tax rows start Off and unverified (R3). "Not priced" for the part period follows RULINGS.
- Backend sections are honest about what does not exist, and the rejected alternatives are reasoned.
- Segmented for 2 options and a full page for the 18-field plan editor follow design-system 5.12 and Form 1.

## Points the designer will resist

- R1 versus R7 on the reader default. R7 says "lead, clarifying R1" and "ALL THREE", so it wins.
- The nested Segmented. They will say one tab saves room. The tab row already scrolls, so it saves nothing.
- "Edit a copy" for seeded tax rows (they want the original kept) and the 8-field panel ("the owner asked").
- Save disabled for a country with no pack (they will cite the real Hotel rules). Answer: that blocks one VAT number, here it blocks the whole product.
- Waive in Decisions (they want one place for the manager). Answer: the manager cannot decide it by default.
- The fixed 305 meter example (it is in the facts file). The facts file needs fixing, not the rule.

## Could not verify

- Phone card versus row shape at 390 and 375 (read from page text, no screenshot).
- What the real app shows for a role that opens a tab it cannot see (only whole-Setup denial seen).
- The competitor claims (Cloudbeds, Hostaway, Guesty, Mews) and any market-2 legal figure beyond what the pages quote. I did not re-fetch them.
- Whether the real seed has 44 rooms (the checklist says "44 rooms"; the list looked flat and long).
