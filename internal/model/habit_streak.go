package model

import (
	"fmt"
	"sort"
	"time"
)

// ParseHabitDay parses a YYYY-MM-DD check-in day as a UTC date
func ParseHabitDay(day string) (time.Time, error) {
	t, err := time.Parse(HabitDayLayout, day)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid day %q: use YYYY-MM-DD", day)
	}
	return t, nil
}

// HabitDate truncates t to its UTC calendar day
func HabitDate(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func isWeekend(t time.Time) bool {
	return t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
}

// weekStart returns the Monday that starts t's ISO week
func weekStart(t time.Time) time.Time {
	offset := (int(t.Weekday()) + 6) % 7
	return t.AddDate(0, 0, -offset)
}

// habitPeriod is one slot a habit should be done in: a day, a weekday, or a week
type habitPeriod struct {
	met        bool
	inProgress bool // the slot containing today, not yet met: it neither counts nor breaks the streak
}

// habitPeriods lays out every period from start to today for the cadence, marking which were met.
// Weekends are not periods for a weekdays habit, so they never break its streak.
func habitPeriods(cadence HabitCadence, target int, counts map[string]int, start, today time.Time) []habitPeriod {
	periods := []habitPeriod{}
	if start.After(today) {
		return periods
	}
	if cadence == HabitCadenceWeekly {
		if target < 1 {
			target = 1
		}
		for w := weekStart(start); !w.After(today); w = w.AddDate(0, 0, 7) {
			sum := 0
			for d := range 7 {
				sum += counts[w.AddDate(0, 0, d).Format(HabitDayLayout)]
			}
			met := sum >= target
			current := !today.Before(w) && today.Before(w.AddDate(0, 0, 7))
			periods = append(periods, habitPeriod{met: met, inProgress: current && !met})
		}
		return periods
	}
	for d := start; !d.After(today); d = d.AddDate(0, 0, 1) {
		if cadence == HabitCadenceWeekdays && isWeekend(d) {
			continue
		}
		met := counts[d.Format(HabitDayLayout)] > 0
		periods = append(periods, habitPeriod{met: met, inProgress: d.Equal(today) && !met})
	}
	return periods
}

// streaksOf returns the current and longest run of met periods. The current run may end at the period
// before an unfinished in-progress one, so a streak is not "broken" until the day (or week) is over.
func streaksOf(periods []habitPeriod) (current, longest int) {
	run := 0
	for _, p := range periods {
		if p.met {
			run++
			longest = max(longest, run)
		} else if !p.inProgress {
			run = 0
		}
	}
	for i := len(periods) - 1; i >= 0; i-- {
		p := periods[i]
		if p.inProgress {
			continue
		}
		if !p.met {
			break
		}
		current++
	}
	return current, longest
}

func habitCounts(checkIns []HabitCheckIn) (map[string]int, []string) {
	counts := make(map[string]int, len(checkIns))
	for _, c := range checkIns {
		if c.Count > 0 {
			counts[c.Day] += c.Count
		}
	}
	days := make([]string, 0, len(counts))
	for d := range counts {
		days = append(days, d)
	}
	sort.Strings(days)
	return counts, days
}

// ComputeHabitStats works out a habit's streaks and completion as of today. Tracking starts on the habit's
// creation day, or on its earliest check-in if days were back-filled before it was created.
func ComputeHabitStats(h Habit, checkIns []HabitCheckIn, today time.Time) HabitStats {
	today = HabitDate(today)
	cadence := h.Cadence
	if !cadence.IsValid() {
		cadence = HabitCadenceDaily
	}
	stats := HabitStats{HabitID: h.ID, Cadence: cadence, StreakUnit: cadence.StreakUnit(), AsOf: today.Format(HabitDayLayout)}

	counts, days := habitCounts(checkIns)
	start := HabitDate(h.CreatedAt)
	if len(days) > 0 {
		stats.FirstCheckIn, stats.LastCheckIn = days[0], days[len(days)-1]
		if first, err := ParseHabitDay(days[0]); err == nil && first.Before(start) {
			start = first
		}
	}
	for _, d := range days {
		if dt, err := ParseHabitDay(d); err == nil && !dt.After(today) {
			stats.TotalCount += counts[d]
			stats.ActiveDays++
		}
	}
	stats.DoneToday = counts[today.Format(HabitDayLayout)] > 0

	periods := habitPeriods(cadence, h.TargetPerPeriod, counts, start, today)
	stats.CurrentStreak, stats.LongestStreak = streaksOf(periods)
	for _, p := range periods {
		if p.met {
			stats.PeriodsMet++
		}
		if !p.inProgress {
			stats.PeriodsTotal++
		}
	}
	if stats.PeriodsTotal > 0 {
		stats.CompletionRate = float64(stats.PeriodsMet) / float64(stats.PeriodsTotal)
	}
	return stats
}
