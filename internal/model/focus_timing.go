package model

import (
	"fmt"
	"time"
)

// DefaultFocusSettings is the classic Pomodoro: 25 minutes of focus, 5-minute breaks,
// a 15-minute break after every fourth focus session, and a two-hour daily goal.
func DefaultFocusSettings(workspaceID, user string) FocusSettings {
	return FocusSettings{
		WorkspaceID:       workspaceID,
		User:              user,
		FocusMinutes:      25,
		ShortBreakMinutes: 5,
		LongBreakMinutes:  15,
		LongBreakEvery:    4,
		DailyGoalMinutes:  120,
	}
}

// Validate checks the settings are within sensible bounds
func (s FocusSettings) Validate() error {
	checks := []struct {
		name    string
		val, lo int
		hi      int
	}{
		{"focus_minutes", s.FocusMinutes, 1, 240},
		{"short_break_minutes", s.ShortBreakMinutes, 1, 60},
		{"long_break_minutes", s.LongBreakMinutes, 1, 120},
		{"long_break_every", s.LongBreakEvery, 1, 12},
		{"daily_goal_minutes", s.DailyGoalMinutes, 0, 1440},
	}
	for _, c := range checks {
		if c.val < c.lo || c.val > c.hi {
			return fmt.Errorf("%s must be between %d and %d", c.name, c.lo, c.hi)
		}
	}
	return nil
}

// MinutesFor returns the configured length of a session kind
func (s FocusSettings) MinutesFor(k FocusKind) int {
	switch k {
	case FocusKindShortBreak:
		return s.ShortBreakMinutes
	case FocusKindLongBreak:
		return s.LongBreakMinutes
	}
	return s.FocusMinutes
}

// ElapsedSecondsAt returns the time actually on the clock at now: wall time since the start, minus every
// pause, including a pause still in progress. An ended session's elapsed time is frozen at its end.
func (f *FocusSession) ElapsedSecondsAt(now time.Time) int {
	end := now
	if f.EndedAt != nil {
		end = *f.EndedAt
	}
	paused := f.PausedSeconds
	if f.Status == FocusStatusPaused && f.PausedAt != nil {
		paused += int(end.Sub(*f.PausedAt).Seconds())
	}
	return max(0, int(end.Sub(f.StartedAt).Seconds())-paused)
}

// ComputeTiming fills the read-only timing fields for display at now
func (f *FocusSession) ComputeTiming(now time.Time) {
	elapsed := f.ElapsedSecondsAt(now)
	planned := f.PlannedMinutes * 60
	f.ElapsedSeconds = elapsed
	f.RemainingSeconds = max(0, planned-elapsed)
	f.Overrun = elapsed > planned
}
