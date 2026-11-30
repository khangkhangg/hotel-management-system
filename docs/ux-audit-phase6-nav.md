# UX audit, phase 6: merged navigation

Date: 2026-11-26. Seen in Neo at 1280 (full window), and at 390 and 744 in iframes, as Daniel (manager), Mai (front desk), Rita (revenue), Tuan (housekeeping) and Linh (owner). Shots are in `docs/audit-shots/phase6-nav/`.

## What was built

- Prices is one screen with six tabs: Grid, Rates, Rate plans, Suggestions, Yield rules, Promo codes (`/prices/...`).
- Money is one screen with four tabs: Payments, End of day, Payouts, Reports (`/money/...`).
- Setup is one screen: a Checklist with progress, then tabs Staff, Activity, Booking site, Site content, Branding, Channels, Sync log, Automatic actions, Chain plans (`/setup/...`).
- Messages is gone. `/messages` sends the person to `/inbox` and keeps `?reservation=`.
- One shared tab bar (`src/lib/ui/TabBar.svelte`, built on `Segmented`) is drawn by the app layout from `tabsFor()` in `src/lib/nav.ts`. Each tab lists the roles that may open it, so no role gained or lost a screen.
- The old pages moved with `git mv`, unchanged inside. Each old address keeps a small `+page.ts` that redirects (`src/lib/moved.ts`).

## Menus and why

| Role | Main menu (phone bar) | More |
| --- | --- | --- |
| Owner | Today, Calendar, Inbox, Prices, Rooms | Overview, All properties, Guests, Issues, Extras, Lost and found, Reviews, Review queue, Money, Setup |
| Manager | Today, Calendar, Inbox, Prices, Rooms | Same without All properties |
| Front desk | Today, Calendar, Inbox, Guests, Money | Lost and found |
| Revenue | Prices, Setup | none |
| Housekeeping | Rooms, Issues, Lost and found | none |

Decisions, with the rule from `docs/design-system.md` (navigation row, section 3) and `docs/target-model.md`:

1. Owner and manager get the same five. Target model rule 3 says Today is home, rule 5 the calendar is the work surface, and the Inbox now holds messages and reviews (rule 7: a fact lives in one place). Prices and Rooms are daily work for both. Money and Setup are weekly, so they sit in More.
2. Front desk keeps Guests and gets Money in the bar because the desk takes payments all day (journey: arrival with balance). End of day sits inside Money as a tab, so the bar did not need a sixth item.
3. Revenue gets Prices and Setup. The Setup screen for revenue shows only Channels, Sync log and Chain plans, because those are the only Setup pages revenue could open before. I did not give revenue Money or Reports: the brief asked to keep permissions as they were, and revenue could never open `/reports`. This stays open as a product question.
4. Housekeeping is unchanged: three items, nothing else (target model rule 9, phone first for the floor).
5. Reviews and the Review queue stay as their own entries under More. Replying to a review already happens in the Inbox (the Reviews filter). The Reviews screen is where a manager hides or shows a review, and the Review queue holds risky bookings for a decision. Neither is a reply the desk must give.
6. Reports lives only as a Money tab. It was not kept in More as well, so no screen appears twice (a nav test checks this).
7. The phone bottom bar has no More button. On a phone the menu button in the sidebar opens the same grouped More list. That is how it already worked and it was not changed.
8. The checklist hides rows a role cannot open (a manager does not see Payment methods or Booking site), so the progress count is "3 of 4", not "3 of 6" with dead links.

## Rules checked

| Rule | Result | Note |
| --- | --- | --- |
| Navigation: at most five items on the bottom bar | Pass | Tested in `nav.test.ts` and in Playwright for each role |
| Tabs: for related content of one thing | Pass | Prices, Money, Setup each group one subject |
| Headings name the subject, sentence case | Pass | "Price grid", "Chain plans" |
| Controls 44px on phone, no sideways page scroll | Pass | Tabs that do not fit scroll inside their own box, the open tab is scrolled into view |
| Denied roles see "You do not have access" | Pass | Seen as Tuan on `/setup` |
| Old links work | Pass | 24 redirect checks in `e2e/navigation.spec.ts` |
| ai-design-check on changed files | Pass | No findings |

## The four design questions

1. Value: the menu has five items per role at most, and a person looks in one place for prices, money or setup instead of 12 separate screens.
2. Friendly: the Setup checklist says Done or Not done in words, with a "Set up" button on what is left. It tells a new owner what comes next.
3. Space: a tab bar costs one row. On a phone nine Setup tabs would not fit, so they scroll sideways in their own strip.
4. Intuitive: names match what people say (Money, Prices, Inbox). Old bookmarks and links still land on the right tab.

## Words changed (glossary)

One word per thing: a booking is what a guest makes (new booking, booking site), a stay is the booking as staff see it in the panel, a guest is the person, a room is the unit, a rate is the price of one night on one rate plan, and Prices is the screen where rates are set.

| Before | After | Where |
| --- | --- | --- |
| Messages | Inbox | menu, redirect, links |
| More screens | More | sidebar label |
| Prices (heading of the grid) | Price grid | grid page, so it is not the same word as the screen |
| Chain rate plans | Chain plans | page heading, matches the tab |
| Reservations (report column) | Stays | Reports |
| Price grid, Rates, Rate plans, Price suggestions, Yield rules, Promo codes (menu items) | tabs Grid, Rates, Rate plans, Suggestions, Yield rules, Promo codes | Prices |
| Prices and money, Online and guests (More groups) | Hotel, Reviews and risk, Money and setup | More |

## Seen in Neo and fixed

1. Payments showed an "End of day" link right under the new tab bar. The tab does that job, so the link was removed.
2. A redirect that kept `url.hash` made SvelteKit fail with a 500. A load cannot read the hash, so only the query is kept now. In-app links to a channel step already point to the new address.
3. On a phone the open tab could sit past the edge of the strip. The tab bar now scrolls it into view.

## Not done

- The Price grid page still has its own Grid and Suggestions switch under the tab bar, so "Grid" and "Suggestions" appear twice on that tab. The pages were moved, not rewritten, as asked.
- The Channels page links "Open log" to the Sync log tab, which only revenue may open. That was already so before the merge.
- The checklist counts a check that fails as "not done". It does not say "could not check".
- Hash links (`/channels#channel-step2`) from outside the app land on the top of the Channels tab.
- The e2e spec `messages.spec.ts` was deleted with the Messages screen. The Inbox spec covers the thread, reply and Ctrl+Enter.
- Revenue and Reports, and a More button on the phone bar, need a product decision.
