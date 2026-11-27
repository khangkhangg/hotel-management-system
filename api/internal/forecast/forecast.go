// Package forecast says what a hotel's next months of revenue will probably be, and
// reports results for a period against last year. The forecast is a few plain rules,
// so the owner can follow them: last year's month, this year's trend, how fast the
// month is booking against the same point last year, and holidays.
package forecast

import "math"

const (
	minHistory  = 3    // months of actuals before a forecast is worth showing
	holidayLift = 0.08 // a month with a holiday that last year's month did not have, or the reverse
	hit         = 0.06 // "within 6%" is what counts as a good forecast
	minRange    = 0.05
)

func clamp(v, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, v)) }

func sum(v []int64) (s int64) {
	for _, x := range v {
		s += x
	}
	return
}

// Predict is the revenue expected h months after the last month of history (h = 1 is the
// next month). history is monthly revenue in minor units, oldest first. pace is booked
// revenue now divided by booked revenue at the same point last year (0 when unknown).
// holiday is +1 when the month has a holiday that last year's month did not, -1 for the
// reverse and 0 otherwise. ok is false with under 3 months of history.
func Predict(history []int64, h int, pace float64, holiday int) (amount int64, ok bool) {
	n := len(history)
	if n < minHistory {
		return 0, false
	}
	recent := history[max(0, n-12):]
	base := float64(sum(recent)) / float64(len(recent))
	if i := n + h - 1 - 12; i >= 0 && i < n && history[i] > 0 {
		ly := float64(history[i])
		trend := 1.0
		if n >= 15 {
			if before := sum(history[n-15 : n-12]); before > 0 {
				trend = clamp(float64(sum(history[n-3:]))/float64(before), 0.8, 1.25)
			}
		}
		base = ly * trend
		if pace > 0 {
			base = (base + ly*clamp(pace, 0.7, 1.4)) / 2
		}
	}
	return int64(math.Round(base * (1 + holidayLift*float64(holiday)))), true
}

// Result is how the forecast did on months it did not see.
type Result struct {
	Within int     `json:"within"` // months forecast within 6% of the real number
	Of     int     `json:"of"`     // months tested
	Error  float64 `json:"error"`  // average miss, as a share of the real number
}

// Backtest forecasts each of the last k months from the months before it only, and
// compares with what happened. Months with under 3 months of history before them are skipped.
func Backtest(history []int64, k int) (r Result) {
	for i := max(minHistory, len(history)-k); i < len(history); i++ {
		if history[i] <= 0 {
			continue
		}
		got, _ := Predict(history[:i], 1, 0, 0)
		miss := math.Abs(float64(got-history[i])) / float64(history[i])
		r.Of++
		r.Error += miss
		if miss <= hit {
			r.Within++
		}
	}
	if r.Of > 0 {
		r.Error /= float64(r.Of)
	}
	return
}

// Range is the likely range around a forecast: the back-test error either side, never
// narrower than 5%.
func Range(amount int64, err float64) (low, high int64) {
	e := math.Max(err, minRange)
	return int64(math.Round(float64(amount) * (1 - e))), int64(math.Round(float64(amount) * (1 + e)))
}
