# Bookings (owner, manager, front desk)

Neo at 390 and 1280 on a fresh demo database; the earlier audit saw the 187-row demo.

## Overall impression
Search, status chips, date range, a table, "Show 25 more". Right shape. The list opened on the oldest bookings, so the stays that matter today sat on page 8.

## First impression
Search box with focus first. Good for a desk that looks for a guest.

## Usability
Find by name, code or phone; open a row for the panel. Phone shows code, guest, stay, status.

## Hierarchy
Heading and note, search, chips, dates, table, count. Order of controls is fine.

## Consistency, accessibility, words
Phone 0 controls under 44 px. Desktop table buttons 36 px by design (55 small controls, rows). Empty result text said "these filters" even when only a name was typed.

## What works
Count line, "Show more", search keeps chips, clear button names the problem.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | Default order oldest first | FIX with Go test: stays here or coming first (nearest first), past stays last (newest first). Today comes from the property time zone |
| 2 | Empty text says "these filters" for a plain search | FIX: names the search words |
| 3 | History guest rows with 12 rooms and 0 total | SKIP: seed data |
| 4 | Phone drops Rooms and Total | SKIP: matches the design system |
| 5 | Both "Clear search" and "Clear filters" | SKIP: the search box clear icon and the empty-state button do different things |

## Element log
Header, search box (clear icon), status segmented control (5), Stay from / Stay until date inputs, table (Code, Guest, Stay, Status, Rooms, Total; row opens panel), count line, Show more, empty states (no bookings yet with New booking button; no match with Clear filters) FIX 2, reservation panel (covered in the stay screen pass). No title attributes or rich tooltips.

## After
Neo 1280 and 390: first rows are the three stays in the house, then upcoming. API test added in `api/internal/booking/search_test.go`.
