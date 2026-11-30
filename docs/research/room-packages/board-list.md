# Boards for releases 1 and 2

40 boards. A4 and C6 were removed, and other numbers are unchanged. Data comes from `facts.md`, specs from `proposal.md` section 4. Widths are 1280, 744 and 390. R is the release.

## Family A: setup and kitchen design (9)

### A1. Dishes list | Kitchen | 744 | filled | R1
Meals tabs Today, Dishes, Buy. Search and "New dish".
5 dishes with cost per portion and allergens.
No selling price anywhere.

### A2. Dish design | Kitchen | 744 | Pho bo filled | R1
Cost per portion 2.10 on top.
4 ingredient lines: amount, grade, quality note, unit cost, line cost.
Allergens "None of these". Sticky Save.

### A3. Dish design | Kitchen | 390 | new, incomplete | R1
Name typed, 1 ingredient, allergens "not recorded" warning.
Ingredient picker with "Create ingredient" (unit, pack, cost, grade, note).

### A5. Extras, room offers tab | Manager | 1280 | filled | R1
Tabs Packages and extras, Room offers, Seller packages.
3 offers with base plan, added price, margin, on sale. "Stay with lunch" shows "Change waiting".

### A6. Package editor | Owner | 1280 | anniversary dinner | R1
Parts: sea bass x2, cake, flowers, with price share and tax rate.
Cost 25.92. Notice 48 hours, staff owner Lan, setup note, Deluxe only.

### A7. Room offer editor | Owner | 1280 | Anniversary night | R1
Base plan, included package, added 65.00 per stay.
Effect: guest total 145.00, margin 39.08 (60%). Cancellation rule from base plan.

### A8. Room offer editor | Manager | 1280 | below floor | R1
Stay with lunch price changed to 2.00, margin 30% under 40%.
Save reads "Send to owner". Old price stays on sale.

### A9. Meal times panel | Manager | 1280 | filled | R1
3 meal times with cut-offs, market days Monday and Thursday.
Included meals link: Breakfast included to Hotel breakfast, default dish.

### A10. Food budget and approvals | Owner | 1280 | filled | R1
Month 1,000.00, spent 930.00, left 70.00.
Rule table with week and month limits, approver, stand-in, 24 hour answer time. Kitchen names, kitchen sees cost switch.

## Family B: daily operations (22)

### B1. Orders | Front desk | 1280 | needs you | R1
Chips Today, Tomorrow, 7 days. Tomorrow selected.
Needs you: 205 gluten conflict, 3 not asked. Orders by meal time with who entered. No cost.

### B2. Orders | Front desk | 390 | today | R1
2-line rows. 202 anniversary dinner 19:00 with owner Lan.

### B3. Stay panel, add meal | Front desk | 744 | room 305 | R1
Meals block: orders, dietary per person.
Add meal form with date preset, dish, price effect 16.00.

### B4. Today, cook | Kitchen | 744 | Tue breakfast | R1
Allergy block first with "205, guest 2" labels and "3 guests not asked". No names.
Pho 7, Eggs 5, Fruit 2, each with included and ordered. Print, Close meal.

### B5. Today, cook | Kitchen | 390 | tonight dinner, changed | R1
Grilled sea bass 2, cake 1, room 202, 19:00.
"1 change since 07:00" marker.

### B6. Today, serve | Kitchen | 390 | in progress | R1
Tue breakfast "9 of 14 served". Waiting rooms with allergy badges, served folded.
Undo toast.

### B7. Close meal panel | Kitchen | 390 | 30 Nov breakfast | R1
Served per dish typed as 6, 3, 2 into blank fields. Walk-ins 1, left over 2.
"Save counted" and "Close as booked (estimate)". "Closing changes no bill".

### B8. Print sheet | Kitchen | 744 | preview | R1
Black on white. "Allergies as of 06:10" large, allergy block, dish totals, rooms.
No names or money.

### B9. Today | Kitchen | 390 | offline | R2
Warning bar with "as of" time. Counts readable, saving off with reason.

### B10. Buy list | Kitchen | 390 | waiting for owner | R1
Expected 114.00, "Waiting for owner, decide by Tuesday 07:10". Buy now 69.00 and Wait 45.00 groups.
Flowers listed. Grade and amount per line. No budget figure.

