package model

import (
	"errors"
	"time"
)

// FocusKind is the type of a timed session in a Pomodoro cycle
type FocusKind string

const (
	FocusKindFocus      FocusKind = "focus"
	FocusKindShortBreak FocusKind = "short_break"
	FocusKindLongBreak  FocusKind = "long_break"
)

// IsValid reports whether k is a known session kind
func (k FocusKind) IsValid() bool {
	return k == FocusKindFocus || k == FocusKindShortBreak || k == FocusKindLongBreak
}

// FocusStatus is the lifecycle state of a session
type FocusStatus string

const (
	FocusStatusRunning   FocusStatus = "running"
	FocusStatusPaused    FocusStatus = "paused"
	FocusStatusCompleted FocusStatus = "completed"
	FocusStatusAbandoned FocusStatus = "abandoned"
)

// IsActive reports whether the session is still on the clock (running or paused)
func (s FocusStatus) IsActive() bool {
	return s == FocusStatusRunning || s == FocusStatusPaused
}

// InterruptionSource says where an interruption came from
type InterruptionSource string

const (
	// InterruptionInternal is self-inflicted: checking chat, a sudden idea, the urge to switch tasks
	InterruptionInternal InterruptionSource = "internal"
	// InterruptionExternal comes from someone or something else: a call, a meeting, a colleague
	InterruptionExternal InterruptionSource = "external"
)

var (
	// ErrFocusSessionActive is returned when starting a session while the user already has one running or paused
	ErrFocusSessionActive = errors.New("user already has an active focus session")
	// ErrFocusSessionNotRunning is returned when pausing or interrupting a session that is not running
	ErrFocusSessionNotRunning = errors.New("focus session is not running")
	// ErrFocusSessionNotPaused is returned when resuming a session that is not paused
	ErrFocusSessionNotPaused = errors.New("focus session is not paused")
	// ErrFocusSessionEnded is returned when changing a completed or abandoned session
	ErrFocusSessionEnded = errors.New("focus session has already ended")
	// ErrNoActiveFocusSession is returned when a user has nothing on the clock
	ErrNoActiveFocusSession = errors.New("no active focus session")
)

