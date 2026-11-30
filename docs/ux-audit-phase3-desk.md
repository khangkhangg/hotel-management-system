# UX audit, phase 3: front desk money

Screens: End of day (`/end-of-day`, also reachable at `/payments/end-of-day` until the menu entry is merged), the late check-out dialog and the cancel dialog in the Stay panel. Roles: front desk (Lan), manager (Daniel). Checked in Neo on a demo copy at 1,781 px, 744 px and 390 px wide. Screenshots are in `docs/audit-shots/phase3-desk/`.

Journeys: F14 (end of shift), M6 (close the day), F10 (late check-out with fee), F12 (cancel with fee). Pains: FP5, MP6, FP7.

## What was built

- End of day: totals by payment method (after refunds), who took what, expected cash against counted cash, a Close day action. A difference needs a note. A closed day shows who closed it and when. A manager can reopen it.
- Locking: once a day is closed, taking a payment dated that day is refused ("This day is closed. A manager can reopen it.") until a manager reopens it.
- Late check-out: pressing Check out after the hotel's cut-off asks first and shows the fee. The fee goes on the folio as a line when the check-out is confirmed. On time, nothing changes (still one press).
- Cancel: the existing dialog now says what the policy charges, what the guest has paid, and what is owed or goes back.

## Rules table (docs/design-system.md)

| Rule | Result |
| --- | --- |
| 1 One primary action per view | Pass. End of day has one: Close day. Dialogs have one filled button. |
| Touch targets 44 px | Uses the shared Button and Field components. Not measured separately. |
| 24 px gaps between groups | Pass. Uses `--gap-group`. |
| States empty, loading, error | Pass. Loading text, error notice, "No payments were taken on this day." |
| Money format $240.00 | Pass. Uses `formatMoney` everywhere. |
| Plain words | Pass. No jargon. "Short by $30.00." |
| No em dashes | Pass. |
| Tokens only | Pass. One test failure found and fixed (an undefined colour token). |
| Phone layout | Pass at 390 px: tiles two per row, table turns into rows. |

## Found in Neo and fixed

1. The top tile said Taken $1,260.00 while the person table said $1,290.00. The first is after refunds and the second was not. Fixed by naming them "Taken after refunds" and "Taken", and by showing "$30.00 refunded" under the cash tile.
2. After closing, a tile titled "Day closed" repeated the badge. Retitled "Counted cash".
3. On the phone the person row showed a bare "6" with no label. It now reads "6 payments".
4. An undefined colour variable broke the token test. Replaced by `--color-status-danger-fg`.

## Four design questions

- Value: the desk ends a shift in one screen instead of adding up a paper list. A manager sees the difference and the note without asking.
- Friendly: no blame. "Short by $30.00" is followed by a plain note field, not a warning. The fee dialogs say the amount in words and offer Keep the guest in.
- Space: the page is one column of three blocks (tiles, who, cash). Nothing is hidden in a menu.
- Intuitive: the Close day button only turns on once the cash is counted and, when it differs, explained. Late check-out asks only when a fee applies.

## Deferred

- No setting screen for the cut-off time and the late fee. The columns exist on the property (`checkout_cutoff`, `late_checkout_fee`, default 12:00 and no fee). The demo hotel is seeded with a $30.00 fee. A setup field belongs to the Setup checklist phase.
- Refunds paid out on a closed day are not locked, only payments.
- A fee cannot be waived at check-out. A waive needs a manager step.
- The late fee is one flat amount, not tiers by hour.
- The late dialog in the screenshot used a faked preview, because the demo stay leaves tomorrow. The cancel dialog used the real API.

## Nav entry for the merge phase

Add to the money group: `End of day`, href `/end-of-day`, icon `receipt` or `card`, for front_desk, manager and owner. After that, delete `routes/(app)/payments/end-of-day/+page.svelte` and the link on the Payments page can point to `/end-of-day`.
