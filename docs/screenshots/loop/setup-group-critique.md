## Design Critique: Setup screens (/setup/*), 21 screens, owner and manager, 390 first

Run with the design:design-critique framework. Per-screen element logs are in setup-<screen>/critique.md.

### Overall Impression
Calm, consistent cards with one primary action each. The biggest opportunity was long stacks of repeated forms and loose buttons on a phone (62 room forms, 62 link rows, four text buttons per staff row), which are now folded or in one menu.

### Usability
| Finding | Severity | Recommendation |
|---|---|---|
| Replacing a calendar link silently stopped the old link | Moderate | Fixed: asks first |
| 62 room forms and 62 link rows open at once | Moderate | Fixed: folded per room and per room type |
| Staff row actions were four loose text buttons | Moderate | Fixed: one three-dot menu |
| Browser's own bubble for a bad invite email | Minor | Left: clear and localised |
| Disabled Save buttons give no reason text | Minor | Left: the unchanged field is the reason |

### Visual Hierarchy
- What draws the eye first: the green primary button or the card title; correct.
- Reading flow: page title, note, cards top to bottom; good.
- Emphasis: card titles repeated the page title on four screens (fixed); empty state on Self check-in was one big sentence (fixed).

### Consistency
| Element | Issue | Recommendation |
|---|---|---|
| Row action buttons | Different widths on Booking site, language rows on Site content | Fixed: shared width, short Edit |
| Row actions | Menu on Staff and Rooms, loose buttons elsewhere | Left: other screens have one action per row |
| Card title | Repeated page title | Fixed |

### Accessibility
- Color contrast: not measured with numbers this round; no text looked faint by eye except placeholder grey on Name on the guest site.
- Touch targets: all buttons, tabs, disclosure rows and list rows are 44 px or more at 390; checkbox and radio inputs are 16 to 20 px inside 44 px rows; one inline link (Rooms) is 19 px inside a sentence.
- Text readability: sentence case, plain words; Vietnamese at 320 and forced RTL show no overflow.

### What Works Well
- Every screen has one h1 and a one-line note.
- Empty states say what to do next.
- Manager role gets a clear read-only note or a no-access page that names the tab.

### Priority Recommendations
1. Check contrast numerically for muted text on cards (not done).
2. Decide whether a manager may edit Long stay rules (decision for the owner).
3. Add a visible edit hint on Food rule rows if users miss that rows open a panel.

## Round 3 (owner checklist, 2026-12-06)
Measured with Playwright (msedge) on all 21 setup screens at 320, 390, 744, 1024 and 1280, owner role; looked at by eye in Neo at 320 and 390 on Staff and Chain plans only.
- Number inputs: money fields (cash float, late check-out fee, food amount and limits, service price, staff pay, long-stay late fee) now group thousands while typed, show the currency sign, keep the decimal keypad, and save the plain number. Counts show their unit (hours, days, nights, percent, km or min). Fixed in code, tests added (cash float page, moneyLive).
- Header description: capped to 2 lines below 1024 px with a Show more button when longer (shared PageHeader), so no phone header is taller than 2 description lines plus one button.
- Room QR: 62 rows are now 12 plus a search and Show all; a long URL pushed the page 19 px wider at 320 (fixed).
- Not done: /ui-design-review:polish was not run as a skill; bottom-of-form scroll was checked by measuring the gap above the bottom bar (all 21 pass, 33 px or more), not by eye on each; the top tab "Daily work" still wraps to two lines at 320 (Segmented lets words wrap by design).
