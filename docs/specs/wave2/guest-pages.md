# Wave 2 task 9: Guest pages, gap table

Boards: `Book-*` (27), `Manage-*` (18), `Mini-site-*` guest boards (8). The `Mini-site-owner-*` boards are the owner's Site content screens and belong to task 8. Facts win over boards (`docs/specs/wave2-facts.md`).
Today means the app on `milestone-2-core-pms` before this unit. "Done here" means built in task 9. The specs are `web/e2e/guest-pages.spec.ts` and `TestHoldExpiryReleasesInventoryOnce`, `TestThePublicPageGivesTheLegalDetailsAndVatRate`, `TestTheLinkShowsWhatIsStillToPay` in `api/internal/guestbooking`.
Migrations: `0320_room_facts.sql`, `0321_card_failed.sql` and `0322_vat_period.sql` and `0323_public_contact.sql`, the rest of `0320` to `0329` stays free. Pass 2 added none either; its plan file names `0330` to `0339`, which does not match this block.

| State | App today | Gap | Decision |
| --- | --- | --- | --- |
| Book, rooms and prices (390, 744, 1280) | Room cards with price and Select | Board adds size, beds, room amenities, "Rooms (1 of 3 free)", the plan name and the "5% less" note | Done here: size, beds and amenities (migration `0320`, in the public API, shown on the card). Not done: "Rooms (1 of 3 free)" and the "5% less" note |
| Book, change the stay | Arrival, departure, adults, children, promo in one form | Board asks each child's age and the room count | Done here: one age field per child, sent as `childAges` per room. Ruling: a child of 12 or more is charged as an adult, a younger child at the child rate - the usual hotel cut-off, one line to change in `childAges` (`guestbooking.go`) if the owner wants another age. Room count is done, see two rooms |
| Book, two rooms | One room per booking | Board books 2 rooms of one type | Done here: a Rooms field (1 to 4) of one type, the adults and children shared over the rooms with an adult in each. Children are priced by the ruling in the change-the-stay row |
| Book, seller price | Seller link is not read | Board shows "Saigon Tours price", no promo | Not done: task 8 owns seller links and prices |
| Book, sold out | Waiting list form | Board offers the next free dates | Done here: button "See the next free dates" |
| Book, last room taken | Message only, old rooms stay | Board shows the message and fresh rooms | Done here: the rooms are searched again, the message is an alert, next dates one tap away |
| Book, your details | Form and summary | Board has "Back to rooms" and a hold line | Done here: Back to rooms and the hold line. Ruling: nothing is held while the guest types - a pre-booking hold would take inventory with no reservation and needs an owner rule for how long. The line says so and says the room and price are checked again at booking |
| Book, hold ended | No state | Board re-holds the room before booking | Done here: after 15 minutes on the details step an alert says the room and price may have changed, with "Check rooms again". Ruling: this is a warning, not a held room (see the details row). The release of a card-payment hold at expiry is covered by `TestHoldExpiryReleasesInventoryOnce` |
| Book, price lines (plain and Tet) | Lines and total | Board adds "includes VAT 8%: amount", 10% at Tet | Done here: "Includes VAT 8%: amount", and a rate per night: the owner sets periods (`PUT /api/vat-periods`, table `vat_period`, migration `0322`, public in `legal.vatPeriods`) such as Tet 5 to 9 Feb 2027 at 10%, and the line reads "Includes VAT (10% / 8%)" when a stay crosses a boundary. The total is shared equally over the nights. Not done: invoices still use the hotel's one `vat_percent`, so a period is shown to the guest but not yet issued on the invoice (task 7 owns invoices), and no screen for the owner to edit periods |
| Book, offline | A raw error line | Board says details are kept and offers Try again | Done here: also on Manage |
| Book, loading | Page is drawn on the server | None | Exists |
| Book, Arabic | Right to left | Must hold at all widths | Done here: Arabic and Urdu checked at 320, 390, 744, 1280 |
| Confirmation, pay at the hotel | Heading, code | Board shows where the email went and Copy | Done here: "We sent this to", Copy, a stay card (room, dates, guests) and a check-in block (address, show the code and an ID). Not done: a check-in time, the hotel does not store one |
| Confirmation, card pending, failed, slow | Heading and hold time | Board has "Try again", "Check again", bank wait text | Done here: the provider's failed and expired events are kept (migration `0321`, `card_failed_at`) and the booking status says `card` is `pending`, `failed` or empty. The page shows the bank wait text with "Check again", or an alert with "Book again". Not done: "Try again" on the same booking, it needs a new checkout for a booking that exists |
| Confirmation, hold expired | Heading shows a raw state | Board says the room was let go and offers Book again | Done here: cancelled state, reason, Book again. Not done: the kept dates |
| Confirmation, transfer | Bank text and hold time | Board has a code, a field list with Copy and a reference | Done here: Copy for the code, Copy on each "Label: value" line of the bank text, and the payment reference. Not done: the QR code (needs a bank QR standard) |
| Confirmation, change email | None | Board has a Change email panel | Done here: "Send it to another email" sends the confirmation to the new address after the code and email on file match. The email on file stays as it was |
| Footer on every guest page | None | Legal name, registration no., address, Terms, Privacy | Done here: legal name, registration no. and address from the hotel's invoice details, phone and email (owner sets them with `PUT /api/public-contact`, migration `0323`, no Setup screen yet), and links to the new Terms and Privacy pages (`/book/{slug}/terms` lists each rate plan's cancellation terms, `/privacy` says what is kept and who to write to). The copy is a plain draft in all 10 languages and needs the owner's or a lawyer's review |
| Skip link | None | Board has "Skip to content" | Done here |
| Manage, default | Status, dates, paid | Board shows total, paid, still to pay | Done here: total, paid, still to pay, the room line and the masked email (`i**@example.com`) |
| Manage, waiting for payment | Status "Waiting for payment" | Board says "Pay X by time" | Done here |
| Manage, cancel (card, transfer) | Inline confirm with the refund or fee | Board uses a dialog | Done here: a dialog that shows the refund or fee, with "Yes, cancel my booking" and "Keep my booking" |
| Manage, cancelled | Message with the refund | None | Exists |
| Manage, change dates | Form in the page | Board uses a side panel | Done here: a "Change dates" button opens the form in a side panel, which closes after sending |
| Manage, add to your stay | None | Board lets the guest add extras | Done here: `POST /api/manage/{token}/extras` (1 to 10 of a website extra, only while the booking is pending, confirmed or checked in) and an "Add to your stay" side panel |
| Manage, messages | Chat in the page | Board uses a panel | Done here: a "Messages" button opens the chat in a side panel |
| Manage, check in online | `CheckInOnline` form | None | Exists |
| Manage, after the stay | Review form | None | Exists |
| Manage, Booking.com booking | None | Board says change it on Booking.com | Done here: the view carries `source`; a booking from another site shows a note and cannot be cancelled here. The cancel route itself still accepts it |
| Manage, link expired, request, sent | Invalid message and request form | Board adds a 60 second resend note | Done here: a 60 second wait note, then "Get a new link" |
| Manage, offline | None | Board keeps the page and offers Try again | Done here |
| Mini-site, about, photos, amenities, reviews, policies | One page with all sections | None | Exists |
| Mini-site, photo viewer | A grid of photos | Board opens a viewer with Previous and Next | Done here: a photo opens in a dialog with caption, "Photo 2 of 5", Previous and Next (disabled at the ends). Unit test only, since the seed has no photos |
| Mini-site, machine draft label | None | Board labels machine text | Not done: texts carry no machine flag |
| Mini-site, no content | Sections are left out | None | Exists |
| Languages | English only is offered, nine drafts wait | Decision 2026-11-27: guest pages ship in nine languages | Done here: all 10 are offered, see the note below. Fourteen new keys in each file |

Note on languages: the nine drafts were held back until a native speaker reviews them. The 2026-11-27 decision says the guest pages ship in nine languages, so `reviewed` is now true for all of them and `drafts.test.ts` follows. The drafts are still machine text. Flip `reviewed` back in `web/src/lib/guest/locale.ts` to hold a language.
