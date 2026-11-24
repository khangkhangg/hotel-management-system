# Personas, responsibilities and screen purposes

Status: written 2026-11-24. This file is the first thing every design audit reads. A screen is built for the responsibilities of the roles that open it. If a screen cannot name the responsibility it serves, it is a finding.

How to use it:

1. Find the role that is logged in (section 1). Read what the person answers for and what they decide.
2. Find the screen (section 2). Its purpose is one sentence. The "serves" column says which responsibility it fulfils.
3. Check the screen: does the first thing on it help that role do their job or decide what they must decide? Is anything on it somebody else's job?
4. Each role's home screen (the first screen after sign-in) must show that role's decisions first, then how their area is doing, then the next action. See section 3.

## 1. Personas and what they answer for

| Persona | Role | Answers for | Decides | Needs to be told | Does not do |
| --- | --- | --- | --- | --- | --- |
| Linh | Owner | The hotel earns money and nothing goes wrong that she hears about from a guest first | Refunds above what the manager may approve, who has access, pricing strategy, branding, which channels to use | How the month compares with last month, how full the next weeks are, what staff changed, anything risky (refund waiting, sync failed, bad review) | Day to day work: assigning rooms, taking payments, cleaning |
| Daniel | Manager | The day runs: arrivals and departures flow, rooms are ready, staff are covered, complaints are answered | Approve or reject refunds, resolve stuck problems, move a stay, who covers what | What is stuck right now, rooms not ready for arrivals, unpaid arrivals, open issues and how old they are | Setting prices and channel rules |
| Lan, Mai | Front desk | Each arriving guest gets a room, pays and checks in in under a minute; each leaving guest settles | Which room to give, whether to take a payment now, whether to refuse a walk-in | Who arrives today and has no room or unpaid balance, whether a room is clean, new messages from guests | Prices, staff, channel setup |
| Rita | Revenue | The right price reaches every channel at the right time | Raise or lower rates, close nights, apply or ignore a price suggestion, which channel gets which room | How fast nights are filling, what competitors charge, why a suggestion was made, whether a channel received the change | Guests' contact details (she never sees them), room status |
| Tuan | Housekeeping | Every room that must be ready is ready, in the order that matters (arrivals first) | Which room to clean next, whether a room needs inspection, whether a fault blocks a room | Which rooms are dirty or waiting, which have an arrival today, problems he reported that are still open | Guests, money, prices |
| Ana | Guest | Booking a room, knowing the full price and the cancellation rule, getting a confirmation | Which room and plan, whether to pay now or at the hotel | The total with taxes, what happens if she cancels, that the booking is confirmed | (not staff) |

Journeys (unchanged, in `docs/ux-audit.md`): Owner morning check, Front desk arrival, Revenue weekend price, Housekeeping morning round, Manager complaint, Guest booking.

## 2. Screens: purpose and who they serve

Roles: O owner, M manager, F front desk, R revenue, H housekeeping.

