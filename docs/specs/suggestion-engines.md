# Suggestion engines: pricing, promotions, guest support

Status: proposal, 2026-11-27. Nothing here is built except what the "Today" column says.

## Principle

Engines propose, people approve, every approval is one tap and can be undone. Each suggestion carries its reason, its expected money effect, and a risk label (safe or check). "Safe" means inside limits the owner already set, so a batch approval is allowed. Money-moving or out-of-limit items always need a person.

## What exists today

| Area | Today |
| --- | --- |
| Room pricing | `pricing`: suggests a price from occupancy and rival prices, one approval each. `yieldrules`: stop-sell and caps. `channels/parity`: finds nights where a booking site is cheaper. |
| Promotions | `promo`: codes made by hand. No suggestion of when or to whom. |
| Support | `automation`: no-show, room-ready message, review request. `guestcare`: reconfirm and waiting list. Inbox exists, replies are typed by staff. |
| Risk | `risk` (fraud score), `cancelrisk` (cancel chance, overbooking hint). |

## What to build

1. One suggestion record (kind, target, change, reason, expected effect, risk label, expires, state). All engines write it, one page reads it. Approve, reject, undo go through the existing audit log.
2. Batch approve for "safe" items, with a limits screen (largest change per night, floor and ceiling per room type).
3. Pricing engine v2: add pickup speed (bookings per day vs the same weeks last year), day of week, local events, and lead time. Rules first, then a simple regression once 12 months of data exist. No black box: the reason line must be readable.
4. Promotion engine: finds empty stretches in the next 60 days, picks the guests most likely to book (past stays, no stay in 6 months), proposes a code with its cost and expected gain.
5. Support engine: drafts replies to common messages (late check-out, early check-in, directions, invoice request) from the booking and room state. Staff edit and send. Auto-send only for a short list the owner switches on, never for money.
6. Learning loop: record approvals, rejections and edits, so rejected kinds are shown less and limits can be proposed from what the owner always accepts.

## Order of work

1. Suggestion record and page (value: one place to approve).
2. Pricing v2 on that page.
3. Support drafts.
4. Promotion engine.
5. Learning loop.

## Risks

- A wrong price loses money, so limits and undo come first.
- Drafts can be wrong about facts, so each draft shows the data it used.
- Rival price data is vendor sourced and can be stale, so each reason shows its age.
