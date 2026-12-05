# Section 9 round 2 progress

Pass 1, partly done. Looked at with Neo: sign-in, unknown URL, /dev/components, invite with a bad token, Today shell as owner at 320, 390, 744, 1280 in en, and rail labels in vi, es, pt, zh-Hans.
Fixed: More sheet shows nav groups first, account rows once after them.
Open: signed-out visitors who never had a session see the "signed out after a long time" note on any URL. Not looked at yet: admin screens, install, ar RTL, other roles, tooltips, element log.

## Round 2 update
Pass 1 done for shell (6 roles), admin (4 screens at 390), sign-in, invite bad token, unknown URL. Pass 2 and pass 3 not run: Neo was slow while Playwright ran. Not looked at: install, sign-up, reset good token, code step, organization picker, tooltips beyond the avatar and bell menus.

Round 2, later: pass 1 now also covers sign-up, reset, install, invite good token, admin at 744 and 1440, Today refund card, owner removal confirm. Pass 2 and 3 notes at the end of this file.

## Round 2 final
Pass 1 done for the listed screens. Pass 2 (fresh looks) was done only for the shell after the fixes: header, bar, More sheet at 320 and 390, Today bottom edge, schedule header; nothing new found beyond the items below. Pass 3 not run.
Fixed late: end of every phone page clears the bottom bar by 24 px plus safe area (layout padding, spec at 320 and 390 on 6 pages); PageHeader actions fill the row on a phone; owner removal asks first.
Left for other sections: Today "Leaves Wed Jan 27" wraps mid date next to Take payment (section 1); Staff row actions stack beside the name (section 7); schedule arrows still sit with the buttons, not the title (section 6); number format in inputs not checked on admin, auth, install (no money or quantity inputs there).
