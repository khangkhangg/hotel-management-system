# UX audit by role

Audited 2026-11-24. Each screen is checked once per role that can open it. The answers drive the change, and the change is made before the next screen.

## Questions asked for every screen and role

1. Who is looking, and in what moment (start of shift, busy desk, month end)?
2. What are they responsible for?
3. Which 1 to 3 actions did they come to take? Are those the loudest things on the screen?
4. What would help them do it better and get better results (a comparison, a reason, a warning, a default)?
5. Then the general checks in `docs/design-rules.md` (grouping, filter and search, grid forms, empty states, shared components, plain words, desktop, phone, right-to-left).

## Roles

| Role | Lands on | Responsible for | Needs to know now |
| --- | --- | --- | --- |
| Owner | Overview | Whole hotel, money, people | What needs a decision, how the hotel is doing against its own numbers, who did what |
| Manager | Overview | Running the property day to day | Problems to resolve, staff load, rooms and bookings that are stuck |
| Front desk | Calendar | Guests arriving, staying, leaving | Who arrives and what blocks check-in (no room, unpaid), messages waiting |
| Revenue | Rates | Prices and sales rules, channels | Where prices lag demand, channel errors, what a change will do |
| Housekeeping | Rooms | Clean rooms on time, report issues | Which rooms to do first (arrivals today), what is blocked |
| Guest | Booking site | Finding a room and booking it | Price total, what is included, cancellation rule, trust |

## Personas and journeys

Each journey is walked in the running app as that person, screen to screen. A step that needs more than one obvious click, a guess, or a trip to another screen to find information is a finding.

| Persona | Who | Goal | Fear |
| --- | --- | --- | --- |
| Linh, owner | Owns 1 hotel, checks on a phone in the morning and at a desk in the evening | Know if the month is on track, no surprises with money or staff | Finding a problem from a guest, not from the system |
| Daniel, manager | Runs the property, 10 to 12 hour days | Clear what is stuck, keep staff and rooms moving | A refund or complaint sitting unseen |
| Lan, front desk | Busy desk, one hand on the phone | Check guests in and out in under a minute | A guest arriving with no room or an unpaid stay |
| Rita, revenue | Part time, prices and channels | Raise prices when demand is high, catch errors on channels | A channel showing a wrong price or no stock |
| Tuan, housekeeping | On a phone, on his feet | Know which rooms to clean first and report problems | Cleaning a room a guest is waiting for last |
| Ana, guest | Booking a room on her phone, in her language | Find a room, see the full price, pay safely | Hidden fees, not knowing the cancellation rule |

| Journey | Steps | Screens |
| --- | --- | --- |
| Owner: morning check | Sign in, see what needs a decision, see month against last month, find who did something odd | Sign in, Overview, Payments, Activity |
| Front desk: arrival | Sign in, open today, find Ana, give her a room, take payment, check in | Sign in, Calendar, booking panel, Payments |
| Revenue: weekend price | Sign in, see rates for next weekend, raise them, see what channels will receive | Sign in, Rates, Price suggestions, Channels |
| Housekeeping: morning round | Sign in, see rooms to clean with arrivals first, mark clean, report a broken lamp | Sign in, Rooms, Issues |
| Guest: booking | Land from search, pick dates, see total, enter details, pay, get confirmation | Booking site |
| Manager: complaint | See issue, find the booking and what was done, reply, offer a refund | Overview, Issues, Messages, Payments, Activity |

Every journey starts at the sign-in page, the header and the sidebar, so those three are audited as part of each one.

## Findings and changes

Filled in screen by screen below.

### Overview (owner, manager)

Purpose: tell the person who answers for the hotel what needs a decision now and how the hotel is doing.

| Change | Why |
| --- | --- |
| Money row: taken this month against the same days last month, refunds waiting | An owner judges results by money and trend. The screen showed only rooms, so it could not say if the month was good. |
| Needs attention stays first, each alert on one line with its actions | It is the thing to act on. Stacked cards pushed the numbers down the page. |
| Five room tiles in one row | The fifth tile sat alone on a second row and looked like a mistake. |
| "Go to" links grouped by purpose and ordered as in the menu, All properties inside Hotel | Single-item groups and random order slowed scanning. |

### Calendar (front desk, manager, owner)

Purpose: see who is in which room and place unplaced bookings.

| Change | Why |
| --- | --- |
| Alerts on one line each | Two tall cards pushed the grid below the fold, and the grid is the job. |
| Hint under "Bookings without a room" | The chips looked like labels. The hint says they open the booking to give it a room. |

### Payments (owner, manager, front desk)

Purpose: see what was taken and decide refunds.

| Change | Why |
| --- | --- |
| Refunds section always shown, with "none waiting" | The subtitle promised refunds, the screen hid them when empty, so the manager could not tell if the check had run. |
| Empty text says what fills the list | "No payments today yet" gave no next step. |
| Tile no longer stretches full width | A single tile across the page looked broken. |

### Activity (owner, manager)

Purpose: find what went wrong, fast.

| Change | Why |
| --- | --- |
| Search and staff filter, backed by a new `q` search on the API | The owner asked to filter by staff and search. Tested for action, target, reason and person. |
| Codes such as `alert.opened` read as "opened alert" | Codes are for developers, not for the person looking for a problem. |

### Rates (revenue, manager, owner)

Purpose: set prices and sales rules and see what is in force.

| Change | Why |
| --- | --- |
| Nights with the same price and rules fold into one row | 30 identical rows hid the one night that differed, which is what a revenue manager looks for. |

### Rooms (housekeeping, manager, owner)

Purpose: housekeeping cleans in the right order, managers see room state.

| Change | Why |
| --- | --- |
| Summary line: clean, dirty, waiting for inspection | The manager had to count badges. |
| Buttons say "Mark clean", "Mark dirty", "Needs inspection" | "Dirty" on a clean room read as a state, not an action. |
| Status words start with a capital | Lowercase badges looked unfinished. |

### Sign in (everyone)

Purpose: get each person into their own view quickly and safely.

| Change | Why |
| --- | --- |
| Form in a centred card | The form hung at the top of an empty screen and looked unfinished. A card gives one clear place to look. |
| Line "You see the screens for your role." | Tells a new user that the app adapts to them, so they do not look for missing screens. |
| "or" between the password button and Google | Two full-width buttons competed. The divider shows Google is an alternative. |
| Not done | Show password, autofocus on email. The shared Field has neither, so adding them is a separate change. |

### Header and sidebar (everyone)

Purpose: say who and where you are, and get to the 5 screens of your role.

| Change | Why |
| --- | --- |
| Signed-in name beside the bell | Front desk computers are shared. An icon-only sign-out gave no sign of who was signed in. |
| Role pill under the hotel name (earlier) | The owner asked that each person see their own role. |
| One compact "Viewing as" menu, owner only (earlier) | Two wide buttons crowded the header and invited every role to try it. |
| Not done | Unread count on Messages and today's count on Arrivals in the menu. Needs a count endpoint for each, so it is a separate change. |

### Arrivals (front desk, manager)

Purpose: check guests in and out in under a minute and see what blocks each check-in.

| Change | Why |
| --- | --- |
| "No room yet" as a warning badge | A missing room blocks check-in. Plain text in the table did not stand out from a normal row. |
| Status words capitalised | Lowercase badges looked unfinished. |
| Not done | A "Due" column with the balance. The calendar API has no balance per stay, so it needs an API change. Today the alert above the table carries it. |

### Guests (front desk, manager)

Purpose: recognise a returning guest and find a booking when someone calls.

| Change | Why |
| --- | --- |
| Search matches phone numbers (only for roles that can see contact details), tested | People often call with a number, not an email. Roles without contact access still cannot search by it. |
| Not done | Stays count and last stay beside each guest. Needs an API change. |

### Messages (front desk, manager)

Purpose: answer guests before they call.

| Change | Why |
| --- | --- |
| Empty text says where messages come from | "No guest has written yet" did not say how a message would arrive, so an empty list looked like a fault. |
| Not done | Unread count in the menu, and a populated-list review (no message data in the sample hotel). |

### Issues (housekeeping, manager)

Purpose: report something broken in a room in a few seconds, and see what is still open.

| Change | Why |
| --- | --- |
| "New ticket" became "Report a problem", "Close ticket" became "Mark fixed" | "Ticket" is help desk wording. Tuan reports a broken lamp, and says it that way. |
| Empty text says nothing is broken and names the action | "No maintenance tickets" read as a missing feature. |

### Rooms, cleaning list (housekeeping)

| Change | Why |
| --- | --- |
| Rooms with a guest arriving today come first, finished rooms last | Tuan's fear is cleaning the room a guest is waiting for last. The list was in database order. |

### Channels (revenue, manager, owner)

Purpose: connect the hotel to booking sites and keep prices and stock right on them.

| Change | Why |
| --- | --- |
| The 11 channel managers that need vendor approval sit in one closed group | Eleven closed rows pushed the real choices and the setup form far down the page, for options Rita cannot use today. |
| Connection fields in a grid, the key hint on its own row | Three short codes were full-width boxes. |
| Not done | A health summary (connected, last sync, failed pushes) at the top once a channel is connected. The sample hotel has none connected, so it could not be reviewed on screen. |

### Sidebar brand (everyone)

| Change | Why |
| --- | --- |
| Long hotel names shorten with an ellipsis | At a narrow width "Sample Hotel" ran under the collapse button, so the name and the button overlapped. |

### Sync log (revenue, manager)

| Change | Why |
| --- | --- |
| Empty text names Channels and says what will be listed | Rita could not tell if the log was broken or just unused. |

### Price suggestions (revenue, manager)

Purpose: decide which suggested prices to apply, knowing why.

| Change | Why |
| --- | --- |
| Dates read "Nov 24", not "2026-11-24" | Machine dates are slower to scan, and the year is clear from context. |
| Apply button shows how many are checked | After scrolling a long list, Rita needs to know what the button will do. |
| Not done | Expected revenue effect per suggestion and for the whole set. Needs a forecast on the API. |

### No access page (everyone)

| Change | Why |
| --- | --- |
| Button "Go to your start screen" | The page said what was wrong but left a dead end. One click should return the person to work. |

### Reports (manager, owner)

Purpose: get records out for month-end accounting.

| Change | Why |
| --- | --- |
| Buttons "This month", "Last month", "Last 30 days" | Accounting runs on whole months. Picking two dates by hand each time invited a wrong range. |
| Dates side by side, page on Section and FormGrid | Two short fields were full-width, and the page had its own card style. |

### Rate plans (revenue, manager)

Purpose: see how each room type is sold, then set its prices.

| Change | Why |
| --- | --- |
| "Set rates" on each row opens Rates with that plan chosen | The table was a dead end. The next step is always the prices of that plan. |

### Yield rules (revenue)

Purpose: hold back rooms or adjust prices on booking sites without touching the hotel's own page.

| Change | Why |
| --- | --- |
| "Your rules" first, the new rule form second | What is already in force matters more than creating another, and a new rule should be written knowing what exists. |
| Short fields in a grid, built on Section | One column of full-width inputs made a short form look long. |

### Promo codes (owner, manager, revenue)

Purpose: give guests a discount code, knowing which codes are live.

| Change | Why |
| --- | --- |
| "Your codes" first, the new code form second | Before adding a code, the person should see which exist, so they do not duplicate or clash. |
| Seven short fields in a grid | A column of seven full-width boxes made adding a code look like a long task. |

### Reviews (owner, manager)

| Change | Why |
| --- | --- |
| Empty text says how a review arrives (link in the booking email, after check-out) | An empty list gave the owner no way to tell whether reviews were switched off or just not written. |

### Payouts (owner)

Purpose: know what to expect in the bank, by day.

| Change | Why |
| --- | --- |
| The same "This month, Last month, Last 30 days" buttons as Reports, from one shared component | The owner reconciles the bank by month, and one component keeps the two screens identical. |

### Lost and found (housekeeping, front desk, manager)

Purpose: front desk answers "did you find my charger?", housekeeping logs what turns up.

| Change | Why |
| --- | --- |
| Items waiting first, the log form second | The desk looks up items far more often than it adds them, and often with a guest on the phone. |
| Fields in a grid on Section | Three fields in one tall column, with the page's own card style. |

### All properties (owner)

| Change | Why |
| --- | --- |
| Tiles sized so all five sit in one row | The fifth tile ("Paid in") wrapped alone onto a second row. |
| Not done | Compare "Paid in" with the 30 days before. Needs a second figure from the API. |

### Site content (owner, manager)

Purpose: make the booking page persuasive, since guests decide on its words and photos.

| Change | Why |
| --- | --- |
| "See the page as a guest" in the page header | The owner edits blind otherwise. One click shows what a guest sees, so each edit can be checked. |
| Not done | A completeness hint (tagline, description, photo missing), and the file chooser still shows the browser's own "Choose File" wording. |

### Branding (owner)

| Change | Why |
| --- | --- |
| Preview moved above the colour form | The owner picks a colour to see its effect. With the preview below a long form, the result was out of sight while choosing. |
| Built on Section | The three blocks each had their own card style. |

### Booking site, room choice (guest)

Purpose: find a room, see the full price and know the rules before paying.

| Change | Why |
| --- | --- |
| Each room card states the cancellation rule in a sentence, from the rate plan's own terms (API tested) | Ana's fear is not knowing what cancelling costs. The card said only "Flexible", which is a name, not a rule. |
| The sentence is translated in all 9 draft languages | The guest page is multilingual. The drafts wait for native review like the rest. |
| Not done | Room photos and descriptions beside each room (the sample hotel has none), and a total with taxes broken down. |

## Round 4: design system pass (2026-11-24, /khang-design-audit)

Method: docs/design-system.md and the khang-design-audit skill. Baseline before changes: 146 unit tests, svelte-check clean, 90 Playwright tests, ai-design-check 3 findings (2 locale-aware-case, 1 no-exclamation-copy). Screens done so far: Promo codes, Lost and found, Guests, and the shell edge. Screens still on the old pattern are listed at the end.

### Promo codes as manager at 1280
Purpose: let the manager give guests a discount code for the booking page.
Role and actions: manager. Add a code, switch it on or off, remove it.
Findings:
1. The new-code form sits under the list, with 7 fields in one row (A, slows the task).
2. Codes were a list of boxes, so status, uses and rules were hard to compare (A).
3. The empty state said "No codes yet." and nothing else (D).
Changes:
1. A "New code" button in the header opens a side panel with the form - Why: the list stays in view and the page stays short.
2. Codes are a table with discount, rules, uses and an On or Off badge - Why: a manager can see which codes are live at one look.
3. The saved row is marked and the panel asks before discarding typed values - Why: the person sees where the new code went and never loses typing by accident.
4. The empty state says to use New code - Why: it names the next step without a second identical button.
Not done: search shows only above 6 codes. Dates in rules show as typed (ISO), not as local dates.

