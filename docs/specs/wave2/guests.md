# Wave 2 task 6: gap table for Guests, Guest profile, Group, Registration

Boards: Guests 13, Guest-profile 13, Group 15, Registration 16. State: done, partly, or not built.

| Area | What the boards show | State in the app |
| --- | --- | --- |
| Guests list | Search, stay counts, "Registrations" column, here-today and next-30-days filters, returning-guest line | Done: search, stay count, Registrations column (count per guest), All guests, Here today and Arriving in 30 days filters. Returning-guest line done (c33c857): the panel says "Stayed here N times before. Last left on DATE" from the guest's finished stays at this hotel |
| Guests search by booking code | Matches a code to one guest | Done: a booking code finds its guest (guestbooking test) |
| Guests no match, empty, error, loading | Messages and states | Done |
| Guests role access | Housekeeping and revenue see no contact or no page | Done in the API (guests.contact.view, route matrix) |
| Guest profile panel | Contact, stays, care needs, notes, consent, registration status | Done: contact, stays, notes with author and date, care needs, marketing consent switch and registration status (none, received, verified) in the panel (migration 0293) |
| Merge | Pick a duplicate, stays move, 24 hour undo | Done: merge for owner and manager, a "Possibly the same guest" hint (same name or phone), undo for 24 hours (guest_merge table, migration 0291) |
| Forget | Dialog, keeps stays and legal records, logged | Done (owner and manager, logged as guest.forgotten). The "kept until" date (5 years after the last departure) shows in the panel and the dialog. The forget-off setting is done (77dc85f, migration 0294): the owner turns forgetting off under Guest data, the API then answers 403 forget_off and the button is disabled with the reason |
| Notes with author and date, care needs for housekeeping | Add note, housekeeping task | Notes done (author and date, desk, manager, owner). Care needs are saved and shown to desk, manager and owner. Housekeeping task done (6245fda and 0b0390d, migration 0295): Tell housekeeping puts the saved care needs on a task for the room of the stay that is here or next, and the Rooms list shows the words |
| Group booking | List, new, panel, rooming-list upload, link, release, revenue | Done: list, new, panel, link by booking code, release with confirmation, revenue total at /guests/groups (API /api/group-bookings, migration 0292). Rooming-list upload done (POST /api/group-bookings/{id}/rooming-list, one booking code per line, bad lines named). Group hold done (5 commits ending 2cf992b, migration 0296): a group with a room type takes its rooms off sale night by night, linking a stay frees one held room per night, release or the release date gives the rest back. Nav entry is not added (nav.ts is off limits): the page opens from the Guests header |
| Registration | Per country forms (VN, IN, BR, MX, SA), couple, night, online, sent, error | Per-country forms done (5d71adc and c11df2f): VN, IN, BR, MX, SA and the generic default show their own fields, mark the needed ones and take their own documents, on the desk and on the guest's online page. Couple and night are not built as states of their own, see the Rulings. Nationality is required before a registration is saved (test added, already held) |

## Rulings

- Ruling: care needs and consent are contact data, so desk, manager and owner read them and housekeeping and revenue do not - this keeps private data with the roles that see it today. A housekeeping task line is a later row.
- Ruling: registration records are kept 5 years after the last departure - one constant to change per country when the pluggable country rules land.
- Ruling: a rooming list is a plain file of booking codes, one per line, first line "code" optional, at most 500 lines - the simplest layout the desk can export from any sheet.

- Ruling: the registration form follows the hotel's country pack, with the field lists below until a local owner confirms them - nobody supplied a list, so each country asks for what its local form is known to ask - cost if wrong: one table edit in api/internal/guestbooking/registration_rules.go, and stays registered under a wrong list need a re-save.
  VN needs entry date and port of entry. IN needs visa type, visa expiry, entry date, port of entry and purpose of stay, and takes no id card. BR hides the visa fields and needs the purpose of stay. MX hides the visa fields and takes passport or other. SA needs the visa fields, entry date and port of entry. Any other country gets the generic form.
- Ruling: one registration record per stay, so the couple state is the same form for the person who signs and a second adult goes in the requests field - this keeps the table and the export unchanged - cost if wrong: a country that wants every adult on its own record (India Form C) needs a second record per stay.
- Ruling: the night state is not a separate form - the form is the same at night, the Today row is where the night auditor starts it - cost if wrong: none for the form, a night-only shortcut would be a later row.
- Ruling: a group hold is taken by room type and is optional - a group made without a type stays a count as before - cost if wrong: a desk that forgets the type gets no hold and sells the rooms twice.
- Ruling: the held rooms use the same off-sale count as a maintenance block, so every channel, the public page and the calendar honour it at once - the booking code stays untouched - cost if wrong: when the hotel is full except the held rooms, the desk cannot book a member until it releases the group.
- Ruling: the release date means the hotel's day, and a hold with no release date goes back on its arrival day - a hold that never ends would keep rooms off sale for ever - cost if wrong: a group that arrives late loses its rooms on the arrival day.
- Ruling: forgetting guests is a choice of the hotel group, on by default, owner only - guests belong to the group, not to one hotel - cost if wrong: a hotel that must forget at once has to ask its owner to turn it back on.
- Ruling: Tell housekeeping copies the care needs to the task on purpose - housekeeping still cannot open the guest's profile - cost if wrong: the words stay on the task after the guest leaves, until the task is done.
