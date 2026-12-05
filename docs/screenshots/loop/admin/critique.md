# Admin: organizations, users, system, organization page (round 2, pass 1, Neo, superadmin via test login)

Looked at: /admin, /admin/users, /admin/system, /admin/organizations/<id> at 390 (full-page); the admin Playwright spec also runs at 744 and 1440 with axe and RTL (passed).
Not looked at by eye: 744 and 1440 screenshots, add-owner and remove-owner popups, plan edit save state.

First impression: tidy tabs and cards. Weakest: phone cards ran label and value together ("Planstandard"); users and team status was raw lowercase text while organizations used a badge; system page repeated "Version".

## Element log
element | for | finding | FIX/SKIP | commit
tabs Organizations/Users/System | switch | active tab filled, ok | ok | -
Back to the hotel app | leave admin | ok | ok | -
search box | filter | ok | ok | -
organizations card (phone) | list | labels glued to values, values right aligned apart | FIX | tables: phone cards write detail rows as Label: value
users status | active flag | raw "active" text | FIX | admin: users show a status badge
team status | active flag | raw text, and owner row showed "Actions:" label squeezed beside Status | FIX | admin: team table shows a status badge, phone cards drop the label on action cells
system Version section | build info | section title and row both "Version" | FIX | admin: system version section no longer repeats its label
background jobs table | sweepers | empty in the e2e demo API, no empty text | SKIP, real data has rows | -
Reseed button | reset demo | ok | ok | -
org form Name/Plan/active | edit | ok; checkbox row is 44 px | ok | -
Add owner form | add | ok | ok | -
read-only banner | explain | bold grey box, ok | ok | -