### B11. Buy list | Manager | 1280 | over budget | R1
16-line table from `facts.md`. Budget left 70.00, over by 44.00.
Line detail open for brisket with dishes and quality note.

### B12. Record purchase | Kitchen | 390 | price differs | R1
Bought by "Hoa". 13 lines, brisket 14.00 (up 27%) with "Use this price".
Receipt photo, reason, total 72.00. "The owner will be told".

### B13. Today, decisions | Owner | 390 | 2 requests | R1
Buy list over budget and Stay with lunch price. Ages shown.

### B14. Approval panel | Owner | 390 | buy list | R1
114.00, left 70.00, after -44.00. What happens now: cook may buy 69.00.
Decide by Tuesday 07:10, then Daniel. Approve, Reject with reason.

### B15. Approval panel | Manager | 1280 | large order | R1
24 Dinner sets 4 Dec, 432.00, cost 107.04, margin 75%.
"Not cooked, bought or charged until approved". Decide by Tuesday 09:40, then Linh. Approve, Reject.

### B16. Sell a room offer | Front desk | 1280 | new booking | R1
Anniversary night chosen for 5 December, beside the plain Deluxe rate.
Included items, total 145.00, dinner time, dietary question. No cost.

### B17. Allergy conflict | Front desk | 744 | room 205 | R1
Guest 2 gluten against Eggs and bread, with the guest's name.
Replace dish (preset Fruit and yoghurt, shows its allergens) or confirm with a reason. Saved with name and time.

### B18. No-show review and reversal | Manager | 1280 | 30 Nov | R1
Room 102 ordered breakfast marked no-show by a tap, charge 8.00.
Keep charge or reverse with reason. Reversing line shown on the bill.

### B19. Rejected request | Kitchen | 390 | buy list rejected | R1
Reason from the owner, held lines marked "Not approved".
"Buy now" stays. Change and send again. A lapsed large order shows "Do not cook".

### B20. Today, meals line | Front desk | 1280 | with reminder | R1
"Meals today: breakfast closed, 12 portions, 1 anniversary at 19:00". Opens Meals.
Occasion reminder for Lan with setup note and Done.

### B21. My rooms | Housekeeping | 390 | setup note | R1
Room 202 card: "Anniversary, set up before 18:00".
No price, guest contact or meal order.

### B22. Orders, guest requests | Manager | 744 | accept and sold out | R2
A guest Dinner set request for 5 December: Accept, Decline with reason.
Second row: sold out for 4 December, Override with reason.

## Family C: owner view and guest pages (9)

### C1. Food report | Owner | 1280 | November | R2
Spend 930.00 of 1,000.00. "72 of 87 meals closed, 58 counted". Sales, cost, estimated margin. "First month".
Included breakfast cost shown, not split.

### C2. Food report | Owner | 390 | November | R2
Same figures as stacked rows, budget first.

### C3. Past and coming meals | Manager | 744 | date range | R1
Closed 30 Nov marked "Counted": booked 12, served 11, walk-ins 1, left over 2.
Booked portions 1 to 3 December: Pho 20, Eggs 16, Fruit 6. No percentages.

### C4. Approvals and purchases log | Owner | 1280 | filled | R1
The 3 requests from `facts.md` with status waiting.
Purchases link to the report. No invented past decisions.

### C5. Booking, room choice | Guest | 390 | offers | R2
Dates 5 to 6 December, 2 guests. Deluxe 80.00 beside Anniversary night 145.00.
What is included, total with taxes, cancellation rule.

### C7. Booking, details | Guest | 390 | dish choice | R2
Bed and breakfast: pick dish per guest, allergens shown, fixed allergen list, consent line.
Total before Confirm.

### C8. Manage, meals | Guest | 390 | room 305 | R2
Own orders by day. Add by date with first open date preset. Cancel until cut-off.

### C9. Manage, meals | Guest | 390 | closed and sold out | R2
"Ordering closed. Ask reception" for tonight. "Sold out for 4 Dec" on Dinner set.

### C10. Booking, details | Guest | 390 | right to left, Arabic | R2
C7 mirrored, long dish names wrap, numbers left to right.
