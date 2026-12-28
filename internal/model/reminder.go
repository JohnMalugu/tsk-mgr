package model

import (
	"errors"
	"strings"
	"time"
)

// ReminderChannel is how a reminder reaches its recipient
type ReminderChannel string

const (
	ReminderChannelInApp ReminderChannel = "in_app"
	ReminderChannelEmail ReminderChannel = "email"
	ReminderChannelPush  ReminderChannel = "push"
	ReminderChannelSlack ReminderChannel = "slack"
)

// ReminderRecurrence controls whether a reminder repeats after it fires
type ReminderRecurrence string

const (
	ReminderRecurNone     ReminderRecurrence = "none"
	ReminderRecurDaily    ReminderRecurrence = "daily"
	ReminderRecurWeekdays ReminderRecurrence = "weekdays"
	ReminderRecurWeekly   ReminderRecurrence = "weekly"
)

// ReminderStatus is the lifecycle state of a reminder
type ReminderStatus string

const (
	ReminderStatusPending   ReminderStatus = "pending"
	ReminderStatusSnoozed   ReminderStatus = "snoozed"
	ReminderStatusSent      ReminderStatus = "sent"
	ReminderStatusCancelled ReminderStatus = "cancelled"
)

// IsOpen reports whether the reminder can still fire
func (s ReminderStatus) IsOpen() bool {
	return s == ReminderStatusPending || s == ReminderStatusSnoozed
}

// TaskReminder schedules a nudge about a task for a recipient at a point in time
type TaskReminder struct {
	ID             string             `json:"id"`
	WorkspaceID    string             `json:"workspace_id"`
	TaskID         string             `json:"task_id"`
	Recipient      string             `json:"recipient"`
	Note           string             `json:"note,omitempty"`
	Channel        ReminderChannel    `json:"channel"`
	Recurrence     ReminderRecurrence `json:"recurrence"`
	NotifyWatchers bool               `json:"notify_watchers"`
	RemindAt       time.Time          `json:"remind_at"`
	Status         ReminderStatus     `json:"status"`
	SnoozeCount    int                `json:"snooze_count"`
	SentCount      int                `json:"sent_count"`
	LastSentAt     *time.Time         `json:"last_sent_at,omitempty"`
	CreatedBy      string             `json:"created_by,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// CreateReminderRequest schedules a new task reminder
type CreateReminderRequest struct {
	WorkspaceID    string             `json:"workspace_id"`
	TaskID         string             `json:"task_id"`
	Recipient      string             `json:"recipient"`
	Note           string             `json:"note,omitempty"`
	Channel        ReminderChannel    `json:"channel,omitempty"`
	Recurrence     ReminderRecurrence `json:"recurrence,omitempty"`
	NotifyWatchers bool               `json:"notify_watchers"`
	RemindAt       time.Time          `json:"remind_at"`
	CreatedBy      string             `json:"created_by,omitempty"`
}

func validReminderChannel(c ReminderChannel) bool {
	switch c {
	case ReminderChannelInApp, ReminderChannelEmail, ReminderChannelPush, ReminderChannelSlack:
		return true
	}
	return false
}

func validReminderRecurrence(r ReminderRecurrence) bool {
	switch r {
	case ReminderRecurNone, ReminderRecurDaily, ReminderRecurWeekdays, ReminderRecurWeekly:
		return true
	}
	return false
}

// Validate checks CreateReminderRequest fields
func (r *CreateReminderRequest) Validate() error {
	if strings.TrimSpace(r.TaskID) == "" {
		return errors.New("task_id is required")
	}
	if strings.TrimSpace(r.Recipient) == "" {
		return errors.New("recipient is required")
	}
	if r.RemindAt.IsZero() {
		return errors.New("remind_at is required (RFC 3339 timestamp)")
	}
	if r.Channel != "" && !validReminderChannel(r.Channel) {
		return errors.New("channel must be in_app, email, push, or slack")
	}
	if r.Recurrence != "" && !validReminderRecurrence(r.Recurrence) {
		return errors.New("recurrence must be none, daily, weekdays, or weekly")
	}
	return nil
}

// UpdateReminderRequest reschedules or edits an open reminder
type UpdateReminderRequest struct {
	Note           *string             `json:"note,omitempty"`
	Channel        *ReminderChannel    `json:"channel,omitempty"`
	Recurrence     *ReminderRecurrence `json:"recurrence,omitempty"`
	NotifyWatchers *bool               `json:"notify_watchers,omitempty"`
	RemindAt       *time.Time          `json:"remind_at,omitempty"`
}

// Validate checks UpdateReminderRequest fields
func (r *UpdateReminderRequest) Validate() error {
	if r.Channel != nil && !validReminderChannel(*r.Channel) {
		return errors.New("channel must be in_app, email, push, or slack")
	}
	if r.Recurrence != nil && !validReminderRecurrence(*r.Recurrence) {
		return errors.New("recurrence must be none, daily, weekdays, or weekly")
	}
	if r.RemindAt != nil && r.RemindAt.IsZero() {
		return errors.New("remind_at cannot be empty")
	}
	return nil
}

// SnoozeReminderRequest pushes a reminder back by a number of minutes (default 15)
type SnoozeReminderRequest struct {
	Minutes int `json:"minutes"`
}

// ErrReminderClosed is returned when a sent or cancelled reminder is changed
var ErrReminderClosed = errors.New("reminder is no longer open")

// TaskWatcher subscribes a user to notifications about a task
type TaskWatcher struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	TaskID      string    `json:"task_id"`
	UserID      string    `json:"user_id"`
	Reason      string    `json:"reason,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// AddWatcherRequest subscribes a user to a task
type AddWatcherRequest struct {
	WorkspaceID string `json:"workspace_id"`
	TaskID      string `json:"task_id"`
	UserID      string `json:"user_id"`
	Reason      string `json:"reason,omitempty"`
}

// Validate checks AddWatcherRequest fields
func (r *AddWatcherRequest) Validate() error {
	if strings.TrimSpace(r.TaskID) == "" {
		return errors.New("task_id is required")
	}
	if strings.TrimSpace(r.UserID) == "" {
		return errors.New("user_id is required")
	}
	return nil
}

// ReminderFilter filters reminder listing queries
type ReminderFilter struct {
	WorkspaceID string
	TaskID      string
	Recipient   string
	Status      string
	Limit       int
	Offset      int
}

// ReminderDispatch is one reminder fired by a dispatch run, with everyone it should reach
type ReminderDispatch struct {
	Reminder   TaskReminder `json:"reminder"`
	Recipients []string     `json:"recipients"`
}

// ReminderAnalytics summarizes reminder volume and follow-through for a workspace
type ReminderAnalytics struct {
	WorkspaceID      string         `json:"workspace_id"`
	TotalReminders   int            `json:"total_reminders"`
	OpenReminders    int            `json:"open_reminders"`
	OverdueReminders int            `json:"overdue_reminders"`
	SentReminders    int            `json:"sent_reminders"`
	CancelledCount   int            `json:"cancelled_reminders"`
	RecurringCount   int            `json:"recurring_reminders"`
	TotalDeliveries  int            `json:"total_deliveries"`
	TotalSnoozes     int            `json:"total_snoozes"`
	SnoozeRate       float64        `json:"snooze_rate"`
	WatchedTasks     int            `json:"watched_tasks"`
	TotalWatchers    int            `json:"total_watchers"`
	ChannelBreakdown map[string]int `json:"channel_breakdown"`
	EvaluatedAt      time.Time      `json:"evaluated_at"`
}
