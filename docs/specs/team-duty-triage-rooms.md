# Who is working, what waits, which rooms are at risk

Status: proposal, 2026-11-27. From three read-only code reviews (staff and login, inbox and queues, rooms and housekeeping). Mockup: board 9 "Today: team and work" on the Smart Prices canvas.

## What the reviews found

| Area | Today |
| --- | --- |
| Duty | Nothing records who is working. No shift, clock-in or presence. Only `last_sign_in_at` and `session.last_seen_at`, which do not mean "working". |
| Staff record | Name, email, role, property, status. No phone, skills, languages or hours. Five fixed roles. |
| Inbox | Merges chats, reviews, alerts and date changes, oldest first. No owner, no claim, so two people can answer one guest. No priority, no deadline, no first-answer target. |
| Other queues | Refunds, risky bookings, issues, lost items, cancel risk and waiting list sit on separate screens and do not reach the inbox. |
| Escalation | Exists only for urgent notifications (10 minutes, then manager, then owner). Not for inbox items. |
| Rooms | Status, tasks, inspection and holds work. Assignment is by hand. Tasks have created and done time only, so no duration. The order is "arrival today first". Nothing reads the arrival time or early check-in request. Nothing checks who is on duty. |

## Proposal

### 1. Duty (foundation for the rest)

- A deliberate "Start shift" button on the home screen. Login is not presence: sessions last long and people sign in from home.
- Header shows "On shift since 08:02". A Break toggle takes the person out of assignment.
- Shared front-desk device: starting a shift needs a personal sign-in or a short PIN.
- Forgotten end of shift: closes at the planned end plus a grace period, marked "auto-closed" for a manager to fix.
- Optional handover note when a shift ends, shown to the next person.
- Staff record gains phone, languages, skills and usual hours. Languages and skills feed suggested assignees.
- Labour rules (maximum hours, break length, rest between shifts) are per-country settings. Default off. The system warns and never blocks.
- Privacy: staff see their own hours, managers see their property's. No location or device data. Retention per country.

### 2. One ranked list of work

- Every waiting item gets an owner field, a claim time, a due time and a priority. Chats, reviews, alerts, date changes, refunds, risky bookings, issues and lost items all appear in one list.
- Ranking: money at stake first, then the nearest deadline, then wait time.
- A claimed item shows who has it, so two people cannot answer one guest.
- Each row shows a suggested owner (on duty, right role, lightest load, right language), a draft reply or action and a reason. One tap approves it. Undo stays.
- Rules: first answer to a guest in 15 minutes, then a manager, after 30 more minutes the owner. Unclaimed items move to the next shift. Nobody on duty for a role: the manager is told.
- Similar items are bundled: three chats about late check-in the same day get one reply.
- Warnings before a deadline: a review window closing, a refund hold lapsing.
- Privacy stays as today: refund amounts, risk scores and reviews only for owner and manager.

### 3. Rooms

- Tasks get a start time, so duration is known. Cleaning time per room type and person is learned (median of recent tasks, default until about 5 samples, long-open tasks ignored).
- Suggested cleaning order: arrival time, early check-in requests, VIP and group first, then effort, then floor.
- Suggested split across the housekeepers on duty, by effort minutes and floor, shown for approval.
- Expected finish time per person and a warning when a room will finish after the guest arrives, with an offer to move it or swap the order.
- Someone goes off duty: only their open rooms are re-split, with new finish times shown.
- Group arrival: shared deadline, floor by floor, check the day before, and a suggestion to call extra staff when effort is more than the people on duty can do.

### 4. What owner and manager see

One page "Team and work": who is working and since when, what each person has open, the ranked list with suggestions, rooms at risk, and a cover warning for the next days from the forecast.

## Order of work

1. Duty: shift table, Start shift, Break, auto-close, staff fields. (Everything else reads it.)
2. Owner and claim on inbox items, due time and priority, then pull refunds and risky bookings into the list.
3. Task start time and learned cleaning times.
4. Suggested assignee, order and split, each with its reason and one-tap approval.
5. Escalation rules for inbox items, handover notes.
6. Forecast cover warnings (needs the forecast from the pricing plan, phase 7).

## Test scenarios

Duty
1. Start shift, break, end shift: durations add up. Break time is not on duty.
2. Forgotten end: closes after the grace period, marked auto-closed, manager can correct, the correction is audited.
3. Two shifts in one day, a shift across midnight, a time zone change in the hotel's zone.
4. Shared device: shift for person A cannot be started with person B's session.
5. Starting a second shift while one is open: refused with the reason.
6. Role without permission cannot read others' hours; manager sees only their property; owner sees all; row level security between organizations.
7. Labour rule on: warning appears, never blocks; rule off: no warning; retention removes old records.

Work list
8. Claim: second person sees it claimed, cannot answer without taking it over; take-over is audited.
9. Ranking: a refund outranks an older chat; a deadline within the hour outranks wait time.
10. Suggested owner: never someone off duty or on break; prefers the guest's language; ties go to the lightest load.
11. Nobody on duty for the role: falls to manager, and the owner is told.
12. First answer missed at 15 minutes goes to a manager, then to the owner at 45.
13. Shift ends with items claimed: they return to unclaimed for the next shift, and the person is told.
14. Bundle of similar items: one reply answers all and closes all; undo reopens all.
15. Items the role may not see (reviews, refund amounts) never appear for that role, in the list, counts or search.
16. One-tap approve fails (booking changed meanwhile): the item stays, with the reason.
17. 500 items: the list loads under 2 seconds and does not jump.

Rooms
18. Checkout creates a task; start and finish give a duration; a task left open overnight is ignored by the learning.
19. Median with fewer than 5 samples falls back to the default; outliers do not move it.
20. Order: early check-in and group first; no arrival last; same floor kept together.
21. Split balances effort within 10% across people on duty; an absent person's rooms only are re-split.
22. Warning appears when finish time is after arrival; moving the room clears it.
23. Group of 12 rooms: shared deadline, extra-staff suggestion when effort exceeds capacity.
24. Phone layout and the offline queue still work with the new fields.

Cross-cutting
25. Every new screen: loading, empty, error, no access; 375, 744, 1280 and right to left; axe; keyboard.
26. Audit entry for every shift correction, claim, take-over and approved suggestion.
27. Languages: new text in every language file with matching keys.
28. Journey: housekeeper starts a shift, a checkout makes a task, the manager approves the suggested split, the room finishes late, the manager is warned, and the owner sees it on the team page.