| Screen | Purpose (one sentence) | Roles | Serves this responsibility | First thing it must show | Main action |
| --- | --- | --- | --- | --- | --- |
| Overview | Tell the owner what needs her decision and how the hotel is doing; tell the manager how today is going. | O, M | O: decide and be informed. M: run the day. | O: decisions, then the month and the next 14 nights. M: what is stuck today. | Act on the first decision |
| Calendar | Show every room and stay over the next two weeks and let the desk book and assign. | O, M, F | F: give rooms and take bookings. M: see load. | Today's attention items, then bookings without a room | New booking |
| Rooms | Show which rooms need work and keep each room's status true. | O, M, H | H: ready rooms in the right order. | Rooms to clean, arrivals first | Mark clean |
| Staff | Let the owner and manager see who has access and change it. | O, M | O: who has access. | People and their role and last sign-in | Invite user |
| Activity | Show who changed what and when, so nothing is a surprise. | O, M | O: be informed of staff changes. | Latest changes, grouped by day | Search and filter |
| Payments | Show money taken and refunds waiting for a decision. | O, M, F | M and O: decide refunds. F: see what was taken. | Refunds waiting, then taken today against yesterday | Approve or reject |
| Arrivals | List who arrives and leaves today and take them through check-in and out. | M, F | F: check-in in under a minute. | Arrivals with no room or unpaid balance | Check in |
| Guests | Find a guest, see their stays, reach them and book them again. | O, M, F | F: find a guest fast, contact them, book a returning guest. | Search box, focused | Open a guest, Book again |
| Messages | Answer guests. | O, M, F | F: reply. | Unread first | Reply |
| Issues | Track faults in rooms and block rooms that cannot be sold. | O, M, H | H: report. M: see what is stuck. | Open issues, oldest first | Report a problem |
| Extras | Define and sell add-ons. | O, M, F | F: sell an extra. | List of extras | Add extra |
| Lost and found | Keep a record of what guests left behind. | O, M, F (view), H | H: log and hand over. | Items on the shelf | Log an item |
| Rates | Show and set nightly prices for the next 30 days. | O, M, R | R: set the right price. | Prices by date range with weekdays | Set rates |
| Rate plans | Define the plans a room can be sold under. | O, M, R | R: offer the right terms. | Plans and their cancellation rule | New rate plan |
| Chain plans | Share a rate plan across properties. | O | O: one price policy. | Shared plans | New chain rate plan |
| Yield rules | Automatically change what booking sites see when rooms run low. | O, M, R | R: protect price and stock. | Rules in force and their effect | New rule |
| Price suggestions | Suggest prices from occupancy and competitors, with the reason. | O, M, R | R: decide with evidence. | The suggestions with now and suggested price | Apply the checked prices |
| Promo codes | Give guests a discount code for the booking page. | O, M, R | R: campaigns. | Codes and how often used | New code |
| Reports | Show results for a period. | O, M, R | O: performance. | The period and its totals | Choose the period |
| Payouts | Show what online bookings paid out. | O, M | O: money received. | Payouts by period | Choose the period |
| Channels | Connect the hotel to booking sites and check they receive prices. | O, M, R | R: distribution. | Connection state first, setup steps only when not connected | Connect |
| Sync log | Show what was sent to booking sites and whether it worked. | R | R: trust that channels are right. | Failures first | Open a failure |
| Booking site | Link to the hotel's own booking page. | O, M | O: own channel. | The address | Open the page |
| Site content | Edit the words and photos on the booking page. | O, M | O: brand. | Preview | Save |
| Branding | Set the booking page's colours and logo. | O | O: brand. | Preview | Save |
| Reviews | Read and answer guest reviews. | O, M | O: reputation. | Newest, lowest first | Reply |
| Review queue | Hold bookings that look risky for a human decision. | O, M | O and M: protect money. | The queue with the reason | Accept or refuse |
| All properties | Compare hotels in a chain. | O | O: the whole business. | One row per hotel | Open a hotel |
| Sign-in | Let a person in as themselves. | all | everyone | Email and password | Sign in |
| Guest booking page | Let a guest see rooms, the full price and the cancellation rule, and book. | guest | G: book with confidence. | Rooms with price and cancellation | Choose a room |

## 3. What each home screen must do

| Role | Home | It must show, in this order |
| --- | --- | --- |
| Owner | Overview | 1. Decisions waiting for her (refunds, risk, sync failures). Front-desk chores are one line, not a list. 2. The month: money against last month, occupancy over the last 14 nights, what is booked for the next 14. 3. The next 14 nights as bars, so gaps are visible. 4. What staff changed lately. |
| Manager | Overview | 1. What is stuck today (rooms not ready for arrivals, unpaid arrivals, open issues). 2. Today's arrivals and leavings with names. 3. Rooms in house, occupancy, dirty rooms. |
| Front desk | Calendar | 1. Arrivals with no room or unpaid balance. 2. Bookings without a room. 3. The calendar. |
| Revenue | Rates | 1. Prices by date with weekdays. 2. How full those nights are (gap: not shown yet). 3. Suggestions waiting. |
| Housekeeping | Rooms | 1. Rooms to clean, arrivals first. 2. Other rooms. |

## 4. Rules for audits

1. Every audit starts by reading the role's row in section 1 and the screen's row in section 2.
2. A screen with no purpose line, or a purpose no role needs, is removed or merged.
3. A screen that shows another role's chores to this role, or hides this role's decisions below the fold, is a finding even if it looks fine.
4. When a role's responsibility changes, change this file first, then the screens.
