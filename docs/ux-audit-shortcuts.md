# UX audit: keyboard shortcuts

Date 2026-11-26. Screens: Today, Calendar, header. Role: front desk (lan@hotel.com). Widths: 1280 and 390.

## What changed

- `n` opens New booking on Today and Calendar for front desk, manager and owner. It is ignored while typing in a field, while any dialog is open, and with Ctrl, Meta or Alt held.
- `?` opens a "Keyboard shortcuts" dialog listing `/`, `n`, `?` and Esc as `kbd` keys. Escape closes it.
- A quiet "Help" button in the header opens the same sheet, so people without a keyboard can find it.
- One place wires `n`: `shortcuts.svelte.ts`. Each page says what `n` does with one `$effect` line.

## Design system check

| Rule | Result |
| --- | --- |
| Components 4.2 shared components | Passes. Uses the shared Dialog and Button. |
| Always follow 4.4 visible focus, name, 44px target | Passes. The close button shows the focus ring in the 1280 shot and measured 44 by 44 at 390. |
| Always follow 4.8 sentence case, short labels | Passes. |
| Form 1 (create forms open in a dialog or panel) | New booking opens in a side panel after `n`, as the button does. |
| Tokens | Passes. No literal px, rem or odd media widths (tokens.test.ts). |

Shots: `docs/audit-shots/shortcuts/` (1280 New booking after `n`, 1280 help sheet, 390 help sheet).

## Findings

1. The More menu opens upward and anchors to its left edge (`MoreMenu.svelte`, not in my scope), so it does not fit a header. I used a plain Help button instead. A header-ready menu would need a direction option.
2. `Icon.svelte` has no help or keyboard icon, so Help is text only. Fine at 390, but it takes header room.
3. `n` is not wired on Arrivals, which also has a New booking dialog. Arrivals was out of scope; the help line says "Today and Calendar" to stay true.
4. The `n` key does nothing on screens without a New booking dialog, and the sheet does not say so beyond the label.
5. Inline `<details>` blocks still in `web/src` (none create a record, so none break the new rule):
   - `lib/booking/ReservationPanel.svelte` line 274, change stay form inside a panel.
   - `lib/booking/ReservationPanel.svelte` line 359, refund form inside a panel.
   - `routes/(app)/channels/+page.svelte` lines 164 and 168, partner help text.
   The two panel forms edit an existing booking, so they are not "create a record". Not changed.
6. Pre-existing and not mine: `ui.test.ts` SearchBox timing test failed once during the full run and passed alone. ai-design-check reports 3 warnings in `messages/guest.en.json`, `CalendarGrid.svelte` and `arrivals/+page.svelte`.
