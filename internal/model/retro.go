package model

import (
	"errors"
	"time"
)

// RetroFormat is the template that decides a retrospective's columns
type RetroFormat string

const (
	RetroFormatStartStopContinue RetroFormat = "start_stop_continue"
	RetroFormatWentWell          RetroFormat = "went_well_improve_actions"
	RetroFormatMadSadGlad        RetroFormat = "mad_sad_glad"
	RetroFormatFourLs            RetroFormat = "four_ls"
)

// RetroPhase is the stage a retrospective is in. Phases only move forward:
// collect → group → vote → discuss → closed.
type RetroPhase string

const (
	RetroPhaseCollect RetroPhase = "collect"
	RetroPhaseGroup   RetroPhase = "group"
	RetroPhaseVote    RetroPhase = "vote"
	RetroPhaseDiscuss RetroPhase = "discuss"
	RetroPhaseClosed  RetroPhase = "closed"
)

// RetroActionStatus is the state of an action item
type RetroActionStatus string

const (
	RetroActionOpen    RetroActionStatus = "open"
	RetroActionDone    RetroActionStatus = "done"
	RetroActionDropped RetroActionStatus = "dropped"
)

var (
	// ErrRetroWrongPhase is returned when an action is not allowed in the retro's current phase
	ErrRetroWrongPhase = errors.New("not allowed in the retrospective's current phase")
	// ErrRetroVoteBudget is returned when a voter has used all of their votes
	ErrRetroVoteBudget = errors.New("no votes left")
	// ErrRetroNotAuthor is returned when editing or deleting someone else's card
	ErrRetroNotAuthor = errors.New("only the card's author can change it")
)

// Retro is a team retrospective: cards are collected in columns, grouped into themes, voted on,
// and discussed into action items
type Retro struct {
	ID           string      `json:"id"`
	WorkspaceID  string      `json:"workspace_id"`
	Name         string      `json:"name"`
	SprintID     string      `json:"sprint_id,omitempty"`
	Facilitator  string      `json:"facilitator"`
	Format       RetroFormat `json:"format"`
	Columns      []string    `json:"columns"`
	Phase        RetroPhase  `json:"phase"`
	VotesPerUser int         `json:"votes_per_user"`
	Anonymous    bool        `json:"anonymous"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	ClosedAt     *time.Time  `json:"closed_at,omitempty"`
}

// RetroCard is one note on the board. A card with a GroupID has been merged under that card's theme.
type RetroCard struct {
	ID        string      `json:"id"`
	RetroID   string      `json:"retro_id"`
	Column    string      `json:"column"`
	Text      string      `json:"text,omitempty"`
	Author    string      `json:"author,omitempty"`
	GroupID   string      `json:"group_id,omitempty"`
	Votes     int         `json:"votes"`
	MyVotes   int         `json:"my_votes,omitempty"`
	Hidden    bool        `json:"hidden,omitempty"`
	Children  []RetroCard `json:"children,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// RetroVote is one dot a voter placed on a card; a voter may stack several dots on one card
type RetroVote struct {
	ID        string    `json:"id"`
	RetroID   string    `json:"retro_id"`
	CardID    string    `json:"card_id"`
	Voter     string    `json:"voter"`
	CreatedAt time.Time `json:"created_at"`
}

// RetroActionItem is a follow-up the team committed to. Action items outlive their retro, so the next
// retro can check what actually got done.
type RetroActionItem struct {
	ID          string            `json:"id"`
	RetroID     string            `json:"retro_id"`
	WorkspaceID string            `json:"workspace_id"`
	CardID      string            `json:"card_id,omitempty"`
	Title       string            `json:"title"`
	Owner       string            `json:"owner,omitempty"`
	DueDate     string            `json:"due_date,omitempty"`
	Status      RetroActionStatus `json:"status"`
	Overdue     bool              `json:"overdue"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
}

// RetroColumnView is one column of the board with its top-level cards (groups nest their members)
type RetroColumnView struct {
	Name  string      `json:"name"`
	Cards []RetroCard `json:"cards"`
}

// RetroBoard is the whole retro as one participant sees it
type RetroBoard struct {
	Retro          Retro             `json:"retro"`
	Viewer         string            `json:"viewer,omitempty"`
	Columns        []RetroColumnView `json:"columns"`
	VotesUsed      int               `json:"votes_used"`
	VotesRemaining int               `json:"votes_remaining"`
	VotesVisible   bool              `json:"votes_visible"`
	ActionItems    []RetroActionItem `json:"action_items"`
	CarriedOver    []RetroActionItem `json:"carried_over"`
}

// RetroTopic is a voted theme in the summary
type RetroTopic struct {
	CardID  string `json:"card_id"`
	Column  string `json:"column"`
	Text    string `json:"text"`
	Votes   int    `json:"votes"`
	Members int    `json:"members"`
}

// RetroSummary is what came out of a retro
type RetroSummary struct {
	Retro          Retro             `json:"retro"`
	TotalCards     int               `json:"total_cards"`
	CardsPerColumn map[string]int    `json:"cards_per_column"`
	Themes         int               `json:"themes"`
	TotalVotes     int               `json:"total_votes"`
	Participants   int               `json:"participants"`
	Voters         int               `json:"voters"`
	TopTopics      []RetroTopic      `json:"top_topics"`
	ActionItems    []RetroActionItem `json:"action_items"`
}

// RetroAnalytics summarises retrospectives across a workspace
type RetroAnalytics struct {
	WorkspaceID        string         `json:"workspace_id"`
	TotalRetros        int            `json:"total_retros"`
	ClosedRetros       int            `json:"closed_retros"`
	AvgCardsPerRetro   float64        `json:"avg_cards_per_retro"`
	AvgParticipants    float64        `json:"avg_participants"`
	TotalActionItems   int            `json:"total_action_items"`
	OpenActionItems    int            `json:"open_action_items"`
	DoneActionItems    int            `json:"done_action_items"`
	DroppedActionItems int            `json:"dropped_action_items"`
	OverdueActionItems int            `json:"overdue_action_items"`
	FollowThroughRate  float64        `json:"follow_through_rate"`
	FormatBreakdown    map[string]int `json:"format_breakdown"`
	TopActionOwners    map[string]int `json:"open_actions_by_owner"`
	EvaluatedAt        time.Time      `json:"evaluated_at"`
}
