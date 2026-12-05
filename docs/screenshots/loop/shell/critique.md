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

# Round 2 (Neo at w7-s9.localhost:5809, widths checked via clientWidth: 390, 320, 744, 1280)

Demo routes locally: the e2e API now runs the demo hotel with `E2E_DEMO=1` (seeds Riverside, turns on the demo flag and guard). Do not combine it with `HOTEL_DEMO=1` (duplicate reservation codes). Driven in the browser: Owner, Manager, Front desk, Revenue, Housekeeping, Kitchen, then Front desk, Owner x4 and Kitchen again, 13 role sign-ins from one address, none refused; each landed on its role home (Owner /today, Revenue /prices/rates, Kitchen /meals). The first sign-in after a cold dev server took 24 s with no sign of life, which is likely what looked like "does nothing": FIXED, the dialog now says "Starting the demo" while it waits. The Go test covers 60 role picks then a refusal with Retry-After.

## Element log, round 2
| element | for | finding | decision | commit |
|---|---|---|---|---|
| sign-in code step | enter the 6-digit code | opened with no sign-in under way it showed "your email" and a running timer | FIX goes back to sign-in (unit test) | auth and admin commit |
| sign-in organization step | choose the organization | already leaves when no choices | ok | |
| sign-up | create hotel | fields 308 px wide inside a card inside a margin; currency default USD whatever the zone | SKIP taste | |
| reset | email a reset link | ok | ok | |
| invite/<token> | accept an invite | expired state has title and help | ok | |
| role dialog (demo) | pick one of six roles | all six disabled with no message while starting | FIX status line, five languages | demo commit |
| refused role start | tell the wait | generic message | FIX minutes in message | 164515d6 |
| admin tabs bar (phone) | Organizations, Users, System | System wrapped under, header 105 px and uneven | FIX own tab row, name and back link share row one | auth and admin commit |
| admin organizations cards (phone) | list orgs | values "standard", "1", date with no label | FIX shared DataTable names each value (data-label) | auth and admin commit |
| admin /admin/organizations (no id) | not a page | shows the app 404 | ok, never linked | |
| admin users, system | lists | tables scroll in own box; checked at 390 | ok | |
| dev/components | design catalogue | measured by spec, no sideways scroll | ok | |
| install | add to home screen | quiet Back button text is inset from the heading | SKIP | |
| error page (500) | server error | only Try again, no way home | FIX adds Go to the start page (unit test) | auth and admin commit |
| 404 signed in | unknown URL | shows shell, title, help, Go to Today | ok | |
| 404 signed out | unknown URL | goes to sign-in with the "signed out after a long time" note | SKIP (two specs assert it) | |
| bell panel (phone 320) | list alerts | 3 unread entries, Mark all read, fits 288 px | ok | |
| offline chip (320) | offline state | text chip squeezed the hotel name to "Mai..." | FIX amber dot only under 400 px, text kept for screen readers | offline commit |
| owner More sheet | rest of the nav | opens on View as, Language, Help, Sign out; no destination on first screen; the account rows repeat the avatar menu | SKIP for now: a test pins this order; recommend groups first | |
| vi header (320) | long language | one row, name 97 px | ok | |
| header globe | guest site link | bare globe, tooltip only | SKIP | |

## After round 2
Header at 320 in vi and en, offline at 320, bell panel, owner sheet, admin at 390 and 320 and 1280 re-measured: no sideways scroll, no control under 44 px.

## Pass 2 note
A second full pass was only partly done (header, bell, offline, admin, sign-in, sign-up, install re-read); /dev/components, invite and reset were read as text only.
