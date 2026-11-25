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
