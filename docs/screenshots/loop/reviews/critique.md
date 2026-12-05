# Reviews (/reviews). Roles: owner, manager. No access: front desk (and others) with the standard owner pointer.
Looked with Playwright PNGs here at 390/744/1280. The demo database has no guest reviews and the import needs Booking.com bookings, so the list was read with the reviews API answer replaced by four sample reviews (published, replied via Booking.com, reported, hidden). Everything else is the real app.

## Overall / first impression
A plain stack of cards, one per review; the name and score lead, the comment follows, then the reply box. Reads fine until a guest writes something long: an unbroken 220-character comment made the whole page scroll sideways (1683 px at 744).

## Findings (FIX/SKIP)
1. Long or unbroken comments broke the layout. FIX: ClampText (wraps anywhere, 3 lines, Show more). Test.
2. Reply was a one-line box. FIX: 3-row box.
3. A live reply and an unsaved draft looked the same; button always said Publish reply (audit). FIX: a saved reply on a shown review says "Your reply is live on your booking page." and the button reads Update reply. Test.
4. Cards used page-specific border, radius and padding. FIX: shared Card.
5. Native Choose File in the import panel. FIX: FileButton "Choose a CSV file".
6. Report panel did not say which review is reported. FIX: guest name and score line.
7. "Report" next to "Hide" does not say it reports to whom. SKIP: the panel says the review is hidden until checked; a rename needs the owner's wording.
8. Toast after Hide is only "Saved". SKIP: the card changes at once (muted, Hidden in the heading), so the toast is not the only feedback.
9. Import from Booking.com result list and skipped reasons: not run with a real file. Not seen.

## Element log
Title and note | ok. Import from Booking.com | ok. Cards: name, score, hidden mark in heading, Reported being checked line, date, comment, reply box, live line, sent-to-source line, Publish/Update/Send reply, Hide / Show again, Report | fixed as above. Empty state (no reviews, link to automations) | in code, not seen. Error and retry state | not seen. Import panel: note, file button, ready / bad counts, result list, Import reviews | file button fixed. Report panel: Why report? segmented, hint, Report review | name line added; 36 px segmented at 1280 is the desktop size.

## After
390, 744, 1280: no sideways scroll, Show more on long comments, panels read.
