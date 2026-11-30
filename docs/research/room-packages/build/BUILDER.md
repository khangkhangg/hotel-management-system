# Builder brief: room package boards

Workspace: `C:/Projects/Hotel PMS/docs/research/room-packages/`. The app: `C:/Projects/Hotel PMS`.

Read first: `board-list.md` (your boards), `facts.md` (every name and number comes from here), `proposal.md` (behaviour), `rulings.md` (binding, later wins), `docs/design-system.md`, `docs/design-rules.md`, `web/src/lib/tokens.css`, `web/src/lib/nav.ts`, and the real screens in `web/src/routes` that your boards sit on.

Copy the shell and component markup from the long stay boards in `docs/research/long-stay-debate/build/project/` (they follow the real app): sidebar, header, phone bottom bar, side panel (544px, full width at 390), tabs, tables, badges. The real app wins over old boards. No role pill. Lucide icons. Dates like "Dec 1". One filled button per view.

Output: one self-contained HTML file per board in `build/project/<your folder>/rp-<ID>-<short-name>.html`, for example `rp-A1-dishes.html`. Each has `<meta name="board-height" content="N">` measured, and links `../assets/tokens.css`, `../assets/mock.css`, `../assets/ls-shell.css`, then your own `../assets/rp-<folder>.css`. Never edit the shared assets. Use only tokens, no raw colours, logical CSS. A switch or segmented control in a table cell stays on one line. Headers have space (12px) before what they head. The sidebar fills the board height.

Standing rules: every screen answers value, friendly, space, intuitive. Kitchen never sees selling price, margin, budget, guest names or contacts. Kitchen screens are for standing users: big counts, 44px targets. Unverified tax or allergen rules say "check with a local professional".

Check your own work: screenshot every board with Playwright (`require` from `C:/Projects/Hotel PMS/web/package.json`, `chromium.launch({channel:'msedge'})`, Node at `C:/Program Files/nodejs`), look at each image, and fix what is wrong. Check no sideways scroll, no control under 44px at 390 and 744, and run `npx --no-install @enmera/ai-design-check <file>` from `web`. Start no servers.

Report: files written, what you did not look at, numbers that disagree with facts, invented values, anything you could not do.
