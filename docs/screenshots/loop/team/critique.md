# Team now (/team). Roles: owner, manager (assign), front desk (take over). No access: housekeeping, kitchen, revenue (page says who to ask, one link out).
Looked with Neo (390, 744) and Playwright PNGs here (now, mine, search-empty, more-menu for manager; now for front desk, owner; no-access for three roles). Demo data: 23 waiting front-desk alerts, 5 cleaning tasks.

## Overall / first impression
Summary line first, then risk, search, work lists, team table: the right order for a manager. With real volume the page grows to 5,500 px at 390 because every item is a 140 px row with its own Assign button and the same suggested person.

## Findings (FIX/SKIP)
1. Five cleaning tasks (and 23 alerts) all suggest one person, each row with the same button. FIX: "Assign all N to Bao" in the section header when 3 or more unowned items share one suggested person, manager and owner only, All view and no search. One toast with Undo that releases them all. Tests added (3).
2. All / Mine segments 39 px wide on touch. FIX: Segmented keeps 44 px width below 1024.
3. Waiting minutes wrapped to two lines ("30 / min") at 744. FIX: no wrap.
4. Controls under 44 px at 744 (audit: 16 on Team). Gone after the DataTable change made in the issues commit (compact only from 1024). Measured 0 at 390 and 744.
5. Alert rows say only "Unassigned arrival" with no guest or room, so 23 rows look identical. SKIP here: the label comes from the API item subject, needs a backend field; reported to lead.
6. Page is 23 rows up to 25 before View more: design system value. SKIP.
7. Nested box (card, then dashed empty state) in Rooms at risk. SKIP, taste.
8. Front desk sees Take over only, not Assign: correct role split. KEEP.

## Element log
Tabs Now / Schedule / Time off (front desk sees Now only) | ok. Title, summary line | ok. All / Mine | fixed width. Rooms at risk card, note, empty state | ok; table with Clean next not seen (no late rooms in demo). Search waiting items | ok; no-match state seen (search-empty PNG). Needs front desk / housekeeping sections: counts, table columns Item, Waiting, Suggested, Money at stake (manager), Action | ok. Assign to X | ok. More menu (Someone else, Take over) | opened, ok. Someone else panel and Clean next panel | not opened live in this pass. Toasts assigned, released | not read live. View more | not seen (under 25 rows). Today's team table | ok. Off and office lines | not in demo data. No-access page | ok.

## After
Neo 744: Assign all 23 to Lan in header, no small controls, waiting column on one line.

## Round 2 (w8-s6)
First impression: Rooms at risk and Needs front desk read as two stacked cards; the eye goes to the big empty box.
Weaknesses before this round: alert rows said only "Unassigned arrival" with no guest; on a phone the name, wait and button fought for one line ("0 min" touching the text); the empty "No room is at risk" was a heavy dashed box; the Someone else panel showed four names squeezed into one segmented bar and a sentence ending "... number. has waited 7 min."
FIXED: alert rows carry the stored sentence (guest and what is wrong); phone rows give the name a full line; empty rooms is one quiet line; the panel uses a dropdown for four long names and reads "Waiting 7 min."; tab bar fits at 320.
ELEMENT LOG (round 2)
Tabs Now / Schedule / Time off | switch | clipped at 320 | FIX min width | -
Title Team now + summary | counts | ok | - | -
All / Mine | filter | ok | - | -
Rooms at risk section + note | housekeeping | empty is one line now | FIX | -
Clean next button + panel | not seen (no rooms at risk in demo) | SKIP | -
Search waiting items | filter | ok | - | -
Needs front desk table: Item, Waiting, Suggested, Money at stake, actions | queue | item now has the guest | FIX | workitems Text
Assign to <name> | action | ok | - | -
More for ... menu, Someone else | menu opens, closes with Esc | ok | - | -
Someone else panel | pick a person | FIX | -
Today's team table | who is on | ok | - | -
