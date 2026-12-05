# Critique: /setup/long-stay (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Rules and tax for stays of a month or more.
First impression (2 seconds): Grouped tables of rules.
Three biggest weaknesses: 1 'Pack default' repeated under every unchanged value; 2 many Edit buttons; 3 long page.

## Element log (by eye)
- card Generic pack + Hotel rules button | where the pack comes from | ok | - |
- cards Stay, Cancel and deposit, Late and people, Tax: rule table + Edit | rules | ok | - |
- row 'Pack default: x' | compare with the default | repeated even when equal | FIX: only on changed rules | long-stay commit |
- badge Changed | marks a changed rule | ok | - |
- manager view | manager sees Edit and Change price buttons | not changed: no owner decision on whether a manager may edit | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Check-out rules | ok |
| tab | Cash float | ok |
| tab | Food budget and approvals | ok |
| tab | Long stay | ok |
| h1 | Long stay | ok |
| h2 | Generic pack | ok |
| link | Hotel rules | ok |
| h2 | Stay | ok |
| button | Edit Stay | ok |
| column | Rule | ok |
| column | Value | ok |
| column | Pack default | ok |
| h2 | Cancel and deposit | ok |
| button | Edit Cancel and deposit | ok |
| column | Rule | ok |
| column | Value | ok |
| column | Pack default | ok |
| h2 | Late and people | ok |
| button | Edit Late and people | ok |
| column | Rule | ok |
| column | Value | ok |
| column | Pack default | ok |
| h2 | Meter prices | ok |
| column | Meter | ok |
| column | Price | ok |
| column | From | ok |
| column | Actions | ok |
| button | Change price Electricity | ok |
| button | Change price Water | ok |
| h2 | Tax on long stays | ok |
| button | Add rule | ok |
| h3 | Other places | ok |
| column | Place | ok |
| column | Tax name | ok |
| column | Effect | ok |
| column | Switch | ok |
| button | Texas | ok |
| toggle | Hotel occupancy tax, Texas | ok |
| button | Washington | ok |
| toggle | State and local lodging tax, Washington | ok |
| button | New York State | ok |
| toggle | Sales tax on rooms, New York State | ok |
| button | Florida | ok |
| toggle | Transient rental tax, Florida | ok |
| button | United Kingdom | ok |
| toggle | VAT, United Kingdom | ok |
| button | Barcelona | ok |
| toggle | Tourist tax, Barcelona | ok |
| button | Dubai | ok |
| toggle | Tourism Dirham, Dubai | ok |
