package model

import (
	"errors"
	"strings"
	"time"
)

// BoardType identifies the delivery methodology a board is run with
type BoardType string

const (
	BoardTypeKanban BoardType = "kanban"
	BoardTypeScrum  BoardType = "scrum"
)

// Board represents a Kanban/Scrum board that visualizes task flow through columns and swimlanes
type Board struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	ProjectID   string    `json:"project_id,omitempty"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Type        BoardType `json:"type"`
	Archived    bool      `json:"archived"`
	Owner       string    `json:"owner,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateBoardRequest provisions a new board, optionally seeded with a default column workflow
type CreateBoardRequest struct {
	WorkspaceID        string    `json:"workspace_id"`
	ProjectID          string    `json:"project_id,omitempty"`
	Name               string    `json:"name"`
	Description        string    `json:"description,omitempty"`
	Type               BoardType `json:"type,omitempty"`
	Owner              string    `json:"owner,omitempty"`
	WithDefaultColumns bool      `json:"with_default_columns"`
}

// Validate checks CreateBoardRequest fields
func (r *CreateBoardRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("board name is required")
	}
	switch r.Type {
	case "", BoardTypeKanban, BoardTypeScrum:
	default:
		return errors.New("board type must be kanban or scrum")
	}
	return nil
}

// UpdateBoardRequest renames, re-describes, or archives a board
type UpdateBoardRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Owner       *string `json:"owner,omitempty"`
	Archived    *bool   `json:"archived,omitempty"`
}

// ErrBoardArchived is returned when a write targets an archived board
var ErrBoardArchived = errors.New("board is archived")
