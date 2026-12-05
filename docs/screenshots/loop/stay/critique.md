# Guest stay page /stay/[code] (guest, no login)

Neo at 390, 744, 1280 with a real room QR code (101) and with a bad code. A booking-code token page (opened from the guest email) was not reachable without a sent email, so the signed-in stay view is not audited here.

## Overall impression
Calm and short. A room code asks for booking code and last name. A bad code gave only a red line with no heading and no next step.

## First impression
"My stay, Room 101", language picker, two fields. Clear.

## Usability
Two fields and one button. No sideways scroll at 390, 744 or 1280. 0 controls under 44 px.

## Hierarchy
Hotel name small and quiet, h1 My stay, room line, language, instruction, fields, button. Fine.

## Consistency, accessibility, words
Input labels are 12 px; fields stretch the full column at 1280 though a booking code and last name are short (design-system Avoid 2). The Language select holds 11 languages, which is a long dropdown on purpose.

## What works
Language choice first for a guest who cannot read English, robots noindex, RTL via dir.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | Bad code page had no heading and no next step | FIX: h1 "My stay" and "Ask the front desk of your hotel to send your link again." in 11 languages |
| 2 | Full-width short inputs at 1280 | SKIP: shared Field component, guest theme owns widths |
| 3 | No hotel contact on the dead-link page | SKIP: the page cannot know the hotel when the code is bad |

## Element log
Hotel name, h1, room line, Language select (11 options), instruction line, Booking code input, Last name input, Open my stay button (quiet until filled). Dead link: h1, red chip, new help line. No tooltips.

## After
Neo 390: bad code shows "My stay", the red line and the help line; no overflow.
