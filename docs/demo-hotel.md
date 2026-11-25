# Demo hotel

A hotel with a working day in it, so every screen can be judged with data on it (improvement plan, phase 1, XP2).

Run the e2e server with the demo day added:

```powershell
cd api
$env:HOTEL_DEMO = "1"
go run ./cmd/e2e
```

Then start the web app (`npm run dev -- --host 127.0.0.1 --port 5173` in `web`) and sign in as `lan@hotel.com` (front desk), `daniel@hotel.com` (manager), `owner@hotel.com`, `rita@hotel.com` (revenue) or `tuan@hotel.com` (housekeeping) through `/api/test/login?email=...`.

What the day holds, on top of the sample hotel (Ana Reyes and Ben Carter):

| Area | What is there |
| --- | --- |
| Arriving today | Cy Dao (no room, nothing paid), Dara Pham (room 104, paid, ready), Eli Tran (room 103, still owes) |
| In the house | Fay Nguyen (paid), Hana Kim (suite, half paid) |
| Later | Ivan Petrov (+3 days), Jun Park (+7), Kara Smith (+10) |
| Closed | Mona Ali cancelled, Noor Haddad no-show, Liam Chen, Pia Novak and Quinn Ward checked out |
| Money | A refund done at once ($30.00) and one waiting for a manager ($90.00) |
| Messages | Cy waits 40 minutes, Ivan 2 hours, Jun 50 hours; Eli was answered |
| Rooms | 101 and 105 dirty, 106 being inspected, 202 out of order with an open ticket; two more tickets, one done |
| Other | A note on Cy's stay, a lost umbrella, three reviews (5, 4 with a reply, 2) |

It adds rooms 107 to 112 and 203 and 204 so the day fits. Running it twice changes nothing. The test is `TestTheDemoHotelShowsEveryStateAWorkingDayHas` in `api/cmd/e2e/demo_test.go`.

## A permanent copy for checking screens

In the desktop app, `.claude/launch.json` (local, not in git) has two configurations, `demo-api` (port 8090, demo day on) and `demo-web` (port 5180). Start them once with `preview_start`; they keep running, with hot reload, so a screen can be checked at any time at `http://127.0.0.1:5180` without waiting for a start. To get a fresh demo day, stop and start `demo-api`.

Browser tests: `E2E_REUSE=1 npx playwright test e2e/<spec>` (with `E2E_API_PORT` and `E2E_WEB_PORT` set to the ports of a running copy) uses that copy instead of starting one. The full suite must start its own fresh copy, because its tests book rooms and are not repeatable on a used database.

Several checkouts side by side: `scripts/dev-instance.sh <api-port> <web-port>` starts a demo copy of the checkout it is run from.
