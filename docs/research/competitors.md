# How modern hotel PMS products are designed

Research date: 2026-11-25. Method: web search and page fetches only (no product trials). Several review sites (Capterra detail pages, Little Hotelier, Opera reviews) blocked fetching with HTTP 403, so review themes come from search snippets. No Reddit threads came up in search. Where a claim comes from a vendor's own marketing, it is marked "vendor". Where I could not find something, the text says "not verified". Nothing here comes from using the products.

## Summary

The products that review well (Mews, Cloudbeds, Little Hotelier, RoomRaccoon, Sirvoy) share one idea: the calendar or timeline is the working surface, and almost every daily job starts from a booking on that surface and finishes in a side panel next to it, without leaving the page. Mews says its goal is to cut the time staff spend in the system and to hide complexity until it is needed. Cloudbeds rebuilt its calendar in 2026 around a side Reservation Panel with one primary action that changes with the booking stage (Check-in, Check-out, Add note), up to three pinned actions, and a three-dot menu for the rest, filtered by role. Guest messaging works best as one inbox across email, SMS and WhatsApp, with automation by stay stage (Canary, Hostaway, Mews). Housekeeping is a phone-first status flow (Clock, Cloudbeds, Mews). Revenue tools keep a human in control with guardrails (Cloudbeds RMS). Oracle Opera Cloud is the opposite pole: powerful, menu and search driven, with a dashboard of tiles, praised for depth and criticised for learning curve and cost. Complaints about the better products are mostly about slow support and thin reports, not about the calendar. Across the board, vendors themselves say staff take months to feel confident (Cloudbeds survey, vendor), so "learnable without training" is the real competitive edge. Agentic AI is arriving as a layer on existing PMS products (Apaleo Copilot, Cloudbeds Ask Signals, Stayntouch messaging), and I found no verified, shipping, AI-native PMS.

## Design principles, ranked for a small hotel's daily work

1. **The calendar is home, and every booking action starts from a booking on it.** Cloudbeds (New Calendar with Reservation Panel and Quick Actions), Mews (interactive timeline), Little Hotelier and RoomRaccoon (calendar praised in reviews), Clock (room calendar), Sirvoy (one calendar for all sources).
2. **Selecting a booking opens a side panel beside the calendar, not a new page or a modal.** Cloudbeds opens a Reservation Panel, then a wider Reservation Details panel with tabs, and keeps a full reservation page as an option. The grid stays visible.
3. **One primary action per booking state, placed at the top of the panel, with a few pinned actions and the rest in a menu.** Cloudbeds shows Check-in, Check-out or Add note depending on stage; role privileges change which menu items appear.
4. **Move, extend and split by dragging, with a price check before it commits.** Cloudbeds warns when the target room has a different rate and offers continue, keep the old price, or cancel. Mews lets staff move, extend or split stays and fix gaps by drag. Opera has a Do Not Move lock; Cloudbeds has a lock too.
5. **Unassigned bookings and groups live in panels on the calendar, not on separate screens.** Cloudbeds New Calendar has an Unassigned Reservations panel grouped by room type and a Groups and Events panel, both usable while the grid stays visible.
6. **Remove steps instead of adding shortcuts.** Mews lists batch check-out, no night audit step, and payments automated from rate cancellation rules as friction it removed. Apaleo says its night audit is automated (user and third-party statements, not official docs).
7. **Fast scanning: filters dim non-matching bookings instead of hiding them, and a search is always in the toolbar.** Cloudbeds New Calendar does this; Mews lists search, filters and adjustable views on its timeline.
8. **One inbox for every channel, with automation by stay stage.** Canary (SMS, WhatsApp, OTA, email, WeChat, LINE in one dashboard; pre-arrival to post-stay messages), Hostaway (email, SMS, WhatsApp, OTA; AI replies with a choice of auto-send or review first), Mews (automated confirmation, pre-arrival, post-stay), Sirvoy (sent messages logged in the booking history).
9. **Housekeeping is a phone status flow tied to the booking, not a desk report.** Clock (QR code opens tasks on the phone, no app install; Completed, In Progress, Inspection), Cloudbeds (Dirty, Clean, Inspected, set from the unit panel; auto-dirty on check-in; mobile Tasks), Mews (real-time room status praised in reviews). Housekeeping status does not block selling in Cloudbeds.
10. **Revenue suggestions are reviewable and bounded.** Cloudbeds RMS: accept, edit or override each suggestion, set min and max rates, locked dates and target occupancy; Autopilot acts only inside those limits. Bulk Edit opens from the calendar.
11. **Rates are edited in the calendar and sync to channels automatically.** Cloudbeds (calendar changes reach the channel manager), Little Hotelier (one calendar, automatic updates against double bookings), Mews (rate rules and inheritance; inventory sync with OTAs).
12. **Payments live on the booking: deposits, pre-authorisations, refunds and folio charges post automatically.** Mews (payment automation including pre-auths, deposits, refunds), Stayntouch (charges from mobile, POS, spa post to the folio), Clock (minibar posts to the folio from housekeeping).
13. **Progressive disclosure: hide complexity until needed.** Mews says so directly. Opera is the counter-example, where search screens, menus and "I Want To" actions expose everything and learning takes time (Capterra reviewer, snippet).
14. **A morning briefing and a natural-language assistant on top of the same data.** Apaleo Copilot (morning briefing, room assignment, overbooking fix, no-show list), Cloudbeds Ask Signals (pilot). Both are new and vendor claims.
15. **Open API and webhooks so the product fits the rest of the hotel.** Apaleo (API-first), Stayntouch (public docs, sandbox, webhooks), Mews (open API). This matters less to a small hotel's day than items 1 to 11.

