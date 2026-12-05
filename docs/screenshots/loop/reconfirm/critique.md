# Reconfirm (/reconfirm/[org]/[token]), guest, no login, pass 1

Looked at in Neo at 320, 390 and 1280 (ask and invalid states); other states are covered by reconfirm.spec.ts (done, already, cancelled, offline, night arrival after 23:00, right to left). Inline shots only.

First impression: one question, one green button. Right. Weak: at 1280 the form and buttons stretched across 620 px; the invalid state was a dead end.

| Finding | Verdict |
| --- | --- |
| Invalid link: heading and one line, no next step | FIX: second line "Contact the hotel that sent you this email, and they will confirm your stay." in all 11 guest languages |
| Wide screen stretched the select and buttons to 620 px | FIX: column limited to the form width token (26 rem) |
| No hotel contact on the invalid state | SKIP: the token is invalid, so the hotel is not known and showing a phone number would leak data |
| No language switcher | SKIP: follows the browser, new feature |
| Small body text (14 px) at 1280 | SKIP: guest type scale is shared |

Element log: hotel name line (ok), heading (ok), stay line, nights, guest name (ok), arrival select with hotel time label and 18 times (ok, 44 px), Yes I am coming (ok), I need to change or cancel plus help line (ok), night arrival phone line (ok, tested), status lines done/already/cancelled (ok), offline alert and Try again (ok), invalid alert plus new next step (FIX).

After: Neo invalid state shows both lines, no sideways scroll at 320 to 1280. reconfirm.spec.ts 8 pass.

## Pass 2
Nothing new. Not walked in a browser by hand: ar, de, fi renderings (reconfirm.spec.ts covers right to left).
