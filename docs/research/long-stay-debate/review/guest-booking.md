# Review: guest booking boards (ls-search, ls-price, ls-paynow), 48 files

| Board | Fault | Rule or fact | Fix |
| --- | --- | --- | --- |
| all 390 and 744 boards | Page scrolled sideways (414 px at 390, 768 px at 744) because the wrap padding sat outside the frame | brief, no sideways scroll | ls-guest.css: frame fills the screen at 768 px or less |
| 25 boards | Closed folds had no chevron and Included and Rules were closed | Book-Price "open inline" | chevron added, folds opened except repeat folds |
| 3 rtl boards | Urdu translation not labelled as sample | brief | caption says samples for review |
| search arabic | No Arabic board though the app has Arabic and _cross-guest 9 asks for RTL | _cross-guest 9 | ls-search-arabic-390.html built from the Urdu board, labelled sample |
| boards with bottom bar | Bar not labelled as a proposed change | R37 | caption says proposed, real page has none |
| 10 price boards | VAT amount unlabelled | brief, derived numbers | Example chip (arithmetic checked: 101.23, 315.56, 1,266.17) |
| price vnd | No VAT line, unlike the real page | real app | VAT line 9,466,667, Example |
| price itemized parking | "Not included: parking" while parking is ticked | Book-Price | parking removed from the not-included list |
| search itemized and rtl | Card showed rent only | Book-Search 2 (rent, Internet, Service fee) | Internet 15.00 and Service fee 25.00 added |
| search multiroom | No contact line | Book-Search 5 | contact line, Example |
| 5 paynow confirmation boards | Reference LS-7K2M4 not labelled | R23 "example" | Example chip |
| 5 paynow confirmation boards | "Send 1,960.00" had no parts | R25 | one line: rent 1,400.00, cleaning 60.00, deposit 500.00 |
| boards with rules or hold | Where each rule is set not shown | R4, R14, R39 | caption names the Setup or Plans place and pack default |