## What a good PMS feels like on a normal day for a front desk person

You open the calendar and it is already on today. Arrivals are marked, a few rooms show as dirty with a housekeeper assigned, and one booking has no room. You click the unassigned booking, the panel opens beside the grid, matching rooms light up, and you assign one by dragging. A guest walks in: you click the booking and the one big button says Check-in. The panel shows the balance, so taking the payment is the next click, not a trip to another screen. A guest asks to swap rooms: you drag the bar, the system says the new room costs more, you keep the old price and confirm. A message arrives on WhatsApp and lands in the same inbox as email, with the booking beside it. Nothing asks you to find the right menu, and nothing needs training notes taped to the monitor. At the end of the shift there is no manual closing ritual that can go wrong. This picture is assembled from vendor descriptions and review themes, not from watching staff use any product.

## Per-product findings

Each product answers the ten questions where I found evidence. "Not verified" means I did not find a source.

### Cloudbeds (strongest evidence base)

1. **Home and click counts.** The front-desk page says staff get operational, financial, marketing and guest-experience dashboards and reporting from one PMS (vendor). The New Calendar toolbar has date picker, Today, a view range of up to 4 weeks, Quick Actions (+), Compact view, Search, Filters, Settings, and a link to the Legacy Calendar. Click counts for check-in, payment and date/room change: not verified. From the help article, check-in is the primary action at the top of the Reservation Panel after one click on the booking, so about 2 clicks is a reasonable reading, not a measured figure.
2. **Calendar.** Classic Calendar: drag to move rooms; a price-change alert appears if the target room has a different rate (continue, override to keep old price, cancel); past reservations cannot be dragged until status is Confirmed; a target room still occupied blocks the move; split stays are used when the guest must change room mid-stay and a single accommodation cannot have gaps; a group icon appears beside the guest name; assignments can be locked. New Calendar: Unassigned Reservations panel grouped by accommodation type, with matching units highlighted; Groups and Events panel with allotments and pickup; filters by status or source dim non-matches; Quick Actions create reservations, out-of-service periods, courtesy holds and blocked dates; supports 4,000+ rooms and 30 concurrent users (vendor, June 2026). Colour coding and bar contents: not verified (help article points to a separate icons and badges article I did not read). Resize: not verified. OTA room-type changes must be made through the OTA.
3. **Reservation detail.** Side Reservation Panel beside the calendar: tag control, one primary action by stage, up to three pinned actions, three-dot menu (Payment, Note, Auto assign, Lock, Move, Reservation status, Edit reservation, Quick edit (split), View reservation), shaped by role privileges. "Open Reservation Details" widens to a tabbed panel that can be expanded; "View reservation" opens the full page.
4. **Communication.** Unified inbox and team workflows (vendor). Templates, SMS and WhatsApp: not verified. The June 2026 release article does not mention inbox features.
5. **Payments.** Vendor says faster checkouts, faster refunds, easier reconciliation. Split bills, cash-up and refund approvals: not verified. Accounting module adds audit trails and USALI-aligned reporting (vendor, 2026).
6. **Housekeeping.** Condition (Dirty, Clean, Inspected) is set from the unit panel in the calendar, with Assigned To; condition does not affect availability; room auto-dirty at check-in; schedules viewable in the mobile app, printable or exportable; mobile app has a Tasks section; no dedicated task board found. A G2 reviewer says there is no maintenance area for repairs.
7. **Revenue.** Rates and availability are edited in the calendar and sync to the channel manager. RMS (2026, vendor): suggestions from booking pace, demand, competitor rates, Bulk Edit from the calendar, min/max guardrails, locked dates, Autopilot inside limits, suggestions within about 30 minutes of a change (vendor claim, not verified).
8. **Reports and night audit.** Insights redesigned with simpler filtering and dashboard creation (June 2026). Night audit: not verified.
9. **Philosophy.** Markets speed and usability and "no implementation army" (vendor). Its own 2025 survey says half of managers needed 4+ months before front desk staff felt confident (vendor figure).
10. **Reviews.** Capterra 4.3 overall; praise for a clear, modern interface and calendar. Complaints: slow email-only support, sluggish loading (one G2 reviewer waited 10 to 20 seconds on reload), rate setup per room type, pricing surprises, clunky booking edits and limited history.

