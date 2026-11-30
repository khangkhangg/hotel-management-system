# Setup > Long stay > Tax on long stays (a Section of the Long stay tab)

1. Who and decision. Owner or manager (R3). Decision: which tax rules that change after N nights this hotel turns on. Not legal advice, said once. Others get the real denial.

2. First screenful. One note: "Seeded rows are not checked yet. Check with a local professional." Then "Your place" rows, then "Other places (3)" folded. Which rows are yours: rows whose country is the hotel country (Hotel rules). A region row also needs the hotel's region (Not verified that Property has one). The Generic pack has no rows. Below the table, one quiet line: "No length rule found for Berlin, France, Amsterdam, Vietnam, California. Add one if your accountant says so."

3. Table: Place, Tax, Applies to the first (N and unit), Effect, Agreement, Refund, Switch (On or Off, plus "Active from" on active rows only).
Model, 4 settings per row:
- Unit: nights or months.
- Effect: Exempt (the stay's tax stops), Reduced (only the room charge loses the tax, extras keep it), Cap nights (tax counts at most N nights, for per-night fees).
- Written agreement: Not needed, or "Waives tax from the date it is filed" (a per-stay field).
- Refund earlier tax: Yes or No.
Seeded rows: Washington 30 nights, Exempt, agreement waives from day 1 if made before the stay, Refund No. New York State 90 nights, Exempt, Refund Yes. Florida 6 months, Exempt, Refund No. Texas 30 nights, Exempt, agreement from the notice date. UK VAT 28 nights, Reduced (day 29 on). Barcelona 7 nights, Cap. Dubai 30 nights, Cap.
- Left out: tax rates (Hotel rules), calculators, legal text.

4. Controls. Filter chip Place. "Add rule" is the one primary. A row opens the side panel with 6 fields: Place (country, region optional), Tax name, Applies to the first (number and unit), Effect, Written agreement, Refund earlier tax (design-system Form 1). Source and note show read-only for seeded rows.

5. Interactions. Switch on: Dialog with the effect first, "Guests staying more than 30 nights stop paying Texas hotel tax after night 30. 2 booked long stays change." [Turn on] [Cancel]. Overlaps: the more specific place wins (region over country). Two active rows for one place and tax: "Texas hotel tax is already on." [Turn the other off] [Cancel]. Editing a seeded row keeps it in place with "Changed from seed" and a quiet "Use seeded values".

6. STATE BOARDS (owner/).
- setup-tax-rules.html (default), -panel.html, -add.html, -switch-dialog.html, -overlap.html
- setup-tax-rules-empty.html (Generic pack: "No rules for this pack. Add the first rule.")
- setup-tax-rules-error.html (N blank), -noaccess.html
- setup-tax-rules-tablet.html, -phone.html, -long.html (German), -rtl.html

7. Edge cases. 1 row, 300 rows (page 25, search). Long tax names wrap. Month rules count from arrival.

8. Data. Rows and sources from market-2 section 4 (WAC 458-20-166, 20 NYCRR 527.9, FAC 12A-1.061, HMRC Notice 7093). The refund count and "booked stays that change" come from the stays.

9. Change versus today. Hotel rules has one country and one VAT percent. It has no per-night rule. The effect line uses the row's tax name; Hotel rules keeps "VAT".

10. Rejected. (a) Auto-applying a tax by country: law differs by city. (b) Hard-coding Texas 30 nights (R4).

11. Backend needed. Tax rule columns: unit, effect, applies-to count, refund, agreement need, active from. A seeded packs table. A per-stay "written agreement on file" date on the stay. A folio engine that stops, reduces or caps tax and refunds earlier tax. Not built.

Competitors (search summaries only, unverified): Cloudbeds per-night or full-stay length tax (myfrontdesk.cloudbeds.com/hc/en-us/articles/44689049498523), Guesty length-of-stay condition (help.guesty.com/hc/en-gb/articles/9364440500765), Hostaway threshold (support.hostaway.com/hc/en-us/articles/1260801381070), Mews automatic long-stay tax (help.mews.com/s/article/about-taxation-in-mews).
