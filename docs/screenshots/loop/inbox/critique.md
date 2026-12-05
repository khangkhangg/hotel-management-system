# Inbox, Service requests, Messages (owner, manager, front desk; housekeeping, kitchen, revenue see the no-access screen)

Looked at with Neo (390 and 1280, widths checked with clientWidth) and Playwright (320, 390, 744, 1280 saved PNGs in this folder; Neo copies are `neo-*.png`).

## Overall impression
One list, longest wait first, reason required to close. Calm. The weak points are small: two rows that both say "All", a panel with the close controls above the message, flat template chips, and raw keys on Messages.

## First impression
List of cards with who, what, wait time and a kind badge. Right for a desk that answers guests. 11 items, 8 of them alerts, so the 3 guest messages share the screen with alerts that Today already shows.

## Usability
Open, optionally Take, type or tap a template, send. Four steps, fine. Snooze menu lists two disabled items each with the same explanation when an item is past target.

## Hierarchy
Heading, helper line, tab strip, person filter, kind chips, list. Three control rows before the first item is heavy but each is labelled once All kinds is named.

## Consistency, accessibility, words
44 px everywhere in the panel at 390. Template buttons were borderless text. Messages: 7 rows, sibling rows put the switch beside or below the text depending on text length; "The text is not checked ..." repeated on 5 rows; two raw keys.

## What works
Past-target explanation, reason required to close, counts on chips, panel footer pinned.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | Two "All 11" controls | FIX: kind chip reads "All kinds" |
| 2 | Template buttons look like plain text | FIX: secondary variant |
| 3 | Raw keys msgs.kind.arrival_info / msgs.when.arrival_info | FIX with test, 5 languages |
| 4 | Same lock sentence on 5 rows for read-only staff | FIX: one count under the languages line; editors keep the per-row action text |
| 5 | Switch beside or below text per row | FIX: text takes 60% so rows wrap alike |
| 6 | Services: three "Nothing here." | FIX: one empty state saying what fills it |
| 7 | Close controls above the message in the panel | SKIP: reorders the claim flow, needs the owner |
| 8 | Snooze menu repeats the same reason twice | SKIP: second pass |
| 9 | Late-arrival template | SKIP: scope creep, staff can type |
| 10 | Offer refund beside Create issue for front desk | SKIP: gated by the API amount limit, not hidden; not changed |
| 11 | Alerts in Inbox repeat Today's attention list | SKIP: same data by design |

## Element log
Tab strip Inbox/Messages/Service requests ok. Title and helper line ok. Person filter All/Mine/Not taken ok. Kind chips FIX 1. Item cards (who and code, preview, wait, badge) ok. Empty states: Reviews 0 and Mine 0 say what is shown ok. Panel: title, wait line, Close, Take, More actions (menu with Snooze 30 minutes and 1 hour, disabled with reason) SKIP 8, Why close select (4 reasons) and Close item (disabled until a reason) ok, guest message block ok, Reply templates FIX 2, Your reply textarea with note ok, Other actions: saved message select and Email to the guest ok, What is wrong in the room textarea with Create issue ok, Offer refund and Open booking ok, footer Send reply to <name> disabled while empty (reason is the empty box) ok. Messages: Automatic/Templates/Sent segmented control, note line, languages line, locked count FIX 4, row (name, timing, sends, count, channel badge, state, View) FIX 3 and 5. Services: three groups became one empty state FIX 6. Tooltips: no title attributes on these pages; the More menu hint is inline text.

## After
Neo 390: Messages has no raw key, all 7 rows wrap alike, one locked line. Services shows the empty state.
