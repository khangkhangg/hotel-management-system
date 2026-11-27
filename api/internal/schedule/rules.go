package schedule

import (
	"cmp"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Teams a shift or a person belongs to.
const (
	Housekeeping = "housekeeping"
	FrontDesk    = "front_desk"
)

// The day is planned in whole hours from 06:00 to 22:00; the night is the on-call phone.
const (
	dayStart = 6 * 60
	dayEnd   = 22 * 60
	slots    = (dayEnd - dayStart) / 60
	minRest  = 11 * 60
)

// Shift is one planned stretch of work. A shift with no person is an open shift. Times are minutes from midnight.
type Shift struct {
	ID     uuid.UUID  `json:"id"`
	UserID *uuid.UUID `json:"userId"`
	Day    string     `json:"day"`
	Start  int        `json:"start"`
	End    int        `json:"end"`
	Team   string     `json:"team"`
}

func (s Shift) minutes() int { return s.End - s.Start }

// Block is a need: so many people between two times.
type Block struct {
	Start  int `json:"start"`
	End    int `json:"end"`
	People int `json:"people"`
}

// Window is a stretch of the day with too few people.
type Window struct {
	Start   int `json:"start"`
	End     int `json:"end"`
	Missing int `json:"missing"`
}

// HousekeepingNeed works the day's cleaning out from checkouts: everyone cleans 07:00 to 15:00 at about
// 7 productive hours, and rooms that take new guests the same day must be done between 11:00 and 15:00.
// With nothing moving one person still works the day.
func HousekeepingNeed(departures, arrivals, cleanMinutes int) []Block {
	people := max(1, ceilDiv(departures*cleanMinutes, 7*60))
	out := []Block{{Start: 7 * 60, End: 15 * 60, People: people}}
	if peak := ceilDiv(min(departures, arrivals)*cleanMinutes, 4*60); peak > people {
		out = append(out, Block{Start: 11 * 60, End: 15 * 60, People: peak - people})
	}
	return out
}

// FrontDeskNeed is one person at the desk from 06:00 to 22:00.
func FrontDeskNeed() []Block { return []Block{{Start: dayStart, End: dayEnd, People: 1}} }

func ceilDiv(a, b int) int { return (a + b - 1) / b }

// ByHour adds the blocks up per hour from 06:00.
func ByHour(blocks []Block) [slots]int {
	var out [slots]int
	for _, b := range blocks {
		for i := range out {
			if from := dayStart + i*60; from >= b.Start && from+60 <= b.End {
				out[i] += b.People
			}
		}
	}
	return out
}

func haveByHour(shifts []Shift, skip map[uuid.UUID]bool) [slots]int {
	blocks := []Block{}
	for _, s := range shifts {
		if s.UserID != nil && !skip[*s.UserID] {
			blocks = append(blocks, Block{Start: s.Start, End: s.End, People: 1})
		}
	}
	return ByHour(blocks)
}

// Cover is one team's day: need against who is planned. While leave is asked, the shift still counts,
// and the IfApproved figures show the day without it.
type Cover struct {
	NeedMinutes       int        `json:"needMinutes"`
	HaveMinutes       int        `json:"haveMinutes"`
	IfApprovedMinutes int        `json:"ifApprovedMinutes"`
	ExtraMinutes      int        `json:"extraMinutes"`
	NeedByHour        [slots]int `json:"needByHour"`
	HaveByHour        [slots]int `json:"haveByHour"`
	IfApprovedByHour  [slots]int `json:"ifApprovedByHour"`
	Short             []Window   `json:"short"`
	ShortIfApproved   []Window   `json:"shortIfApproved"`
	Status            string     `json:"status"` // ok, extra, leave, short
}

// CoverFor checks one team's day. leaveAsked names the people whose leave for that day waits on a decision.
func CoverFor(need []Block, shifts []Shift, leaveAsked map[uuid.UUID]bool) Cover {
	c := Cover{NeedByHour: ByHour(need), HaveByHour: haveByHour(shifts, nil), Short: []Window{}}
	ifApproved := haveByHour(shifts, leaveAsked)
	c.IfApprovedByHour = ifApproved
	for _, s := range shifts {
		if s.UserID == nil {
			continue
		}
		c.HaveMinutes += s.minutes()
		if !leaveAsked[*s.UserID] {
			c.IfApprovedMinutes += s.minutes()
		}
	}
	for _, n := range c.NeedByHour {
		c.NeedMinutes += n * 60
	}
	c.Short = gaps(c.NeedByHour, c.HaveByHour)
	c.ShortIfApproved = gaps(c.NeedByHour, ifApproved)
	switch {
	case len(c.Short) > 0:
		c.Status = "short"
	case len(c.ShortIfApproved) > 0:
		c.Status = "leave"
	case c.HaveMinutes > c.NeedMinutes:
		c.Status, c.ExtraMinutes = "extra", c.HaveMinutes-c.NeedMinutes
	default:
		c.Status = "ok"
	}
	return c
}

func gaps(need, have [slots]int) []Window {
	out := []Window{}
	for i := range need {
		miss := need[i] - have[i]
		if miss <= 0 {
			continue
		}
		start := dayStart + i*60
		if n := len(out); n > 0 && out[n-1].End == start {
			out[n-1].End += 60
			out[n-1].Missing = max(out[n-1].Missing, miss)
			continue
		}
		out = append(out, Window{Start: start, End: start + 60, Missing: miss})
	}
	return out
}

// Warning is a rule a shift breaks. Rules only warn: the manager decides.
type Warning struct {
	Code    string `json:"code"` // overlap, rest, limit
	Message string `json:"message"`
}

// Warnings checks a shift against the same person's other shifts that week and their week limit.
func Warnings(s Shift, others []Shift, maxWeekMinutes int) []Warning {
	out := []Warning{}
	start, end := at(s.Day, s.Start), at(s.Day, s.End)
	week := s.minutes()
	overlap, rest := false, false
	for _, o := range others {
		if o.ID == s.ID {
			continue
		}
		week += o.minutes()
		os, oe := at(o.Day, o.Start), at(o.Day, o.End)
		if os.Before(end) && start.Before(oe) {
			overlap = true
		} else if gap := max(start.Sub(oe), os.Sub(end)); gap < minRest*time.Minute {
			rest = true
		}
	}
	if overlap {
		out = append(out, Warning{"overlap", "This person already works at that time."})
	}
	if rest {
		out = append(out, Warning{"rest", "Less than 11 hours of rest between two shifts."})
	}
	if maxWeekMinutes > 0 && week > maxWeekMinutes {
		out = append(out, Warning{"limit", "This goes over the person's hours for the week."})
	}
	return out
}

func at(day string, minute int) time.Time {
	d, _ := time.Parse(time.DateOnly, day)
	return d.Add(time.Duration(minute) * time.Minute)
}

// Candidate is a person who could take a shift.
type Candidate struct {
	UserID      uuid.UUID `json:"userId"`
	Name        string    `json:"name"`
	Team        string    `json:"team"`
	Kind        string    `json:"kind"`
	FreeThatDay bool      `json:"freeThatDay"`
	MinutesLeft int       `json:"minutesLeft"`
	PastCleans  int       `json:"pastCleans"`
}

// Rank orders the people who could take a shift of the given length: free that day first, then the
// team's own skill, then the most hours left, then the most rooms cleaned before. People without the
// hours left are dropped.
func Rank(cands []Candidate, team string, minutes int) []Candidate {
	out := slices.DeleteFunc(slices.Clone(cands), func(c Candidate) bool { return c.MinutesLeft < minutes })
	b := func(v bool) int {
		if v {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(out, func(x, y Candidate) int {
		return cmp.Or(cmp.Compare(b(x.FreeThatDay), b(y.FreeThatDay)), cmp.Compare(b(x.Team == team), b(y.Team == team)),
			cmp.Compare(y.MinutesLeft, x.MinutesLeft), cmp.Compare(y.PastCleans, x.PastCleans))
	})
	return out
}
