package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// EstimationScale is the deck of cards voters pick from in a planning poker session
type EstimationScale string

const (
	EstimationScaleFibonacci         EstimationScale = "fibonacci"
	EstimationScaleModifiedFibonacci EstimationScale = "modified_fibonacci"
	EstimationScalePowersOfTwo       EstimationScale = "powers_of_two"
	EstimationScaleTShirt            EstimationScale = "tshirt"
)

// IsValid reports whether s is a known scale
func (s EstimationScale) IsValid() bool {
	switch s {
	case EstimationScaleFibonacci, EstimationScaleModifiedFibonacci, EstimationScalePowersOfTwo, EstimationScaleTShirt:
		return true
	}
	return false
}

// EstimationSessionStatus is the lifecycle state of a session
type EstimationSessionStatus string

const (
	EstimationSessionOpen   EstimationSessionStatus = "open"
	EstimationSessionClosed EstimationSessionStatus = "closed"
)

// EstimationRoundStatus is the lifecycle state of one voting round on a task
type EstimationRoundStatus string

const (
	EstimationRoundVoting   EstimationRoundStatus = "voting"
	EstimationRoundRevealed EstimationRoundStatus = "revealed"
	EstimationRoundAccepted EstimationRoundStatus = "accepted"
	EstimationRoundSkipped  EstimationRoundStatus = "skipped"
	// EstimationRoundRevoted marks a revealed round that was replaced by a fresh vote on the same task
	EstimationRoundRevoted EstimationRoundStatus = "revoted"
)

// IsFinal reports whether no further votes, reveals, or decisions can happen on the round
func (s EstimationRoundStatus) IsFinal() bool {
	return s == EstimationRoundAccepted || s == EstimationRoundSkipped || s == EstimationRoundRevoted
}

var (
	// ErrEstimationSessionClosed is returned when changing a session that has been closed
	ErrEstimationSessionClosed = errors.New("estimation session is closed")
	// ErrEstimationRoundInProgress is returned when starting a round while another one is still voting
	ErrEstimationRoundInProgress = errors.New("another round in this session is still voting")
	// ErrEstimationRoundNotVoting is returned when voting on or revealing a round that is no longer voting
	ErrEstimationRoundNotVoting = errors.New("estimation round is not open for voting")
	// ErrEstimationRoundNotRevealed is returned when accepting or re-voting a round before it is revealed
	ErrEstimationRoundNotRevealed = errors.New("estimation round has not been revealed")
	// ErrEstimationNoVotes is returned when revealing a round nobody has voted in
	ErrEstimationNoVotes = errors.New("estimation round has no votes to reveal")
)

