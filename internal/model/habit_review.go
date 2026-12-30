package model

import (
	"time"
)

// heatmapLevel buckets a day's count into 0–4 relative to the busiest day, like a contribution graph
func heatmapLevel(count, peak int) int {
	if count <= 0 || peak <= 0 {
		return 0
	}
	return min(4, (4*count+peak-1)/peak)
}

// BuildHabitYearInReview assembles a year of activity across an owner's habits. Days after today are
// left out of the totals but kept, empty, in the heatmap so it always covers the whole year.
// A perfect year means at least one check-in on every single day of the year.
func BuildHabitYearInReview(workspaceID, owner string, year int, today time.Time,
	habits []Habit, checkIns map[string][]HabitCheckIn) HabitYearInReview {
	today = HabitDate(today)
	first := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC)
	end := last
	if today.Before(last) {
		end = today
	}

	r := HabitYearInReview{
		WorkspaceID:   workspaceID,
		Owner:         owner,
		Year:          year,
		DaysInYear:    last.YearDay(),
		MonthlyTotals: make(map[string]int, 12),
		Habits:        []HabitYearSummary{},
		Heatmap:       make([]HabitDayCount, 0, last.YearDay()),
	}
	for m := time.January; m <= time.December; m++ {
		r.MonthlyTotals[m.String()] = 0
	}

	daily := map[string]int{}
	bestCount := -1
	for _, h := range habits {
		inYear := []HabitCheckIn{}
		for _, c := range checkIns[h.ID] {
			d, err := ParseHabitDay(c.Day)
			if err != nil || d.Before(first) || d.After(end) || c.Count <= 0 {
				continue
			}
			inYear = append(inYear, c)
			daily[c.Day] += c.Count
		}
		scoped := h
		if HabitDate(h.CreatedAt).Before(first) {
			scoped.CreatedAt = first
		}
		st := ComputeHabitStats(scoped, inYear, end)
		r.Habits = append(r.Habits, HabitYearSummary{
			HabitID:       h.ID,
			Name:          h.Name,
			TotalCount:    st.TotalCount,
			ActiveDays:    st.ActiveDays,
			LongestStreak: st.LongestStreak,
			StreakUnit:    st.StreakUnit,
			Completion:    st.CompletionRate,
		})
		if st.TotalCount > bestCount && st.TotalCount > 0 {
			bestCount, r.TopHabit = st.TotalCount, h.Name
		}
	}

	peak := 0
	for _, n := range daily {
		peak = max(peak, n)
	}
	weekdayTotals := map[time.Weekday]int{}
	run := 0
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		key := d.Format(HabitDayLayout)
		n := daily[key]
		r.Heatmap = append(r.Heatmap, HabitDayCount{Day: key, Count: n, Level: heatmapLevel(n, peak)})
		if d.After(end) {
			continue
		}
		r.DaysElapsed++
		if n == 0 {
			run = 0
			continue
		}
		r.ActiveDays++
		r.TotalCount += n
		r.MonthlyTotals[d.Month().String()] += n
		weekdayTotals[d.Weekday()] += n
		run++
		r.LongestDayStreak = max(r.LongestDayStreak, run)
		if r.BusiestDay == nil || n > r.BusiestDay.Count {
			r.BusiestDay = &HabitDayCount{Day: key, Count: n, Level: 4}
		}
	}

	// The current streak ends today, or yesterday while today has no check-in yet
	if r.DaysElapsed > 0 {
		d := end
		if daily[d.Format(HabitDayLayout)] == 0 {
			d = d.AddDate(0, 0, -1)
		}
		for !d.Before(first) && daily[d.Format(HabitDayLayout)] > 0 {
			r.CurrentDayStreak++
			d = d.AddDate(0, 0, -1)
		}
	}
	r.PerfectYear = r.ActiveDays == r.DaysInYear

	best := 0
	for m := time.January; m <= time.December; m++ {
		if n := r.MonthlyTotals[m.String()]; n > best {
			best, r.BusiestMonth = n, m.String()
		}
	}
	best = 0
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		if n := weekdayTotals[wd]; n > best {
			best, r.BusiestWeekday = n, wd.String()
		}
	}
	return r
}
