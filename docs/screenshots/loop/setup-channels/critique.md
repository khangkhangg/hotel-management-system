# Critique: /setup/channels (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Connect booking sites: provider list, calendar links, calendar import, steps.
First impression (2 seconds): Very long; provider rows first.
Three biggest weaknesses: 1 62 calendar link rows; 2 23 disclosure rows 20 to 28 px; 3 replacing a link had no warning.

## Element log (by eye)
- step 1 heading + Where is your hotel select + provider radio list | choose how to connect | ok | - |
- disclosure rows per booking site (badge, commission) | details per site | 20 to 28 px high | FIX: 44 px | channels commit |
- headings Booking sites in this country / Channel managers / Other markets | grouping | ok | - |
- section Calendar links: per room type name + code box + Copy + Make a new link | secret availability link | ok | - |
- Make a new link | replaces the link a booking site reads | no warning | FIX: asks first, dialog 'Replace the link for Deluxe?' | replace-link commit |
- disclosure Room links (60) | per-room links | 60 rows open | FIX: folded | channels commit |
- calendar import: Link to select, Name, Calendar link (https) + Add calendar | read other sites' calendars | http address gives 'Use the https address the booking site gives you.' | ok | - |
- empty state 'No calendars yet' | nothing imported | ok | - |
- real feed import | needs an https feed the server can reach | not done: the server refuses local addresses and I did not point it at an outside site | - |
- steps 2 to 4 cards | connect, match rooms, turn on | disabled until step 1 saved | SKIP: order explains it | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Channels | ok |
| tab | Sync log | ok |
| tab | E-invoicing | ok |
| tab | Automatic actions | ok |
| tab | Chain plans | ok |
| h1 | Channels | ok |
| h2 | Step 1. Choose how to connect | ok |
| field:select | Where is your hotel? | ok |
| h3 | Start here | ok |
| field:radio | Agoda Straight to the booking sites · Agoda | ok |
| field:radio | Channex Recommended Channel manager · Booking.com, | ok |
| field:radio | Beds24 Channel manager · Booking.com, Expedia, Air | ok |
| field:radio | Booking.com Straight to the booking sites · Bookin | ok |
| field:radio | Expedia Straight to the booking sites · Expedia, H | ok |
| field:radio | Google Hotels Straight to the booking sites · Goog | ok |
| field:radio | Another channel manager (JSON connection) Channel  | ok |
| h3 | Booking sites in this country | ok |
| disclosure | Traveloka Through a channel manager Commission abo | ok |
| disclosure | Airbnb Through a channel manager Commission about  | ok |
| disclosure | Trip.com Through a channel manager Commission abou | ok |
| disclosure | Mytour Cannot connect yet Commission about 15% to  | ok |
| disclosure | iVIVU Cannot connect yet Commission about 15% to 2 | ok |
| disclosure | Grab Cannot connect yet Commission about 15% to 20 | ok |
| disclosure | Klook Cannot connect yet Commission about 15% to 2 | ok |
| disclosure | Yanolja Cannot connect yet Commission about 10% to | ok |
| disclosure | Tripadvisor Cannot connect yet Commission pay per  | ok |
| disclosure | Trivago Cannot connect yet Commission pay per clic | ok |
| disclosure | Hostelworld Cannot connect yet Commission about 15 | ok |
| h3 | Channel managers that serve this country | ok |
| disclosure | Hotel Link Ask to join | ok |
| disclosure | SiteMinder Ask to join | ok |
| disclosure | STAAH Ask to join | ok |
| disclosure | eZee Centrix (Yanolja Cloud Solution) Ask to join | ok |
| disclosure | Rentals United Ask to join | ok |
| disclosure | SabeeApp Ask to join | ok |
| disclosure | Hostaway Ask to join | ok |
| disclosure | Guesty Ask to join | ok |
| disclosure | Little Hotelier Ask to join | ok |
| disclosure | RateTiger Ask to join | ok |
| disclosure | Yanolja Cloud Ask to join | ok |
| disclosure | Other markets | ok |
| disclosure | RateGain Ask to join | ok |
| disclosure | Cloudbeds Ask to join | ok |
| disclosure | Omnibees Ask to join | ok |
| disclosure | TL-Lincoln Ask to join | ok |
| disclosure | Neppan Ask to join | ok |
| disclosure | Mirai Ask to join | ok |
| disclosure | Roiback Ask to join | ok |
| disclosure | WuBook Ask to join | ok |
| disclosure | Aiosell Ask to join | ok |
| disclosure | RoomRaccoon Ask to join | ok |
| disclosure | Tiket.com Cannot connect yet Commission about 10%  | ok |
| disclosure | MakeMyTrip-Goibibo Through a channel manager Commi | ok |
| disclosure | Cleartrip Through a channel manager Commission abo | ok |
| disclosure | Yatra Through a channel manager Commission about 1 | ok |
| disclosure | Despegar-Decolar Through a channel manager Commiss | ok |
| disclosure | Rakuten Travel Through a channel manager Commissio | ok |
| disclosure | Jalan Through a channel manager Commission about 8 | ok |
| disclosure | Goodchoice Cannot connect yet Commission about 10% | ok |
| disclosure | Fliggy Cannot connect yet Commission about 10% to  | ok |
| disclosure | Meituan Cannot connect yet Commission about 8% to  | ok |
| disclosure | HRS Cannot connect yet Commission about 12% to 15% | ok |
| disclosure | Vrbo Through a channel manager Commission about 8% | ok |
| h2 | Calendar links (iCal) | ok |
| button | Make link | ok |
| disclosure | Room links (60) | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| button | Make link | ok |
| disclosure | Room links (2) | ok |
| button | Make link | ok |
| button | Make link | ok |
| h3 | Calendars from booking sites | ok |
| h2 | No calendars yet | ok |
| field:select | Link to | ok |
| field:text | Name placeholder "Airbnb" | ok |
| field:text | Calendar link (https) placeholder "https://" | ok |
| button | Add calendar | ok; disabled (reason in nearby text or step order) |
| button | Step 2. Connect to Channex | ok |
| button | Step 3. Match your rooms | ok; disabled (reason in nearby text or step order) |
| button | Step 4. Turn it on | ok; disabled (reason in nearby text or step order) |
