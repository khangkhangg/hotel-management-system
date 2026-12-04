# /install page

No earlier spec existed. The manifest (`web/static/manifest.webmanifest`) and `sw.js` already make the app installable.

- Who: any staff member, signed out or signed in, and whoever sets up the front desk tablet.
- When: first day on the job, or a new phone or tablet. Linked from setup and from the sign-in page later.
- Device: phone first, then tablet and desktop.
- One decision: which device am I on. The page guesses from the browser and lets the person change it (iPhone or iPad, Android, Computer).
- Result: the steps for that device, plus a one-tap Install button when the browser offers it (Chrome and Edge fire `beforeinstallprompt`).
- Kiosk: a second block for the front desk tablet. Install, open Kiosk, lock the screen (Guided Access on iPad, app pinning on Android).

States
- Default: device switch, steps, kiosk block.
- Ready: the browser can install in one tap, so the Install button shows.
- Installed: the page runs from the home screen (`display-mode: standalone`), so it says nothing more is needed and hides the steps.
- Unsupported: no service worker in this browser, so it says which browsers work.
- Not in scope: no server calls, no sign-in check, no analytics.
