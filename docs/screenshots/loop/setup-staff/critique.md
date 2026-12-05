# Critique: /setup/staff (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Element log read from the live page at 390 (clientWidth 390, scrollWidth 390). Columns: element | what it is | finding. Fixes made this round are listed in the round 2 notes below; "ok" means no fault seen by the checks (height, label, placeholder) and by eye in Neo.

| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Checklist | ok |
| tab | Hotel rules | ok |
| tab | Staff | ok |
| tab | Activity | ok |
| h1 | Staff | ok |
| button | Invite user | ok |
| column | Person | ok |
| column | Role | ok |
| column | Status | ok |
| column | Pay | ok |
| column | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |
| button | Actions | ok |

## Overall and fixes
First impression and weaknesses: People table. At 390 each row showed up to four loose text buttons, the name sat in the middle of the block, rows were uneven.

Decision: FIX: all row actions in one three-dot menu (shared MoreMenu); a role with no actions gets no dots.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
