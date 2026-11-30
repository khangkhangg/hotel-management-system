# Review log: duty boards (Manager Today, Housekeeping Rooms)

| Board | Fault | Rule or fact | Fix |
| --- | --- | --- | --- |
| all manager-today (except noaccess) | Manager named Daniel; real manager is Mai Pham (Daniel is front desk) | R5, R44 | Daniel changed to Mai, also in the owner waiver request |
| all manager-today | Page called Overview, Overview marked active; real manager home is Today | R5, R44 | h1, title, active nav item now Today |
| manager-today-long, rtl | Sidebar labels in English | Board language | Sidebar and role pill translated (German sample, Arabic sample) |
| manager-today-rtl | English "Housekeeping" badge | RTL check | Arabic word |
| manager-today-phone | Bottom bar Overview, Inbox, Rooms, More at 20px high; real bar is Today, Inbox, Rooms, Team, Menu | R44, 44px | Items and labels fixed, bottom bar links 44px in ls-duty.css |
| manager-today-noaccess | Front desk nav had Rooms; real front desk has Calendar | R44 | Rooms replaced by Calendar |
| several manager-today | Empty count "Rooms and people on shift ()" | Numbers | Count filled |
| ask-dialog, refund-dialog, owner-waive-dialog | Two filled buttons in one view (page and dialog) | One filled button | Page button behind scrim made secondary |
| owner-waive boards | Heading "Needs your decision"; real owner Today says "Needs you" | R5 | Renamed |
| housekeeping-rooms-offline | "Mai recorded 44.2 on 24 Nov" contradicts facts (Room 210 water reading is missing) | Facts, R9 | Alert, Review button and journey sentence removed; button reads Open reading |
| housekeeping-rooms-rtl | English "Itemized" and English journey | RTL check | Arabic text |
| housekeeping-rooms-table (375) | Buttons and selects 36px | 44px | Min height 44px under 48rem |
| long, reading-de, manager-today-long | German not labelled as a sample | Review brief | Sentence added: German is a sample, needs native review |

Not fixed: spec files still say Daniel (Manager-Today.md, FACTS-setup.md) and "Mai recorded 44.2" (Housekeeping-Rooms.md section 5). 1280 desktop buttons are 36px, which the design system allows for compact desktop rows.
