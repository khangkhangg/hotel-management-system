package schedule

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

func shift(user uuid.UUID, day string, from, to int) Shift {
	return Shift{ID: uuid.New(), UserID: &user, Day: day, Start: from * 60, End: to * 60, Team: Housekeeping}
}

func TestHousekeepingNeedHasAFallbackOfOnePersonWhenNobodyMoves(t *testing.T) {
	got := HousekeepingNeed(0, 0, 30)
	if want := []Block{{Start: 7 * 60, End: 15 * 60, People: 1}}; !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestHousekeepingNeedGrowsWithCleaningAndAddsAPeakForTurnovers(t *testing.T) {
	// 14 checkouts of 40 minutes are 9.3 h of cleaning: 2 people for the day.
	// 14 of those rooms take new guests the same day, cleaned between 11:00 and 15:00:
	// 14 x 40 = 560 minutes in 240 minutes needs 3 people then.
	got := HousekeepingNeed(14, 16, 40)
	want := []Block{{Start: 7 * 60, End: 15 * 60, People: 2}, {Start: 11 * 60, End: 15 * 60, People: 1}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if h := ByHour(got); h[11-6] != 3 || h[7-6] != 2 || h[15-6] != 0 {
		t.Fatalf("by hour %v", h)
	}
}

func TestFrontDeskNeedsOnePersonFromSixToTen(t *testing.T) {
	h := ByHour(FrontDeskNeed())
	for i, n := range h {
		if n != 1 {
			t.Fatalf("hour %d needs %d", i+6, n)
		}
	}
}

func TestCoverFindsTheShortWindowOnSaturday(t *testing.T) {
	need := []Block{{Start: 7 * 60, End: 15 * 60, People: 3}, {Start: 11 * 60, End: 15 * 60, People: 1}}
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	shifts := []Shift{shift(a, "d", 7, 15), shift(b, "d", 7, 15), shift(c, "d", 7, 15)}
	got := CoverFor(need, shifts, nil)
	if got.Status != "short" || got.NeedMinutes != 28*60 || got.HaveMinutes != 24*60 {
		t.Fatalf("got %+v", got)
	}
	if want := []Window{{Start: 11 * 60, End: 15 * 60, Missing: 1}}; !slices.Equal(got.Short, want) {
		t.Fatalf("short %v", got.Short)
	}
}

func TestCoverMarksExtraHoursOnTuesday(t *testing.T) {
	need := []Block{{Start: 7 * 60, End: 15 * 60, People: 1}, {Start: 7 * 60, End: 11 * 60, People: 1}}
	got := CoverFor(need, []Shift{shift(uuid.New(), "d", 7, 15), shift(uuid.New(), "d", 7, 15)}, nil)
	if got.Status != "extra" || got.ExtraMinutes != 4*60 {
		t.Fatalf("got %+v", got)
	}
}

func TestCoverIsConditionalWhileLeaveIsAsked(t *testing.T) {
	need := []Block{{Start: 7 * 60, End: 15 * 60, People: 2}}
	tuan, hoa := uuid.New(), uuid.New()
	got := CoverFor(need, []Shift{shift(tuan, "d", 7, 15), shift(hoa, "d", 7, 15)}, map[uuid.UUID]bool{tuan: true})
	if got.Status != "leave" || got.HaveMinutes != 16*60 || got.IfApprovedMinutes != 8*60 {
		t.Fatalf("got %+v", got)
	}
	if len(got.Short) != 0 || len(got.ShortIfApproved) != 1 || got.IfApprovedByHour[7-6] != 1 || got.HaveByHour[7-6] != 2 {
		t.Fatalf("got %+v", got)
	}
}

func TestOpenShiftsDoNotCountAsCover(t *testing.T) {
	open := Shift{ID: uuid.New(), Day: "d", Start: 7 * 60, End: 15 * 60, Team: Housekeeping}
	got := CoverFor([]Block{{Start: 7 * 60, End: 15 * 60, People: 1}}, []Shift{open}, nil)
	if got.Status != "short" {
		t.Fatalf("got %+v", got)
	}
}

func TestWarningsForOverlapRestAndWeekLimit(t *testing.T) {
	p := uuid.New()
	week := []Shift{shift(p, "2026-12-01", 14, 22), shift(p, "2026-12-03", 7, 15)}
	cases := []struct {
		name string
		s    Shift
		max  int
		want []string
	}{
		{"fine", shift(p, "2026-12-05", 7, 15), 48 * 60, nil},
		{"overlap", shift(p, "2026-12-03", 12, 18), 48 * 60, []string{"overlap"}},
		{"short rest after a late shift", shift(p, "2026-12-02", 6, 14), 48 * 60, []string{"rest"}},
		{"over the week limit", shift(p, "2026-12-05", 7, 15), 20 * 60, []string{"limit"}},
	}
	for _, c := range cases {
		got := Warnings(c.s, week, c.max)
		codes := []string{}
		for _, w := range got {
			codes = append(codes, w.Code)
		}
		if len(c.want) == 0 && len(got) == 0 {
			continue
		}
		if !slices.Equal(codes, c.want) {
			t.Errorf("%s: got %v want %v", c.name, codes, c.want)
		}
	}
}

func TestCoverRankingPrefersFreePeopleWithHoursLeftAndTheSkill(t *testing.T) {
	cands := []Candidate{
		{Name: "Busy that day", Team: Housekeeping, FreeThatDay: false, MinutesLeft: 30 * 60},
		{Name: "Front desk", Team: FrontDesk, FreeThatDay: true, MinutesLeft: 40 * 60},
		{Name: "Bao", Team: Housekeeping, FreeThatDay: true, MinutesLeft: 24 * 60, PastCleans: 3},
		{Name: "Nhi", Team: Housekeeping, FreeThatDay: true, MinutesLeft: 24 * 60, PastCleans: 9},
		{Name: "No hours left", Team: Housekeeping, FreeThatDay: true, MinutesLeft: 4 * 60},
	}
	got := Rank(cands, Housekeeping, 8*60)
	names := []string{}
	for _, c := range got {
		names = append(names, c.Name)
	}
	if want := []string{"Nhi", "Bao", "Front desk", "Busy that day"}; !slices.Equal(names, want) {
		t.Fatalf("got %v want %v", names, want)
	}
}
