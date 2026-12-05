# Critique: /setup/rules (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Country and tax and the asks managers send the owner.
First impression (2 seconds): Short.
Three biggest weaknesses: 1 'Only the owner can change them' appears twice for a manager; 2 Save rules disabled until a change; 3 none.

## Element log (by eye)
- card Country and tax: Country select, Region, VAT percent + Save rules | rules | ok | - |
- card Asks for changes + status 'Open' | asks from managers | ok | - |
- manager: button Ask the owner for a change -> panel with 'What should change?' textarea, Send ask | ask | works, toast 'Ask sent to the owner.', ask listed | - |
- card Check-out + button | link | ok | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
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
| h1 | Hotel rules | ok |
| h2 | Country and tax | ok |
| field:select | Country | ok |
| field:text | Region (optional) | ok |
| field:text | VAT percent | ok |
| button | Save rules | ok; disabled (reason in nearby text or step order) |
| h2 | Asks for changes | ok |
| h2 | Check-out | ok |
| link | Check-out rules | ok |
