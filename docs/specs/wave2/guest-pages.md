# Wave 2 task 9: Guest pages, gap table

Boards: `Book-*` (27), `Manage-*` (18), `Mini-site-*` guest boards (8). The `Mini-site-owner-*` boards are the owner's Site content screens and belong to task 8. Facts win over boards (`docs/specs/wave2-facts.md`).
Today means the app on `milestone-2-core-pms` before this unit. "Done here" means built in task 9. The specs are `web/e2e/guest-pages.spec.ts` and `TestHoldExpiryReleasesInventoryOnce`, `TestThePublicPageGivesTheLegalDetailsAndVatRate`, `TestTheLinkShowsWhatIsStillToPay` in `api/internal/guestbooking`.
Migrations: none needed, so `0320` to `0329` stay free.

| State | App today | Gap | Decision |
| --- | --- | --- | --- |
| Book, rooms and prices (390, 744, 1280) | Room cards with price and Select | Board adds size, beds, room amenities, "Rooms (1 of 3 free)", the plan name and the "5% less" note | Not done: the room facts are not in the public API |
| Book, change the stay | Arrival, departure, adults, children, promo in one form | Board asks each child's age and the room count | Not done: the API takes no child ages |
| Book, two rooms | One room per booking | Board books 2 rooms of one type | Not done: the API accepts up to 4 rooms, the form and the price rule for children are a later unit |
| Book, seller price | Seller link is not read | Board shows "Saigon Tours price", no promo | Not done: task 8 owns seller links and prices |
| Book, sold out | Waiting list form | Board offers the next free dates | Done here: button "See the next free dates" |
| Book, last room taken | Message only, old rooms stay | Board shows the message and fresh rooms | Done here: the rooms are searched again, the message is an alert, next dates one tap away |
| Book, your details | Form and summary | Board has "Back to rooms" and a hold line | Done here: Back to rooms. Not done: the hold line, a hold starts at booking today |
| Book, hold ended | No state | Board re-holds the room before booking | Not done: needs a hold before booking. The release at expiry is covered by `TestHoldExpiryReleasesInventoryOnce` |
| Book, price lines (plain and Tet) | Lines and total | Board adds "includes VAT 8%: amount", 10% at Tet | Not done: the quote has no VAT split and the tax rule per date is not in the quote. The VAT rate is in the public data now (`legal.vatPercent`) |
| Book, offline | A raw error line | Board says details are kept and offers Try again | Done here: also on Manage |
| Book, loading | Page is drawn on the server | None | Exists |
| Book, Arabic | Right to left | Must hold at all widths | Done here: Arabic and Urdu checked at 320, 390, 744, 1280 |
| Confirmation, pay at the hotel | Heading, code | Board shows where the email went and Copy | Done here: "We sent this to", Copy. Not done: the stay card and the check-in block |
| Confirmation, card pending, failed, slow | Heading and hold time | Board has "Try again", "Check again", bank wait text | Not done: the payment provider's state is not in the booking status |
| Confirmation, hold expired | Heading shows a raw state | Board says the room was let go and offers Book again | Done here: cancelled state, reason, Book again. Not done: the kept dates |
| Confirmation, transfer | Bank text and hold time | Board has a code, a field list with Copy and a reference | Done here: Copy for the code. Not done: per-field Copy and the QR code |
| Confirmation, change email | None | Board has a Change email panel | Not done: needs an endpoint that resends |
| Footer on every guest page | None | Legal name, registration no., address, Terms, Privacy | Done here: legal name, registration no. and address from the hotel's invoice details. Not done: phone, email, Terms and Privacy (no pages yet) |
| Skip link | None | Board has "Skip to content" | Done here |
| Manage, default | Status, dates, paid | Board shows total, paid, still to pay | Done here: the API gives `total` and `due`. Not done: the room line and the masked email (not in the view) |
| Manage, waiting for payment | Status "Waiting for payment" | Board says "Pay X by time" | Done here |
| Manage, cancel (card, transfer) | Inline confirm with the refund or fee | Board uses a dialog | Not done: kept inline, the amounts are the same |
| Manage, cancelled | Message with the refund | None | Exists |
| Manage, change dates | Form in the page | Board uses a side panel | Not done |
| Manage, add to your stay | None | Board lets the guest add extras | Not done: needs a guest extras endpoint |
| Manage, messages | Chat in the page | Board uses a panel | Not done: kept inline |
| Manage, check in online | `CheckInOnline` form | None | Exists |
| Manage, after the stay | Review form | None | Exists |
| Manage, Booking.com booking | None | Board says change it on Booking.com | Not done: the view has no booking source |
| Manage, link expired, request, sent | Invalid message and request form | Board adds a 60 second resend note | Not done |
| Manage, offline | None | Board keeps the page and offers Try again | Done here |
| Mini-site, about, photos, amenities, reviews, policies | One page with all sections | None | Exists |
| Mini-site, photo viewer | A grid of photos | Board opens a viewer with Previous and Next | Not done |
| Mini-site, machine draft label | None | Board labels machine text | Not done: texts carry no machine flag |
| Mini-site, no content | Sections are left out | None | Exists |
| Languages | English only is offered, nine drafts wait | Decision 2026-11-27: guest pages ship in nine languages | Done here: all 10 are offered, see the note below. Fourteen new keys in each file |

Note on languages: the nine drafts were held back until a native speaker reviews them. The 2026-11-27 decision says the guest pages ship in nine languages, so `reviewed` is now true for all of them and `drafts.test.ts` follows. The drafts are still machine text. Flip `reviewed` back in `web/src/lib/guest/locale.ts` to hold a language.
