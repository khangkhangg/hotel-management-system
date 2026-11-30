# Cross-check: shells and tokens (2026-11-30)

Scope: 271 boards in build/project (staff, money, setup, duty, guest) and the 5 family sheets. Real app checked at http://127.0.0.1:5401 (mai@hotel.com, owner@hotel.com) at 1280, 744 and 390, and in web/src/lib/nav.ts.

## Changes and reasons

| Change | Why |
| --- | --- |
| New assets/ls-shell.css holds the side menu, rail, top bar and bottom bar. Moved out of ls-money.css (24 rules). | Four families each drew their own shell (role pill with no icons, sprite icons, rail "S" tile). One sheet means one look. R38: not in mock.css. |
| Side menu, rail, top bar, bottom bar rebuilt on 188 staff, money, setup and duty boards from nav.ts: primary items, then groups Hotel, People, Reviews and risk, Money and setup, Shift and desk, in the real order, with the real Lucide icons at 20px, stroke 1.75. | Boards showed wrong menus: front desk rail "Today Inbox Rooms" (real: Today Inbox Calendar Guests), manager rail with Guests and Money, owner menu missing Overview, Inbox and Shift groups, housekeeping with a Rooms item. R5, R44. |
| Rail at 744 and bottom bar at 390 show the 4 primary items plus More ("Menu" for housekeeping). More is marked when the open screen lives in the menu. 3 duty phone boards and the manager phone board had no bottom bar; added. | nav.ts itemsFor and moreLabel. |
| Brand reads "Sample Hotel / by Miu Hotel Management" with a collapse button. Role pill removed from side menu. | The real shell has no role pill. design-rules rule 3 says it should (question 1). |
| Top bar: search "Search guest, code or phone. Press /", weekday and time, bell, avatar button "Account menu"; phone: hotel name, search, bell, avatar; tablet: search icon. Clock weekday follows the board's date. | Real header. Old boards had 3 different search strings and a kbd chip. |
| Bill badge tones: Open is info everywhere (guest boards had warn), Long stay is neutral (32 info badges changed), Due on move out is neutral (7 money boards were info). | specs/_cross-staff.md item 3: Late danger, Open info, Paid success, Draft warning, Long stay neutral tag. |
| Badges "Move in" (info) and "Move out" (neutral) on 9 manager Today boards became "Confirmed" and "Checked in". | R31: Move in and Move out are button words only. |
| 675 English dates written day first ("1 Dec", "Wednesday 25 November") now month first ("Dec 1", "Wednesday, November 25"). | Real app uses Intl en: "Dec 1", "Mon Nov 30". Real wins (R5). |
| `tr.hot td` uses --color-row-marked, `.scrim` uses ink mix, `.seg span` radius-md, `.phone` radius-card, native controls inherit the font. Brand 18px, kbd 6px, seg 10px, phone 28px, 13.33px Arial controls are gone. | mock.css values that are not tokens. Found by computed-style scan of all boards: font sizes now only 12, 14, 16, 20, 28. |
| ls-money.css: removed `.ls-ico.sm` (14px) and the `sm` class on 9 boards. | The real Icon has one size, 20px. |
| ls-guest.css: removed "Segoe UI" from the Urdu rule; scrim mix. | Font family outside tokens. |
| html lang fixed on 47 guest boards (de, ar, ur, ru were "en"); one-line "X is a sample and needs a native review" note added to every non-English board that lacked it. | Brief. |

## Counts

- Raw hex or rgb in boards or family sheets: 0 found. Emoji: 0. Font Awesome: 0 (real app uses Lucide; boards use inline Lucide paths).
- Physical left/right found only in mock.css (shared, left alone per R38); family sheets override with logical properties.
- Computed font sizes outside the scale: 0 after fixes (was 18px on 65 boards, 13.33px on option elements only). Radii outside tokens: 2 boards at 10px remain.
- Horizontal overflow at the board width: 0 boards.
- Panel width: 544px at 1280 and 744, full width at 390 on staff, duty and setup. Guest phone panel is 388 inside a 1px frame border.
- Status colours in computed styles outside the token palette: 0 (scrim and marked row are token mixes).

## Questions for the owner

1. design-rules.md rule 3 says the sidebar brand shows the role as a pill. The real app does not. I followed the real app (R5). Should the pill be added to the real shell?
2. "Due on move out" has no ruling. I made it neutral so it differs from Open (info). Agree?
3. The real header shows weekday and time ("Mon 5:34 PM"). Boards fix it at 4:42 PM. Fine as a sample?
4. Real "Long stay" and "Due on move out" words and tones do not exist in the real app yet. Both are proposals.
5. Guest .desk, .tab and .phone frames use their own sheet and header (public page, no side menu). Kept apart on purpose.
6. German and Arabic menu words I had to invent: Alle Haeuser, Deine Zimmer, Rezeptions-Kiosk, and the Arabic for All properties, Your rooms, Desk kiosk. Native review needed.