### Lost and found as manager, housekeeping and front desk at 1280
Purpose: keep a record of what guests left behind, and who got it back.
Role and actions: housekeeping logs and hands over. Manager and owner the same. Front desk only looks.
Findings:
1. Every item showed two inline fields for the owner's name and contact, even when nothing was being handed over (A).
2. The log form sat under the list (A).
Changes:
1. "Log an item" opens a side panel, shown only to roles that may log - Why: the front desk never sees a button it cannot use.
2. "Hand over" on a shelf item opens a panel for who collected it, with "Mark returned" and a quieter "Mark thrown away" - Why: closing an item is a decision, so it gets its own space and the destructive choice is not the primary button.
3. Table with item, place and day, status - Why: scanning what is on the shelf is the main job.
Not done: a photo for each item needs file storage.

### Guests as front desk and revenue at 1280
Purpose: find a guest and see their stays.
Findings:
1. The detail opened in a wide centered dialog, covering the list (A).
2. The search box was a plain field, and an empty result gave no hint (A, D).
Changes:
1. Detail opens in the side panel - Why: the list and the search stay in view.
2. Search says what was searched when nothing matches - Why: the person knows whether to fix a spelling or try a phone number.
3. Revenue still gets no email or phone columns - Why: privacy rule, unchanged.
Not done: stays count and last stay in the table need an API change.

### Shell edge at 1280
Findings: the page title in the top bar sat 8px to the left of the page content, and content was centered while the title was not (C, looks).
Changes: content is left aligned and the top bar uses the same side padding - Why: the title and the page now start on one edge, as rule 5 asks.
Not done: other screens still to move to the table and panel pattern are Arrivals, Payments, Activity, Yield rules, Rates, Rate plans, Chain plans, Staff, Rooms, Issues, Channels, Pricing and Reviews. Phone and tablet checked only by the Playwright axe and fit tests at 390, 744 and 1280, not by eye.

### Round 4b: Neo check of the finished screens, and Arrivals, Payments, Activity
A separate agent walked Promo codes, Lost and found, Guests and the shell in the Neo browser at 1797px against the skill checklist, and reported 13 failures. Arrivals and Payments moved to the table, and Activity got the search box and filter chips.
Fixed:
1. Remove promo code deleted on one click - now asks, names the code and says it cannot be undone. Why: a mistaken click loses a code guests may be using.
2. Mark thrown away sat beside Mark returned and acted at once - now asks first, and the discard panel's "Discard" is the quiet button while "Keep editing" is primary. Why: the loud button should be the safe one.
3. Panel opened with focus on Close - the cursor now starts in the first field. Why: typing can start at once.
4. Promo panel gave no example of the discount - it now shows what a 100 USD stay costs after the code. Why: money effect shown before saving.
5. Guests: no "Clear search" on an empty result, the search box had no visible text, email and phone ran together, status words were lowercase, the stay link used the browser default - all fixed.
6. Lost and found: place and date were one column - now two.
Not fixed (needs work of its own):
1. Success messages are banners that push the table down. Needs a Toast component (design system: 5 seconds, Undo where possible).
2. Guest panel is not the two column label and value layout, and money is not first for front desk.
3. Guests as revenue shows a no-access page, so the "names without contact" columns were not looked at in the browser (the Playwright API test covers it).
4. Sidebar of manager has no Promo codes, front desk no Lost and found: they sit behind the Overview links by the role menu design. Decide if that is right.
5. The "Viewing as" yellow banner pushes the page down.
6. Phone, tablet, right-to-left and long text were not looked at by eye.

### Round 4c: Toast, more screens on the pattern, second Neo check
New: Toast (bottom right, 3 at most, about 5 seconds, no layout shift). On the table and side panel pattern now: Yield rules, Issues, Staff, Rate plans, Chain plans, Arrivals, Payments. Activity has the shared search box and filter chips. Not changed on purpose: Rooms and Pricing (cards people compare), Rates (a grid), Channels (setup steps), Reviews (moderation list).
A second agent walked Arrivals, Payments, Activity, Yield, Issues and Staff in Neo at 1797px and reported 15 failures. Fixed:
1. Issues room list read "101 (undefined)" - Why: wrong data. The room type name is shown only when the API sends it.
2. Take payment started empty - Why: the usual payment is what is owed. The amount now starts as the balance (new helper plainAmount, tested).
3. Activity showed raw "system:alerts" - now "System".
4. Row buttons had no names ("Switch off", "Remove") - they now carry the code or rule name for screen readers.
5. Empty tables sat in a second bordered box inside a card - the empty message has no own border now.
6. Staff "Last sign-in" was blank - now "Not yet".
Not fixed, and why:
1. Yield rules, Issues and Promo codes are not in the sidebar of their roles and nothing is highlighted on them. By the role menu design they sit behind the Overview links. Needs an owner decision: add a "More" entry to the sidebar, or keep.
2. The booking detail (ReservationPanel) is still a centered dialog and loses focus after Escape. Converting it to the side panel touches the calendar, arrivals and the attention panel.
3. Toast has no Undo yet, because remove and archive have no restore call in the API.
4. Disabled buttons without a reason (Assign room, Take payment, Report problem). Needs wording for each.
5. "Cancel booking" sits beside "Check in", and "Deactivate" beside "Reset sign-in". Needs a "More actions" menu component.
6. Activity: no day groups or result count, and filters are selects with chips below. Needs a grouping decision.
7. Manager rows in Activity show an IP and owner rows did not in the sample data. The API decides this by role (withWhere). Not confirmed as a leak.
8. Payments "Taken today" tile has no comparison, because the page asks the API for today only.
9. Channels spec (the sync log and channels accessibility test) failed in 2 of 3 full Playwright runs and passes alone. Cause not found.

### Round 4d: sidebar lists every screen a role may open
Finding: Yield rules, Issues, Promo codes, Lost and found and others were reachable only through Overview links. Revenue and front desk have no Overview, so for them those screens had no link at all, and nothing was marked on them.
Decision (the sidebar item from round 4c): the sidebar keeps the 5 main items, which are also the phone bottom bar, and adds a "More screens" list below them, grouped as Hotel, Prices and money, and Online and guests. It shows when the sidebar is open (desktop, and the phone menu), the marked screen scrolls into view, and it is hidden in the narrow rail. Housekeeping has no extra screens, so it shows none. Why: every screen a person may open has a visible way in, and the marked item tells them where they are.
Also fixed: the channels accessibility test failed in full runs because the page was still fading in when the contrast check ran. It now runs without animation, as the other specs do.