### Mews

1. **Home.** The front-desk page describes an interactive timeline of arrivals, departures and rooms with search, filters and adjustable views; it describes no dashboard. Marketing mentions drag-and-drop dashboards and AI insights elsewhere. Click counts: not verified.
2. **Calendar.** Drag to move, extend or split stays and fix gaps; visual alerts for overbookings and gaps; group block templates with automatic release of unused rooms and pickup insights (vendor).
3. **Detail.** Guest profile, requests and payment methods in one record so no re-entry at check-in (vendor). Layout (panel, modal, page): not verified.
4. **Communication.** Centralised guest messaging without opening new windows; automated confirmation, pre-arrival and post-stay messages (vendor). Channels and templates: not verified.
5. **Payments.** Pre-authorisations, deposits and refunds are automated; payment automation follows rate cancellation rules (vendor and design blog). Split bills: not mentioned on the pages I read.
6. **Housekeeping.** Mobile app tied to reservations, front desk sees when a room is ready (vendor); reviewers credit real-time room status; G2 housekeeping score 10.0 from 9 reviews. A reviewer says recurring task checklists (SOPs) are missing.
7. **Revenue.** Rate rules adjust by demand and stay length; rate inheritance across properties; real-time inventory sync (vendor).
8. **Reports and night audit.** The design blog lists removing the Night Audit step as a deliberate friction cut. Reviewers on Capterra say reports and dashboard could be better.
9. **Philosophy.** "The absence of clutter is just a clutter-free product." Minimise time in the system; find the fastest route automatically so shortcut keys are not needed; reveal complexity only when needed; keep quick links where they speed work; Google Maps for addresses; batch check-out; perpetual start-up. Mobile is not covered in the design blog.
10. **Reviews.** G2 about 4.7, Capterra about 4.6 (small samples). Praise: intuitive across departments including housekeeping, shorter learning curve. Complaints: slow or inconsistent support, weaker reports and dashboard, limited event management and custom reporting, a few harsh Trustpilot outliers.

### Little Hotelier

1. **Home.** One centralised calendar receives website, OTA, channel manager and walk-in bookings (vendor). Click counts: not verified.
2. **Calendar.** SelectHub: drag-and-drop for check-ins and check-outs. Reviewers find it easy to read and say creating bookings and blocks is simple. A reviewer misses calendar view preferences. Splits and groups: not verified.
3. **Detail.** Not verified.
4. **Communication.** Listed as a feature on Software Advice; details not verified.
5. **Payments.** Not verified.
6. **Housekeeping.** Listed as a feature; details not verified.
7. **Revenue.** Sells on many booking sites at once with automatic updates against double bookings (vendor); integrates with SiteMinder. A reviewer dislikes having to make the same update in both the channel manager and the front desk.
8. **Reports and night audit.** Not verified.
9. **Philosophy.** Built for small properties; plans reported at $29 and $109 a month (listings, may be outdated).
10. **Reviews.** Capterra: "intuitive and simple interface" noted as a pro in 87% of 53 reviews with a pros list. Complaints: occasional glitches and outages, support access varies.

### Apaleo

1. **Home.** Not verified. Apaleo markets itself as API-first; its Copilot (March 2026) is a chat interface that produces a morning briefing of arrivals, departures, no-shows, upgrades and families with children.
2. **Calendar.** Not verified. Copilot can extend reservations, smart-assign rooms, resolve overbookings by rules, and list no-shows with fees.
3. **Detail.** Not verified.
4. **Communication.** Not verified.
5. **Payments.** Finance API covers invoices, folios and accounting (vendor).
6. **Housekeeping.** Copilot can report room statuses and suggest which floor to start on.
7. **Revenue.** Not verified.
8. **Night audit.** Users and third parties say it is automated; official documentation not found.
9. **Philosophy.** API-first: every function in the platform is available to third parties; many narrow APIs; Copilot accepts plain-text SOPs.
10. **Reviews.** Not verified (only aggregator snippets).

