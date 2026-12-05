# Shell: header, rail, bottom bar, More sheet, menus (round 2, pass 1, looked at in Neo)

Looked at: owner, manager, front desk, revenue, housekeeping, kitchen at 320 and 744 (owner and manager also 390 and 1280); vi, es, pt, zh-Hans rail and bar labels; RTL forced with dir=rtl at 390. No ar or de in the staff app.

First impression: calm, one clear green action, header one row. Hierarchy: page title first, bar second.
Weakest points: phone More sheet buried the nav under account rows (fixed); search hint clipped (fixed); rail More button and bottom bar used two names for housekeeping (fixed).
Works well: header 56 px one row at 320 and 390, 64 px at 744 and 1280; no sideways scroll for any role or width; no label wraps or clips in vi, es, pt, zh-Hans; RTL mirrors header, bar order and sheet.

## Element log
element | for | finding | FIX/SKIP | commit
page header (phone) | hotel name, search, guest site, bell, avatar | one 56 px row, name truncates with an ellipsis | ok | -
search button / box | find a guest | hint "Search guest, code or phone. Press /" clipped to "Press" at 390 | FIX | shell: the search box hint no longer ends in a clipped Press /
guest site link | open booking page | ok, 44 px | ok | -
bell panel | alerts | opens, reads "Nothing needs your attention" while Today shows a refund waiting; the bell is for another kind of alert | SKIP, taste | -
avatar menu | account, language, help, view as, sign out | 44 px rows, check on current role, Demo chip wraps to its own row | ok | -
bottom bar (phone) | 5 destinations + More | labels on one line in all 5 languages, count badge on icon | ok | -
bottom bar More label | opens sheet | housekeeping says Menu on phone, More on the rail | FIX | shell: rail More button uses the role's menu name
More sheet | rest of nav, account | account rows came first, hiding the nav; first fix put them in every group | FIX | shell: More sheet lists nav groups first (two commits)
More sheet group headings | group names | ok | ok | -
rail (744) | icons with labels | 71 x 58 items, labels not clipped in vi, es, pt, zh | ok | -
rail expand button | widen rail | 44 x 44 | ok | -
sidebar (1280) | full nav | all items for manager, no overflow | ok | -
role bars | what each role sees | housekeeping, kitchen, front desk, manager, revenue all lay out with no overflow | ok | -
revenue tab "Rates" | Prices tab | under 44 px high on phone and 744 | SKIP here, section 3 (TabBar on Prices) | -
Today "Open Team now" link | inline link | 19 px high | SKIP, section 1 (inline text in a sentence) | -
Today Approve/Reject | refund buttons | 36 px on desktop is the compact token on purpose; the phone row for the refund card overlaps amount and name | SKIP here, section 1 | -
Today refund card (phone) | refunds | amount sits on top of the guest name | SKIP here, section 1 | -
RTL header | mirrored | hotel name ellipsis cuts the start of an English name; staff app has no RTL language | SKIP | -
signed-out note | expiry message | showed for first-time visitors on any URL | FIX | auth: the signed-out note follows a mark kept in the browser

## Per-width element log (round 2, measured in Neo)
width | element | result
320 | header | 56 px, one row, no overflow, all 6 roles
320 | bottom bar | 5 items, labels one line (en, vi); housekeeping "Menu", others "More"
320 | search box | hint now fits (no "Press /")
390 | header, bar, More sheet | ok; sheet 560 px high, groups then account rows once, rows 44 px
390 | avatar menu | 44 px rows, language select, view as list with check
390 | bell panel | opens under header, one status line
390 | RTL (dir=rtl) | header, bar and sheet mirror, no overflow
744 | rail | 71 x 58 items, More/Menu button, labels fit in vi, es, pt, zh-Hans
744 | header | 64 px, Demo chip, clock, language, bell, avatar
1280 | sidebar | all groups, scrolls inside its own box, hotel name truncates with ellipsis
1280 | header | search box wide, Demo chip, on-shift chip, bell badge
1280 | icon buttons | all 25 header and nav controls have a name; no title tooltips exist, so nothing to read on hover
390 Today refunds | buttons now on their own row, amount no longer on top of the name | FIX, Today only (RefundsWaiting.svelte)
390 Today Team link | 44 px now | FIX, Today only
1280 Approve/Reject | 36 px compact buttons | SKIP, design-system rule 2 sets 36 px in tables on desktop only
Revenue Rates tab | under 44 px | not reproducible on a later look at 320, 390, 744 | SKIP
