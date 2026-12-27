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

// BoardColumnCategory maps a column onto a normalized workflow stage used for flow metrics
type BoardColumnCategory string

const (
	ColumnCategoryBacklog    BoardColumnCategory = "backlog"
	ColumnCategoryTodo       BoardColumnCategory = "todo"
	ColumnCategoryInProgress BoardColumnCategory = "in_progress"
	ColumnCategoryReview     BoardColumnCategory = "review"
	ColumnCategoryDone       BoardColumnCategory = "done"
)

// IsValid reports whether the column category is a known workflow stage
func (c BoardColumnCategory) IsValid() bool {
	switch c {
	case ColumnCategoryBacklog, ColumnCategoryTodo, ColumnCategoryInProgress, ColumnCategoryReview, ColumnCategoryDone:
		return true
	}
	return false
}

// IsActive reports whether cards in this category count as work in progress
func (c BoardColumnCategory) IsActive() bool {
	return c == ColumnCategoryInProgress || c == ColumnCategoryReview
}

// BoardColumn is an ordered workflow stage on a board with an optional work-in-progress limit
type BoardColumn struct {
	ID          string              `json:"id"`
	WorkspaceID string              `json:"workspace_id"`
	BoardID     string              `json:"board_id"`
	Name        string              `json:"name"`
	Category    BoardColumnCategory `json:"category"`
	Position    int                 `json:"position"`
	WIPLimit    int                 `json:"wip_limit"`
	Policy      string              `json:"policy,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// CreateBoardColumnRequest adds a workflow column to a board (WIP limit 0 means unlimited)
type CreateBoardColumnRequest struct {
	BoardID  string              `json:"board_id"`
	Name     string              `json:"name"`
	Category BoardColumnCategory `json:"category,omitempty"`
	WIPLimit int                 `json:"wip_limit"`
	Policy   string              `json:"policy,omitempty"`
}

// Validate checks CreateBoardColumnRequest fields
func (r *CreateBoardColumnRequest) Validate() error {
	if strings.TrimSpace(r.BoardID) == "" {
		return errors.New("board_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("column name is required")
	}
	if r.Category != "" && !r.Category.IsValid() {
		return errors.New("column category must be backlog, todo, in_progress, review, or done")
	}
	if r.WIPLimit < 0 {
		return errors.New("wip_limit cannot be negative")
	}
	return nil
}

// UpdateBoardColumnRequest renames, recategorizes, reorders, or re-limits a column
type UpdateBoardColumnRequest struct {
	Name     *string              `json:"name,omitempty"`
	Category *BoardColumnCategory `json:"category,omitempty"`
	Position *int                 `json:"position,omitempty"`
	WIPLimit *int                 `json:"wip_limit,omitempty"`
	Policy   *string              `json:"policy,omitempty"`
}

// BoardSwimlane is a horizontal lane that groups cards across columns (by team, class of service, etc.)
type BoardSwimlane struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	BoardID     string    `json:"board_id"`
	Name        string    `json:"name"`
	Position    int       `json:"position"`
	Color       string    `json:"color,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateBoardSwimlaneRequest adds a swimlane to a board
type CreateBoardSwimlaneRequest struct {
	BoardID string `json:"board_id"`
	Name    string `json:"name"`
	Color   string `json:"color,omitempty"`
}

// Validate checks CreateBoardSwimlaneRequest fields
func (r *CreateBoardSwimlaneRequest) Validate() error {
	if strings.TrimSpace(r.BoardID) == "" {
		return errors.New("board_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("swimlane name is required")
	}
	return nil
}

// BoardCardPriority expresses the class of service of a card
type BoardCardPriority string

const (
	CardPriorityLow    BoardCardPriority = "low"
	CardPriorityMedium BoardCardPriority = "medium"
	CardPriorityHigh   BoardCardPriority = "high"
	CardPriorityUrgent BoardCardPriority = "urgent"
)

// IsValid reports whether the card priority is known
func (p BoardCardPriority) IsValid() bool {
	switch p {
	case CardPriorityLow, CardPriorityMedium, CardPriorityHigh, CardPriorityUrgent:
		return true
	}
	return false
}

// BoardCard places a unit of work (optionally linked to a task) in a column and swimlane
type BoardCard struct {
	ID              string            `json:"id"`
	WorkspaceID     string            `json:"workspace_id"`
	BoardID         string            `json:"board_id"`
	ColumnID        string            `json:"column_id"`
	SwimlaneID      string            `json:"swimlane_id,omitempty"`
	TaskID          string            `json:"task_id,omitempty"`
	Title           string            `json:"title"`
	Assignee        string            `json:"assignee,omitempty"`
	Priority        BoardCardPriority `json:"priority"`
	StoryPoints     int               `json:"story_points"`
	Position        int               `json:"position"`
	Blocked         bool              `json:"blocked"`
	BlockedReason   string            `json:"blocked_reason,omitempty"`
	EnteredColumnAt time.Time         `json:"entered_column_at"`
	StartedAt       *time.Time        `json:"started_at,omitempty"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// CreateBoardCardRequest adds a card to a board; ColumnID defaults to the board's first column
type CreateBoardCardRequest struct {
	BoardID     string            `json:"board_id"`
	ColumnID    string            `json:"column_id,omitempty"`
	SwimlaneID  string            `json:"swimlane_id,omitempty"`
	TaskID      string            `json:"task_id,omitempty"`
	Title       string            `json:"title"`
	Assignee    string            `json:"assignee,omitempty"`
	Priority    BoardCardPriority `json:"priority,omitempty"`
	StoryPoints int               `json:"story_points"`
	Force       bool              `json:"force"`
}

// Validate checks CreateBoardCardRequest fields
func (r *CreateBoardCardRequest) Validate() error {
	if strings.TrimSpace(r.BoardID) == "" {
		return errors.New("board_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("card title is required")
	}
	if r.Priority != "" && !r.Priority.IsValid() {
		return errors.New("priority must be low, medium, high, or urgent")
	}
	if r.StoryPoints < 0 {
		return errors.New("story_points cannot be negative")
	}
	return nil
}

// UpdateBoardCardRequest edits card details without moving it between columns
type UpdateBoardCardRequest struct {
	Title       *string            `json:"title,omitempty"`
	Assignee    *string            `json:"assignee,omitempty"`
	Priority    *BoardCardPriority `json:"priority,omitempty"`
	StoryPoints *int               `json:"story_points,omitempty"`
	TaskID      *string            `json:"task_id,omitempty"`
}

// MoveBoardCardRequest moves a card to a column/swimlane and position.
// Position 0 appends to the end of the target column; Force overrides a full WIP limit.
type MoveBoardCardRequest struct {
	ColumnID   string  `json:"column_id"`
	SwimlaneID *string `json:"swimlane_id,omitempty"`
	Position   int     `json:"position"`
	MovedBy    string  `json:"moved_by,omitempty"`
	Force      bool    `json:"force"`
}

// Validate checks MoveBoardCardRequest fields
func (r *MoveBoardCardRequest) Validate() error {
	if strings.TrimSpace(r.ColumnID) == "" {
		return errors.New("column_id is required")
	}
	if r.Position < 0 {
		return errors.New("position cannot be negative")
	}
	return nil
}

// BlockBoardCardRequest flags a card as blocked with a reason
type BlockBoardCardRequest struct {
	Reason string `json:"reason"`
}

// BoardCardTransition records a card moving between columns, used for cycle time and flow analytics
type BoardCardTransition struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	BoardID        string    `json:"board_id"`
	CardID         string    `json:"card_id"`
	FromColumnID   string    `json:"from_column_id,omitempty"`
	ToColumnID     string    `json:"to_column_id"`
	MovedBy        string    `json:"moved_by,omitempty"`
	WIPOverride    bool      `json:"wip_override"`
	DwellSeconds   int64     `json:"dwell_seconds"`
	TransitionedAt time.Time `json:"transitioned_at"`
}

// ErrWIPLimitExceeded is returned when a card would push a column past its WIP limit
var ErrWIPLimitExceeded = errors.New("WIP limit reached for column")

// BoardFilter filters board listing queries
type BoardFilter struct {
	WorkspaceID     string
	ProjectID       string
	Type            string
	Search          string
	IncludeArchived bool
	Limit           int
	Offset          int
}

// BoardCardFilter filters card listing queries on a board
type BoardCardFilter struct {
	BoardID    string
	ColumnID   string
	SwimlaneID string
	Assignee   string
	Blocked    *bool
	Limit      int
	Offset     int
}

// BoardView is the full renderable state of a board: columns, swimlanes, and cards in order
type BoardView struct {
	Board     Board           `json:"board"`
	Columns   []BoardColumn   `json:"columns"`
	Swimlanes []BoardSwimlane `json:"swimlanes"`
	Cards     []BoardCard     `json:"cards"`
}

// BoardColumnLoad reports current work-in-progress for a single column against its limit
type BoardColumnLoad struct {
	ColumnID  string              `json:"column_id"`
	Name      string              `json:"name"`
	Category  BoardColumnCategory `json:"category"`
	WIPLimit  int                 `json:"wip_limit"`
	CardCount int                 `json:"card_count"`
	OverLimit bool                `json:"over_limit"`
}

// BoardAnalytics summarizes Kanban flow metrics for a board: WIP, throughput, cycle/lead time, and aging
type BoardAnalytics struct {
	BoardID           string            `json:"board_id"`
	WorkspaceID       string            `json:"workspace_id"`
	TotalCards        int               `json:"total_cards"`
	OpenCards         int               `json:"open_cards"`
	ActiveCards       int               `json:"active_cards"`
	CompletedCards    int               `json:"completed_cards"`
	BlockedCards      int               `json:"blocked_cards"`
	ColumnsOverWIP    int               `json:"columns_over_wip"`
	WIPOverrides      int               `json:"wip_overrides"`
	TotalTransitions  int               `json:"total_transitions"`
	Throughput7d      int               `json:"throughput_7d"`
	Throughput30d     int               `json:"throughput_30d"`
	AvgCycleTimeHours float64           `json:"avg_cycle_time_hours"`
	AvgLeadTimeHours  float64           `json:"avg_lead_time_hours"`
	AvgWIPAgeHours    float64           `json:"avg_wip_age_hours"`
	OldestWIPAgeHours float64           `json:"oldest_wip_age_hours"`
	ColumnLoad        []BoardColumnLoad `json:"column_load"`
	PriorityBreakdown map[string]int    `json:"priority_breakdown"`
	FlowHealthScore   float64           `json:"flow_health_score"`
	EvaluatedAt       time.Time         `json:"evaluated_at"`
}
