package schedule

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/duty"
)

func init() { duty.PublishedWeek = phoneWeek }

func clockText(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

// phoneWeek is the person's own shifts for the 7 days from today, read from the published copy only.
// A day in a week that is not published is left out, so the phone never says "off" for a day nobody has planned.
func phoneWeek(ctx context.Context, tx pgx.Tx, property, user uuid.UUID, now time.Time) ([]duty.Day, bool, error) {
	var zone string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, property).Scan(&zone); err != nil {
		return nil, false, err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	today := now.In(loc).Format("2006-01-02")
	thisWeek := mondayOf(today)
	shifts := map[string][]Shift{} // week start -> its published shifts
	for _, w := range []string{thisWeek, addDays(thisWeek, 7)} {
		var snapshot []byte
		err := tx.QueryRow(ctx, `select shifts from schedule_week where property_id = $1 and week_start = $2`, property, w).Scan(&snapshot)
		if err == pgx.ErrNoRows {
			continue
		}
		if err != nil {
			return nil, false, err
		}
		var all []Shift
		if err := json.Unmarshal(snapshot, &all); err != nil {
			return nil, false, err
		}
		shifts[w] = all
	}
	_, nextPublished := shifts[addDays(thisWeek, 7)]
	var days []duty.Day
	for i := 0; i < 7; i++ {
		day := addDays(today, i)
		all, published := shifts[mondayOf(day)]
		if !published {
			continue
		}
		d := duty.Day{Date: day, Off: true}
		for _, s := range all {
			if s.UserID == nil || *s.UserID != user || s.Day != day {
				continue
			}
			if d.Off || clockText(s.Start) < d.Start {
				d.Start = clockText(s.Start)
			}
			if d.Off || clockText(s.End) > d.End {
				d.End = clockText(s.End)
			}
			d.Off = false
		}
		days = append(days, d)
	}
	return days, nextPublished, nil
}

func mondayOf(day string) string {
	t, _ := time.Parse("2006-01-02", day)
	return addDays(day, -int((t.Weekday()+6)%7))
}
