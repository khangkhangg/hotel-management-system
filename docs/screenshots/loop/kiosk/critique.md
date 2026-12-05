# Desk kiosk (owner, manager, front desk, and kitchen/housekeeping via their own menus)

Neo at 390 and 1280. The PIN pad was opened for Lan Vo; no PIN is known in the demo, so clocking in and out was not run.

## Overall impression
A name list with a state badge, then a PIN pad. Fit for a shared tablet.

## First impression
Heading, one explanatory line, then a banner about a forgotten clock-out. The banner is right to lead.

## Usability
Tap name, 4 digits, clock in or out. Back is next to Clock out. Pad keys are 44 px or more.

## Hierarchy
Banner, "Pick your name" with the count, rows with initials, role and state. Clear.

## Consistency, accessibility, words
Banner said "from yesterday" when the time shown was today. The state is a word plus colour. Back and Clock out sit centred under a left-aligned pad.

## What works
Count in the heading, role under each name, auto-clear note, Fix as manager is separate from the person's own action.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | "Still clocked in from yesterday" is wrong: the rule is "past the planned end" | FIX: "Still clocked in after the end of the shift" in 5 languages |
| 2 | Everyone's clock state is visible to anyone at the desk | SKIP: owner decision, standard for a shared clock |
| 3 | Pad actions centred under a left pad | SKIP: taste |

## Element log
Header, helper line, stale banner (heading, row, Fix as manager), name list (11 rows: avatar initials, name, role, state badge), PIN view (title, instruction, 4 dots, keys 1-9, Erase, 0, Back, Clock out disabled until 4 digits with the instruction line as reason). Clock-in/out result and wrong PIN states not run (no PIN). No tooltips.