// FocusSettings is a user's Pomodoro configuration
type FocusSettings struct {
	WorkspaceID       string    `json:"workspace_id"`
	User              string    `json:"user"`
	FocusMinutes      int       `json:"focus_minutes"`
	ShortBreakMinutes int       `json:"short_break_minutes"`
	LongBreakMinutes  int       `json:"long_break_minutes"`
	LongBreakEvery    int       `json:"long_break_every"`
	DailyGoalMinutes  int       `json:"daily_goal_minutes"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// FocusSession is one timed block of focus or rest, optionally on a task
type FocusSession struct {
	ID             string      `json:"id"`
	WorkspaceID    string      `json:"workspace_id"`
	User           string      `json:"user"`
	TaskID         string      `json:"task_id,omitempty"`
	Label          string      `json:"label,omitempty"`
	Kind           FocusKind   `json:"kind"`
	PlannedMinutes int         `json:"planned_minutes"`
	Status         FocusStatus `json:"status"`
	StartedAt      time.Time   `json:"started_at"`
	PausedAt       *time.Time  `json:"paused_at,omitempty"`
	PausedSeconds  int         `json:"paused_seconds"`
	EndedAt        *time.Time  `json:"ended_at,omitempty"`
	ActualSeconds  int         `json:"actual_seconds"`
	Interruptions  int         `json:"interruptions"`
	Note           string      `json:"note,omitempty"`

	// Computed on read, not stored
	ElapsedSeconds   int  `json:"elapsed_seconds"`
	RemainingSeconds int  `json:"remaining_seconds"`
	Overrun          bool `json:"overrun"`
}

// FocusInterruption records something that broke a focus session's concentration
type FocusInterruption struct {
	ID        string             `json:"id"`
	SessionID string             `json:"session_id"`
	Source    InterruptionSource `json:"source"`
	Reason    string             `json:"reason,omitempty"`
	At        time.Time          `json:"at"`
}

// StartFocusRequest starts a session; empty kind means "whatever the cycle suggests next"
type StartFocusRequest struct {
	WorkspaceID    string    `json:"workspace_id"`
	User           string    `json:"user"`
	TaskID         string    `json:"task_id"`
	Label          string    `json:"label"`
	Kind           FocusKind `json:"kind"`
	PlannedMinutes int       `json:"planned_minutes"`
}

// EndFocusRequest completes or abandons a session with an optional note
type EndFocusRequest struct {
	Note string `json:"note"`
}

// InterruptFocusRequest logs an interruption against a running session
type InterruptFocusRequest struct {
	Source InterruptionSource `json:"source"`
	Reason string             `json:"reason"`
}

// UpdateFocusSettingsRequest changes any subset of a user's settings
type UpdateFocusSettingsRequest struct {
	FocusMinutes      *int `json:"focus_minutes"`
	ShortBreakMinutes *int `json:"short_break_minutes"`
	LongBreakMinutes  *int `json:"long_break_minutes"`
	LongBreakEvery    *int `json:"long_break_every"`
	DailyGoalMinutes  *int `json:"daily_goal_minutes"`
}

// FocusSessionFilter narrows a session listing
type FocusSessionFilter struct {
	WorkspaceID string
	User        string
	TaskID      string
	Kind        string
	Status      string
	From        *time.Time
	To          *time.Time
	Limit       int
	Offset      int
}

// FocusSuggestion is what the Pomodoro cycle says to do next
type FocusSuggestion struct {
	Kind            FocusKind `json:"kind"`
	PlannedMinutes  int       `json:"planned_minutes"`
	FocusInCycle    int       `json:"focus_in_cycle"`
	UntilLongBreak  int       `json:"until_long_break"`
	Reason          string    `json:"reason"`
	ActiveSessionID string    `json:"active_session_id,omitempty"`
}

// FocusDayStats summarises one day of focus for a user
type FocusDayStats struct {
	Day               string  `json:"day"`
	FocusMinutes      float64 `json:"focus_minutes"`
	BreakMinutes      float64 `json:"break_minutes"`
	CompletedSessions int     `json:"completed_sessions"`
	AbandonedSessions int     `json:"abandoned_sessions"`
	Interruptions     int     `json:"interruptions"`
	GoalMinutes       int     `json:"goal_minutes"`
	GoalProgress      float64 `json:"goal_progress"`
	GoalMet           bool    `json:"goal_met"`
}

// FocusTaskTime is the focus time spent on one task
type FocusTaskTime struct {
	TaskID       string  `json:"task_id"`
	FocusMinutes float64 `json:"focus_minutes"`
	Sessions     int     `json:"sessions"`
}

// FocusStats summarises a user's focus over a range of days
type FocusStats struct {
	WorkspaceID           string          `json:"workspace_id"`
	User                  string          `json:"user"`
	From                  string          `json:"from"`
	To                    string          `json:"to"`
	TotalFocusMinutes     float64         `json:"total_focus_minutes"`
	CompletedFocus        int             `json:"completed_focus_sessions"`
	AbandonedFocus        int             `json:"abandoned_focus_sessions"`
	CompletionRate        float64         `json:"completion_rate"`
	Interruptions         int             `json:"interruptions"`
	InternalInterruptions int             `json:"internal_interruptions"`
	ExternalInterruptions int             `json:"external_interruptions"`
	InterruptionsPerHour  float64         `json:"interruptions_per_hour"`
	AvgFocusMinutes       float64         `json:"avg_focus_minutes"`
	GoalDaysMet           int             `json:"goal_days_met"`
	BestHour              *int            `json:"best_hour,omitempty"`
	Days                  []FocusDayStats `json:"days"`
	Tasks                 []FocusTaskTime `json:"tasks"`
}
