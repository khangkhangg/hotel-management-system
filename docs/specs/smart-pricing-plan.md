# Smart pricing, channels, sources and extras: implementation plan and test scenarios

Status: proposal, 2026-11-27. Mockup: the "Smart Prices mockup" canvas (7 boards). Builds on [suggestion-engines.md](suggestion-engines.md).

## What changes

1. Record where each booking came from (source, campaign, referrer, code).
2. Channels and sellers: price rule, commission, codes, allotment per channel.
3. Extras priced per channel, with packages.
4. Forecast and suggestions with a reason, a money effect and a risk label.
5. Revenue by source: what the owner keeps per night, and where to focus.

## Rules that hold in every phase

- Nothing changes a price, code or rule until a person approves. Approvals are audited and undoable.
- Every money amount is stored as integer minor units, in the property currency.
- Every new table has `organization_id` and FORCE row level security, like the rest.
- Private data (guest identity, partner contracts) is shown to no more roles than today.
- Each phase ships with its tests, written first, and a Neo look at 1280, 744 and 390 wide.

## Phases

| Phase | Build | Depends on |
| --- | --- | --- |
| 1 Source tracking | Booking page reads the link a guest arrived by (referrer, campaign tags, code) and keeps it for the visit. Booking stores `source`, `campaign`, `referrer_host`, `code`. Privacy notice and a consent check where law needs one. | none |
| 2 Channels and sellers | Tables `channel_rule` (price rule, commission, allotment, dates) and `seller` (type, contact, own code). Price resolver: base, then channel rule, then code. Setup screen "Channels and sales" with the price ladder and effect before saving. | 1 |
| 3 Codes by source | Code belongs to a source or seller, with a cost cap, a limit per month and an expiry. Code use records source and discount given. | 1, 2 |
| 4 Extras by channel | `extra_price` per channel, extra cost, hide per channel, packages in rate plans. Folio line keeps the price charged. Guest page and desk both use the resolver. | 2 |
| 5 Revenue sources | Report: share, nights, average price, kept per night, cancel rate, trend, per source. Own-website table by link. | 1, 2, 4 |
| 6 Suggestion record and page | One record for all engines, batch approve of "safe" items, limits screen, undo. | none |
| 7 Forecast and pricing v2 | Pickup speed, weekday, lead time, last year, rivals. Rules first. Forecast accuracy score stored and shown. | 6 |
| 8 Focus engine, promo and extras suggestions | Ranked actions from phase 5 data, with reasons and money effect. | 5, 6, 7 |
| 9 Learning loop | Learn from approvals, edits and rejections. | 6 |

## Files, by phase (sketch)

- Phase 1: `web/src/routes/book/*` (read tags on load, keep in session storage), `api/internal/guestbooking` (accept `attribution`), migration adds columns to `reservation`.
- Phase 2: new package `api/internal/channelpricing`, migrations `channel_rule`, `seller`, handlers with `PaymentsConfigure`-style permission (owner, manager), web `setup/channels`.
- Phase 3: `api/internal/promo` (source link, caps), `web/.../promo-codes`.
- Phase 4: `api/internal/extras` (`extra_price`, `cost`), `guestbooking` extras list, `folio` line price.
- Phase 5: `api/internal/reports` or new `sources` package, web `prices/sources`.
- Phases 6 to 9: new package `api/internal/suggest`, reuse `pricing`, `yieldrules`, `promo`, `cancelrisk`.

## Open decisions for the owner

1. Which roles can edit channel rules: owner only, or manager too.
2. Whether a seller may see their own results (a portal), or the hotel shares reports by hand.
3. How long attribution data is kept, and the consent wording per country.
4. Whether booking-site prices are pushed by the channel connection or set on the site by hand.

## Test scenarios

Notation: API test (A), browser test (B), unit (U). Every scenario also runs as each role it concerns. Data uses the demo hotel plus extra fixtures.

### 1. Source tracking

1. A guest opens the page with no tags: source is `direct`, no campaign. (A, B)
2. Link with `utm_source=facebook&utm_campaign=december`: booking stores both. (A, B)
3. Referrer is google.com, no tags: source `google`, medium organic.
4. Referrer is the hotel's own site or the booking page itself: not counted as a source.
5. Tags are present on the first page, the guest browses 3 pages, then books: the first source is kept.
6. A second visit with a different link before booking: the last paid link wins, rule is written and tested.
7. Very long, empty, unicode, script or SQL text in a tag is trimmed, escaped, stored safely.
8. A tag value that is a private address or a phone number is not echoed in any page.
9. Guest blocks storage or cookies: booking still works, source is `unknown`.
10. Consent is refused where required: nothing about the visit is saved, booking works.
11. A code in the link (`?code=SAIGON12`) pre-fills and shows its price; an expired or unknown code shows a plain message.
12. Two tabs, one booking: no double count.
13. Bot traffic with no browser headers is flagged and excluded from conversion.
14. Booking-site bookings keep their site name as source and cannot be edited by staff.
15. Staff-made bookings: source is a required choice (phone, walk-in, other), default `front desk`.
16. Existing old bookings show `unknown`, not an error, in every report.

### 2. Channels and sellers