// EstimationSession is a planning poker meeting: a facilitator and voters estimating tasks on one scale
type EstimationSession struct {
	ID          string                  `json:"id"`
	WorkspaceID string                  `json:"workspace_id"`
	Name        string                  `json:"name"`
	Description string                  `json:"description,omitempty"`
	Scale       EstimationScale         `json:"scale"`
	Cards       []string                `json:"cards"`
	Facilitator string                  `json:"facilitator"`
	Status      EstimationSessionStatus `json:"status"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
	ClosedAt    *time.Time              `json:"closed_at,omitempty"`
}

// EstimationRound is one vote on one task. A re-vote creates a new round with the next round number.
type EstimationRound struct {
	ID            string                `json:"id"`
	SessionID     string                `json:"session_id"`
	WorkspaceID   string                `json:"workspace_id"`
	TaskID        string                `json:"task_id"`
	RoundNumber   int                   `json:"round_number"`
	Status        EstimationRoundStatus `json:"status"`
	FinalEstimate string                `json:"final_estimate,omitempty"`
	FinalPoints   *float64              `json:"final_points,omitempty"`
	Consensus     bool                  `json:"consensus"`
	StartedAt     time.Time             `json:"started_at"`
	RevealedAt    *time.Time            `json:"revealed_at,omitempty"`
	DecidedAt     *time.Time            `json:"decided_at,omitempty"`
}

// EstimationVote is one voter's card in a round. Each voter has at most one vote per round.
type EstimationVote struct {
	ID        string    `json:"id"`
	RoundID   string    `json:"round_id"`
	Voter     string    `json:"voter"`
	Value     string    `json:"value,omitempty"`
	Points    *float64  `json:"points,omitempty"`
	Hidden    bool      `json:"hidden,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EstimationRoundStats summarises the revealed votes of a round
type EstimationRoundStats struct {
	VoteCount      int            `json:"vote_count"`
	NumericVotes   int            `json:"numeric_votes"`
	Abstentions    int            `json:"abstentions"`
	Min            *float64       `json:"min,omitempty"`
	Max            *float64       `json:"max,omitempty"`
	Mean           *float64       `json:"mean,omitempty"`
	Median         *float64       `json:"median,omitempty"`
	Distribution   map[string]int `json:"distribution"`
	Consensus      bool           `json:"consensus"`
	SuggestedValue string         `json:"suggested_value,omitempty"`
	Outliers       []string       `json:"outliers,omitempty"`
}

// EstimationRoundView is a round with its votes; vote values stay hidden until the round is revealed
type EstimationRoundView struct {
	Round  EstimationRound       `json:"round"`
	Votes  []EstimationVote      `json:"votes"`
	Voters []string              `json:"voters"`
	Stats  *EstimationRoundStats `json:"stats,omitempty"`
}

// CreateEstimationSessionRequest is the payload for opening a session
type CreateEstimationSessionRequest struct {
	WorkspaceID string          `json:"workspace_id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Scale       EstimationScale `json:"scale"`
	Facilitator string          `json:"facilitator"`
}

// Validate checks the request fields
func (r CreateEstimationSessionRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(r.Facilitator) == "" {
		return errors.New("facilitator is required")
	}
	if r.Scale != "" && !r.Scale.IsValid() {
		return fmt.Errorf("invalid scale %q", r.Scale)
	}
	return nil
}

// UpdateEstimationSessionRequest changes a session's name or description
type UpdateEstimationSessionRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// StartEstimationRoundRequest is the payload for putting a task up for a vote
type StartEstimationRoundRequest struct {
	TaskID string `json:"task_id"`
}

// CastEstimationVoteRequest is the payload for casting or changing a vote
type CastEstimationVoteRequest struct {
	Voter string `json:"voter"`
	Value string `json:"value"`
}

// AcceptEstimationRequest records the agreed estimate; an empty value accepts the suggested one
type AcceptEstimationRequest struct {
	Value string `json:"value"`
}

// EstimationSessionFilter narrows a session listing
type EstimationSessionFilter struct {
	WorkspaceID string
	Status      string
	Facilitator string
	Limit       int
	Offset      int
}

// EstimationSessionSummary rolls up the outcome of a session
type EstimationSessionSummary struct {
	Session          EstimationSession `json:"session"`
	TasksEstimated   int               `json:"tasks_estimated"`
	TasksSkipped     int               `json:"tasks_skipped"`
	TotalRounds      int               `json:"total_rounds"`
	TotalPoints      float64           `json:"total_points"`
	ConsensusRate    float64           `json:"consensus_rate"`
	AvgRoundsPerTask float64           `json:"avg_rounds_per_task"`
	Estimates        []EstimationRound `json:"estimates"`
}

// EstimationAnalytics summarises estimation activity in a workspace
type EstimationAnalytics struct {
	WorkspaceID      string         `json:"workspace_id"`
	TotalSessions    int            `json:"total_sessions"`
	OpenSessions     int            `json:"open_sessions"`
	TotalRounds      int            `json:"total_rounds"`
	AcceptedRounds   int            `json:"accepted_rounds"`
	SkippedRounds    int            `json:"skipped_rounds"`
	TotalVotes       int            `json:"total_votes"`
	DistinctVoters   int            `json:"distinct_voters"`
	TasksEstimated   int            `json:"tasks_estimated"`
	ConsensusRate    float64        `json:"consensus_rate"`
	AvgVotesPerRound float64        `json:"avg_votes_per_round"`
	AvgRoundsPerTask float64        `json:"avg_rounds_per_task"`
	TotalPoints      float64        `json:"total_points"`
	ScaleBreakdown   map[string]int `json:"scale_breakdown"`
	EvaluatedAt      time.Time      `json:"evaluated_at"`
}
