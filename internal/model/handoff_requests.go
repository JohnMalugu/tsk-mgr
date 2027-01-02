package model

import (
	"errors"
	"fmt"
	"strings"
)

// Handoff expiry bounds, in hours after sending
const (
	DefaultHandoffExpiryHours = 48
	MaxHandoffExpiryHours     = 24 * 14
)

// CreateHandoffRequest drafts a handoff; checklist items can be added up front as plain text
type CreateHandoffRequest struct {
	WorkspaceID    string        `json:"workspace_id"`
	TaskID         string        `json:"task_id"`
	FromUser       string        `json:"from_user"`
	ToUser         string        `json:"to_user"`
	Reason         HandoffReason `json:"reason"`
	ContextNote    string        `json:"context_note"`
	ExpiresInHours int           `json:"expires_in_hours"`
	Checklist      []string      `json:"checklist"`
}

// Validate checks the request fields
func (r CreateHandoffRequest) Validate() error {
	if strings.TrimSpace(r.TaskID) == "" {
		return errors.New("task_id is required")
	}
	from, to := strings.TrimSpace(r.FromUser), strings.TrimSpace(r.ToUser)
	if from == "" || to == "" {
		return errors.New("from_user and to_user are required")
	}
	if from == to {
		return errors.New("cannot hand a task off to yourself")
	}
	if r.Reason != "" && !r.Reason.IsValid() {
		return fmt.Errorf("invalid reason %q (vacation, reassignment, shift_change, overloaded, other)", r.Reason)
	}
	if err := validHandoffExpiry(r.ExpiresInHours); err != nil {
		return err
	}
	for _, item := range r.Checklist {
		if strings.TrimSpace(item) == "" {
			return errors.New("checklist items cannot be empty")
		}
	}
	return nil
}

func validHandoffExpiry(hours int) error {
	if hours < 0 || hours > MaxHandoffExpiryHours {
		return fmt.Errorf("expires_in_hours must be between 1 and %d", MaxHandoffExpiryHours)
	}
	return nil
}

// UpdateHandoffRequest edits a draft; Actor must be the sender
type UpdateHandoffRequest struct {
	Actor          string         `json:"actor"`
	ToUser         *string        `json:"to_user"`
	Reason         *HandoffReason `json:"reason"`
	ContextNote    *string        `json:"context_note"`
	ExpiresInHours *int           `json:"expires_in_hours"`
}

// AddHandoffItemRequest adds a checklist item to a draft
type AddHandoffItemRequest struct {
	Actor    string `json:"actor"`
	Text     string `json:"text"`
	Required *bool  `json:"required"`
}

// SetHandoffItemRequest ticks or unticks a checklist item
type SetHandoffItemRequest struct {
	Actor string `json:"actor"`
	Done  bool   `json:"done"`
}

// HandoffActionRequest is who is sending, cancelling, accepting, or declining, with an optional note
type HandoffActionRequest struct {
	Actor string `json:"actor"`
	Note  string `json:"note"`
}

// HandoffFilter narrows a handoff listing
type HandoffFilter struct {
	WorkspaceID string
	TaskID      string
	FromUser    string
	ToUser      string
	Status      string
	Limit       int
	Offset      int
}
