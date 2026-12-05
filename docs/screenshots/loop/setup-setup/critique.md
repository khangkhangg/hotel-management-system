# Critique: /setup (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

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
| h1 | Setup | ok |
| h2 | Before your first booking | ok |
| button | Property and rooms | ok |
| link | Open | ok |
| button | Room types and prices | ok |
| link | Open | ok |
| button | Hotel rules: country and VAT | ok |
| link | Set up | ok |
| button | Staff | ok |
| link | Open | ok |
| h2 | To sell online | ok |
| button | Policies | ok |
| link | Set up | ok |
| button | Hotel contact and location | ok |
| link | Set up | ok |
| button | Branding | ok |
| link | Set up | ok |
| button | Room descriptions and photos | ok |
| link | Set up | ok |
| button | Payment methods | ok |
| link | Open | ok |
| button | Booking site | ok |
| link | Set up | ok |
| h2 | Optional | ok |
| button | Automatic actions | ok |
| link | Set up | ok |

## Overall and fixes
First impression and weaknesses: Checklist reads as a list of equal cards. Weakness fixed: the status line floated top right on some cards and below on others, and a bare Set repeated Done.

Decision: FIX: status line on its own row; no bare Set beside Done (92e1def6). SKIP: 11 cards stack to a very long phone page; grouping is by step already.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
