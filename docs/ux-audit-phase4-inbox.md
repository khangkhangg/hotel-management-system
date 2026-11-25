# UX audit, phase 4: Inbox

Date: 2026-11-26. Screen: `/inbox`. Seen in Neo as Lan (front desk) and Daniel (manager), at 1280 (full window), and at 390 and 744 in iframes. Demo hotel (`docs/demo-hotel.md`). Shots are in `docs/audit-shots/phase4-inbox/`.

Journeys: F11, M4, FP6, MP3 (Inbox with templates, Create issue, Offer refund), G2 and GP2 (change dates becomes a desk task), G5 and GP4 (one-tap star email).

## What was built

- One list of everything that waits: guest messages not yet answered, published reviews with no reply, open alerts, and date requests. The one waiting longest comes first. Filter chips show a count per kind.
- Detail in a side panel. A message has the thread, three reply templates with the guest's first name and the stay dates filled in, a reply box, and "Other actions": Create issue (ticket for the room of the stay, linked to the stay), Offer refund (opens the booking at its money tab, the existing refund flow), Open booking.
- A date request shows now and asked-for dates, the guest's note and the effect. Approve applies the dates through the existing stay change (price recalculated, room checked). Decline leaves the stay alone. The guest gets an email either way.
- Reviews can be answered from the Inbox with two templates.
- Guest portal: a "Change your dates" form on the manage page, and a star link (`?stars=N`) that sends the rating at once and shows as a review. Staff can send the star email from `POST /api/reservations/{id}/review-request` (only after check-out).

## Rule table

Rules are numbered as in `docs/design-system.md`. L = section 3 List, D = Detail, F = Form, A = section 4 Always, V = section 5 Avoid, M = section 6 Must not.

| Rule | Result | Note |
| --- | --- | --- |
| L3 row opens detail | Pass | Whole row is a button. |
| L7 mobile row: main text, one line, badge | Pass | Name and code, last text, kind badge, and the wait on the first line. |
| L1 table on tablet and desktop | Not followed, on purpose | Rows are 2 to 3 lines of free text and a kind. The Messages screen uses the same row. Needs a decision when the navigation phase merges both. |
| L6 paging at 25 | Not done | The list holds waiting items only. If it grows past 25 it needs paging. |
| D1 one main action pinned in the footer | Pass | Send reply to Cy, Publish reply, Approve new dates, or the alert action. The others sit in "Other actions". |
| D3 related items | Pass | Thread is shown above the reply. |
| F1 form in a side panel | Pass | Reply and issue are inside the panel, no dialog. |
| F7 effect shown before a change | Pass | The date request says it moves the stay and works the price out again. Create issue says which room ticket it makes. |
| A1 lead with what the role came to do | Pass | Oldest waiting first, one tap to reply. |
| A4 44px touch, focus ring | Pass | Chips and rows use `--row-height`, focus uses the token ring. |
| A5 times as durations | Pass | "Waiting 2 h", never a clock time. |
| A7 sentence case, plain words | Pass | Checked with `ai-design-check`, no findings. |
| A8, A9 reasons | Pass | An alert shows its reason and what it will change. |
| A10 list has filters | Pass | Chips by kind with counts. |
| A10 list has search | Not done | Global search in the header finds the guest. |
| A12 375, 744, 1280 | Pass | Seen in Neo. Right-to-left was not checked. |
| V6 colour only | Fixed | The chosen chip was only tinted. It is now also bold and has a pressed state for screen readers. |
| V12 long dropdowns | Pass | Chips, not a dropdown. |
| M9 send to a guest with a confirmation that names the effect | Partly | The button says "Send reply to Cy" and a line says the guest gets an email. There is no extra dialog, as on the Messages screen. Approve and Decline also name the email. |
| M11 failed action stays visible | Pass | The error shows in the panel and the typed text stays. |
| M8 private data | Pass | Reviews and alerts are loaded per role. A role refused one source still sees the rest. |
| Money format | Not applicable | The Inbox shows no money. Refunds are in the booking panel. |

## Found in Neo and fixed

1. At 390 the first version used the shared Segmented control. Its five labels wrapped to three lines ("Date requests 0"). Changed to wrapping chips, each one line.
2. Reply template buttons sat on separate lines with the label. The label is now above a row of buttons.
3. A review row read "2 out of 5, Quinn Ward" under the name Quinn Ward. The name is gone from the second line.
4. Create issue on a stay with no room showed "Assign a room before checking in." The server used the code `no_room`, which the web app words for check-in. The code is now `stay_without_room` so the server's own sentence shows.
5. Browser cookies on `localhost` are shared between the agents' demo copies, so the session was lost often. Using `phase4.localhost` gave a cookie of its own.

## Not done

- Date requests and alerts were not in the demo data. The date request panel was checked by the Playwright spec with stubbed data, not in Neo. The alert panel was not seen with data because front desk and manager had none open.
- The star email is not sent automatically at check-out. That belongs to the automatic actions.
- Draft guest languages got the English text for the new keys, so the key test passes. A native reviewer must translate them before those languages are offered.

## The four design questions

1. Value: what does the desk gain? One place to look instead of Messages, Reviews, the alert list and a phone call. The oldest waiting item comes first, and a reply, an issue, a refund or a date change is one tap away from the item.
2. Friendly: is it kind to the person? The templates carry the guest's own name and dates, so a polite answer takes one tap. Errors say what to do ("Assign a room to this stay first"). Waiting is shown as a time span.
3. Space: does it use the screen well? One column of rows with one panel beside it at 1280, a full panel at 390. The chips wrap instead of squeezing. Not yet a table at tablet width (see L1).
4. Intuitive: can someone guess it? The kinds have the same words in the chips, the badges and the panel titles. The main button always names what it does and for whom.
