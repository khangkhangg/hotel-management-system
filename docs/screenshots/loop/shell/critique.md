# Screen: app shell header and bottom nav (phone first)

Looked at with Neo against local servers (w7-s9.localhost:5809), Front desk (lan@hotel.com), widths 390, 320 and 744, plus ar (RTL). Neo screenshots could not be saved to disk, so this file records what was seen. Not yet looked at: 360 by eye (the Playwright spec measures it), vi, offline state, owner sheet.

## Critique
Overall: the phone header was two stacked rows (about 105 px). Search, bell and avatar sat on different rows, and the Demo and shift pills floated with no group.
First impression: the eye went to the empty left half of row 2. Wrong, it should go to the hotel name and the page title.
Hierarchy: now one 56 px row, name left, search, bell, avatar right, all centred on one line.
Consistency: the badge on the bottom bar count now matches the bell count (a corner badge on the icon). Selected tab is a tinted pill using --radius-control and --color-action-wash.
Accessibility: every control in the bar and bottom nav is 44 px or more at 320, 390 and 744 (measured). The avatar dot is aria-hidden and the chips stay reachable by keyboard inside the menu.
Weaknesses left: the bell panel and Help sheet were not re-read; the offline chip is long at 320 when offline; the vi and long-language states of the menu need a look.

## Element log
| element | for | finding | decision | commit |
|---|---|---|---|---|
| header row (phone) | name, search, bell, account | two rows, 105 px | FIX one row 56 px (--topbar-height-phone) | header commit |
| hotel name | where am I | wrapped risk on narrow | ok, truncates with ellipsis, one line | ok |
| search icon | find guest, booking, room | far from bell and avatar | FIX same row and baseline | header commit |
| bell + count | alerts | count already a corner badge | ok | ok |
| avatar | account menu | no status hint | FIX dot when Demo or viewing-as | header commit |
| Demo chip + rich tooltip | tells this is the demo, resets nightly | took row space on phone | FIX on phone it moves into the avatar menu, same HoverCard; desktop unchanged | header commit |
| viewing-as chip | owner is seeing another role | same | FIX same move | header commit |
| shift chip | clock state | second row | FIX in the avatar menu on phone | header commit |
| account menu panel | name, role, status, language, help, sign out | name wrapped to two lines (narrow panel) | FIX panel sizes to content | header commit |
| language switch | pick staff language | ok | ok | ok |
| offline chip | unsent changes | kept in the row | SKIP check at 320 while offline in pass 2 | |
| bottom nav item | go to area | count under label, items misaligned | FIX count is a badge on the icon, labels share a baseline | header commit |
| bottom nav selected | current area | flat grey box, hard edges | FIX rounded tint pill | header commit |
| More sheet | rest of nav, language, help, sign out | not re-read | SKIP pass 2 | |
| rail label (744) | nav at tablet width | Calendar broke as Calenda / r | FIX rail items lose side padding | header commit |

## After
390: one row 56 px, all four controls on one centre line, no sideways scroll. 320 and 744: no sideways scroll, no control under 44 px. RTL: order mirrors, badge sits on the correct corner. Tests: BottomBar and UserMenu unit tests, e2e/shell-header.spec.ts (390, 360, 320, bottom bar), e2e/demo-banner.spec.ts still passes.

## Auth pages (first pass, looked at in Neo at 390 and measured by e2e/auth-locales.spec.ts in en, es, zh-Hans, pt, vi and RTL at 320, 390, 1280)
Pages: /sign-in, /sign-up, /reset, /invite/<token>, /install, unknown URL. Result: no sideways scroll, no prefilled field, no raw message key, controls 44 px on phones and tablets (the Segmented picker is 36 px on desktop by design).
- Sign-in at 390: clean, one column, the Language select sits right-aligned above the heading (taste, SKIP).
- Refused demo start showed a generic message, and the API refused after 30 role picks per hour per address: FIXED (limit 300 an hour, Retry-After header, message with minutes in five languages).
- Unknown URL when signed out lands on sign-in with "signed out after a long time": SKIP, the same redirect serves real expiry and two specs assert the text.
- Not looked at yet: sign-in code and organization steps, admin organizations/system/users, dev/components, error page, role sign-ins in the demo (the e2e API does not mount demo routes), second pass.
