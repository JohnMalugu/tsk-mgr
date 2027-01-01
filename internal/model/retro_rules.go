package model

import (
	"errors"
	"fmt"
	"strings"
)

var retroFormatColumns = map[RetroFormat][]string{
	RetroFormatStartStopContinue: {"start", "stop", "continue"},
	RetroFormatWentWell:          {"went_well", "to_improve", "action_ideas"},
	RetroFormatMadSadGlad:        {"mad", "sad", "glad"},
	RetroFormatFourLs:            {"liked", "learned", "lacked", "longed_for"},
}

// IsValid reports whether f is a known format
func (f RetroFormat) IsValid() bool {
	_, ok := retroFormatColumns[f]
	return ok
}

// Columns returns the format's column names in board order
func (f RetroFormat) Columns() []string {
	return append([]string(nil), retroFormatColumns[f]...)
}

// HasColumn reports whether col is one of the format's columns
func (f RetroFormat) HasColumn(col string) bool {
	for _, c := range retroFormatColumns[f] {
		if c == col {
			return true
		}
	}
	return false
}

var retroPhaseOrder = []RetroPhase{RetroPhaseCollect, RetroPhaseGroup, RetroPhaseVote, RetroPhaseDiscuss, RetroPhaseClosed}

// IsValid reports whether p is a known phase
func (p RetroPhase) IsValid() bool {
	return p.index() >= 0
}

func (p RetroPhase) index() int {
	for i, q := range retroPhaseOrder {
		if q == p {
			return i
		}
	}
	return -1
}

// Next returns the phase after p, or false when p is closed
func (p RetroPhase) Next() (RetroPhase, bool) {
	i := p.index()
	if i < 0 || i == len(retroPhaseOrder)-1 {
		return "", false
	}
	return retroPhaseOrder[i+1], true
}

// AtLeast reports whether p has reached q
func (p RetroPhase) AtLeast(q RetroPhase) bool {
	return p.index() >= q.index()
}

// CreateRetroRequest is the payload for starting a retrospective
type CreateRetroRequest struct {
	WorkspaceID  string      `json:"workspace_id"`
	Name         string      `json:"name"`
	SprintID     string      `json:"sprint_id"`
	Facilitator  string      `json:"facilitator"`
	Format       RetroFormat `json:"format"`
	VotesPerUser int         `json:"votes_per_user"`
	Anonymous    bool        `json:"anonymous"`
}

// Validate checks the request fields
func (r CreateRetroRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(r.Facilitator) == "" {
		return errors.New("facilitator is required")
	}
	if r.Format != "" && !r.Format.IsValid() {
		return fmt.Errorf("invalid format %q (start_stop_continue, went_well_improve_actions, mad_sad_glad, four_ls)", r.Format)
	}
	if r.VotesPerUser < 0 || r.VotesPerUser > 20 {
		return errors.New("votes_per_user must be between 1 and 20")
	}
	return nil
}

// AdvanceRetroRequest moves a retro on. From is the phase the caller is looking at: when set, the retro
// only advances if it is still in that phase, so a double click or two facilitators clicking at once
// moves it one step instead of two.
type AdvanceRetroRequest struct {
	From RetroPhase `json:"from"`
}

// UpdateRetroRequest renames a retro or changes its vote budget before voting starts
type UpdateRetroRequest struct {
	Name         *string `json:"name"`
	VotesPerUser *int    `json:"votes_per_user"`
}

// AddRetroCardRequest is the payload for adding a card
type AddRetroCardRequest struct {
	Author string `json:"author"`
	Column string `json:"column"`
	Text   string `json:"text"`
}

// EditRetroCardRequest changes a card's text or column; Editor must be its author
type EditRetroCardRequest struct {
	Editor string  `json:"editor"`
	Text   *string `json:"text"`
	Column *string `json:"column"`
}

// GroupRetroCardRequest merges a card under another card's theme; an empty Into ungroups it
type GroupRetroCardRequest struct {
	Into string `json:"into"`
}

// RetroVoteRequest places or removes one vote
type RetroVoteRequest struct {
	Voter string `json:"voter"`
}

// CreateRetroActionRequest is the payload for an action item
type CreateRetroActionRequest struct {
	CardID  string `json:"card_id"`
	Title   string `json:"title"`
	Owner   string `json:"owner"`
	DueDate string `json:"due_date"`
}

// UpdateRetroActionRequest changes an action item
type UpdateRetroActionRequest struct {
	Title   *string            `json:"title"`
	Owner   *string            `json:"owner"`
	DueDate *string            `json:"due_date"`
	Status  *RetroActionStatus `json:"status"`
}

// RetroFilter narrows a retro listing
type RetroFilter struct {
	WorkspaceID string
	Phase       string
	SprintID    string
	Limit       int
	Offset      int
}

// RetroActionFilter narrows an action item listing
type RetroActionFilter struct {
	WorkspaceID string
	RetroID     string
	Owner       string
	Status      string
}
