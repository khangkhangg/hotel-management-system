# Build monthly bill panel (front desk, manager)

Board: `front-desk/long-stay-bill-panel.html`. Journey F18. Itemized plans only. All-in bills build themselves.

1. Who and when. Daniel or Lan when a bill is flagged "to check". The build window is a setting, default 7 days before due (Setup, Long stay rules). Ana's December bill was issued Nov 25, 6 days before Dec 1. One decision: is the bill right before the guest gets it.

2. First screenful. A nested side panel (the real invoice form does the same), 544px, header "Ana Reyes, December bill" so the hidden Money tab behind it is named. Badge "Draft", total $1,632.90. Footer: Cancel, "Issue and send to Ana".

3. Sections.
- Rent and extras: Rent 1,500.00, Internet 15.00, Parking 30.00, Service fee 25.00, Laundry November 4 loads at 5.00 = 20.00, each with a basis line.
- Meters: table with last, this, used, price, amount. Electricity 3,996.0 to 4,210.0, 214 kWh at 0.15 = 32.10, "12% more than October". Water 109.4 to 118.4, 9 m3 at 1.20 = 10.80. Price is the tariff in force on the end reading date, quiet note "Price from Oct 1". Stacked rows at 390.
- Tax: "Tax: none. Rule: Setup, Tax by nights (unverified)" (R3).
- Total and due: "Total 1,632.90, due Dec 1, reference LS-101-1212". Effect line: "Ana gets an email now with $1,632.90, due Dec 1."
Left out: a preview of the email.

4. Controls. Reading cells are editable only for roles that may record readings (R1 setting, default housekeeping, manager, owner). Desk sees them read-only with "Housekeeping reads meters" and the button "Ask housekeeping to read" on a missing row (R9). Manager or owner can enter it or tick "Issue without this reading". A lower reading is refused unless "Meter replaced" is ticked, which shows two cells: old final reading and new start reading.

5. Interactions. Issue sends at once. After sending there is no Undo, and the toast says why: "Sent to Ana. A mistake now needs a corrected bill." Before sending, Cancel keeps the draft.

6. State boards.
- `long-stay-bill-panel.html`
- `-reading-missing.html`, `-meter-replaced.html`, `-lower-reading-error.html`, `-no-access.html`
- `-744.html`, `-390.html`, `-rtl.html`, `-long-text.html`
- `-empty.html` (rent only)

7. Edge cases. Zero use shows 0.0 and 0.00. 40 laundry lines fold into one with a count. A price change inside the period uses one price (no split).

8. Data. Readings from housekeeping. Prices from Setup, Meter prices (default 0.15 per kWh and 1.20 per m3 from Oct 1 2026, owner sets). Extras from the plan.

9. Change versus today. No such panel exists. Old boards had Today and Folios tabs that the real Money page does not have, a 480px panel, and front desk typing readings (R1 removes that). Bills to check show as a Draft chip on Statements and a "Bills to check" kind in the attention banner.

10. Rejected alternatives. Inline edit in the Statements table (forms stay out of lists). A full page (a panel holds 7 rows).

11. Backend needed. Draft state, issue endpoint, readings with photo, tariffs with effective dates, reading-task creation, a "bills to check" count. None exist.
