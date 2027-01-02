package model

import (
	"errors"
	"time"
)

// HandoffStatus is where a handoff is in its lifecycle:
// draft → pending → accepted | declined | expired, and draft or pending → cancelled
type HandoffStatus string

const (
	HandoffDraft     HandoffStatus = "draft"
	HandoffPending   HandoffStatus = "pending"
	HandoffAccepted  HandoffStatus = "accepted"
	HandoffDeclined  HandoffStatus = "declined"
	HandoffCancelled HandoffStatus = "cancelled"
	HandoffExpired   HandoffStatus = "expired"
)

// IsOpen reports whether the handoff still holds the task (being prepared or awaiting an answer)
func (s HandoffStatus) IsOpen() bool {
	return s == HandoffDraft || s == HandoffPending
}

// HandoffReason says why work is changing hands
type HandoffReason string

const (
	HandoffReasonVacation     HandoffReason = "vacation"
	HandoffReasonReassignment HandoffReason = "reassignment"
	HandoffReasonShiftChange  HandoffReason = "shift_change"
	HandoffReasonOverloaded   HandoffReason = "overloaded"
	HandoffReasonOther        HandoffReason = "other"
)

// IsValid reports whether r is a known reason
func (r HandoffReason) IsValid() bool {
	switch r {
	case HandoffReasonVacation, HandoffReasonReassignment, HandoffReasonShiftChange, HandoffReasonOverloaded, HandoffReasonOther:
		return true
	}
	return false
}

var (
	// ErrHandoffOpenForTask is returned when a task already has a draft or pending handoff
	ErrHandoffOpenForTask = errors.New("task already has an open handoff")
	// ErrHandoffWrongStatus is returned when an action does not fit the handoff's current status
	ErrHandoffWrongStatus = errors.New("not allowed in the handoff's current status")
	// ErrHandoffNotParty is returned when someone other than the sender or receiver acts on a handoff
	ErrHandoffNotParty = errors.New("only the sender or the receiver can do that")
	// ErrHandoffChecklistIncomplete is returned when sending a handoff with required items still open
	ErrHandoffChecklistIncomplete = errors.New("required checklist items are not done")
)

// Handoff passes ownership of a task from one person to another. The sender prepares it as a draft,
// ticks off a checklist (notes written, branch pushed, ...), and sends it; the receiver accepts or
// declines before it expires.
type Handoff struct {
	ID             string             `json:"id"`
	WorkspaceID    string             `json:"workspace_id"`
	TaskID         string             `json:"task_id"`
	FromUser       string             `json:"from_user"`
	ToUser         string             `json:"to_user"`
	Reason         HandoffReason      `json:"reason"`
	ContextNote    string             `json:"context_note,omitempty"`
	Status         HandoffStatus      `json:"status"`
	ExpiresInHours int                `json:"expires_in_hours"`
	SentAt         *time.Time         `json:"sent_at,omitempty"`
	ExpiresAt      *time.Time         `json:"expires_at,omitempty"`
	RespondedAt    *time.Time         `json:"responded_at,omitempty"`
	ResponseNote   string             `json:"response_note,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	Checklist      []HandoffCheckItem `json:"checklist"`
	ChecklistDone  int                `json:"checklist_done"`
	ChecklistTotal int                `json:"checklist_total"`
}

// HandoffCheckItem is one thing the sender should do before the work changes hands
type HandoffCheckItem struct {
	ID        string     `json:"id"`
	HandoffID string     `json:"handoff_id"`
	Text      string     `json:"text"`
	Required  bool       `json:"required"`
	Done      bool       `json:"done"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
	Position  int        `json:"position"`
	CreatedAt time.Time  `json:"created_at"`
}

// HandoffAnalytics summarises how handoffs go in a workspace
type HandoffAnalytics struct {
	WorkspaceID        string         `json:"workspace_id"`
	Total              int            `json:"total"`
	ByStatus           map[string]int `json:"by_status"`
	ByReason           map[string]int `json:"by_reason"`
	AcceptanceRate     float64        `json:"acceptance_rate"`
	AvgResponseMinutes float64        `json:"avg_response_minutes"`
	PendingOverdue     int            `json:"pending_overdue"`
	TopReceivers       map[string]int `json:"accepted_by_receiver"`
	EvaluatedAt        time.Time      `json:"evaluated_at"`
}
