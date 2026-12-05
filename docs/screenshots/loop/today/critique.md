# Today (front desk, owner, manager, revenue, housekeeping; kitchen has no access)

Screenshots: desk, owner, manager, revenue, housekeeping, kitchen at 390/744/1280 (desk also 320), "-after" files, vi at 390 and 744, rtl at 390.

## Overall impression
Decisions come first and every row says why. The weak spots were a 40-row wall of "Room , History guest", a label that said "today" over a total balance, a dead housekeeping home, English units in other languages, and 36 px buttons on the tablet.

## First impression
Desk: Needs you now (5) with one button per row. Right. Housekeeping: an empty card. Wrong.

## Usability
Desk: assign, check in, reply and take payment all from the page. Housekeeping saw "No rooms assigned" and nothing about the building.

## Hierarchy, consistency, accessibility, words
- Leaving today was a flat wall (rule 2). Plain links showed browser blue and 20 px high. Tablet table buttons were 36 px. Rail label "Calendar" broke to "Calenda/r" at 744. vi showed "min", "days", "For your information".
- Server alert text and action labels ("Contact the guest") are English from the API in every language.

## Works well
Counts agree between the heading, the line and the list. RTL mirrors cleanly.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | "Room , History guest" stray comma | FIX: "No room, guest" key |
| 2 | 40 rows of guests already gone | FIX: only gone guests who still owe keep a row; the count line stays |
| 3 | "Money to collect today" is all open balances | FIX: label "Open balances" |
| 4 | Housekeeping home empty | FIX: count of rooms still to clean and arrivals among them |
| 5 | Tablet table buttons 36 px, name button 20 px | FIX in DataTable: compact only at 1024 and up |
| 6 | Rail label wraps at 744 | FIX: rail padding |
| 7 | Plain links blue | FIX: base.css link colour; Open Rooms/Issues/Payments become quiet buttons |
| 8 | formatWait English units; alert severity words English | FIX: keys in all 5 files |
| 9 | "See the plan" floated above suggestions | FIX: moved under the list |
| 10 | Needs attention repeats guests from Needs you now | SKIP: different fact (no-show alert), owner can dismiss |
| 11 | Meals card above Needs you now | SKIP: not shown for desk in current data |
| 12 | Tonight 28 of 25 | SKIP: w7-staff |
| 13 | Server alert text English | SKIP: API strings, out of scope here; listed for the lead |
| 14 | Manager "Decisions: Nothing needs attention" under a refund | SKIP for now, second pass |

## Element log
Page header (title, date line, New booking) ok. Needs you now table (Guest, Why, row buttons Assign room, Check in, Reply) ok. Arriving today table ok. Leaving today (heading, line, rows) FIX 1, 2. In the house table (Take payment) ok. Open balances card FIX 3, 7. Needs attention rows (badge, Contact, Snooze, Dismiss) FIX 8. Refunds waiting (Approve, Reject) ok. Suggested for you FIX 9. Stuck today, Arriving and leaving, Rooms and people on shift, Complaints, Working today ok. Housekeeping Your rooms card FIX 4. Revenue Inside your limits (Why, Apply, Apply 38 safe changes) ok. Kitchen no-access screen ok (names Today, links to Meals today). Loading state ok. Tooltips: none found on this page in a hover pass of buttons (second pass to open the Why popover on Revenue).

## After
390/744/1280, vi, rtl re-shot: no overflow, 0 controls under 44 px at 390 and 744, wall gone, hk count line shown, rail label whole.
