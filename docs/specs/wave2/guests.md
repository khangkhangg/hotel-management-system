# Wave 2 task 6: gap table for Guests, Guest profile, Group, Registration

Boards: Guests 13, Guest-profile 13, Group 15, Registration 16. State: done, partly, or not built.

| Area | What the boards show | State in the app |
| --- | --- | --- |
| Guests list | Search, stay counts, "Registrations" column, here-today and next-30-days filters, returning-guest line | Done: search, stay count, Registrations column (count per guest), All guests, Here today and Arriving in 30 days filters. Open: returning-guest line |
| Guests search by booking code | Matches a code to one guest | Done: a booking code finds its guest (guestbooking test) |
| Guests no match, empty, error, loading | Messages and states | Done |
| Guests role access | Housekeeping and revenue see no contact or no page | Done in the API (guests.contact.view, route matrix) |
| Guest profile panel | Contact, stays, care needs, notes, consent, registration status | Done: contact, stays, notes with author and date, care needs, marketing consent switch and registration status (none, received, verified) in the panel (migration 0293) |
| Merge | Pick a duplicate, stays move, 24 hour undo | Done: merge for owner and manager, a "Possibly the same guest" hint (same name or phone), undo for 24 hours (guest_merge table, migration 0291) |
| Forget | Dialog, keeps stays and legal records, logged | Done (owner and manager, logged as guest.forgotten). The "kept until" date (5 years after the last departure) shows in the panel and the dialog. The forget-off setting is not built |
| Notes with author and date, care needs for housekeeping | Add note, housekeeping task | Notes done (author and date, desk, manager, owner). Care needs are saved and shown to desk, manager and owner. Open: the housekeeping task |
| Group booking | List, new, panel, rooming-list upload, link, release, revenue | Partly: list, new, panel, link by booking code, release with confirmation, revenue total at /guests/groups (API /api/group-bookings, migration 0292). Rooming-list upload done (POST /api/group-bookings/{id}/rooming-list, one booking code per line, bad lines named). The room block is a count, not a hold on inventory. Nav entry is not added (nav.ts is off limits): the page opens from the Guests header |
| Registration | Per country forms (VN, IN, BR, MX, SA), couple, night, online, sent, error | Open: one generic form. Per-country forms (VN, IN, BR, MX, SA), couple, night, online, sent and error need the field list per country from the owner. Nationality is required before a registration is saved (test added, already held) |

## Rulings

- Ruling: care needs and consent are contact data, so desk, manager and owner read them and housekeeping and revenue do not - this keeps private data with the roles that see it today. A housekeeping task line is a later row.
- Ruling: registration records are kept 5 years after the last departure - one constant to change per country when the pluggable country rules land.
- Ruling: a rooming list is a plain file of booking codes, one per line, first line "code" optional, at most 500 lines - the simplest layout the desk can export from any sheet.
