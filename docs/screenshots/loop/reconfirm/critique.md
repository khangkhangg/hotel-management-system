# Reconfirm (round 2, w8-s2), Neo 390 and 1280
Invalid link: heading, one line, and "Contact the hotel that sent you this email" (round 1): ok. Valid link: hotel name, stay, nights, arrival select, Yes and Change buttons; centred narrow column at 1280: ok. Not covered: language (the page reads only the browser language, no way to switch it in Neo), cancelled and already-answered states, offline retry.

## ELEMENT LOG (round 2)
- Hotel name, title, stay line, nights, guest | confirm what | ok | - |
- Arrival select, Yes I am coming, I need to change or cancel | answer | ok at 390 and 1280 | - |
- Invalid link text and next step | dead link | ok | - |
- Language | only the browser decided | FIX: ?lang= works; Arabic checked at 390, reads right to left | last groups commit |
- Cancelled, already answered, offline retry | states | not reached (need a cancelled booking) | NOT DONE |
