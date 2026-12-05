# Money > Invoices (/money/invoices, the invoice panel, print page, issue panel), pass 1

Neo at 390 and 1295 content width for list, detail panel, seller panel, print page, and the Issue invoice panel on a stay (front desk and owner). Seeded: 2 issued invoices (one with a 100 character Vietnamese company name). Roles: owner, manager, front desk. Revenue, housekeeping and kitchen: no access. Voiding and Fix invoice not exercised in the browser (not in the demo flow).

## Overall and first impression
List is calm: search, status chips, table. On phone each row was 5 lines (number, buyer, date, amount, badge). The print page dragged sideways at 390 and cut the Total column.

## Usability, hierarchy, consistency, words
- Status filter starts on "All" now (the audit saw "Issued" with a duplicate chip: not reproducible).
- A click on any part of a row opens the detail panel (was the name only) from the shared DataTable change; the panel offers "Open print view" and "Fix invoice", so the print page is no longer reachable only from the stay.
- Seller details panel: clear, with the note that an invoice keeps the details it was issued with. Short values (tax code, VAT) are full width (Avoid 2): SKIP, taste.
- Issue invoice panel: before this pass the desk could fill 5 fields and only then read "Fill in the seller details first". Now the check happens when the button is pressed: no form, a message naming who can set them and where.
- Panel over panel (issue panel opens on the stay panel): SKIP, the stay panel is the host of the Money tab and the issue form is a short side panel.

## Element log
| Element | What for | Finding | Decision |
| --- | --- | --- | --- |
| Title and note | what this is | ok | ok |
| Seller details button (owner) | set seller | ok | ok |
| Search | number, buyer, stay | ok | ok |
| Status chips All, Issued, Voided, Fixed, Refused | filter | fit at 390 | ok |
| Rows | invoices | 5 lines on phone | FIXED: date moves to extra, 4 lines |
| Row click | open detail | name only | FIXED (shared DataTable) |
| Number column | main | 20 px high link | FIXED by row click |
| Status badge | issued, voided, fixed, refused | ok | ok |
| Detail panel | facts and two actions | no invoice lines, only total | SKIP, print view has them |
| Seller panel | edit seller | ok | ok |
| Empty state | none yet | says what to do, no button | SKIP |
| Print page header buttons | back, print, fix | ok | ok |
| Print table | lines, VAT | 399 px in a 375 px page | FIXED: scrolls in its own box (print unchanged) |
| Issue panel on the stay | buyer, provider number | ok | ok |
| Seller missing | gate | after typing | FIXED |
| Tooltips, popups | none | n/a | ok |

## Tests
- e2e/money-invoice-print.spec.ts (red, then green): no sideways scroll at 390, long buyer.
- src/lib/booking/InvoiceBlock.test.ts: seller gate for front desk.

## After
Print page 390: page width equals viewport; Phone list rows 4 lines. Weak: seller and invoice errors from the provider are not seen.

## Round 2 (w8-s4)
Seeded seller details and two invoices through the UI for the screenshots.
| Element | What for | Finding | FIX/SKIP | Fixed in |
|---|---|---|---|---|
| Status filter | narrow | stretched over the full page width, unlike Statements | FIX same row as search, compact | invoices page |
| Invoice rows | open the invoice | 3 lines on phone, whole row opens | ok | |
| Seller details panel | set seller | Save disabled with no reason | FIX hint line (en + vi es pt zh) | invoices page, messages |
| Invoice panel | read, print, fix | ok | ok | |
| Print page, 390 | the sheet | Total column cut off inside a scroll box; 320 widened the page by 38 px | FIX lines stack as small blocks on screen, table on paper, parties in one column | print page |
| Print page facts | labels | "Provider number" wrapped in a 4 rem column | FIX max-content | |
| Print at 1280 | | ok | ok | |
Not done: Fix invoice save, Void, refused state, CSV.

## Neo pass (owner checklist, 2026-12-06)
- Seller details, Issue (provider number and series), Void (reason), Fix invoice all done through the UI with fake data. The void reason and fix panels now say why the button is disabled.
- VAT field shows the % sign.
- Open question: the panel buttons Open print view and Fix invoice go to the same page; harmless, left.