### Round 4e: booking panel and the rest of the open list
Done:
1. The booking detail (ReservationPanel) and the forms for New booking, Set rates, Add room type and Add room open in the side panel, not a centered dialog. Why: forms never cover the page the person was working on.
2. In the booking panel, "Cancel booking" and "Mark as no-show" sit in an "Other actions" block under a divider, and Cancel asks first and says it cannot be undone. Why: the destructive choice is not next to Check in.
3. "Assign room" says "Choose a room to assign." while disabled.
4. Activity groups entries by day and shows how many are on screen. A system entry no longer repeats "The system" twice, and the search box no longer cuts its placeholder.
5. The Payments tile says what it is compared with (yesterday's total), and a lone tile fills the row on a phone.
6. Switching a promo code or yield rule on or off shows a toast with Undo.
7. Toasts sit in the browser's top layer, so they show above an open side panel. The panel on a phone now fills the width (a browser rule left a strip of the dimmed page).
8. Looked at by eye in Playwright screenshots at 390 and 744px: Promo codes and its panel, Guests, Arrivals, Payments, Lost and found, Yield rules, Activity, Staff.
Still open:
1. At 744px the owner's "Viewing as" select squeezes the hotel name in the top bar to "Main ...".
2. Undo covers on/off switches only. Remove and cancel have no restore call in the API.
3. "Take payment" has no stated reason when disabled with an empty amount (the amount now starts filled, so it is rare).
4. The attention panel and the arrivals table both offer "Assign room" for the same guest.
5. Right-to-left and long German or Finnish text were not looked at.
6. The Staff "Deactivate" sits beside "Reset sign-in". It asks first, so no menu was built.
7. The shell test at 390px failed once in a full run and passed on rerun (timing).

## Round 5: restart with the visual gate (2026-11-24)

Why: rounds 4 to 4e called screens "pass" on green tests, the checker and the checklist. A person pointed out that the side panel and the experience looked bad and still passed. The audit skill now has a visual gate (section 2b): no screen passes without a written answer from a real screenshot. This round restarts the audit from the shared pieces and the persona journeys, in Neo.

### Booking panel as Lan at 1797px (journey: front desk arrival)
Purpose: everything for one booking, and the one next step.
Visual gate before: fail. Two filled buttons, "Check in" lost in the middle, equal-weight stack, three big headings, quiet buttons off the left edge, the booking code in the title. It also broke the design system's Detail rule (facts in two columns, related items in tabs).
Changes and why:
1. Header holds the guest name, status badge, code and source - the title says who, the line under it says what state.
2. Tabs Booking, Money, Notes - the long scroll became three short views.
3. One filled button, pinned in the footer, that follows the situation: Check in, Check out, Confirm payment, or Take payment on the Money tab with a balance - so the next step is always in the same place.
4. Facts in two columns with one label width, sections with small quiet labels - the eye reads values down one edge.
5. Money: amounts line up on the right edge, Balance due is the largest figure, and the Take payment form shows only while something is owed.
6. Cancel risk has a label and reloads after a payment (it showed "Nothing has been paid yet" after paying). Check in is disabled with a reason until a room is assigned.
7. The alert "Take payment at check-in" opens that guest's booking, not the Arrivals list, and the room confirm names the guest and says "Assign room 101" instead of "Do it".
Visual gate after: pass on Booking and Money tabs. Notes tab not looked at.
Not done: phone width of the new panel not looked at by eye.

### Rooms as Tuan at 1797px (journey: housekeeping morning round)
Purpose: know which rooms to clean first and keep each room's status true.
Visual gate before: fail. Eye landed on a muted summary line and six identical cards, two buttons on every card (12 on screen), cards styled by the page, no confirmation, and the room type was blank for every room.
Changes and why:
1. One table with the rooms to clean first, headed "To clean (n)" - Tuan sees his work before anything else.
2. One filled button per row that needs cleaning ("Mark clean"), "Needs inspection" beside it, "Mark dirty" only on clean rooms - the buttons that make sense for that state.
3. "Report problem" on every row opens Issues with that room chosen - one tap, not a room pick.
4. Every status change shows a toast with Undo - a stray tap on a phone is reversible.
5. Room type is read from the room types list (the rooms list does not carry it); Issues does the same, so "101 (undefined)" is gone.
Visual gate after: pass at desktop width, with a note that "Mark dirty" repeats on every clean row. Phone width not looked at by eye.

### Still to redo with the gate
Shared pieces (table, toast, header, sidebar, promo and lost-and-found panels), then the journeys of Rita, Linh, Daniel and Ana. Everything marked "pass" before this round without a written gate answer counts as not yet passed.

### Round 5b: design system rule tables (measured in Neo, 2026-11-24)
Method: each screen is opened in Neo, measured or inspected in the live page, and checked by rule number against docs/design-system.md. The tables below are the only screens checked this way so far. Every other screen is still "not yet passed".

Shared components, measured on Channels and Rooms:
| Rule | Result | Evidence |
| --- | --- | --- |
| 1 Radius: card 16, control 12, badge full, rows 0 | pass after fix | Section was 8px, now 16px; inputs, selects, buttons 12px; badge 999px; rows 0 |
| 1 Type scale 12, 14, 16, 20, 28 | pass | sizes on screen 20, 14, 12 |
| 2 Controls 36px in tables, 44px elsewhere | pass after fix | table buttons now 36px; inputs 44px |
| 2 Input text 14px on desktop, 16px on touch | pass after fix | desktop inputs measured 16px; new token override at 1024px |
| 3 List 3 Rows 40 or 52px | pass | 52px plus 1px border |
| 4 Always 11 Header and content on one left edge | pass | both at 264px |
| 5 Avoid 5 More than 3 text sizes | fail on Channels before the input fix (20, 16, 14, 12) | now 3 on desktop |
| 5 Avoid 12 No dropdown for 5 options or fewer | fixed in New booking, Promo codes and the payment method | new shared Choice: buttons up to 5, dropdown above, plain text for one |

Rooms as Tuan: 1 Radius pass, 2 Controls 36px pass, 3 List 8 Group by purpose pass ("To clean (n)" first), 3 List 1 Column order fail (status should follow the main column), Toast pass, Empty state n/a.
New booking as Lan: Form 1 side panel pass, Form 3 sections (Stay, Guest, Price) fixed, Form 4 defaults pass, Form 6 Save bar and reason on one row fixed, Form 7 effect before saving pass ("1 night, $120.00. Available."), Avoid 12 fixed.
Booking panel as Lan: Detail 2 two-column facts pass, Detail 3 tabs with counts fixed (Money shows the number of payments; Notes has no count yet), Detail 5 money first fixed (balance due in the header), Detail 1 main action in the header fail by decision (it is pinned in the footer because the panel scrolls; the doc should say so), "Other actions" is outlined buttons, not a More menu (no menu component yet).
Promo codes, Set rates, Price suggestions, Channels: Form 3 sections pass, Form 7 effect pass on Set rates, Cards 1 no cards for records pass after the table change, Section card CSS now shared, Toast and Empty state pass. Channels still has no step indicator, and Set rates stays in the Rates header without a count.
Copy (no-ai-slop): "The first night is $120.00 now" repeated "now", now "Currently $120.00"; column "Now to suggested" now "Now and suggested". ai-design-check: no findings.
Playwright is run only as a regression suite after Neo; it is not evidence for any rule above.

### Round 5c: personas first, then Overview (2026-11-24)
New: docs/personas.md. Each persona now has what they answer for, what they decide, what they must be told and what they do not do. Each screen has a purpose, the roles that use it and the responsibility it serves. Section 3 says what each home screen must show, in order. The audit skill reads it first.

Overview as Linh (owner). Persona row: answers for profit and for no surprises; decides refunds, access, pricing and brand; needs to be told how the month compares, how full the next weeks are and what staff changed.
Purpose before: the screen was one front-desk dashboard for everyone. Visual gate before: fail on the persona, not on the look. Evidence: "Needs attention" listed front-desk chores ("Assign room 101"), arrivals and dirty rooms took the space, and nothing showed the weeks ahead.
Four questions per area:
1. Needs attention - value was low for her (chores), so it now lists only decisions (alerts for the owner or manager) and counts the rest in one line ("2 tasks are with the team.").
2. Arriving and leaving lists, dirty rooms - value low for an owner, space high. They stay for the manager and leave the owner's screen.
3. Go-to cards - duplicated the sidebar. Removed for everyone.
4. Missing and added: how the month is going (money against last month, occupancy over the last 14 nights, booked for the next 14 nights, refunds waiting), the next 14 nights as bars with Friday and Saturday in bold, and recent changes by staff (system events left out).
Design system rules: Cards 2 pass (16px radius, 16px padding, no shadow, measured); Always 1 pass (decisions first); Always 8 pass (every number says what it is out of); Loading pass after fix (stat tiles and lists hold their place while loading); no card in a card fixed (the month tiles no longer sit in a section card); Avoid 5 amended (the 28px stat figure is counted apart, reason in the doc).
Also fixed on the way: the two alerts changed order between loads (equal opened-at time), now ordered by kind and id; the guest and Overview refresh no longer depend on chance.
Manager: keeps today's operations (what is stuck, arrivals and leaving with names, rooms in house, occupancy, dirty rooms), as the personas file says.
Tests: occupancy helper (3), attention audience (2), skeleton and stat tile loading (2), occupancy bars (2), all written first. The alert order test passed before the change, so it guards the order but did not fail first.
Not yet checked against the personas file: every other screen. Revenue's home (Rates) still lacks how full the nights are.

### Round 5d: Rates as Rita, revenue (2026-11-24)
Persona row: answers for room revenue; decides prices, sales rules and which suggestions to accept; needs to be told how full the nights are and what is waiting. Home screen order from docs/personas.md section 3: prices by date with weekdays, how full the nights are, suggestions waiting.
Visual gate before: fail on the persona. The screen showed prices only, and one row for 30 nights, so "Booked 3%" was an average that hid the busy nights.
Four questions: price table (value high, now carries Booked and rules); rate plan picker (Choice, two options, no dropdown); suggestions line (new, links to Price suggestions, 44 waiting in the seed); Set rates panel (unchanged, checked earlier). Space: the table uses the shared DataTable, rows 52px, nothing decorative.
Fixes: a row now ends where price, rules or how full the night is changes, so Booked is true for every date in the row (Tue to Wed 25%, Thu 0%, Fri to Sat 25%, rest 0%); the "See them" link used the browser's visited purple, now the action colour.
Design system rules: Table pass (shared DataTable, numbers right aligned); Avoid 12 pass (no dropdown for 2 options); Always 8 pass (Booked says what it is out of by its header and the nights it covers); Loading: page stays empty until data arrives in dev, no skeleton yet (open).
Tests: occupancyFor (test first); vitest 172, Playwright 92 pass. The row split has no unit test of its own, it is checked by eye in Neo.
Open: no skeleton while Rates loads; phone and tablet not checked by eye.

### Round 5e: Calendar as Lan, front desk (2026-11-24)
Persona row: answers for guests being in the right room and paying; decides room assignment and bookings; needs to be told arrivals with no room or an unpaid balance. Order from docs/personas.md section 3: arrivals with no room or unpaid balance, bookings without a room, the calendar. The screen already follows it (checked in Neo: attention, then bookings without a room, then the grid, today's column marked).
Four questions: Needs attention (value high, kept); Bookings without a room (value high, kept, chips 44px); grid (value high; the status word "clean" on all 6 rooms was noise, space for no value). Fix: the word shows only when a room is not clean (test first, failed with the label present, passes now).
Design system rules: Layout pass (attention, then work, then grid); Touch pass (rows and chips 44px, measured); Always 1 pass.
Tests: CalendarGrid label test first; vitest 173, Playwright 92 pass.
Open: both alerts carry the same "Needs action" badge (badge spam, shared AttentionPanel, also on Overview); Friday and Saturday are not marked in the grid; the seed has no dirty room, so the dirty label was not seen by eye; phone and tablet not checked by eye.

### Round 5f: Calendar editing review, then Arrivals as Lan (2026-11-24)
Calendar, can the desk book and change stays on the grid? Checked in code and in Neo as Lan.
- Book: only by clicking a day header (opens New booking on that day, one night) or the New booking button. Clicking an empty cell does nothing. No drag across days or rooms.
- Change dates: not possible. There is no drag, no resize handle (0 draggable elements, 0 handles) and the API has no date-change endpoint. The only move endpoint changes room type and rate plan.
- Several guests or ranges: the API takes a list of rooms per booking, but the dialog sends one room with one date range. A group booking needs one booking per room.
- Verdict: fail for the front desk persona (book in under a minute, change a stay without leaving the grid). Not built yet. It needs an API to change dates and availability check, a drag and resize UI that also works by keyboard and touch, and a multi-room booking form. Waiting for a decision.

Arrivals as Lan. Persona row: check in under a minute; first thing shown is arrivals with no room or unpaid balance; main action is Check in.
Visual gate before: three alerts about one guest (nine buttons) sat above the table, so the people were at y=458. Four questions: alerts (value high, space high, duplicates the table); table (value high, was second). Fix: the lists come first and the alerts follow (e2e test first, failed 449 against 163, passes now).
Design system rules: Always 1 pass after the fix (the thing the person came for is first); Table pass (shared DataTable).
Tests: vitest 173, Playwright 93 pass.
Open: the table shows Total, not the balance still to pay (calendar data has no balance, needs an API change); the main button is Assign room until a room exists, then Check in, so the one-minute flow with payment is still three steps; the three alerts repeat Snooze and Dismiss; phone and tablet not checked by eye.

### Round 5g: Calendar and Arrivals built for the front desk's duties (2026-11-24)
Persona row (docs/personas.md): Lan and Mai answer for each arriving guest getting a room, paying and checking in in under a minute, and each leaving guest settling. They decide which room, whether to take a payment now, whether to refuse a walk-in. They must be told who arrives with no room or an unpaid balance, whether a room is clean, and new messages from guests.

Calendar, what the desk can do now (it could do none of the changes before, see round 5f):
- Book: drag across free nights in a room's row (ghost shows "3 nights", red when the room is taken), or click one night. New booking opens with those dates and says which room it goes into. The booking takes that room if it is ready, and a toast says if it is not.
- Change: drag a stay's ends to add or drop nights, drag the body to move it in time or to another room of the same type. The toast says the new total and the old one, and has Undo. Esc cancels a drag.
- Without a pointer: Alt and arrow keys move a stay a day, Shift and arrow keys change its last night, and the booking panel has "Change dates or room" (this is also the path on touch, where bars are tapped, not dragged).
- Group: New booking takes up to 10 rooms, each with its own type, plan and guests, one price per room and a total.
- Guests waiting for an answer show above the grid, with what they wrote.
- A guest in the house can only be shortened or extended (arrival and room stay); a stay that left or was cancelled cannot change.
Bug found on the way: every stay bar was as wide as its guest's name, not its nights, because the hover card wrapper was an inline box. Bars now fill their nights.

Arrivals, what the desk can do now: New booking for a walk-in; each row shows the balance ("$240.00 due" in amber, "Paid"); the row's main button follows the guest (Assign room, then Check in, with Take payment beside it while money is owed); leaving guests get Settle then Check out; a third list, In the house, shows who stays and when they leave; a room that is not clean shows a "not ready" badge; guest messages are listed. Alerts the table already covers (no room, unpaid arrival or departure, room not ready) are no longer repeated below it. Empty Leaving and In the house lists are hidden, because the header count already says none.

API: POST /api/reservations/{id}/reschedule (dates, optional room of the same type) gives back the old nights, takes the new ones, reprices, checks the rate rules and the room in one transaction. Calendar stays carry a balance for today's arrivals and guests in the house.

Four questions: drag and resize (value high, was missing); the three alerts on Arrivals (value low, space high, duplicated the table, removed); empty groups on Arrivals (value low, removed); the balance column (value high, was missing).
Design system rules: Always 1 pass (the thing the person came for is first on Arrivals); Always 8 pass (a balance says what it is owed); Touch partly (rows 44px, bars cannot be dragged by touch, taps and the panel form do the work); Detail 1 pass (main action follows the state).
Tests, all written first and seen to fail: reschedule API (5, one mutation check: not giving back the old nights fails 2), balance on the calendar, drag rules (4), clean-room label, guest messages (2), alert exclusion, Playwright calendar (4) and arrivals (2). vitest 180, Playwright 99, Go all packages pass.
Seen in Neo as Lan: Arrivals (balance column, single main action, order) and a live drag in room 101 (ghost "3 nights", New booking at Nov 26 to 29, $360.00). Not seen by eye: the Leaving today list and the Settle button (the seed has nobody leaving), the "not ready" badge, drag with a dirty or blocked room, phone and tablet.

Open: all rooms of a group booking share dates, and a drag assigns only the first room; a stay cannot be dragged to another room type; the price is worked out again for every night, so a kept night is charged at today's rate; the drag preview does not mark days in the past (the server refuses them with a message); guest messages open the Messages screen, not the thread; the Calendar grid starts below the first screen on a 924px window because of the alerts above it; no-show and cancel are not on the Arrivals row; Rates/Staff/other screens are still unchecked against personas.md.

### Round 5h: the open items from 5g (2026-11-24)
Fixed, each test first:
- Price of kept nights: a reschedule now keeps the sold price of every night the guest already holds and prices only new nights at today's rate (Go test failed with 45000 against 35000, passes now).
- Past nights: the drag ghost turns red and a message says "Those nights are in the past." (Playwright, failed first). The end of a stay already in the house can still change.
- Group dates: each room after the first has its own arrival and departure, empty meaning "same as the booking" (Playwright, failed first). Seen in Neo: a divider and a larger gap now separate the rooms and the fields of a room; before, Room 2's heading read like another field.
- Guest messages: each row opens that guest's thread in Messages (unit test for the link, Playwright for the page, which fails without the change and passes with it).
Checked and left as they are:
- No-show and cancel on Arrivals: Cancel and No-show are one click away in the booking panel (a row opens it), and the no-show alert in the attention list offers "Mark as no-show" directly once it is late (seen in Neo). A third button on every row would crowd the main action.
- Drag to another room type: not built. A different type means a different rate plan and a different price, and the plan cannot be chosen by a drag. The panel shows the room type; to change it the desk cancels and books again, or uses the existing move in the API later.
- Calendar grid below the first screen: measured at 924px high, the attention rows and Bookings without a room take 460px and four of six rooms show. The desk's order (alerts, unassigned, grid) is what personas.md asks for, so it stays. A compact alert list is a possible later change.
Tests: Go all pass, vitest 180, Playwright 102.
Open: a group drag assigns only the first room; the shared dates do not carry into a room that already has its own; not seen by eye: phone and tablet, the red ghost for past nights.

### Round 5i: Guests as Lan, front desk (2026-11-24)
Persona row: Guests exists to find a guest and see their stays; front desk needs to find a guest fast; the main action is to open a guest. Revenue sees names only.
Visual gate before (Neo, Lan): the search box is first but not focused, so finding a guest took a click first; the panel was plain muted text with a bare "Stays" heading, no sections, no pinned action; email and phone were not links, so calling or writing meant copying; a returning guest could not be booked again from here.
Four questions: search (value high, was one click short); list (name, email, phone: value fine, space fine at 52px rows); panel contact (value high, was not actionable); panel stays (value high, kept); "Book again" (value high, was missing).
Fixes, each test first: the search takes focus on arrival (unit test and Playwright); the panel has Contact and Stays sections (Notes when there are some), mailto and tel links, and a pinned Book again that opens the Calendar's New booking with the guest's name, email and phone filled in (Playwright). Revenue gets no contact and no Book again, as before.
Design system rules: Detail 1 pass after the fix (main action pinned in the panel footer); Form sections pass; Always 1 pass (the search is first and ready).
Tests: vitest 181, Playwright 104 pass.
Open: the list cannot tell two guests with the same name apart (no last stay or stay count column, needs the API); a stay in the panel opens the calendar, not the booking panel; revenue's sidebar has no Guests link although personas.md lists names-only access for revenue (a test for revenue on /guests found no guest rows, so the persona row or the navigation is wrong and needs a decision); phone and tablet not seen by eye.

### Round 5j: revenue and Guests settled, then Payments as Lan (2026-11-25)
Revenue and Guests: decided that the navigation is right and the persona row was wrong. Revenue sets prices and channels and never needs a guest list or contact details, so docs/personas.md now lists Guests for owner, manager and front desk only, and names Book again as that screen's second action. A nav test guards that revenue cannot open /guests (it passed at once, so it is a guard, not a failing-first test).

Payments as Lan. Persona row: show money taken and refunds waiting; owner and manager decide refunds; front desk sees what was taken. First thing: refunds waiting, then taken today against yesterday; main action: approve or reject (not Lan's).
Visual gate before (Neo): three stacked cards, the first of them an empty "Refunds waiting" that Lan cannot act on, a subtitle that talks about refunds, and nothing about what guests still owe, which is the cash-up question.
Four questions: refunds list for front desk (value low when empty, space high, hidden when empty; shown read-only when there are some); refunds list for manager and owner (value high even when empty, kept); Still to collect (new, value high: what guests here today owe, with a link to Arrivals); taken today with methods and yesterday (kept); subtitle (copy fixed for the desk).
Fixes, each test first: Still to collect tile and "See who owes" link; empty refunds hidden for front desk, kept for manager (guard); desk subtitle.
Design system rules: Always 1 pass (the money question comes first for this role); Always 8 pass (each figure says what it is: guests here today, payments and yesterday); Cards pass (tiles equal height, 16px radius).
Tests: vitest 181, Playwright 106 pass. Seen in Neo as Lan: Still to collect $240.00 for 1 guest, Taken today $0.00, no refund card.
Open: no per-method breakdown or who took each payment for the shift (the API does not return the staff member); the list of payments taken is only today, so a cash-up that spans midnight cannot be done here; phone and tablet not seen by eye; manager and owner Payments not re-checked by eye this round.

### Round 5k: Payments re-run in Neo, and its open items (2026-11-25)
Why this round: round 5j was checked in Neo but the tab opened in a background window, so it was not seen. Neo's tabs open in the background and cannot be brought to the front, so this session is named "payments check" (its own tab group) and every step is in the transcript with a screenshot.

Re-run as Lan, front desk, with a real $100 cash payment taken through the UI (Arrivals, Ana Reyes, Money tab, Take payment):
- Found by eye, not by any test before: in the Money tab the payment Method switch was squeezed beside Amount and Note, so "Card terminal", "Bank transfer" and "Other" overlapped. The switch now has its own full-width row (Playwright, failed first: the word did not fit its button).
- Still to collect fell from $240.00 to $140.00 after the payment; Taken today $100.00; a Cash tile $100.00; the table shows Ana Reyes, $100.00, Cash, Taken by Lan Vo, time, Paid.
- Copy: "1 payments" is now "1 payment" (failed first). The Cash tile said "today" over a wider range; it now says the days (failed first).
Open items from 5j, closed:
- Who took each payment: the API list returns takenBy (Go test failed first), and the table has a Taken by column.
- Cash-up across midnight: From and To days; the headline, the list title and the comparison ("the period before") follow the range; Still to collect shows for today only (Playwright, failed first). Seen in Neo: Taken Nov 24 to Nov 25, $100.00, 1 payment.
- Per-method breakdown: the method tiles already existed; they now carry the range.
- Phone and tablet: checked by eye with the page embedded at 390 and 768 wide. No sideways scroll (375 inside 390), bottom bar on the phone. At tablet width From and To stacked; they now sit side by side (Playwright, failed first on the old layout).
- Manager and owner: seen as manager. Persona row says deciders see Refunds waiting first; the screen led with the money tiles. Refunds now come first for manager and owner, and stay below for the desk (Playwright, failed first).
Tests: Go all pass, vitest 181, Playwright 112. Two of my new tests failed on their own wording (a text match that also hit the Taken by header, a label that hit two fields) and were fixed.
Open: the owner view was not opened by eye, only the manager's (same role rules in code); a payment on a past day was not seen by eye with several rows; a night auditor may want a time of day, not whole days.

### Round 5l: Messages as Lan, front desk (2026-11-25)
Persona row: answer guests; front desk replies; unread first; main action Reply.
Visual gate before (Neo, with guest messages inserted into the dev database): the list said "unread", so a guest whose question was opened but not answered would drop out of the front desk lists and be lost; an answered guest still showed "1 unread"; no time on a thread; the conversation opened in a hand-built card under the list, not the side panel; no booking context when answering.
Fixes, each test first: a guest waits when the last message is theirs, whether read or not (unit tests; the lists on Calendar and Arrivals use the same rule); waiting guests come first, the one waiting longest on top, with a "Needs reply" badge and the time; the conversation opens in the side panel with the code, the dates, an Open booking link and a pinned Send reply; Ctrl+Enter sends and a toast confirms; link and message layout fixed after looking in Neo (link was the browser's blue).
Tests: vitest 182, Playwright 114 pass. Seen in Neo as Lan: list order and badge, the open panel with the typed reply.
Open: no canned replies or templates (early check-in, parking), no SMS or WhatsApp, the list shows the last message only, phone and tablet not seen by eye, owner view of Payments with several rows not seen by eye (round 5k open item), time of day in Payments left as whole days on purpose.

### Round 6: Phase 1 screens as Lan, front desk (2026-11-25)
Why this round: the Phase 1 work (header search, chained footer, Undo toasts) was checked in Neo for whether it worked, not against the design system. This round checks it against `docs/design-system.md` by rule number, `docs/personas.md` and the philosophy in `docs/target-model.md`, at 1280, 744 and 390. Baseline: vitest 198, Playwright 121, ai-design-check no findings.

#### Stay panel, Booking tab and footer, as Lan at 1280, 744, 390
Purpose (personas): "Each arriving guest gets a room, pays and checks in in under a minute." Lan decides which room to give and whether to take payment now.
Visual gate: fail. The eye lands on the dark footer button, which is right, but the body leads with the guest's email and phone, then the stay. Lan's first question is the room. At 390 the footer is two rows (method menu, then button), 160px of an 880px screen, and the body scrolls under it.
Design system rules:
- Detail 1 and 5 (money and the decision first): fail. Balance is in the header, but the body starts with Guest contact, not the Stay and room.
- Avoid 12 (no dropdown for 5 options or fewer): fail. The footer method menu has 5 options.
- Always 4 and Screen sizes (44px targets on mobile and tablet): fail. Booking, Money and Notes tabs measure 36px at 390 and 744.
- Form 7 (money effect before saving): partial. The footer says the amount but the method choice is hidden in a menu.
- Detail 1 ("Other actions" until a menu exists): pass, with no menu yet.
- Must not 10 (destructive apart from primary): pass. Cancel is in the body, the primary is in the footer.
- Type scale (at most 3 sizes): pass, 20, 14 and 12 measured. Radius: pass, 12 controls, 999 badges, 8 inside the segmented control (nested radius).
- Section gaps: pass, 24px between groups measured.
- Philosophy 2 (the next step is the button): fail for later arrivals. A booking that arrives on a later day got "Assign, take payment and check in". The server refuses check-in before the arrival day, so the chain would take the money and then fail. Severity: wrong action, money moved.
- Philosophy keyboard (Ctrl+Enter confirms the primary): fail. Not built.
Findings:
1. Chain offered check-in for a stay that arrives later (money taken, check-in refused). Cannot use.
2. Method menu in the footer with 5 options, and a heavy two-row footer on a phone. Slows the task.
3. Tabs are 36px on touch widths. Slows the task.
4. Body order puts contact before the room. Slows the task.
5. No Ctrl+Enter. Slows the task.
6. "Refund the rest" is disabled with no reason shown. Slows the task.
Changes:
1. A stay that arrives later offers "Assign 102", "Take $240.00" or both, never check-in, and says when check-in opens. Why: money must not move for a step the server will refuse.
2. The payment method moves into a labelled group in the body, "Take payment at check-in", as one row of choices with Pay later; the footer is one button. Why: 5 options are choices to see, and the footer stays one row on a phone.
3. Segmented tabs are 44px high on touch widths. Why: a thumb target.
4. The Stay group comes before Guest. Why: the room is the decision.
5. Ctrl+Enter presses the footer button in every side panel. Why: the front desk works fast on a keyboard.
6. The disabled refund button says "Write a reason to refund." Why: a disabled control says why.

#### Money tab, as Lan at 1280
Visual gate: pass with fixes. Blocks are clear (Folio, Payments, Refund).
Design system rules: Always 5 and format (dates use one formatter): fail, folio lines read "night of 2026-11-25". Status badge (same word and colour everywhere): partial, a refund status is plain muted text while a payment status is a badge.
Findings: 7. Raw ISO dates in folio lines. Changes: 7. Dates in a folio line show as "Nov 25". Why: one date format on every screen.
Not done: refund status as a badge (needs a tone for each of four states and a look at the Payments screen, left for the Money screen redesign).

#### Header search, as Lan at 1280, 744, 390
Purpose: find a guest, a booking or a room (Search 5).
Visual gate: fail at 744. The box is 231px wide and the results list takes that width, so "ZU896QDQ · 2026-11-25 to 2026-11-27" wraps to two lines.
Design system rules:
- Search 2 and 4 (list says what matched; empty result says what was searched): fail. "No booking found" does not repeat the words typed.
- Always 5 (one date format): fail. Results show 2026-11-25.
- Screen sizes, Tablet header (search collapses to an icon): fail. It stays a 231px box.
- Mobile header: pass, no search box on a phone.
- Keyboard (`/` for search): partly. It works but nothing on screen says so.
Findings: 8. Raw ISO dates and no status in results. 9. Narrow results list. 10. Empty result does not name the search. 11. The `/` key is not discoverable.
Changes: 8. Results show "Nov 25 to Nov 27" and the status word. 9. The results list is at least 20rem wide. 10. The empty result reads "No booking found for ana". 11. The placeholder ends with "Press /". Why: the desk finds a booking by phone in 2 seconds.
Not done: the tablet icon collapse (needs a header layout decision for all roles); arrow keys through the results (Enter opens the first, Tab reaches the rest).

#### Toasts with Undo, as Lan
Visual gate: fail. After pressing the footer button at the bottom right of the panel, the confirmation appeared at the bottom left of the window, 1200px away from the eye.
Design system rules: Toast (confirms a finished action, offers Undo): partial. The message is right but far from the action.
Findings: 12. Toast far from the button just pressed. Changes: 12. While a side panel is open the toast sits inside it, above the footer, full width of the panel. Why: the result and Undo appear where the eye already is.

#### Cancel dialog, as Lan
Design system rules: Dialog (states the effect and names the choices): partial. Title "Cancel this booking?" names no guest.
Findings: 13. Changes: 13. The title names the guest: "Cancel Ana Reyes's booking". Why: the desk confirms the right booking.
Not done (all screens above): the panel footer has no secondary button or three-dot menu yet and "Other actions" stays a block (target model 4.2, Phase 2); the assign button beside the room menu duplicates the footer for a stay that arrives today; the cancel-risk block uses 100px of the Booking tab for a check-in job.

#### Round 6 result, seen in Neo as Lan after the fixes (2026-11-25)
Screenshots, before and after, are in `docs/audit-shots/round6/`.
- Stay panel, 1280: the Stay and room group is first, then the payment choice, then Guest. Gaps between groups measured 24px each. The footer is one button. Visual gate: pass. Not fixed and left on purpose: the cancel-risk block is still about 100px tall for a check-in job, and "Other actions" is still a block, not a menu.
- Stay panel, 744 and 390: found by eye after the first fix: five payment choices ran into each other at 390 ("Card termiBahk transOther"). The choices now wrap their words inside their box. A test checks that no choice's words are cut. Tabs are 44px, the footer is one row of 80px or less. Visual gate: pass.
- Money tab: the folio line reads "Deluxe, night of Nov 25". Seen by eye.
- Toast: inside the panel, above the footer, with Undo beside the message. Seen by eye, and a test checks the position.
- Cancel dialog: "Cancel Ana Reyes's booking". Seen by eye.
- Header search: results show "Nov 25 to Nov 27" and the status, the list is at least 26rem wide, the box says "Press /". Seen at 744 in a small frame only; the empty-result wording is covered by a unit test and not looked at by eye.
- Later arrival chain: a unit test proves no money is taken for a check-in the server would refuse. Not looked at by eye, because the test hotel has no booking for a later day.
Two tests the audit added caught real defects on the way: the token test (a literal 22rem and a media width that is not a breakpoint) and the phone test.

### Round 7: the demo day, first look as Lan, front desk (2026-11-25)
Why: `HOTEL_DEMO=1` (see `docs/demo-hotel.md`) fills the hotel with a working day. Screenshots are in `docs/audit-shots/round7/`. This was a first look, not a full audit: Arrivals and Calendar at 1280 only, other roles and widths not yet looked at.
Findings, in order of harm:
1. Calendar: the board is not on the first screen. "Needs attention" (5 full-width rows), "Bookings without a room" and "Guests waiting for an answer" push the grid down by about 600px. The same guest appears twice in the alerts (Ana Reyes: no room, and owes $240.00; Cy Dao the same). Philosophy 3 and 5 and design rule 1 (lead with what this role came to do). Fix belongs to phase 2 (Today): one row per guest, the grid first.
2. Money reads two ways: alerts say "240.00 USD still to pay", the tables say "$240.00 due". Design system, Always 5 (one money format).
3. "Guests waiting for an answer" shows "Nov 25, 2026, 7:27 PM", not how long they have waited. The desk needs "40 min", not a clock time (target model 4.4).
4. Arrivals: the row buttons differ by guest (Assign room; Check in with Take payment; Check in alone; Take payment alone). That is correct, since each follows the stay, and it reads clearly. Pass.
Not done: all three need the Today screen (phase 2) or a change to the alert text in the API; they are listed here so the next round starts from them.

### Round 8: the demo day, every role (2026-11-25)
Looked at with `HOTEL_DEMO=1`, in Neo: front desk (Messages, Payments), manager (Overview, Rooms), housekeeping at 390 (Rooms), owner (Overview). Round 7 covered front desk Arrivals and Calendar.
Findings, worst first:
1. Housekeeping and Rooms: rooms 102, 105 and 106 carry an "Arrival today" badge, but the guests in them arrived and left today. No guest is arriving into them. The badge decides the order of the day, so a wrong badge sends the housekeeper to the wrong room first (HP1). Cannot use.
2. Rooms (manager and housekeeping): the same rooms appear in "Cleaning today" and again under "To clean (4)", and that table lists every room (16, clean ones with "Mark dirty"), while its title says 4. Wrong count, duplicate rows.
3. Housekeeping at 390: no "mine". Every housekeeper sees every room (HP1, MP2). The buttons in "To clean" wrap as 2 plus 1.
4. Manager Overview: the arrivals list shows two guests with no room and two dirty rooms but offers no action ("Send to Tuan", MP2). The menu has 23 entries and scrolls (OP1).
5. Messages: the list shows "Nov 25, 2026, 6:25 PM", not how long the guest has waited (round 7 finding 3, same on Calendar and Arrivals).
6. Payments: all payments say "Taken by Linh Nguyen" because the demo seed used the owner. Not a screen flaw; the demo should use the front desk.
7. Owner Overview: decision first, then the month, 14 nights, changes. Pass. Occupancy last 14 nights reads 0% because the demo has no past.
Plan for this run (phase 2): fix 1 and 2 test first; build Today for the front desk (finding 1 of round 7, finding 5 here); put the Calendar board back on the first screen; assign rooms to a person with the manager's Send to action; housekeeping sees its own rooms first.

### Round 9: phase 2 first slice, seen in Neo with the demo day (2026-11-25)
What was built, and what a look at it found.
- Today for the front desk (`/today`, home and first menu item). One row per guest, with every reason: "No room yet. Owes $240.00. Waiting 40 min: ...". The wait is a duration, not a clock time. Then Arriving today (ready guests), In the house, Rooms not ready for an arrival, Money to collect. Seen at 1280, 744 and 390. Visual gate: fail first (every row button was filled green, so five primary buttons in one view), then pass after the row buttons became secondary. Left as is: the guest name wraps to two lines in the narrow first column at 744 ("Ivan Petrov").
- Calendar: the board starts above 420px now. The alerts, waiting messages and Needs attention rows moved to Today. A browser test checks the position.
- Rooms: the wrong "Arrival today" badge is fixed in the API (a guest who has arrived and left is not an arrival). "To clean (n)" lists only rooms that need cleaning and are not already in "Cleaning today"; the rest are under "Other rooms (n)". Each room is on the screen once. A manager gives a room to a housekeeper from a select in the row; the housekeeper sees "Yours" and those rooms first, then rooms nobody has, and not other people's.
- Walk-in (F5): "Book and check in" in the new booking dialog books, takes the first ready room and checks in. The journey test allows 2 actions plus typing and uses 2. When the arrival is today it is the main button and "Create booking" is quieter. A hint in a panel footer now takes its own line above the buttons.
Not done in phase 2: Today for the manager and the owner (their home is still Overview); the day list for tablet; housekeeping "report a problem with a photo"; the old `/arrivals` screen is still used by the manager and owner menus; Rooms still shows five filled "Mark clean" buttons.

### Rooms as housekeeping and owner at 390 (2026-11-27)
Purpose: ready rooms in the right order (personas: Rooms, H: ready rooms in the right order).
Role and actions: housekeeping, 1 action per room (Start, Mark clean, Inspect); owner and manager also assign, hold and report.
Visual gate: fail before, pass after (Neo screenshots at 390 sent to the owner).
Design system rules: Sizes Mobile list (stacked rows, 2 lines, badge right): fail before, pass after. List 3 (tap opens the detail): fail before, pass after. List 7 (mobile rows show nothing else): fail before, pass after. Cards 4 to 7 (badge, at most 2 lines, one action, same footer): fail before (up to 3 actions), pass after. Avoid 1 (no cards for long lists): fail before for Other rooms, pass after (rows). Always 1 (the one thing leads): fail before, pass after (first room is the one primary button). Detail 1 (main action pinned, others in a labelled block): pass.
Findings:
1. Every room was a box of 3 to 4 equal full-width controls, including selects (slows the task, severity high).
2. Nothing marked which room to do first.
Changes:
1. Work rooms are cards with one action; the long list is two-line rows. Why: a housekeeper on a phone reads one thing per room.
2. A tap on any card or row opens the room with the other actions (assign, service hold, needs inspection, report) in an "Other actions" block. Why: List 3 and Detail 1.
3. The first room to clean takes the primary style. Why: Always 1.
4. Report a problem from a room is now 3 actions (room, Report problem, send), matching the 3 steps in docs/journeys.md H4.
Not done: tablet (640 to 1023) still shows the table with a More menu in the actions column; not looked at in Neo at 744.

### Account and header (2026-11-27)
Changes: the sign-out icon left the header; the account (initials, name, role, text Sign out) sits at the sidebar foot and at the end of the phone More sheet. Why: a lone logout icon invites a mis-tap and says nothing; the header keeps the hotel, search, Help and the bell.

### Stay registration for foreign guests (2026-11-27, phase 5, journeys F15 and G3)

Purpose: the local temporary residence declaration of a foreign guest. The desk types or scans the passport in the Documents tab of the Stay panel, or the guest does it the day before arrival from the manage link. Roles: owner, manager and front desk read, save and export. Housekeeping and revenue never see passport data. Journeys: F15 (front desk, 3 actions) and G3 (guest, 5 actions), both with end-to-end tests that fail over budget.

Rule table (docs/design-system.md and docs/design-rules.md):

| Rule | Result | How |
| --- | --- | --- |
| Rules 1 and 2 (lead with the one thing; group by purpose) | Pass | The Documents tab opens on the status badge, then the fields. The footer holds the one primary action, "Save registration". |
| Rule 3 and Always follow 10 (long lists have search) | Not applicable | The export is a file, not a list. |
| Rule 4 and Form 1 (form in a side panel or full page) | Pass | Desk form is a tab of the side panel. Guest form is on the manage page. Both use the shared `RegistrationFields`. |
| Rule 6 and Form 4 (smart defaults) | Pass | Document type starts as passport, the name starts as the booking name. Sex and nationality stay empty on purpose, because a guessed value would be a wrong legal record. |
| Rule 7 (empty states say what to do) | Pass | A stay with no record shows "Not registered" and the empty form. |
| Rule 8 and Always follow 2 (shared components, layer 2 tokens) | Pass | `Field`, `Select`, `FormGrid`, `PanelSection`, `StatusBadge`, `Button`. No literal values (tokens test passes for the new files). |
| Rule 9 (words follow no-ai-slop) | Pass | Plain labels, sentence case, no emoji. Guest words exist in all 10 guest files. The 9 draft languages need native review. |
| Rule 10 (ai-design-check, desktop, phone, right-to-left) | Pass in the journey tests | F15 at 1280 and G3 at 390 run axe and the sideways-scroll check. Right-to-left was not looked at by eye. |
| Rule 11 (audit one role at a time) | Pass | Front desk and guest walked by the journey tests. |
| Detail 1 (one main action pinned in the footer) | Pass | "Save registration" submits the form by its id. |
| Form 5 (errors beside the field, in words) | Partly | A missing required field shows one message above the footer. Per-field errors are not built. |
| Form 6 (the Save bar says what it does and shows saving) | Partly | It names the action. No saving state, because the call is fast and a second save only repeats the same record. |
| Form 8 (closing with unsaved changes asks first) | Not done | The panel's own dirty flag is not wired to this form. |
| Avoid 6 (colour is not the only signal) | Pass | The badge always carries a word: "No registration", "Received from the guest", "Checked by the desk". |
| Must not 8 (no private data to more roles) | Pass | The API uses the reservation edit permission, which excludes revenue and housekeeping. The guest link returns only a status, never the passport. A test checks both. |
| Must not 9 (no one-click destructive action) | Pass | Nothing is deleted. A record the desk checked cannot be overwritten by the guest (409). |
| Must not 11 (a failed save keeps the form) | Pass | Errors show under the form and the typed values stay. |
| Poor connection and photos | Pass | One image, png or jpeg, up to 2 MB, checked in the browser and again on the server by its first bytes. |

Changes and reasons:

1. Today and the day list show "No registration" for a foreign guest with a live stay and no record. Why: the desk must see who still needs a passport before check-in (F15).
2. The Guests screen has "Export registrations" for the last 30 days. Why: the file for the local registration must be one click from where the desk already works.
3. A guest counts as foreign when the country on the guest is filled and is not Vietnam. Why: the booking form does not always ask for it. A guest with no country is not flagged.

Not done: the document photo cannot be removed once saved. Nothing reads the photo automatically (no scanning, the file input only takes a picture). The export has one fixed column set and no choice of format. Tablet width was not looked at in Neo.
### Invoices, as front desk, manager and owner (2026-11-27)

Purpose: journey O2 and OP5, a tax invoice for a paid stay. Personas: Lan (front desk) issues, Daniel (manager) and Linh (owner) void, Linh sets the seller details. The legal invoice is made in the provider's portal, so the screen says "Issued outside the app" and the desk types the provider's number and series.

Design system rules, checked one by one:

| Rule | Where | Result |
| --- | --- | --- |
| Always 1, lead with the one thing | Stay panel, Money tab: the Invoice block sits under the folio totals and shows one primary action, Issue invoice, or Print and Reprint once issued | pass |
| Always 2, shared components and layer 2 tokens | `InvoiceBlock.svelte`, the list and the print page use Button, Field, SidePanel, Dialog, DataTable, SearchBox, FilterChips, StatusBadge, PanelSection and tokens only; `tokens.test.ts` passes for the new files | pass |
| Always 5, money in the hotel currency | `formatMoney` everywhere; VAT and net shown apart on the print view | pass |
| Always 6, logical CSS | `inline-size`, `text-align: start` and `end`, `padding-block-start` | pass |
| Always 8 and 9, say what a number is compared with, show the effect | The form shows "Total $120.00, with 8% VAT included" before Issue | pass |
| Always 10, list search and filters | Money, Invoices: search box, Segmented status filter, removable chips | pass |
| Form 1, side panel for forms | Buyer form and seller details are side panels; only Void is a dialog, because it is a decision | pass |
| Form 6, named Save bar, disabled with a reason | "Issue invoice" is disabled until the buyer name and provider number are given, and the reason is written beside it | pass |
| Form 7, effect before saving | See Always 8 | pass |
| Avoid 11, disabled buttons with no reason | Void invoice stays disabled until a reason is typed, and the field is labelled | pass |
| Must not 8, no private data to more roles | Revenue has no Money tab, the invoice routes need the payments permission, and the list shows names the desk already sees | pass |
| Must not 9, destructive action names its effect | Void asks for a reason and says the number stays used | pass |
| List 3, a click on the row opens the detail | A row opens the printable invoice | pass |
| List 7, mobile rows show main text, one supporting line, status | DataTable rows at 390 wide | pass |
| Detail 1, one main action pinned in the footer | The Stay panel footer is unchanged; the invoice action lives in the Money tab body, because the footer follows the stay's next step | note |

Checks run: `journeys-invoice.spec.ts` (3 actions for the desk, 1280 wide, axe and overflow on the print page, print media hides the menu), seen in the browser at 1280 and 390 wide.

Not done: no check at 744 wide or right to left by eye, no translations (staff screens are English only), the Invoice block does not show on the Stay panel's Booking tab.
### Weekly numbers (M7) and cover a gap (M5) (2026-11-27)

Journeys: M7 (Money, Reports, 2 clicks) and M5 (Rooms, By person, 2 actions), from `docs/journeys.md`.

#### Reports: Weekly numbers (owner and manager)

Purpose: tell the owner and manager how the last 7 nights went against the 7 before, and what the next 14 nights have picked up. Role: the manager (Daniel) answers for the day running, the owner (Linh) for the hotel earning; revenue (Rita) has no access to reports.

Rule table (`docs/design-system.md`):

| Rule | Result | Note |
| --- | --- | --- |
| Always 1 (lead with the one thing) | pass | the weekly numbers sit first, the stays export below |
| Always 2 (shared components, layer 2 tokens) | pass | Section, StatTile, DataTable, Button, LoadState; `tokens.test.ts` passes |
| Always 3 (label every group) | pass | the block is a region named Weekly numbers; the table is named Next 14 nights |
| Always 4 (focus, name, 44px) | pass | shared Button, table has a name |
| Always 5 (hotel currency, locale) | pass | `formatMoney` with the property currency, `formatDay` for dates |
| Always 6 (logical CSS) | pass | grid only, no left or right |
| Always 7 (headings name the subject, sentence case) | pass | |
| Always 8 (say what a number is compared with) | pass | every tile reads "Last week" and the value |
| Always 12 (375, 744, 1280, right-to-left) | partial | 1280 by the journey test (no sideways scroll, axe clean); 390 and 744 by screenshot; right-to-left not looked at |
| Always 13 (labels 40% longer) | not checked | |
| Avoid 1 (cards for long lists) | pass | the 14 nights are a table |
| Avoid 5 (more than 3 text sizes) | pass | the tile figure is counted apart |
| Avoid 10 (page scrolls sideways) | pass | asserted in the journey test |
| Cards 5 (stat tile: label, value, compared with) | pass | |
| List 2 (numbers align right) | pass | the three night columns |
| Must not 1, 2, 4, 5, 6 (tokens, grey text, emoji, effects) | pass | |
| Must not 8 (private data) | pass | a front desk person gets 403 from both routes (Go test) |

Findings and changes (each with its reason):
1. Reports was one CSV and no numbers. Added occupancy, ADR and RevPAR for the week against the last week, and the pickup for the next 14 nights. Why: MP5 and M7.
2. Each tile says "Last week" with the value. Why: Always 8.
3. The section note says what ADR, RevPAR and pickup mean. Why: the words are jargon (XP4) and the owner may not know them.
4. A "Download weekly CSV" button gives the same figures. Why: M7 asks for an export; the old stays export is unchanged.
5. The figures are worked out in Go (`api/internal/reports/weekly.go`) and tested with a seeded hotel. Why: one place for the arithmetic, so the screen and the CSV cannot disagree.

Limits: the week is the 7 nights before today (not Monday to Sunday). Pickup counts room nights on stays that are not cancelled or no-show. A property with no inventory rows for a past night (the hotel did not exist yet) shows 0% for it.

#### Rooms: By person (owner and manager)

Purpose: when a housekeeper is away, the manager moves that person's rooms to someone else. Role: Daniel and Linh (assign); housekeeping never sees the switch.

| Rule | Result | Note |
| --- | --- | --- |
| Always 1 (lead with the one thing) | pass | By room stays the default; the switch is one control above the list |
| Always 2 (shared components) | pass | Segmented, Select, DataTable, MoreMenu, SidePanel |
| Always 3 (label every group) | pass | one region per person, named with the room count |
| Always 4 (focus, name, 44px) | pass | each Select has a name, "Move room 104 to" |
| Avoid 3, 4 (no form over a list, no dialog form) | pass | |
| Avoid 6 (colour alone) | pass | no new colour |
| Avoid 12 (long dropdown for 5 options or fewer) | pass | the view choice is a segmented control; the target person is a select because staff can be many |
| Avoid 13 (content that moves) | pass | the list changes only after a choice |
| Tables and phone (Sizes Mobile list, List 3, List 7) | pass | the same room table as By room, so a phone card keeps one action and Move to sits in the room panel |
| Must not 9 (no one-click effect without naming it) | pass | the toast names the room and the person and offers Undo |
| Must not 1 to 6 (tokens, grey, emoji, effects) | pass | `tokens.test.ts` passes; a literal `52px` that was already in this file now uses `--row-height` |

Findings and changes:
1. A room could be given to a person one row at a time, with no view of one person's work and no Undo. Added By room and By person, one list for each housekeeper, Move to... on a room and Move all rooms to... on a person. Why: M5, MP2.
2. Every move shows "Room 104 moved to Hoa Dang." with Undo. Why: FP8, Must not 9.
3. The toast code in `run` ignored its message and its Undo, so the existing room status Undo never showed. Fixed. Why: the new Undo needs it and the old one was silently broken.
4. A room nobody had cannot be undone, because the assign endpoint only gives a room to a person. Not changed; marked in the code with a `shortcut:` comment.

Not done: no drag and drop (not asked for). Phone and tablet of By person looked at by screenshot only (see the run notes).
### Journeys H4, X1 and X2 (2026-11-27)

Journeys: H4 (report a problem with a photo, Tuan, 390 wide), X1 (a new hotel starts, owner, 1280 wide), X2 (an OTA booking arrives, Lan, 1280 wide). Screens changed: Issues (photo field and photo column), Sign-up (new, in the auth column), Today (a hotel with no rooms points to the checklist), Sign-in (one link).

Design system rules, one line each. Fail means it fails before the change.

| Rule | Screen | Result | Note |
| --- | --- | --- | --- |
| Form 1 (form in a panel or page) | Issues | pass | the photo sits in the existing Report a problem panel |
| Form 1 | Sign-up | pass | one page in the auth column, like Sign-in |
| Form 4 (smart defaults) | Sign-up | pass | time zone comes from the browser, currency starts as USD |
| Form 5 (errors say what to change) | Sign-up | pass | the server words name the field; the notice sits above the form, as on Sign-in |
| Form 6 (save bar names the action) | Sign-up | pass | "Create hotel"; it is never disabled, so no reason is needed |
| Form 7 (effect before saving) | Issues | not applicable | a photo changes no money, room or price |
| Always 3 (every group labelled) | Issues | pass | the photo has its own label and help line |
| Always 4 (focus, name, 44px target) | Issues | partly | the file input has a label and a description; its size is the browser's own control and was not measured |
| Always 12 (375, 744, 1280, right to left) | Issues, Sign-up, Today | partly | Issues at 390, Sign-up and Today at 1280, all by the journey tests; 744 and right to left not looked at |
| Avoid 7 (icons without text) | all | pass | no icons added |
| Avoid 11 (disabled with no reason) | Sign-up | pass | the first draft disabled the button until two fields were filled, so it was changed |
| Detail and List (photo on the issue) | Issues | pass | the photo is a column that shows only when the ticket has one |
| Must not 1 (no literal values) | Issues, Sign-up | pass | `tokens.test.ts` fails once, on `52px` in the Rooms screen, which this work did not touch |
| Must not 8 (no private data to more roles) | Issues | pass | a photo is served only to the roles that can already read the ticket, in the same property |
| Must not 13 (axe, overflow) | Issues, Sign-up, Today | pass | axe ran at the end of H4, X1 and X2 |

Findings and changes, with the reason:

1. A problem could not carry a photo. Added one optional photo, taken with the phone camera. Why: H4 says a ticket has a room and a photo, and a lamp is faster to show than to describe.
2. The photo label first held its help text, so the word "problem" in the help made the Problem field ambiguous for screen readers. Moved the help out of the label and linked it with `aria-describedby`.
3. There was no way for a new hotel to exist except a server command. Added Sign-up: hotel name, email, time zone, currency, then an emailed link. Why: X1. The link proves the address, so no invite or password goes through the browser. The same address twice looks the same as the first time, so the form cannot be used to find out who runs a hotel.
4. A new owner landed on an empty Today with no hint. Today now says "Set up your hotel" with a button to the checklist when the hotel has no rooms. Why: Always 1, lead with the one thing the role came to do.
5. Not done: the checklist has no "Property" row because sign-up makes the property; there is no way back to the checklist except the browser's Back, which the X1 test counts as a click; a sign-up form has no rate limit beyond one email per address.


## E-invoicing setup (E1), 2026-11-27

### E-invoicing as owner at 1280 and 390
Purpose: the owner chooses how the legal tax invoice is made (Manual, SePay eInvoice, Custom endpoint), connects it and tests it.
Role and actions: owner only (payments.configure). Choose, fill the boxes, Save connection, Test connection.
Visual gate: pass at 1280 and 390 after two fixes (see Findings). 744 and right to left not looked at.
Design system rules:

| Rule | Screen | Result | Note |
|---|---|---|---|
| Form 1 (form on a page, not stacked above a list) | E-invoicing | pass | its own Setup tab |
| Form 4 (smart defaults) | E-invoicing | pass | SePay starts on sandbox, the safe choice |
| Form 5 (errors say what to change) | E-invoicing | pass | the server names the field: "fill in Client ID" |
| Form 6 (save names the action) | E-invoicing | pass | "Save connection" |
| Form 7 (effect before saving) | E-invoicing | pass | the cancel note states what happens to a cancelled invoice |
| Always 1 (the one thing leads) | E-invoicing | pass | the choice comes first, the form follows |
| Always 3 (every group labelled) | E-invoicing | pass | "How invoices are made", "Connect <name>" |
| Avoid 11 (disabled with no reason) | E-invoicing | pass | Test connection says "Save your changes to test them." |
| Must not 1 (no literal values) | E-invoicing | pass | `var(--panel-width)`, tokens only |
| Must not 8 (no private data to more roles) | E-invoicing | pass | secrets are sealed, never sent back; the desk sees only the provider name |
| Always 12 (375, 744, 1280, right to left) | E-invoicing | partly | 390 and 1280 looked at; 744 and right to left not |

Findings and changes, with the reason:
1. The form used the multi-column grid, so the help text broke the columns. Changed to one column. Why: a form with long help text reads top to bottom.
2. Choosing a provider crashed the page (a bound field started as undefined). Every box now starts as a string. Why: the owner could not pick Custom at all.
3. The "Saved." notice pushed the form down. Moved below the buttons and cleared on edit. Why: no layout shift under the cursor.
4. The failed-test message began with an internal prefix. Now shows only the reason. Why: the owner can act on "connection refused", not on a code path.
5. Going back to Manual gave a 500. A test caught it first. Why: an owner who changes their mind must not be stuck.
6. The invoice form on the Stay panel asked the front desk for a provider number even when the provider gives it. Now it does not. Why: the front desk types nothing.

Not done:
- Viettel S-Invoice, MISA meInvoice, VNPT, BKAV and FPT have no public API documents, so no adapter was written. Use Manual, or Custom endpoint through an integrator.
- The SePay adapter was built from SePay's public pages and tested against a stand-in server only. SePay's field tables for buyer and items were collapsed in the docs, so those fields are unverified. Run it in SePay's sandbox before production.
- A SePay invoice still being made after 40 seconds is not recorded here. A second try would hit SePay's duplicate-reference rule. Staff must check the SePay portal first.
- SePay has no documented cancel call, so cancelling here records it but staff cancel in the SePay portal.
- Custom endpoint addresses may point at any http or https host. Only the owner can set one; block private addresses before this is offered to hotels that do not run their own server.
- Setting SECRETS_KEY on the real server is required before secrets can be saved. Losing the key makes saved secrets unreadable.

## Smart pricing phase 2: Channels and sales (2026-11-27)

### Channels and sales as owner and manager at 1280, 744 and 375

Purpose: show what each seller pays, what it costs in commission and what the hotel keeps, before any rule is saved.

| Rule | Screen | Result | Note |
| --- | --- | --- | --- |
| Form 1 (side panel, not stacked above a list) | Add channel or seller | pass | The list stays in view behind the panel |
| Form 3 (sections) | Add channel or seller | pass | Who sells, Price and commission, Effect, Rooms and dates |
| Form 5 (errors say what to change) | Add channel or seller | pass | "Type a percent between 0 and 100, such as 12 or 12.5." beside the field; the server refuses the same values |
| Form 6 (save names the action) | Add channel or seller | pass | "Save channel" |
| Form 7 (effect before saving) | Add channel or seller | pass | Guest pays, commission and you keep for the chosen night, worked out by the server |
| Form 8 (closing asks first) | Add channel or seller | pass | Uses the shared panel, which asks when the form is dirty. Not tried by hand |
| List 7 (phone rows) | Ladder and list | pass after fix | Stacked rows showed figures with no headings, so commission and you keep now name themselves below 640px |
| Always 1 (the one thing first) | Page | pass | The ladder comes first, because the owner came to see the effect of a rule |
| Always 8 (compared with something) | Ladder | pass | Own website row first, and "12% above" per seller |
| Always 12 (375, 744, 1280, right to left) | Page and panel | partly | 375, 744 and 1280 are covered by an overflow test, and 375 and 1280 were looked at by eye; right to left was not |
| Avoid 12 (no dropdown for 5 options or fewer) | Panel | pass | Type and price rule use the shared Choice |
| Must not 1 (tokens only) | Page | pass | Layer 2 tokens only, no literal px |
| Must not 4 (no emoji) | Page | pass | One Font Awesome icon, on the add button |
| Must not 9 (no one-click delete) | List | pass | Remove asks first, names the channel and says it cannot be undone |
| Must not 13 (axe, overflow, ai-design-check) | Page | partly | axe and overflow pass in Playwright; the ai-design-check checker was not run |

Findings and changes, with the reason:
1. Figures had no heading on a phone. Added a phone-only label. Why: "$110.21" alone does not say if it is the commission or what the hotel keeps.
2. The effect date showed as 2026-11-27. It now reads as a local day. Why: machine dates are slower to scan.
3. The tab sits between Yield rules and Promo codes, for owners and managers only. Why: revenue never saw commission before, and the brief set owner and manager as the editors.

Not done:
- Editing a saved channel in the panel. Today a seller is switched on or off, or removed. The API already has the change call.
- A Code column in the ladder. The table has no code yet, because codes belong to phase 3.
- Allotment is stored and shown but no booking uses it. Delete does not check bookings, because bookings do not point at a channel yet.
- Three-decimal currencies on screen. The web writes every currency except VND, JPY, KRW, CLP and IDR with 2 decimals, so KWD displays wrongly. The price function itself is tested with a three-decimal amount.
- Search, sorting and filters. The list is short.
- The state sweep in states.spec and the lists in navigation.spec do not include this screen yet.
- Right to left, German and Finnish text, and a Neo look at the merged screen.


## Approvals (suggestion record and page), 2026-11-27

### Prices, Approvals tab, as owner, manager and revenue
Purpose: one place to approve, reject or undo what the engines suggest, with the reasons shown.
Role and actions: owner, manager, revenue (same people as rates.edit). Approve one, approve all safe ones, reject, undo, read the reasons.
Visual gate: not done. No screenshot at 375, 744 or 1280, and no right to left or German length check. Checked by tests only: axe with data and with the panel closed, loading, error with retry, empty state, one Playwright journey.
Design system rules:

| Rule | Screen | Result | Note |
|---|---|---|---|
| Always 1 (the one thing leads) | Approvals | pass | the header button "Approve N safe changes" comes first, rows follow |
| Always 2 (shared components, layer 2 tokens) | Approvals | pass | DataTable, SidePanel, StatusBadge, EmptyState, Button, tokens only; `tokens.test.ts` passes |
| Always 4 (focus, names) | Approvals | pass | the row button says "Approve" plus the title for screen readers; axe is clean |
| Always 8 (compared with what) | Approvals | partly | the effect is a money figure with no comparison; the reason lines carry the comparison |
| Always 9 (reason shown) | Approvals | pass | "Why this suggestion" panel lists each reason line with its value and note |
| Always 10 (search, filters) | Approvals | not done | no search or filter yet; the list is short while only price engines exist |
| List 6 (page at 25 rows) | Approvals | not done | the list loads every open suggestion for the property |
| Detail 1 (main action pinned) | Approvals panel | pass | Approve sits in the panel footer, Reject next to it as secondary |
| Other: Toast | Approvals | pass | approve and batch show a toast with Undo for 5 seconds; reject has no Undo |
| Other: Empty state | Approvals | pass | says what belongs here and offers one button |
| Other: Loading, Error | Approvals | pass | skeleton rows; error says what failed with "Try again" (`states.spec.ts` runs it for each role) |
| Must not 8 (private data) | Approvals | pass | same roles as rates.edit; everyone else gets 403 from the API |
| Must not 9 (no one-click message to a guest) | Approvals | open | no handler exists yet. When the reply engine registers one, approving a reply must show the text and name the effect first |
| Must not 11 (failed save stays visible) | Approvals | pass | a refused action shows its message above the list and the list reloads |

Findings and changes, with the reason:
1. The first version marked a failed load as loaded, so the error showed without a retry button. `states.spec.ts` caught it. Now a failed load keeps the screen in its error state. Why: a person who loses the connection needs a way to try again.
2. Action errors (someone else approved first) show above the list, not as "could not load". Why: the list loaded fine and the message must say what happened.

Not done:
- Visual look at three widths, right to left and long German labels.
- Undo for a rejection. Only approvals can be undone, and an undone suggestion does not come back to the list.
- Real engines. The page is fed by the test route only; no engine calls `suggest.Add` yet.

## Rates (/prices/rates)

Checked against docs/design-system.md by rule number.

| Rule | Result | Note |
| --- | --- | --- |
| 8 (private data) | pass | Same roles as the old grid: owner, manager, revenue. Others get no tab and 403 from the API. |
| 11 (failed save stays visible) | pass | A failed save shows its message inside the open panel. |
| 12 (no dropdown for 5 or fewer) | pass | View and room type are segmented controls. |
| Forms in a 480 px side panel | pass | Set rates and the night panel. |
| Loading, error, empty | pass | LoadState with Try again; empty state with one button. |
| No hover-only function | pass | Every night opens by click or Enter; Review is a button. |
| Phone | pass | List only, one row per night, panel full screen. |

Not done:
- Last year column and line (no data for it), the rivals checked time, and the split of the suggested price into base, bookings, last Fridays and rivals (the engine gives sentences, not parts). The panel shows the engine sentences.
- Prices in millions ("1.85m"): the demo hotel here uses dollars, so cells show the plain currency amount.
- Keyboard drag selection: keyboard users open one night at a time or use Select Fridays and Saturdays.
- Today tag in the list view row.

## Revenue sources and Channels and sales upgrade

Screens: `/prices/sources` (new), `/prices/sales` (status strip, period control, revenue, share and nights columns, row panel, trend table and chart). Checked by rule number in `docs/design-system.md`.

| Rule | Result | Note |
| --- | --- | --- |
| Shared components, layer 2 tokens | pass | `LineChart` is new in `web/src/lib/ui`; the rest is existing components |
| Forms and details in a 480 px side panel | pass | source Details and channel status open in `SidePanel` |
| Loading, error, empty | pass | `LoadState` with retry; empty says "No bookings in this period" |
| No hover-only function | pass | chart points are buttons, the chosen one is written under the plot |
| Colour is never alone | pass | lines are named at their end, change is written as signed points |
| Private data | pass | owner and manager only; front desk, housekeeping and revenue get 403 from the API and no tab |
| Sideways scroll at 375 and 744 | pass | `sources.spec.ts` |
| Axe | pass | `sources.spec.ts` |

Not done:

- Look at three widths, right to left and long German labels.
- Compare "Previous" for the weekly step uses the same count of days, not the same weekdays.
- Agoda row panel shows the channel status message and fix; the list of refused dates is not stored by the sync log yet.
- Revenue is counted on the arrival day of a booking, card fees are not taken off "You keep".

# UX audit, profit (/money/profit)

Checked in the e2e demo at 1280, 744 and 375 px as the owner; manager and front desk are refused. Rule numbers are those of `docs/design-rules.md`.

| Rule | Result | Note |
|---|---|---|
| Four questions | Pass | Value: "Am I making money this month?" with the estimate first. Friendly: each row opens its parts and source. Space: tiles, staff bar, statement, trend, one column. Intuitive: one Edit costs button, empty state has one button |
| Tokens, icons, no emoji | Pass | `tokens.test.ts` passes; no icons needed |
| Must not 8 (private data) | Pass | Pay rates and costs are owner only; API returns 403 to every other role (`matrix_test.go`); the audit entry holds counts, never the rates |
| Loading, error, empty, no access | Pass | Skeleton rows, retry, "Add pay rates and fixed costs to see profit.", "Profit is for the owner." |
| Missing inputs | Pass | Estimate badge plus the named missing inputs (pay rate for a person, room cost for a type, fixed costs, staff hours) |
| Right to left | Not checked | Bar and target label use logical offsets; not looked at in a right to left browser |

Not done:
- Staff cost is zero until the duty and schedule units supply hours (`profit.NoHours`), so the screen shows "Staff hours" as missing.
- Discounts stay at zero: no discount records exist yet.
- The "Next week: Thursday and Saturday are 8 h short in housekeeping" line needs the schedule unit.
- The no-access text says "Ask the owner of this hotel", not a name.
- Extras cost is a percent of extras revenue, not a cost per extra.

## Extras (unit extras-channel)

Checked against `docs/design-system.md` by rule number.

| Rule | Screen part | Result | Note |
| --- | --- | --- | --- |
| List 1 | Extras table | pass | One main column, base price on the right, actions menu last. Cost, margin, sold and revenue show only from 1024px up. |
| List 2 | Numbers | pass | Money is right aligned with tabular figures. |
| List 6 | Paging | pass | 25 rows a page with "26 to 50 of 312" and previous and next buttons. |
| Form 1 | Add and edit extra | pass | Side panel at 480px. A change shows its effect (margin, hidden sellers, old folio lines keep their price) before saving. |
| Form 4 | Errors | pass | Errors sit in the panel in words. |
| Cards 1 | Tiles | pass | Two stat tiles only; the lists are tables. |
| Other: Empty state | No extras, no match | pass | Each says what belongs there and offers one button. |
| Other: Loading, Error | Screen | pass | Skeleton rows, then "Try again". |
| Must not 8 | Private data | pass | Cost, margin and revenue are never sent to front desk (API test) and the columns are not drawn. |

Not done:

- The "What to change" link goes to `/money/reports`, which the forecast-reports unit builds.
- The demo hotel has no extras and no sellers, so a first look needs them added.
- Right to left and long German labels were not looked at.

## Duty: My shift and Desk kiosk, 2026-11-27

### My shift (phone, 390 wide) and Desk kiosk (tablet, 744 wide)

Purpose: let a person say that they are working, and let a manager see who is. Role and actions: every role clocks themselves in, takes a break and clocks out; front desk runs the kiosk; owner and manager fix a forgotten shift. Visual gate: looked at in Neo at 1280 and 390 wide against the boards `Employee-*` (see the commit notes). Checked by tests: axe with data, no sideways scroll at 375 and 744, right to left, Playwright journey `duty.spec.ts`.

| Rule | Screen | Result | Note |
|---|---|---|---|
| Always 1 (the one thing leads) | My shift | pass | one full width "Clock in" button, or "Clock out" with a quiet "Start break" |
| Always 2 (shared components, layer 2 tokens) | both | pass | Card, Segmented, Dialog, SidePanel, Field, StatusBadge, LoadState; new tokens `--control-height-big`, `--control-height-tall`, `--keypad-width`, `--pin-dot-size`, `--avatar-size`; `tokens.test.ts` passes |
| Always 4 (focus, names) | both | pass | keypad keys name their digit, the keyboard types digits, Enter submits |
| Always 8 (compared with what) | My shift | partly | "Shift ends 15:00" is shown, but "on time" needs the published schedule, which is a later unit |
| Detail 1 (clock out always asks) | both | pass | a Dialog states the minutes left before the planned end |
| Other: Loading, Error | both | pass | skeleton rows, "Try again"; with no signal the clock buttons still work and the action waits on the phone |
| Other: Empty state | Kiosk | pass | says nobody works here and where to add people |
| Must not 8 (private data) | both | pass | the PIN is never returned, only "has a PIN"; hours of others only for owner and manager (403 for the rest) |
| Must not 9 (no one-click destructive action) | Kiosk | pass | the manager fix names the person, the time and the end it will set, and asks for the manager PIN |
| Languages | My shift | pass | Vietnamese when the first language on the staff record is vi; a missing word shows in English |

Findings and changes, with the reason:
1. The kiosk confirmation clears after 5 seconds with a visible count. Why: the next person must not see the last name.
2. A wrong PIN is counted on the server, and 5 wrong tries lock the person for 5 minutes. Why: a 4 digit PIN has only 10,000 values.
3. A session can only clock itself in. A user id in the body is ignored. Why: a shared device must not start a shift for a person who is not there.

Not done:
- "On time" and "late" on the phone, the week list and "next week" need the schedule unit. `duty.PublishedWeek` is the hook; until it is set the week says "not published yet".
- "Your rooms today, 5" with the first room is not shown. The page links to Rooms.
- Leave asks are stored in `duty_leave_ask`. The schedule unit has to read them and decide.
- Retention of old records per country is not built.
- The Start shift control for the header is a component only (`web/src/lib/duty/StartShift.svelte`); the shell design decides where it goes.

## Team now, 2026-11-27

Purpose: one place to see who is on shift, what waits in which queue, and which rooms will be late for an arrival. Roles: owner and manager see everything, front desk sees its own queue and no money, housekeeping and revenue have no access (403).

Design system rules: 1 one main action per row (Assign to the suggested person), pass. 2 shared components and tokens only, pass. 4 focus and names (row buttons name the item, More menu names the item), pass, axe clean in e2e. 8 compared with what: waiting time against the 15 min target, pass. 9 reason shown: every suggestion has its reason under the name, pass. 10 search: one box above the lists, pass. List 6 paging: 25 rows per group with a Show more button, counts stay true, pass. Other: toast with Undo for assign and for cleaning order, 5 seconds. Loading, error and no-access states come from LoadState and the API 403. Empty state says what belongs here.

Findings and changes: 1. Alerts carry a check name such as likely_no_show; it is shown as words. 2. A claimed item sorts after waiting ones, so the row under the pointer moves after Assign; the e2e checks the row by text, not by position.

Not done: German length and right to left look (no German strings yet); Today team uses the duty roster, which does not exist until the duty unit merges, so the screen shows nobody on shift without it; rooms at risk use a flat 30 minutes per room until tasks record a start time; no panel for one room (the cleaning order list).

## Promo codes and Yield rules (unit promo-yield), 2026-11-27

Purpose: Promo shows which codes earn more than they give away and lets a manager start, pause and edit one; Yield shows what each rule would have done over the last 90 days and what a change would add.
Role and actions: owner, manager, revenue (same people as rates.edit). Everyone else gets 403 from the API.
Visual gate: not done. Axe runs in the Playwright journeys with the panel closed and open; no sideways scroll at 744 and 375 is asserted in both. No screenshot compared with the board yet, and no right to left or German length check.

| Rule | Screen | Result | Note |
|---|---|---|---|
| Always 1 (the one thing leads) | Promo, Yield | pass | the header button "New code" or "New rule" comes first, then the suggested table, then the list |
| Always 2 (shared components, layer 2 tokens) | Promo, Yield | pass | DataTable, SidePanel, PanelSection, Segmented, Switch, Checkbox, StatusBadge, Dialog, EmptyState; `tokens.test.ts` passes |
| Always 4 (focus, names) | Promo, Yield | pass | row buttons say "Edit" or "Review" plus the code or rule for screen readers; axe is clean |
| Always 8 (compared with what) | Promo, Yield | pass | gain is the price of extra nights less every discount; the rule panel compares the current setting with the better one |
| Always 9 (reason shown) | Promo, Yield | pass | every suggestion row has a "Why" column with the numbers |
| Always 10 (search, filters) | Promo, Yield | pass | search and status filter appear from 10 codes, search from 10 rules |
| List 6 (page at 25 rows) | Promo, Yield | not done | both lists load whole; fine below a few dozen rows |
| Detail 1 (main action pinned) | Promo, Yield | pass | the primary button sits in the panel footer |
| Other: Toast | Promo, Yield | pass | yield saves, switches and removes have Undo; a new code offers "Send to N guests" in its toast |
| Other: Empty state | Promo, Yield | pass | one button each; states.spec.ts covers load, error and no access |
| Must not 8 (private data) | Promo, Yield | pass | same roles as rates.edit; another organization sees no codes, uses or rules |
| Must not 9 (no one-click message to a guest) | Promo | pass | sending a code opens a dialog that names the count first; only guests who agreed to offers get mail |
| Must not 11 (failed save stays visible) | Promo, Yield | pass | a failed action shows its message above the list |

Findings and changes, with the reason:
1. The row menu (MoreMenu) opened inside the table was cut off by the table's own scroll area, so Pause and Remove could not be clicked on the last row. The rows now have one "Edit" button; status, copy and remove live in the panel. Why: a menu that cannot be reached is worse than one more click.
2. The board asks for "Copy link". The booking page does not read a code from its address yet, so the panel has "Copy code" instead.

Not done:
- Nothing sets "agreed to offers" on a guest yet (column `guest.accepts_offers`), so "Past guests" is 0 until the booking page or the desk asks for it.
- Extra nights and the effect before you save use fixed take-up rates (12 percent of quiet room nights, 6 in 10 truly extra); replace them with the hotel's own history after a few months of use.
- Minimum stay rules are stored and shown to the replay but nothing sends them to a booking site yet.

## Team schedule and Time off (unit schedule), 2026-11-27

Purpose: Mai Pham or Linh asks "is next week covered by the hour, and can I publish it?". The answer is the header note, the "To fix" row and the cover rows at the top of the grid.

Role and actions: owner and manager (`schedule.manage`). Plan shifts, see need against planned hours, fix a gap from its popover, decide leave with its effect, approve swaps, publish. Every member reads only their own published shifts (`/api/schedule/mine`) and can ask for leave or a swap. Managers see hours and budget percent, never pay.

Visual gate: looked at 1280 (week, Day view, Saturday popover, leave panel, shift panel, publish dialog, Time off) and 390 (phone day list) against the Schedule boards with the HOTEL_DEMO data. Playwright covers 375 and 744 for sideways scroll and runs axe with the popover and the leave panel open.

| Rule | Screen | Result | Note |
|---|---|---|---|
| Always 1 (the one thing leads) | Schedule | pass | header note gives planned hours and budget percent; "To fix (3)" and the cover rows come before the people rows |
| Always 2 (shared components, layer 2 tokens) | Schedule, Time off | pass | PageHeader, Segmented, SidePanel, Dialog, StatusBadge, DataTable, LoadState, EmptyState; tokens only |
| Always 3 (label every group) | Schedule | pass | Housekeeping and Front desk headings over their rows, each with its need |
| Always 4 (focus, names, 44px) | Schedule | pass | gap cells, fix chips, shift bars and leave badges are buttons with names; Esc closes the popover and returns focus to the cell |
| Always 8 (compared with what) | Schedule | pass | every day cell reads "16 h of 16 h"; the header compares with the staff budget |
| Always 9 (reason shown) | Schedule | pass | each popover says why (load or need) and what the fix does, with +hours |
| Always 10 (search, filters) | Time off | not done | the list is short (last 30 days); no search yet |
| Form 1 (side panel) | Schedule | pass | shift and leave open in the 480 px panel; nothing on the page |
| Form 7 (effect before saving) | Schedule | pass | shift panel shows the day, the person's week, planned hours and budget before and after |
| Detail 1 (main action pinned) | Leave panel | pass | Approve with the cover in the footer, Decline beside it as secondary |
| Dialog | Publish | pass | names the week, the number of people and each day still short; "Publish anyway" or "Go back" |
| Empty state | Schedule, Time off | pass | "No shifts yet" with one button "Draft from usual hours"; Time off says where requests come from |
| Loading, Error | both | pass | LoadState skeleton and retry |
| Avoid 9 (hover-only) | Schedule | pass | popovers open on click or Enter, never on hover |
| Avoid 10 (sideways scroll) | Schedule | pass | the week grid scrolls inside its box with the name column fixed; the phone shows a day strip |
| Avoid 11 (disabled without reason) | Time off | pass | a swap that waits on the other person says "Waits on Hoa" instead of a disabled Approve |
| Must not 8 (private data) | API | pass | no pay, wage or rate in any schedule answer; staff get 403 on the week and see only their own published shifts |

Findings and changes, with the reason:

1. The board's Sunday and Saturday popovers would run off the grid at the inline end. They open towards the inline start for the last three days. Why: the rule is "beside the cell, never over the header or the cell"; the side with room is the one that keeps that.
2. Front desk shows a grey "more than needed" line when the manager overlaps the desk. Kept: it is true, and the cell still reads "Covered".
3. Housekeeping people are listed by name, so Hoa comes before Tuan, unlike the board.

Not done:

- Owner-only money in popovers (pay cost of a fix). Pay rates live in the profit unit; the popover shows hours only for both roles.
- Staff notifications on publish. Staff see the week when they open their phone screen (duty unit).
- The employee phone screens for asking leave and swaps (duty unit); the API is here.
- Right to left and German length check, and a look in Neo.
- Search on Time off.


## Pricing engine v2 and the Suggestions page (unit/pricing-engine), 2026-11-27

### Prices > Suggestions, as owner, manager and revenue (the Approvals tab is gone; its address redirects)

| Rule | Screen | Result | Note |
|---|---|---|---|
| Always 1 (the one thing leads) | Suggestions | pass | the header button "Apply N safe changes (+effect)" comes first, then the safe table |
| Always 2 (shared components, layer 2 tokens) | Suggestions | pass | DataTable, SidePanel, PanelSection, StatusBadge, SearchBox, MoreMenu, Checkbox, EmptyState, LoadState; `tokens.test.ts` passes. Checkbox got a `hideLabel` option for the row selector |
| Always 4 (focus, names) | Suggestions | pass | every row button says what it acts on ("Apply Deluxe, Fri 4 Dec"); axe is clean at 1280, 744 and 375 |
| Always 8 (compared with what) | Suggestions | pass | each row shows now, suggested, change and the effect in money; the panel says what happens if you keep the price |
| Always 9 (reason shown) | Suggestions | pass | one reason line in the row, every reason line and the build-up in the panel |
| Always 10 (search, filters) | Suggestions | pass | "Find a night or room type" |
| List 6 (page at 25 rows) | Suggestions | pass | each table shows 25 and "Show N more" |
| Other: Toast | Suggestions | pass | apply shows "Price applied for Fri 4 Dec" with Undo; a batch shows its count with Undo |
| Other: Empty, loading, error | Suggestions | pass | "No suggestions now. New ones appear each morning." with one button; skeleton rows; "Try again" |
| Must not 8 (private data) | Suggestions | pass | owner and manager approve outside-limit changes (`rates.approve`); revenue gets "Ask owner"; the API answers 403 to revenue |
| Must not 11 (failed save stays visible) | Suggestions | pass | a refused apply (price changed since) shows "stale" above the list and the list reloads |

### Findings and changes

1. Approving a risky suggestion was open to every role that can edit rates, so revenue could approve what needs a person. Now the API refuses it with `needs_person`, and the page shows Ask owner instead.
2. The old Suggestions page also held the price limits and the rival prices. They moved to "Limits and rival prices" (`/prices/suggestions/limits`), linked from the page, because the board has no room for them.

### Not done

- Visual look at the finished screen next to the board at 390 wide is in the unit report, not repeated here.
- "Ask owner" marks the suggestion and writes an audit entry. It does not yet add an item to the owner's Today list, because that screen belongs to another unit.
- Seasons (percent for a date range) have an API but no screen yet; the Yield screen unit is the natural home.
- Tet-style rows for all room types are written per room type and night, not as one grouped row.
- Right to left and long German labels are not looked at.

## Wave 2, Task 1: app shell and sign-in (2026-11-28)

Boards: Shell, Sign-in, Sign-up, Reset, Invite. Gap table: `docs/specs/wave2/shell.md`. Persona rows read: Linh, Daniel, Lan, Rita, Tuan (docs/personas.md, sections 1 and 3).

### Findings and changes

1. The menu showed 5 items per role and hid the role's own home. It now follows the boards: 4 cells and More on a phone, Housekeeping's Today is the rooms screen, Revenue has Prices, Channels and Reports. Reason: Today first for every role (ruling 33), and Tuan has no use for Rooms next to Today.
2. The hotel name showed in the bar and in the menu, and View as, Help and Sign out were spread over the bar and the menu foot. The hotel name now shows once (menu head, with "by Miu Hotel Management"; the bar on a phone only). Name, role, Language, Help, View as (owner only) and Sign out are in one account menu behind the avatar. Reason: rule 11 of design-rules (one left edge, no repeats) and ruling 30.
3. The tablet rail was 68 px with no labels. It is 80 px with a 12 px label under each icon, and the full menu starts at 1280 px, not 1024. Reason: never icon only (ruling 35) and 1133 px is a tablet.
4. Offline was visible on Rooms only. A chip beside the bell and one fixed banner now show on every screen, and the chip opens the list of changes kept. Reason: Tuan loses signal in corridors.
5. Sign out on a shared computer dropped kept changes without saying. It now tries to send them, then asks, naming the effect. Reason: design-system rule "do not delete on one click with no confirmation that names the effect".
6. "You do not have access to this page." said nothing useful. It now names the screen, the roles that open it and a way home. The raw load error is now "The app did not load" with Try again and Sign out.
7. Sign-in had no Show on password fields, no offline notice, no slowed notice and no note after a session ended. Added, and the reset request and an expired reset link have their own states.

### Checked

Unit tests: 381 pass (`nav.test.ts` has the new menu, width and no-access tests). Playwright: `shell.spec.ts`, `auth.spec.ts`, `sign-in.spec.ts`, `shortcuts.spec.ts`, `navigation.spec.ts`, `roles.spec.ts`. Axe and no sideways scroll at 320 (sign-in states), 390, 744 and 1280. Looked at owner 1280, manager 744, housekeeping 390 and the sign-out dialog beside the boards.

### Not done

- Shift chip, popover and kiosk states: no shift data in this branch (duty and schedule units).
- Menu counts (Inbox, Prices, Team late) and the urgent group in the bell: need counts and urgent routes in the API.
- Date and time in the bar: `/api/properties` has no time zone.
- Search groups (Guests, Bookings, Rooms), sign-up country rules, masked emails with resend timers, choose-hotel cards, PIN switch: need API work, listed in the gap table.
- Native review of Vietnamese and Arabic wording; Arabic is a layout test only.
- The 320 px bottom bar and the search icon moving into More under 360 px.

## 2026-11-28 Wave 2 task 2: Stay panel and New booking

### Changed
- The Stay panel has a steps line: "Next step: give a room.", "Room assigned. Money not taken. Next step: take payment." or "Next step: check in."
- The footer button sends one server request (`take-payment-and-check-in`). It stops at the step that fails, and the stay then reads the step left. Nothing is tried again.
- A booking that does not load shows "This booking did not load." with Try again and Close.
- A refund above the desk limit answers with the approving role (`approver: manager`).
- `/bookings/new` opens the booking form on its own address.

### Checked
Go: `TestChainStopsAtFailedPayment`, `TestChainNeedsARoomAndThePermission`, `TestChainPayLaterChecksInAndLeavesTheBalance`, `TestRefundAboveLimitNeedsManager` (each failed first). Playwright `stay-panel.spec.ts` (steps, failed money step with one request, load error) at 1280 as Lan. Not looked at in Neo, at 744 or at 390 yet.

### Not done
- Offline state, move offer, channel cancel, group stay, returning guest and seller price: see `docs/specs/wave2/stay.md`.
- `/bookings/new` is refused for every role until `nav.ts` lists `/bookings`; its two specs are marked fixme.

## 2026-11-29 Wave 2 task 3: Today by role and the calendar

### Changed
- Owner Today opens with "Needs you (n)": refund, price outside limits, held booking, review. Front-desk work is one line ("Front desk has 7 waiting"), never a list (`ownerView`, unit test). Then tonight and arrivals, the next 14 nights as bars with the count written under each, and who works today.
- Manager Today keeps its lists and adds who works today. Its decisions sit in one `needs` block.
- Housekeeping Today (your rooms, arrivals first, Start) and revenue Today (safe price changes, Apply n safe changes) are built.
- Calendar opens with a short attention strip, then filters (search, room type, source, status, "n of m stays match"), then the board with a "Free rooms per night" row.
- The owner no longer gets New booking on Today.

### Checked
Vitest 396 pass. Go (`-p 1`) workitems, alerts, forecast pass. Playwright `today-roles` and `calendar-wave2` fail first (23 of 25), then pass (2 skipped). Full suite: 22 failures; 6 of them (booking x2, calendar drag, calendar-tablet x2, today walk-in) fail the same on the base commit 16ac8fe. Seven old specs that assumed the owner sees the manager page or a taller calendar header were updated. Not looked at in Neo, only in Edge screenshots at 1280 (owner, calendar).

### Not done
- Housekeeping and revenue Today cannot be opened: `nav.ts` (Task 1) does not list Today for them, so their Playwright cases are skipped.
- Side panels, sync-failed row, "Suggested for you", past-target text, block, held, group, stop-sell and move-confirm boards: see `docs/specs/wave2/today-calendar.md`.
- Taken today and month tiles, last-year bars.
## 2026-11-29 Wave 2 task 4: Rooms, Issues, Lost and found, Inspection

### Changed
- A second save that loses to someone else answers 409 with the name and time of the first person and what the row is now. Rooms, Issues and Lost and found show it, reload the row and keep what the second person typed.
- Housekeeping never sees a guest's name or contact on Lost and found: the API blanks them and the Owner column is hidden.
- Rooms: the More button is 44 px under 1024 px and the row buttons wrap instead of running out of the row. `rooms-phone.spec.ts` counts visible filled buttons, reads phone cards as rows, and ignores the hidden room number inside icon buttons. `rooms-phone.spec.ts` counts only visible filled buttons.

### Checked
Go: `TestHousekeeperNeverSeesGuestContact`, `TestSecondSaveKeepsTypingAndNamesEditor` (each failed first). Playwright: `rooms-issues.spec.ts`.

### Not done
The plan block on manager Rooms, phone Request, Found item, Sent back and Guest in states, Issues hold, stop selling and escalation, Lost keep-until, police record and search, Inspection photo and offline sheet. See `docs/specs/wave2/rooms-issues.md`.
## Wave 2 task 5: Inbox, Messages, Reviews, Risk, Reconfirm (partly done)

### Changed
- A change made offline is sent with its own key (`Idempotency-Key`). The API runs it once per person and key and answers a repeat with the first answer, so a phone that reconnects cannot clean a room, clock in or add a note twice.
- Reconfirm (guest page): shows the stay (room type, dates, nights, guest as "Ivan P."), asks for an arrival time, and keeps the first answer. States: done, already confirmed, cancelled booking, link not valid, offline (the answer is kept on the phone, Try again sends it), right to left. All nine guest languages have the new strings. Arabic and the other eight are unreviewed drafts.
- Inbox: while offline a note says when the list was last updated, and every sending button is off.

### Checked
Go: `TestReplayedOfflineActionAppliesOnce`, `TestReconfirmShowsTheStayAndKeepsTheFirstAnswer` (each failed first). Vitest: key sent by `api.put`. Playwright: `reconfirm.spec.ts` (6 states, 390), `inbox-offline.spec.ts` (each failed first). Looked at Reconfirm ask at 390, 744, 1280 (`docs/screenshots/wave2-task5/`).

### Not done
- Inbox as a work-item queue (claim, give, snooze, close, taken by other), Messages tab, Reviews, Risk states and the Reconfirm night-arrival state: see `docs/specs/wave2/inbox-reviews-risk.md`.
- No side-by-side look at the boards for Messages, Reviews and Risk. Not looked at in Neo.
## 2026-11-29 Wave 2 task 6: Guests, Guest profile (partly)

### Changed
- Owner and manager see Merge and Forget guest in the guest panel. Forget asks first and says it cannot be undone. It keeps the stays and the legal registration and removes the name, contact and notes.
- Merge asks for the duplicate, moves its stays onto the kept guest and is logged.
- The front desk, revenue and housekeeping do not get these buttons or routes (new permission `guests.manage`).

### Checked
Go: `TestForgetGuestKeepsLegalRecords`, `TestMergeKeepsBothHistories` (each failed first, 404 for a missing route). `TestRegistrationRequiresNationalityBeforeSent` passed at once because the table already requires it. Playwright `guests-profile` (4 specs). Looked at 1280, 744 and 390 px: no sideways scroll, buttons wrap inside the panel.

### Not done
Group, Registration per country, code search, notes, care needs, merge undo, forget-off setting, offline and right-to-left states. See `docs/specs/wave2/guests.md`.
## 2026-11-29 Wave 2 task 7: Money

### Changed
- A closed day reopens only with a reason, asked in a 480 px side panel. The reason goes to the audit log, and the close stays there too.
- A wrong invoice is fixed, not edited: the old one stays in the list as Fixed with its own number and says "Replaced by invoice N"; the new one takes the next number. Owner and manager only.
- Payments "Taken" is now the money kept, the same as End of day (taken less refunds decided in the same days), so the two totals are equal for one range.

### Checked
Go: `TestEndOfDayTotalsEqualPayments`, `TestCashCountDifferenceNeedsReason`, `TestInvoiceReissueKeepsOriginal` (each failed first). Playwright: `money.spec.ts` (reopen reason, fixed invoice, fix form, four error states, tab order, no sideways scroll at 390). Looked at the new panels at 1280, 744 and 390.

### Not done
See the "Not built" table in `docs/specs/wave2/money.md`.
## 2026-11-29 Wave 2 task 8: Setup (Rates and staff pay only)

### Changed
- Rates: the night panel has a Minimum stay field next to Closed for sale. The Set rates panel can set a minimum stay and close a block of nights without retyping prices; each night keeps its own price unless one is typed.
- `PUT /api/price-grid` accepts `minStay` (1 to 30) and the grid returns it per night.
- Staff pay is owner only at `/api/staff/{id}/pay`. A manager gets 403 and no manager response carries pay.

### Checked
Go: `TestEditingTheGridSetsMinimumStayForOneNightAndARange`, `TestManagerResponseNeverHasPay` (each failed first). Playwright: R6 (minimum stay in 3 actions), R8 (close 3 nights in 4 actions), R4 still passes. Looked at Rates at 1280, 744 and 390: nothing scrolls sideways.

### Not done
The other Setup families in `docs/specs/wave2/setup.md` are open, including `TestRulesCountryNeedsVerifiedPack`, the state specs for every Setup page and the Staff and Connections dialogs.
## Wave 2 task 9: Guest pages (Book online, Manage booking, Mini-site)

### Changed
- Every guest page ends with the hotel's legal name, registration no. and address, taken from its invoice details. The line is left out until the hotel fills them in.
- Every guest page has a "Skip to content" link.
- A booking that cannot reach the server keeps the typed details and says "No connection. Your details are kept on this phone." with Try again. Same on Manage.
- When the last room is taken, the rooms are searched again, the message is an alert, and "See the next free dates" moves the stay one night on.
- The confirmation says where the email went, copies the code, and a booking that was let go shows "cancelled", the reason and Book again (with a new booking key, so the server does not answer with the old booking).
- Manage says "Total, Paid, Still to pay" and, for a transfer, "Pay X by time". It follows `?lang=` and sets the page direction.
- All ten guest languages are offered (decision 2026-11-27). They are machine drafts. Layouts hold in Arabic and Urdu (right to left) at 320, 390, 744 and 1280.

### Checked
Go: `TestHoldExpiryReleasesInventoryOnce` (passed on the first run, the code already did this), `TestThePublicPageGivesTheLegalDetailsAndVatRate` and `TestTheLinkShowsWhatIsStillToPay` (both failed first). Playwright `guest-pages` (15 specs, all failed first): 10 languages x 4 widths x two steps with axe, no sideways scroll and 44 px controls.

### Not done
See `docs/specs/wave2/guest-pages.md`: room facts, child ages, two rooms, seller price, a hold before booking, VAT lines and Tet VAT, per-field Copy and QR on transfer, change email, panels on Manage, Booking.com booking state, photo viewer, machine draft label.
