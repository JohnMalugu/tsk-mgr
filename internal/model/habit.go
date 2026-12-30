package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// HabitDayLayout is the calendar-day format used for check-ins (UTC dates, no time)
const HabitDayLayout = "2006-01-02"

// HabitCadence says how often a habit is meant to be done
type HabitCadence string

const (
	HabitCadenceDaily    HabitCadence = "daily"
	HabitCadenceWeekdays HabitCadence = "weekdays"
	HabitCadenceWeekly   HabitCadence = "weekly"
)

// IsValid reports whether c is a known cadence
func (c HabitCadence) IsValid() bool {
	switch c {
	case HabitCadenceDaily, HabitCadenceWeekdays, HabitCadenceWeekly:
		return true
	}
	return false
}

// StreakUnit is what a streak of this cadence is counted in
func (c HabitCadence) StreakUnit() string {
	if c == HabitCadenceWeekly {
		return "weeks"
	}
	return "days"
}

var (
	// ErrHabitArchived is returned when checking in to or editing an archived habit
	ErrHabitArchived = errors.New("habit is archived")
	// ErrHabitFutureDay is returned for a check-in dated after tomorrow (UTC)
	ErrHabitFutureDay = errors.New("cannot check in for a future day")
)

// Habit is a recurring personal practice, such as "commit code" or "review PRs", tracked as a streak
type Habit struct {
	ID              string       `json:"id"`
	WorkspaceID     string       `json:"workspace_id"`
	Owner           string       `json:"owner"`
	Name            string       `json:"name"`
	Description     string       `json:"description,omitempty"`
	Cadence         HabitCadence `json:"cadence"`
	TargetPerPeriod int          `json:"target_per_period"`
	Color           string       `json:"color,omitempty"`
	Archived        bool         `json:"archived"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

// HabitCheckIn records that a habit was done on a day; Count is how many times (commits, reviews, ...)
type HabitCheckIn struct {
	ID        string    `json:"id"`
	HabitID   string    `json:"habit_id"`
	Day       string    `json:"day"`
	Count     int       `json:"count"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HabitStats summarises a habit's streaks and consistency as of a given day
type HabitStats struct {
	HabitID        string       `json:"habit_id"`
	Cadence        HabitCadence `json:"cadence"`
	StreakUnit     string       `json:"streak_unit"`
	CurrentStreak  int          `json:"current_streak"`
	LongestStreak  int          `json:"longest_streak"`
	DoneToday      bool         `json:"done_today"`
	TotalCount     int          `json:"total_count"`
	ActiveDays     int          `json:"active_days"`
	PeriodsMet     int          `json:"periods_met"`
	PeriodsTotal   int          `json:"periods_total"`
	CompletionRate float64      `json:"completion_rate"`
	FirstCheckIn   string       `json:"first_check_in,omitempty"`
	LastCheckIn    string       `json:"last_check_in,omitempty"`
	AsOf           string       `json:"as_of"`
}

// HabitDayCount is one cell of a contribution heatmap
type HabitDayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
	Level int    `json:"level"`
}

// HabitYearSummary is one habit's share of a year in review
type HabitYearSummary struct {
	HabitID       string  `json:"habit_id"`
	Name          string  `json:"name"`
	TotalCount    int     `json:"total_count"`
	ActiveDays    int     `json:"active_days"`
	LongestStreak int     `json:"longest_streak"`
	StreakUnit    string  `json:"streak_unit"`
	Completion    float64 `json:"completion_rate"`
}

// HabitYearInReview is a person's year: every day's activity, streaks, and highlights across their habits
type HabitYearInReview struct {
	WorkspaceID      string             `json:"workspace_id"`
	Owner            string             `json:"owner"`
	Year             int                `json:"year"`
	DaysInYear       int                `json:"days_in_year"`
	DaysElapsed      int                `json:"days_elapsed"`
	ActiveDays       int                `json:"active_days"`
	TotalCount       int                `json:"total_count"`
	LongestDayStreak int                `json:"longest_day_streak"`
	CurrentDayStreak int                `json:"current_day_streak"`
	PerfectYear      bool               `json:"perfect_year"`
	BusiestDay       *HabitDayCount     `json:"busiest_day,omitempty"`
	BusiestMonth     string             `json:"busiest_month,omitempty"`
	BusiestWeekday   string             `json:"busiest_weekday,omitempty"`
	MonthlyTotals    map[string]int     `json:"monthly_totals"`
	TopHabit         string             `json:"top_habit,omitempty"`
	Habits           []HabitYearSummary `json:"habits"`
	Heatmap          []HabitDayCount    `json:"heatmap"`
}

// HabitTodayItem is one habit on the daily dashboard. AtRisk means a live streak ends unless it is done today.
type HabitTodayItem struct {
	Habit  Habit      `json:"habit"`
	Stats  HabitStats `json:"stats"`
	AtRisk bool       `json:"at_risk"`
}

// HabitToday is an owner's daily dashboard: what is done, what is left, and which streaks are at risk
type HabitToday struct {
	Owner     string           `json:"owner"`
	Day       string           `json:"day"`
	Total     int              `json:"total"`
	Done      int              `json:"done"`
	Remaining int              `json:"remaining"`
	AtRisk    int              `json:"at_risk"`
	Items     []HabitTodayItem `json:"items"`
}

// CreateHabitRequest is the payload for creating a habit
type CreateHabitRequest struct {
	WorkspaceID     string       `json:"workspace_id"`
	Owner           string       `json:"owner"`
	Name            string       `json:"name"`
	Description     string       `json:"description"`
	Cadence         HabitCadence `json:"cadence"`
	TargetPerPeriod int          `json:"target_per_period"`
	Color           string       `json:"color"`
}

// Validate checks the request fields
func (r CreateHabitRequest) Validate() error {
	if strings.TrimSpace(r.Owner) == "" {
		return errors.New("owner is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.Cadence != "" && !r.Cadence.IsValid() {
		return fmt.Errorf("invalid cadence %q (daily, weekdays, weekly)", r.Cadence)
	}
	if r.TargetPerPeriod < 0 || r.TargetPerPeriod > 7 {
		return errors.New("target_per_period must be between 1 and 7")
	}
	return nil
}

// UpdateHabitRequest changes a habit; Archived pauses it without losing its history
type UpdateHabitRequest struct {
	Name            *string `json:"name"`
	Description     *string `json:"description"`
	Color           *string `json:"color"`
	TargetPerPeriod *int    `json:"target_per_period"`
	Archived        *bool   `json:"archived"`
}

// CheckInRequest records a habit for a day; an empty day means today (UTC) and a zero count means 1
type CheckInRequest struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
	Note  string `json:"note"`
}

// HabitFilter narrows a habit listing
type HabitFilter struct {
	WorkspaceID     string
	Owner           string
	IncludeArchived bool
}
