# Wave 2 task 6: gap table for Guests, Guest profile, Group, Registration

Boards: Guests 13, Guest-profile 13, Group 15, Registration 16. State: done, partly, or not built.

| Area | What the boards show | State in the app |
| --- | --- | --- |
| Guests list | Search, stay counts, "Registrations" column, here-today and next-30-days filters, returning-guest line | Done: search, stay count, Registrations column (count per guest), All guests, Here today and Arriving in 30 days filters. Open: returning-guest line |
| Guests search by booking code | Matches a code to one guest | Done: a booking code finds its guest (guestbooking test) |
| Guests no match, empty, error, loading | Messages and states | Done |
| Guests role access | Housekeeping and revenue see no contact or no page | Done in the API (guests.contact.view, route matrix) |
| Guest profile panel | Contact, stays, care needs, notes, consent, registration status | Partly: contact, stays, notes with author and date. Open: care needs, consent, registration status in the panel |
| Merge | Pick a duplicate, stays move, 24 hour undo | Done: merge for owner and manager, a "Possibly the same guest" hint (same name or phone), undo for 24 hours (guest_merge table, migration 0291) |
| Forget | Dialog, keeps stays and legal records, logged | Done (owner and manager, logged as guest.forgotten). The "kept until" date and the forget-off setting are not built |
| Notes with author and date, care needs for housekeeping | Add note, housekeeping task | Notes done (author and date, desk, manager, owner). Open: care needs and the housekeeping task, because the owner has not said what housekeeping may read about a guest |
| Group booking | List, new, panel, rooming-list upload, link, release, revenue | Partly: list, new, panel, link by booking code, release with confirmation, revenue total at /guests/groups (API /api/group-bookings, migration 0292). Open: rooming-list upload, because the file layout needs a product decision. The room block is a count, not a hold on inventory. Nav entry is not added (nav.ts is off limits): the page opens from the Guests header |
| Registration | Per country forms (VN, IN, BR, MX, SA), couple, night, online, sent, error | Open: one generic form. Per-country forms (VN, IN, BR, MX, SA), couple, night, online, sent and error need the field list per country from the owner. Nationality is required before a registration is saved (test added, already held) |
