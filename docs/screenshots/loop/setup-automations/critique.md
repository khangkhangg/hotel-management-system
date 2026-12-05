# Critique: /setup/automations (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Three switches for what the system does itself.
First impression (2 seconds): Three clear cards.
Three biggest weaknesses: 1 disabled Save has no reason text; 2 'Off' text beside every switch is the only state cue; 3 nothing else.

## Element log (by eye)
- page header 'Automatic actions' | names the page | ok | - |
- card + switch 'No-show after the cut-off' | turn on auto no-show | ok | - |
- time field Cut-off time + Save | set the cut-off | Save is disabled until the time changes | SKIP: the unchanged field is the reason | - |
- help 'The hotel's local time...' | explains the time zone | ok | - |
- switch Room-ready message | message guests | ok | - |
- switch Review request after check-out | message guests | ok | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Channels | ok |
| tab | Sync log | ok |
| tab | E-invoicing | ok |
| tab | Automatic actions | ok |
| tab | Chain plans | ok |
| h1 | Automatic actions | ok |
| h2 | No-show after the cut-off | ok |
| toggle | No-show after the cut-off | ok |
| field:time | Cut-off time | ok |
| button | Save | ok; disabled (reason in nearby text or step order) |
| h2 | Room-ready message | ok |
| toggle | Room-ready message | ok |
| h2 | Review request after check-out | ok |
| toggle | Review request after check-out | ok |
