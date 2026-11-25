# UX audit, phase 4: automatic actions and housekeeping offline

Screens checked in Neo on a demo copy (API 8134, web 5234), at 1280, 744 and 390 px, as Daniel (manager) and Tuan (housekeeping). Pictures are in `docs/audit-shots/phase4-auto/`. Rule numbers are those of `docs/design-rules.md`.

## What was checked

| Screen | Role | Widths | Picture |
|---|---|---|---|
| Automatic actions (`/settings/automations`, checked at `/rooms/automations`, see "Menu entry") | Manager | 1280, 744 | `automations-off-1280`, `automations-on-1280`, `automations-744` |
| Stay panel, Notes tab, history with an automatic no-show and Undo | Manager | 1280 | `stay-history-automatic-undo-1280` |
| Rooms, housekeeper's list | Housekeeping | 390 | `rooms-phone-390` |
| Rooms, no signal with 2 taps waiting | Housekeeping | 390 | `rooms-offline-2-waiting-390` |
| Rooms, result of the sending | Housekeeping | 390 | `rooms-sync-result-390` |
| Rooms, do not disturb | Housekeeping | 390 | `rooms-do-not-disturb-390` |
| Inspection checklist | Housekeeping | 390 | `inspection-checklist-390` |

## The four design questions

| Question | Automatic actions | Housekeeping offline, holds, inspection |
|---|---|---|
| Value: why does the person come here? | A manager decides once what the system does by itself, then stops chasing no-shows and sending the same two messages by hand (OP4, O1, F13). | Tuan keeps cleaning in a basement corridor and loses no taps (HP2). He marks a sign on the door in one step (HP3), and an inspector ticks a short list instead of judging by feel. |
| Friendly: does it explain itself? | Each action says what it does in one sentence. The state is a word ("On", "Off"), not only a colour. Every automatic step is named "Automatic" in the stay's history, with an Undo next to the newest one. | The banner says the plain fact: "Offline, 2 changes waiting", then "Changes sent: 2 of 2." and what was not applied. The button says its effect: "Send back to cleaning (3 to fix)". |
| Space: is the screen calm and aligned? | One column of three sections, same layout in each, switch first. At 744 the first card used to put the switch under the text while the others had it beside it; all three now have it in the body. | One stack of 44 px controls per row on touch, as before. A held room loses its Start and Mark clean buttons, so the row is shorter, not longer. |
| Intuitive: does it work the way people expect? | A switch saves at once and says "Saved." The cut-off time has its own Save button because typing a time is not one tap. | Taps look done at once, as they do online. The row shows the new state while the change waits. The checklist is ticked top to bottom; all ticked means pass. |

## Rule table

| Rule | Result | Note |
|---|---|---|
| 1 Lead with the one thing the role came for | Pass | Settings: the three switches. Rooms: the next room to clean stays the filled button; the offline banner sits above the list. |
| 2 Group by purpose, label each group | Pass | One section per action. |
| 3 Own view per role | Pass | Only managers and owners reach the settings (the API refuses others, tested). Housekeepers get the Service control and the checklist, not the manager tools. |
| 4 Long lists have filter and search | Not needed | No list grows here. |
| 5 Forms on a grid, short inputs short | Pass | The time field is short; header and content share one left edge. |
| 6 Smart defaults, disabled button says why | Pass | Everything starts off. Save is disabled while the time is unchanged. The checklist submit changes its label with the effect. Inspection is disabled offline and says why. |
| 7 Empty states | Pass | No new empty list. Offline with nothing waiting says the list is from the last visit. |
| 8 Shared components and tokens | Pass | New shared `ui/Switch.svelte` (the design system had no switch; on/off buttons were used on yield and promo). Section, Field, Button, Select, Checkbox, SidePanel, PageHeader reused. `tokens.test.ts` passes. |
| 9 Words follow no-ai-slop | Pass | Short plain labels, no help-desk words. |
| 10 `ai-design-check` | Pass | No findings on the five changed files. |
| 15 Phone, tablet, desktop | Partly | Settings seen at 1280 and 744. Rooms with the new controls seen at 390 only; at 744 and 1280 only its text was read, not its picture. |
| 16 Write the change with its reason | Pass | This file. |

## What was wrong and what changed

| Item | Change | Reason (rule) |
|---|---|---|
| The inspection panel crashed the Rooms page on load | The checklist state starts with every item false instead of empty | A checkbox cannot bind an undefined value. Found in Neo as an empty page (rule 11, truth). |
| The history row put the time in the middle once an Undo button was added | Time and Undo are in one group on the right | Alignment (rule 5). |
| The first automation card had its switch under the text at 744 | Switch moved into the body of every card | One layout for all cards (rules 5, 8). |
| "Needs inspection" was written "Inspect" in the status badge | The badge says "Needs inspection" | Words say what is true (rule 9). |

## Not checked or not done

- Neo has no offline switch. The offline state was driven by setting `navigator.onLine` to false in the page and sending the `offline` and `online` events, so it shows the screen and the queue but not a real dead network. The real network cut is tested in Playwright (`offline.spec.ts`, `context.setOffline`).
- A session that ends while taps wait keeps them. They were sent after signing in again (seen). Taps of one person could be sent by another person who signs in on the same phone; the queue is not tied to a user.
- Right-to-left and long German or Finnish labels were not looked at.
- The progressive web app has a worker but no install icons and no manifest yet.

## Tests

- Go: `go vet` clean and `go test ./...` all packages ok once. After that the automation run was changed to one transaction per booking (a deadlock showed up while a booking was made at the same time); `internal/automation` was run again after that change and passes. The other packages were not run again.
- Vitest 256 passed, `svelte-check` 0 errors, `ai-design-check` no findings.
- Playwright (`automations.spec.ts`, `offline.spec.ts`, Chrome, ports 8144 and 5244): each of the 7 tests passed in some run, but never all 7 in one run, because I fixed the specs between runs. The last two fixes (the "Done" row check in the first offline test, and the toast after an inspection) were not run again. The full suite and a subset of old specs were started and did not finish: the machine was too slow and Playwright hung, so there is no full-suite result.
- Edge (the configured browser) hung at start here; the runs used `E2E_BROWSER=chrome`.

## Menu entry

`/settings/automations` has no entry in `web/src/lib/nav.ts`, and the layout shows "access denied" for paths the menu does not list. Needed: an item "Automatic actions" linking to `/settings/automations` in the `more` list of Manager and Owner, and the path in the `built` list. For this audit the same page was reached at `/rooms/automations`, a local file that is not committed.