17. Create a channel with +12% and 18% commission: ladder shows guest price, commission, kept.
18. Negative price, rule over 100%, commission over 100%, blank name are rejected with a message naming the field.
19. Two rules for one channel and night: the more specific one wins; tested for date range, room type and plan.
20. Rule starts or ends in the middle of a stay: each night is priced by its own date.
21. Rounding: each night is rounded to the currency's unit, total equals the sum of nights.
22. Zero decimal currency (VND, JPY), two decimal currency (USD), three decimal (KWD): amounts correct.
23. A channel rule makes a price below cost: warning shown, save needs a second confirm, audit records it.
24. A channel rule makes a price lower than the own website by more than the allowed gap: parity warning.
25. Allotment of 4 rooms: the fifth booking from that seller is refused; cancelling frees one.
26. Stop-sell on a night closes it for one channel and leaves others open.
27. Seller is deactivated: code stops working, past bookings keep their data.
28. Delete is blocked when bookings exist; archive works.
29. Permissions: front desk and housekeeping cannot open or call the API (403); manager and owner as decided; read-only roles see no commission.
30. Two organizations: seller, rule and code of one cannot be read or changed by the other (row level security).
31. Two people edit one rule: the second save is told it changed and must reload.
32. Changing a rule never changes the price of an existing booking.

### 3. Codes

33. A code gives 10%, applies only to its source and dates.
34. Percent and fixed amount codes; fixed amount larger than the night price gives zero, never negative.
35. Code with a monthly cap: the cap-plus-one use is refused with the reason.
36. Two codes at once: only one is allowed, or the best, as set; tested both ways.
37. Code case, spaces, similar letters: matched as the code rules say.
38. A code on a booking-site booking is rejected.
39. A code and a channel rule together: order is base, channel rule, then code, shown in the ladder.
40. Used code is recorded with the discount given, source and booking.
41. Cancelling a booking returns the use if the rules say so.
42. Suggested code: creating it from the suggestion produces the same code the preview showed.

### 4. Extras

43. Extra has base price and cost; margin is computed with the cost.
44. Channel price overrides base; a blank channel uses base; "not sold" hides it on that channel's page and desk list.
45. Extra added at the desk uses the channel of the stay; changing the stay's channel later does not reprice lines already added.
46. Per night and per guest units: 3 nights, 2 guests gives the right quantity and total.
47. A package includes extras: the guest sees one price, the folio shows the parts, the report shows each part's cost.
48. Package cancelled with the booking: included extras are removed; paid extras follow the cancel rules.
49. Extra without a cost: margin shows "not set", no division by zero.
50. Extra price changed: old folio lines keep the old price.
51. A booking-site booking with an included extra shows it on the folio at zero guest price and with cost.
52. Extras revenue appears in the same source as the room.
53. Taxes and fees on extras follow the property's VAT setting.

### 5. Revenue sources

54. Totals by source equal the totals on Money for the same range.
55. Kept per night equals price less commission less discount, by hand check on 5 bookings.
56. Cancelled and no-show bookings are excluded from revenue and counted in the cancel rate.
57. Range crossing a month end and a time zone change: nights are assigned to the hotel's day.
58. Empty range, one booking, 10,000 bookings: shows an empty state, one row, and loads under 2 seconds.
59. Source renamed or merged: history follows.
60. Compare to last year with no last year data: says so instead of showing zero change.
61. Revenue stays private to owner, manager, revenue roles; front desk has no access.

### 6. Forecast and suggestions

62. With 12 months of history, forecast is within the stated range on a held-out month (back-test).
63. With under 3 months of history: no forecast, a message saying what is needed, rules still run.
64. A closed month, a refurbishment or a one-time event in history is excluded or marked.
65. Suggestion shows reason lines, each matches the data (spot check of every reason type).
66. Suggested price never goes outside the floor and ceiling; limit changes apply to new suggestions at once.
67. Suggestion expires when the night passes or the data it used changed.
68. Approve, reject, edit then approve, undo: state, audit and price all agree.
69. Batch approve covers only "safe" items; a risky item in the batch is left and reported.
70. Two managers approve the same suggestion: only one wins, the other is told.
71. A price changed by hand after a suggestion is made: the suggestion is recomputed or dropped.
72. Price pushed to booking sites fails for one site: the approval shows which site failed and keeps the others.
73. Rival data older than the set age is shown as old and lowers confidence.
74. Engine failure or empty data never blocks the page; the page says "no suggestions yet".

### 7. Cross-cutting

75. Accessibility: each new screen passes axe in each state; tabs and tables work by keyboard; focus returns after a panel.
76. Widths 375, 744, 1280, right to left, and German text: no overflow, no cut text.
77. States: loading, empty, error with retry, no access, many rows.
78. Audit log has one entry per approval, rule change, code change and price change, with who and the old and new value.
79. Performance: price resolver under 50 ms for a 30 night stay; source report under 2 seconds at 100,000 bookings.
80. Migrations run on a database with data and roll forward cleanly; old bookings load.
81. Offline or slow network at the desk: the approval shows a pending state and does not apply twice.
82. Security: a guest can never read another guest's attribution, a seller's contract, or a commission rate; tags cannot inject script.
83. Language: new copy in every shipped language file with the same keys and placeholders.
84. Journey tests: owner sets a seller, a guest books by their link, the desk adds an extra, the owner sees the source and the money in Revenue sources.
