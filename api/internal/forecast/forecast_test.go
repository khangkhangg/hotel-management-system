package forecast

import "testing"

// A hotel with a steady season: the same 12 amounts each year, 5% more every year.
func seasonal(years int) []int64 {
	base := []int64{820, 760, 700, 880, 940, 1010, 1090, 1120, 960, 880, 910, 900}
	var out []int64
	for y := 0; y < years; y++ {
		for _, b := range base {
			out = append(out, b*1_000_000*int64(100+5*y)/100)
		}
	}
	return out
}

func TestWithoutThreeMonthsOfHistoryThereIsNoForecast(t *testing.T) {
	if _, ok := Predict([]int64{100, 100}, 1, 0, 0); ok {
		t.Fatal("2 months should not make a forecast")
	}
}

func TestTheForecastFollowsLastYearsMonthAndThisYearsTrend(t *testing.T) {
	h := seasonal(2) // the next month is month 1 of year 3: 820m * 1.10
	got, ok := Predict(h, 1, 0, 0)
	if !ok {
		t.Fatal("no forecast")
	}
	want := int64(820_000_000 * 110 / 100)
	if d := got - want; d > want/20 || -d > want/20 {
		t.Fatalf("got %d, want about %d", got, want)
	}
}

func TestBookingPaceAheadOfLastYearRaisesTheForecastAndAHolidayMovesIt(t *testing.T) {
	h := seasonal(2)
	flat, _ := Predict(h, 1, 0, 0)
	fast, _ := Predict(h, 1, 1.3, 0)
	if fast <= flat {
		t.Fatalf("pace 1.3 gave %d, not above %d", fast, flat)
	}
	with, _ := Predict(h, 1, 0, 1)
	without, _ := Predict(h, 1, 0, -1)
	if with <= flat || without >= flat {
		t.Fatalf("holiday shift: %d %d %d", with, flat, without)
	}
}

func TestWithLessThanAYearTheForecastIsTheRecentAverage(t *testing.T) {
	got, _ := Predict([]int64{100, 200, 300}, 1, 0, 0)
	if got != 200 {
		t.Fatalf("got %d, want 200", got)
	}
}

func TestTheBackTestScoresEachOfTheLast12MonthsAgainstWhatHappened(t *testing.T) {
	r := Backtest(seasonal(3), 12)
	if r.Of != 12 || r.Within != 12 {
		t.Fatalf("steady seasons should all land within 6%%: %+v", r)
	}
	// One month 40% off the pattern is a miss, the rest still count.
	h := seasonal(3)
	h[len(h)-1] = h[len(h)-1] * 60 / 100
	if r := Backtest(h, 12); r.Within != 11 {
		t.Fatalf("one bad month: %+v", r)
	}
	if r := Backtest([]int64{1, 2, 3}, 12); r.Of != 0 {
		t.Fatalf("too little history: %+v", r)
	}
}

func TestTheRangeWidensWithTheBackTestError(t *testing.T) {
	lo, hi := Range(1000, 0.03)
	if lo != 950 || hi != 1050 { // never narrower than 5%
		t.Fatalf("%d %d", lo, hi)
	}
	lo, hi = Range(1000, 0.10)
	if lo != 900 || hi != 1100 {
		t.Fatalf("%d %d", lo, hi)
	}
}
