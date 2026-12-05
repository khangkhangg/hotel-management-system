# Critique: /setup/site-content (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Element log read from the live page at 390 (clientWidth 390, scrollWidth 390). Columns: element | what it is | finding. Fixes made this round are listed in the round 2 notes below; "ok" means no fault seen by the checks (height, label, placeholder) and by eye in Neo.

| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Booking site | ok |
| tab | Guest page details | ok |
| tab | Site content | ok |
| tab | Branding | ok |
| tab | Self check-in | ok |
| tab | Services | ok |
| tab | Room QR codes | ok |
| tab | Arrival information | ok |
| h1 | Site content | ok |
| link | See the page as a guest | ok |
| h2 | Text in each language | ok |
| button | Edit English | ok |
| button | Edit Tiếng Việt | ok |
| button | Edit 简体中文 | ok |
| button | Edit हिन्दी | ok |
| button | Edit Español | ok |
| button | Edit Français | ok |
| button | Edit العربية | ok |
| button | Edit বাংলা | ok |
| button | Edit Português | ok |
| button | Edit Русский | ok |
| button | Edit اردو | ok |
| button | Translate into the other languages | ok; disabled (reason in nearby text or step order) |
| h2 | Search engines | ok |
| toggle | Let search engines list my booking page | ok |
| h2 | Policy acceptance | ok |
| toggle | Guests must tick that they read the hotel policies | ok |
| h2 | Amenities | ok |
| button | Edit amenities | ok |
| h2 | Photos | ok |
| field:text | Caption | ok |
| button | Add a photo | ok |
| h2 | Rooms | ok |
| link | Rooms | ok |
| column | Rooms | ok |
| column | Photos | ok |
| column | Description | ok |
| column | Edit | ok |
| button | EditEdit Deluxe | ok |
| button | EditEdit Suite | ok |

## Overall and fixes
First impression and weaknesses: Text per language, search engines. One inline link 19 px high inside a sentence.

Decision: SKIP: inline link in prose is not a target problem; Translate button is disabled until a language is chosen.

## Verification (round 2)
Looked at in Neo (BrowserOS) with the width set through CDP and clientWidth read back: owner at 320, 390, 744, 1280 (no sideways scroll on any), Vietnamese at 320 (no overflow, staff app has no Arabic), manager role for the first ten screens. Staff app languages are vi, es, pt, zh only; ar is not offered, so RTL could not be checked here.
