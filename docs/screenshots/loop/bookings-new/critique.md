# New booking panel (owner, manager, front desk)

Neo at 390, panel opened at /bookings/new. Before and after shots are `neo-*.png`.

## Overall impression
Smart defaults (today, 1 night, first room type), a live price line, a pinned footer that gives the reason for the disabled button. Good. Two wrong or missing messages.

## First impression
A panel titled New booking, Stay first. Right.

## Usability
Name, optional email and phone, Create booking or Book and check in. 4 inputs for a walk-in.

## Hierarchy
Sections Stay, Rooms, Guest, Price, Room offer; footer pinned. Fine.

## Consistency, accessibility, words
All controls 44 px at 390. Email used the browser's own bubble. 9 adults said "Choose dates with a room free".

## What works
Price before saving, counters, disabled reason line, Cancel beside Create.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | Too many guests gives the wrong reason | FIX: "Deluxe sleeps up to 3 guests." in the price line and the footer; unit test |
| 2 | Email error is a browser bubble | FIX: error under the field after leaving it or on Create; unit test |
| 3 | Monthly plans for a 1 night stay | SKIP: may be allowed on purpose, owner to say |
| 4 | No level 1 heading | SKIP: the panel title is the heading, page is a route into a panel |
| 5 | Past and swapped dates not checked | second pass |

## Element log
Title, Close (44 px). Arrival and Departure date inputs. Room type segmented (2). Rate plan segmented (3, third wraps to two lines at 390). Adults, Children. Add another room. Guest name (200 limit counter), Email FIX 2, Phone. Price line FIX 1. Room offer radios. Footer line, Cancel, Create booking, Book and check in. No tooltips.

## After
Neo: 9 adults shows "Deluxe sleeps up to 3 guests."; "not-an-email" shows the red text under the field.
