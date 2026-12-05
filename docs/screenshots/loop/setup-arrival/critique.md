# Critique: /setup/arrival (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: What guests are told about the key, wifi and breakfast, plus each room's own door PIN and wifi.
First impression (2 seconds): Page title and card title were the same words; below them 62 room forms.
Three biggest weaknesses: 1 repeated title; 2 62 open forms of 4 fields and a Save each (about 18,000 px); 3 Hotel text field has no placeholder.

## Element log (by eye)
- page header 'Arrival information' | names the page | ok | - |
- card title (was the same words) | names the card | repeated the page title | FIX: 'What guests are told' | heading commit |
- select 'When guests see it' | release rule | ok | - |
- textarea Hotel text | free text | no placeholder; label and intro explain it | SKIP | - |
- fields Wifi name, Wifi password (Show button) | shared wifi | ok, Show is 44 px | - |
- button Save | save the card | ok | - |
- Rooms card: one form per room (Door PIN, Room wifi name, password, Note, Save) | per-room secrets | 62 forms stacked open | FIX: each room folds under its number, a Set label shows when filled | arrival rooms commits |
- room row summary | open the room form | 52 px, marker kept | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Booking site | ok |
| tab | Guest page details | ok |
| tab | Site content | ok |
| tab | Branding | ok |
| tab | Self check-in | ok |
| tab | Services | ok |
| tab | Room QR codes | ok |
| tab | Arrival information | ok |
| h1 | Arrival information | ok |
| h2 | What guests are told | ok |
| field:select | When guests see it | ok |
| field:textarea | Hotel text | ok |
| field:text | Wifi name | ok |
| field:text | Wifi password | ok |
| button | Show | ok |
| button | Save | ok |
| h2 | Rooms | ok |
| h3 | Room 101 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 102 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 103 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 104 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 105 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 106 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 107 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 108 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 109 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 110 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 111 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 112 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 113 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 114 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 115 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 116 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 117 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 118 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 119 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 120 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 121 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 122 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 123 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 124 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 125 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 126 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 127 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 128 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 129 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 130 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 131 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 132 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 133 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 134 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 135 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 136 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 137 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 138 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 139 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 140 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 141 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 142 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 143 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 144 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 145 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 146 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 147 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 148 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 149 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 150 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 151 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 152 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 153 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 154 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 155 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 156 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 157 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 158 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 159 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 160 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 201 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
| h3 | Room 202 | ok |
| field:text | Door PIN | ok |
| button | Show | ok |
| field:text | Room wifi name | ok |
| field:text | Room wifi password | ok |
| button | Show | ok |
| field:text | Note for the guest | ok |
| button | Save | ok |
