# Critique: /setup/channels (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Element log read from the live page at 390 (clientWidth 390, scrollWidth 390). Columns: element | what it is | finding. Fixes made this round are listed in the round 2 notes below; "ok" means no fault seen by the checks (height, label, placeholder) and by eye in Neo.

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

## Overall and fixes
First impression and weaknesses: Longest page: provider list, calendar links, calendar import. Round 1 left 62 room link rows and 20 disclosure rows under 44 px.

Decision: FIX: room links fold per room type; disclosure rows 44 px. SKIP: step 2-4 cards are disabled until step 1 is saved; order explains it.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
