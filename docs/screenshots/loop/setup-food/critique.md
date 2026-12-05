# Critique: /setup/food (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Budget, approval rules, waiting and kitchen settings for food.
First impression (2 seconds): Dense but ordered.
Three biggest weaknesses: 1 rule rows are buttons with no edit hint; 2 four text lines per rule row; 3 Amount field has no help.

## Element log (by eye)
- page header + note | names the page | ok | - |
- card Budget: Amount (VND) field, Period segmented Week/Month | budget | ok | - |
- table Needs approval: six rule rows (limits, approver, stand-in) | list of rules | rows open a panel; no visible hint | SKIP: same as every DataTable row | - |
- side panel rule: Who approves select, Portions/Amount per week and month, help 'Leave a limit empty to turn it off.', Save rule | edit a rule | ok; strong focus ring on first field | SKIP | - |
- card Waiting: Hours to answer, two stand-in selects | delays | ok | - |
- card Kitchen: names field, switch Kitchen sees ingredient cost | kitchen setup | ok | - |
- button Save budget + toast 'Saved.' | saves the form | ok | - |
- manager view | read-only with 'Only the owner can change these settings.' | ok | - |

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
| h1 | Food budget and approvals | ok |
| h2 | Budget | ok |
| field:text | Amount (VND) | ok |
| button | Week | ok |
| button | Month | ok |
| h2 | Needs approval | ok |
| column | Rule | ok |
| column | Limit a week | ok |
| column | Limit a month | ok |
| column | Approver | ok |
| column | Stand-in | ok |
| button | Purchase over budget | ok |
| button | Purchases within budget | ok |
| button | Large orders of 1 stay | ok |
| button | Free or discounted meals | ok |
| button | Dish cost change | ok |
| button | Price below margin floor | ok |
| h2 | Waiting | ok |
| field:text | Hours to answer | ok |
| field:select | Stand-in for the owner | ok |
| field:select | Stand-in for the manager | ok |
| h2 | Kitchen | ok |
| field:text | Kitchen names, separated by commas | ok |
| toggle | Kitchen sees ingredient cost | ok |
| button | Save budget | ok |
