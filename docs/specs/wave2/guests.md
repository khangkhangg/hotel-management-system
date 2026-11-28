# Wave 2 task 6: gap table for Guests, Guest profile, Group, Registration

Boards: Guests 13, Guest-profile 13, Group 15, Registration 16. State: done, partly, or not built.

| Area | What the boards show | State in the app |
| --- | --- | --- |
| Guests list | Search, stay counts, "Registrations" column, here-today and next-30-days filters, returning-guest line | Partly: search and open panel only |
| Guests search by booking code | Matches a code to one guest | Not built |
| Guests no match, empty, error, loading | Messages and states | Done |
| Guests role access | Housekeeping and revenue see no contact or no page | Done in the API (guests.contact.view, route matrix) |
| Guest profile panel | Contact, stays, care needs, notes, consent, registration status | Partly: contact, stays, notes text |
| Merge | Pick a duplicate, stays move, 24 hour undo | Partly: merge works for owner and manager, no undo, no "possible same guest" hint |
| Forget | Dialog, keeps stays and legal records, logged | Done (owner and manager, logged as guest.forgotten). The "kept until" date and the forget-off setting are not built |
| Notes with author and date, care needs for housekeeping | Add note, housekeeping task | Not built |
| Group booking | List, new, panel, rooming-list upload, link, release, revenue | Not built. api/internal/group is the multi-property view, not group bookings |
| Registration | Per country forms (VN, IN, BR, MX, SA), couple, night, online, sent, error | Partly: one generic form. Nationality is required before a registration is saved (test added, already held) |
