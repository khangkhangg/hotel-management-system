# Prices > Rate plans: long-stay plan editor

1. Who and decision. Revenue (Rita) on desktop or iPad. Owner and manager can open it. Decision: what one month costs and what the guest gets for it. The phone shows the list only.

2. First screenful. The real list (Name, Room type, Cancellation, Actions) gets a Status column (Draft, Active, Stopped). A long-stay row has a "Long stay" badge, a second line "Monthly 1,400.00, 28 to 365 nights", "Free cancel until 7 days before, then first month" in Cancellation, and "Edit" instead of "Set rates". The editor opens on fee model, room type and monthly rent, with a sticky "Guest sees" card.

3. Editor sections (full page; under 1024px the card sits above the Save bar).
- Plan: name, room type, fee model as Segmented (All-in rate, Itemized bills; design-system 5.12).
- Rent: monthly rent. Card: Itemized "Rent 1,500.00. With the required extras 1,540.00 a month, against 2,400.00 for 30 nights at today's 80.00." All-in "1,400.00 for 30 nights, plus 60.00 cleaning once, against 2,100.00 (33% less)". The nightly price is the one on the card's date.
- Money (per plan, R14): deposit as Segmented (Amount, Months of rent). Cleaning fee once. Cleaning as Segmented (Every N days, On request with a price per visit). All-in adds "Included" text. Itemized adds a lines table (Internet, Parking optional, Service fee, Laundry per load). Switching model keeps the lines, marks them "Not used by All-in" and warns on Save. Meters: text "Electricity 0.15 per kWh, Water 1.20 per m3. Set by the owner or manager" (a link for them, text for Revenue).
- Terms: rent due (first day of each period, or N days after) and billing basis (per plan). Under them, one read-only line of hotel rules: stay length, notice, grace, late fee, "Free cancel until 7 days before move in, then the first month".
Each plan value shows "Pack default: 500.00" or a "Changed" badge.
- Left out: length tiers, derived rates, booking-site channels, several rooms per stay.

4. Controls. Segmented fee model (default All-in). Short number fields with currency suffix. Lines table with add and remove. Footer "Save plan", or "Send to owner" when "New plans need owner approval" is on (hotel rule, default On). Save is disabled only with the reason shown.

5. Interactions. "New rate plan" stays the one primary. Its panel gets a first Segmented (Nightly, Long stay), then "Continue" opens the page with name and room type kept. Stop selling opens a Dialog: "Stop selling Monthly itemized? 2 booked stays keep their terms." [Stop selling] [Keep selling]. Closing with changes asks first.

6. STATE BOARDS (all in revenue/).
- long-stay-plans-list.html, long-stay-plan-editor.html (itemized, redo), long-stay-plan-editor-allin.html
- long-stay-plan-editor-error.html, -stop.html (Dialog), -noaccess.html (housekeeping: "You cannot open Prices")
- long-stay-plan-editor-tablet.html, -phone.html (list, read-only), -long.html (German), -rtl.html

7. Edge cases. 1 plan and 500 plans (25 per page, search). Long names wrap. A plan change leaves booked stays alone.

8. Data. Nightly price from Rates, the extras from the plan lines, texts from the hotel rules. Numbers from long-stay-facts.

9. Change versus today. The real panel has 4 fields and no money terms. We add a Status column, a cancellation text, and one page, because about 18 fields do not fit 480px.

10. Rejected. (a) One tall panel: it scrolls and hides the card. (b) A separate "Long stay plans" screen: it splits one list.

11. Backend needed. GET and PUT /api/long-stay-plans/{ratePlanId}. Plan status with Stopped. Owner approval record and owner Today row. Lines table. Pack default per plan field.
