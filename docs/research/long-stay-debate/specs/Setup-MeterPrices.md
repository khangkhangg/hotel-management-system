# Setup > Long stay > Meter prices (a Section of the Long stay tab)

1. Who and decision. Owner and manager, on desktop, a few times a year. Decision: what one unit of electricity and water costs the guest, from which date. Revenue and front desk get the real denial: "You cannot open Setup. Setup is open to the owner and manager. Ask the owner for access." with a Go to button. Seen for Revenue at /setup/rules, Not verified for the new tab.

2. First screenful. Two rows, Electricity and Water, with today's price and start date.

3. Content.
- Table: Meter, Price, Unit, From. Electricity 0.15 per kWh, Water 1.20 per m3, both from 1 Oct 2026.
- Earlier prices: up to 3 show under the row. From 4 they fold ("17 more"). Old prices stay, so old bills never change.
- One rule line: "A reading is priced at the price on the day it is read." Ana's period 25 Nov to 24 Dec is read on 24 Dec, so a price that starts 1 Dec covers the whole period and the guest never gets two prices for one reading.
- Country note: shown only when the hotel's country pack has one. For Vietnam: "Check the local rule for what you may charge per unit. Not checked yet." (market-2 section 3: landlords charge about 2 times the official tariff.)
- Left out: stepped prices, gas. "Other meters: later".

4. Controls. "Change price" per row, secondary. Panel with 2 fields: new price and starts on, default today. Footer "Save price".

5. Interactions. The panel shows the effect: "From 1 Dec, electricity costs 0.18 per kWh. 0 issued bills change. 1 open bill uses the new price." A start date in the past is allowed only when no issued bill has a reading date after it. Otherwise: "2 issued bills would change. Pick a later day." On a hotel's first day with no price, today's date lets Priya's first bill (25 Nov) be priced. The saved row is marked. Closing with changes asks first.

6. STATE BOARDS (owner/).
- setup-meter-prices.html (default, redo)
- setup-meter-prices-panel.html (effect line)
- setup-meter-prices-empty.html ("No prices yet. Add the electricity price.")
- setup-meter-prices-error.html (past date, 2 bills named)
- setup-meter-prices-noaccess.html (front desk)
- setup-meter-prices-tablet.html, -phone.html, -long.html (German), -rtl.html, -vnd.html (3,500 per kWh)

7. Edge cases. 1 row, 20 earlier prices. Two prices with one start date are refused. A currency without decimals stores the unit price as a whole number.

8. Data. Rows from the tariff table. "Open bill" counts statements not issued.

9. Change versus today. The real app has no meters or prices. Setup has 15 tabs for the owner, 10 for the manager, 3 for Revenue. One tab, "Long stay", holds Rules, Meter prices and Tax on long stays as stacked Sections, with no second switch. The Checklist gets one optional row.

10. Rejected. (a) Meter prices inside the plan editor: a rise would mean editing every plan. (b) Editing the price in place: it rewrites the past.

11. Backend needed. GET and PUT /api/tariffs with effective dates. Count of issued bills a date would change. A price per 1,000 units for small currencies.