### Oracle OPERA Cloud

1. **Home.** Home takes you to a dashboard of tiles that can be rearranged; an Arrivals tile exists. Check-in: open Arrivals from the Front Desk menu, the dashboard tile or Quick Launch, search, select the reservation, press Check In or choose it from the "I Want To" menu. That is roughly 3 or more steps (my reading of the docs, not measured).
2. **Calendar.** A Room Diary exists (referenced in docs; behaviour not read). Rooms can be moved to another room or property; a Do Not Move lock exists; split, shared, linked and multi-room reservations exist as "complex functions"; step detail not verified.
3. **Detail.** Reservation screen opened from search; "I Want To" menu offers actions. Tabs not verified.
4. to 8. Not verified beyond a Housekeeping Board existing in the docs and advance deposits being supported.
9. **Philosophy.** Not verified in the vendor's own words beyond marketing PDFs I did not read.
10. **Reviews.** Hotel Tech Report ease of use 4.57/5 (696 reviews); a Capterra reviewer says so many functions make shortcuts hard to learn, another praises search and shortcut keys; smaller properties report weaker support and high price. Specific "too many clicks" complaints: not found.

### RoomRaccoon

1. to 5. Not verified in detail. Vendor pitch: PMS, channel manager, booking engine and payments together, with housekeeping, upselling and online check-in.
7. Automatic pricing by occupancy and sell probability (vendor buyer's guide, 2022).
10. **Reviews.** Capterra about 4.2 (72 reviews), ease of use 4.4; G2 4.4 (14); praise for an easy calendar view and onboarding; support scored lowest on SourceForge (3 reviews).

### Sirvoy

1. **Calendar.** OTA, website and walk-in bookings in one calendar; room swaps and date changes in a few clicks (vendor).
4. **Communication.** Automated emails and texts; sent messages appear in the booking history.
6. **Housekeeping.** Tasks generated from check-ins and check-outs (vendor); a reviewer praised the housekeeping report.
10. **Reviews.** Capterra 4.7 (301 reviews). One reviewer called the lack of multi-select in dropdowns, including in the calendar, the biggest defect.
Other questions: not verified.

### Canary Technologies (guest layer, not a PMS)

4. Unified inbox across SMS, WhatsApp, OTAs, WeChat, LINE and email; two-way texting including from an existing landline number; direct and group messages from pre-arrival to post-stay; automated on-brand messages with timing control; AI replies; PMS sync of guest and reservation data; no guest app needed (vendor). Templates and canned replies: not confirmed on the page. Credit-card authorisation and digital tipping come from a Hotel Tech Report summary, not Canary documentation.
Other questions: not applicable.

### Clock PMS+

1. to 2. Front desk page: run the day from the room calendar, move a booking with a couple of clicks (vendor).
5. Charges can be routed to guest, company or group folios, manually or automatically, with audit trails (vendor).
6. Housekeeping Assistant: tasks for rooms, meeting rooms and common areas; QR code opens tasks on a phone with no app install; statuses Completed, In Progress, Inspection; auto-assignment by availability; issue and lost-item reports with photos; minibar posts to the folio; forecast report (vendor blog).
8. Night audit is listed among daily operations; details not verified.
Reviews: not verified.

### Stayntouch (and Hostaway as short-term-rental contrast)

**Stayntouch.** Public API with sandbox, OAuth 2.0, webhooks (Reservation, RoomStatus, Guest, Inventory); check-in events reach door locks and messaging in seconds; reservations "created, modified and searched from one screen"; charges from mobile, POS, spa and kiosk post to the folio; 54% fewer staff-assisted check-ins and 240% ROI on mobile upsells are vendor claims; AI guest messaging inside the PMS announced for ITB Berlin 2026 (95% automation is a vendor claim). Home screen: not described.

**Hostaway.** Unified inbox for email, SMS, WhatsApp and OTA messages with templates and automation; AI Replies where the host picks what sends automatically and what to review; multi-calendar across listings, rates and tasks (vendor). Independent reviews: not verified. Third-party claim of 90% automated guest messages (Hostvana) not verified.

### Not found: an AI-native PMS

I looked for 2025 to 2026 launches. What I found is AI layers on existing systems: Apaleo Copilot, Cloudbeds Ask Signals (pilot), Stayntouch AI messaging, Mews agentic AI positioning, roommaster AI Connector for ChatGPT, Claude and others (read-oriented), and a Jurny and Visual Matrix letter of intent. I did not verify any new PMS built AI-first. Roomkey: not researched.

## What this means for the team's product (observations, not a verdict)

- Compare each of your screens against principles 1 to 5: does a booking click open a side panel beside the calendar with one primary action? Do unassigned bookings and groups sit on the calendar?
- Principles 8 to 12 map to your messages, rooms, rates and payments screens: one inbox, phone-first housekeeping, bounded pricing suggestions, payments on the booking.
- Your list of 17 screens is longer than what the best small-hotel products expose as top-level destinations. I could not verify their navigation depth, so treat this as a question to test, not a finding.

## Sources

Cloudbeds
- https://myfrontdesk.cloudbeds.com/hc/en-us/articles/48384262863771-Managing-Reservations-and-Quick-Actions-on-the-New-Calendar
- https://myfrontdesk.cloudbeds.com/hc/en-us/articles/48372183498907-Getting-Started-with-the-New-Cloudbeds-Calendar
- https://myfrontdesk.cloudbeds.com/hc/en-us/articles/219025318-Calendar-Troubleshooting-Drag-and-Drop-Reservations
- https://myfrontdesk.cloudbeds.com/hc//articles/48389981165083 (housekeeping from the New Calendar, via search snippet)
- https://myfrontdesk.cloudbeds.com/hc/en-us/articles/55035842204315-Cloudbeds-RMS-New-experience-and-rollout-overview (via search snippet)
- https://www.cloudbeds.com/front-desk-managers/
- https://www.hospitalitynet.org/news/4132742/cloudbeds-unveils-major-platform-upgrades-across-revenue-operations-data-intelligence-and-ai-capabilities
- https://www.hospitalitynet.org/news/4132576/cloudbeds-introduces-ask-signals-a-conversational-ai-interface-built-on-unified-hotel-data
- https://www.capterra.com/p/158839/Cloudbeds/reviews/ (via search snippet)
- https://cloudbeds.com/articles/front-desk-software (2025 PMS user experience report, via snippet)

Mews
- https://www.mews.com/en/blog/ourdesign
- https://www.mews.com/en/products/hotel-front-desk-software
- https://www.mews.com/en/products/reservation-management
- https://www.capterra.com/p/145487/Mews-Commander/reviews (via snippet; direct fetch returned 403)
- https://www.mews.com/en/blog/beyond-the-chatbot-the-agentic-future-of-hospitality

Apaleo
- https://www.apaleo.com/blog/apaleo-news/apaleo-launches-AI-copilot
- https://apaleo.com/open-apis
- https://www.hospitalitynet.org/opinion/4093428.html

Oracle OPERA Cloud
- https://docs.oracle.com/en/industries/hospitality/opera-cloud/24.3/ocsuh/ch_reservations.htm
- https://docs.oracle.com/cd/E81346_01/doc.183/e81527/t_managing_dashboard_tiles.htm (via snippet)
- https://docs.oracle.com/en/industries/hospitality/opera-cloud/22.3/ocsuh/t_checking_in_reservations.htm (via snippet)
- https://www.capterra.com/p/266207/OPERA-Cloud-Property-Management/reviews/ (via snippet)
- https://hoteltechreport.com/news/oracle-opera-pms (via snippet)

Others
- https://www.capterra.com/p/144307/Little-Hotelier/reviews (via snippet)
- https://www.littlehotelier.com/hotel-front-desk-software
- https://www.capterra.com/p/153249/RoomRaccoon and https://www.capterra.co.uk/reviews/153249/roomraccoon (via snippet)
- https://sirvoy.com/front-desk/ and https://www.capterra.com/p/103570/Sirvoy-Booking-System/reviews/ (via snippet)
- https://canarytechnologies.com/products/guest-messaging
- https://www.clock-software.com/blog/housekeeping-assistant-explained
- https://www.clock-software.com/clock-front-desk
- https://www.stayntouch.com/articles/?p=215
- https://www.hospitalitynet.org/news/4131073/stayntouch-to-launch-ai-powered-guest-messaging-fully-embedded-in-cloud-pms-at-itb-berlin-2026.html
- https://www.hostaway.com/features/property-management-system/ (via snippet)
- https://www.hospitalitynet.org/opinion/4127256.html (PMS UX principles)
- https://hoteltechreport.com/compare/mews-vs-cloudbeds-myfrontdesk-vs-opera-hotels-software (via snippet)
- https://hoteltechnologynews.com/2026/07/recent-hotel-technology-launches-show-ai-moving-from-standalone-tools-into-connected-hotel-operations/ (via snippet)
