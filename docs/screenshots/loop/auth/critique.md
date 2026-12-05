# Auth: sign-in, demo dialog, invite, reset (round 2, pass 1, Neo)

Looked at: sign-in at 390 and 1524 wide, unknown URL while signed out, /invite/not-a-real-token, demo dialog and its six role buttons, bad-token invite.
Not opened: sign-up, reset with a good token, sign-in code step, organization picker, install (see PROGRESS.md).

First impression: clear, one primary button, Google and demo options are quieter. At desktop width the promo panel left and form right balance well.
Weakest: the "signed out after a long time" note for a visitor who never signed in (fixed); phone sign-in has the language select above the form which pushes Sign in down about 60 px (taste, SKIP).

## Element log
element | for | finding | FIX/SKIP | commit
language select | pick staff language | ok, 44 px | ok | -
email, password fields | sign in | labels above, no placeholder text, Show button 44 px | ok | -
Sign in button | submit | ok | ok | -
Continue with Google | alternative | quiet secondary look | ok | -
Forgot your password / Start a new hotel | links | centered text buttons, 44 px | ok | -
Try the demo + dialog | sample hotel | six Try as role buttons | ok | -
expired note | status | wrongly shown to new visitors | FIX | auth: signed-out note follows a mark kept in the browser
invite with bad token | explain dead link | "This invite has expired / Ask your manager for a new one." says expired for a token that never existed | SKIP, server returns one code for both | -
