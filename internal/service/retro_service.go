package service

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// RetroService defines business logic for retrospectives: cards, grouping, voting, and action items
type RetroService interface {
	CreateRetro(req model.CreateRetroRequest) (*model.Retro, error)
	GetRetro(id string) (*model.Retro, error)
	ListRetros(filter model.RetroFilter) ([]model.Retro, int, error)
	UpdateRetro(id string, req model.UpdateRetroRequest) (*model.Retro, error)
	DeleteRetro(id string) error

	AdvancePhase(id string) (*model.Retro, error)

	AddCard(retroID string, req model.AddRetroCardRequest) (*model.RetroCard, error)
	EditCard(cardID string, req model.EditRetroCardRequest) (*model.RetroCard, error)
	DeleteCard(cardID, editor string) error
	GroupCard(cardID string, req model.GroupRetroCardRequest) (*model.RetroCard, error)
}

const maxRetroCardText = 500

func cleanRetroCardText(text string) (string, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		return "", errors.New("text is required")
	}
	if len([]rune(t)) > maxRetroCardText {
		return "", errors.New("text must be at most 500 characters")
	}
	return t, nil
}

type retroService struct {
	repo repository.RetroRepository
	now  func() time.Time
	// groupMu serializes grouping so two concurrent merges (A into B, B into A) cannot form a loop
	groupMu sync.Mutex
}

// NewRetroService creates a new RetroService
func NewRetroService(repo repository.RetroRepository) RetroService {
	return newRetroServiceWithClock(repo, time.Now)
}

// newRetroServiceWithClock lets tests pin "today" for action item due dates
func newRetroServiceWithClock(repo repository.RetroRepository, now func() time.Time) *retroService {
	return &retroService{repo: repo, now: now}
}

func (s *retroService) CreateRetro(req model.CreateRetroRequest) (*model.Retro, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	format := req.Format
	if format == "" {
		format = model.RetroFormatWentWell
	}
	votes := req.VotesPerUser
	if votes == 0 {
		votes = 3
	}
	now := s.now().UTC()
	r := &model.Retro{
		ID:           "retro_" + uuid.New().String(),
		WorkspaceID:  ws,
		Name:         strings.TrimSpace(req.Name),
		SprintID:     strings.TrimSpace(req.SprintID),
		Facilitator:  strings.TrimSpace(req.Facilitator),
		Format:       format,
		Columns:      format.Columns(),
		Phase:        model.RetroPhaseCollect,
		VotesPerUser: votes,
		Anonymous:    req.Anonymous,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateRetro(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *retroService) GetRetro(id string) (*model.Retro, error) {
	return s.repo.GetRetroByID(id)
}

func (s *retroService) ListRetros(filter model.RetroFilter) ([]model.Retro, int, error) {
	return s.repo.ListRetros(filter)
}

// UpdateRetro renames a retro or changes its vote budget; the budget is locked once voting starts
func (s *retroService) UpdateRetro(id string, req model.UpdateRetroRequest) (*model.Retro, error) {
	r, err := s.repo.GetRetroByID(id)
	if err != nil {
		return nil, err
	}
	if r.Phase == model.RetroPhaseClosed {
		return nil, model.ErrRetroWrongPhase
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		r.Name = name
	}
	if req.VotesPerUser != nil {
		if r.Phase.AtLeast(model.RetroPhaseVote) {
			return nil, model.ErrRetroWrongPhase
		}
		if *req.VotesPerUser < 1 || *req.VotesPerUser > 20 {
			return nil, errors.New("votes_per_user must be between 1 and 20")
		}
		r.VotesPerUser = *req.VotesPerUser
	}
	r.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateRetro(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *retroService) DeleteRetro(id string) error {
	return s.repo.DeleteRetro(id)
}

// AdvancePhase moves the retro one phase forward: collect → group → vote → discuss → closed.
// A retro with no cards cannot leave collect, since there would be nothing to group or vote on.
func (s *retroService) AdvancePhase(id string) (*model.Retro, error) {
	r, err := s.repo.GetRetroByID(id)
	if err != nil {
		return nil, err
	}
	next, ok := r.Phase.Next()
	if !ok {
		return nil, model.ErrRetroWrongPhase
	}
	if r.Phase == model.RetroPhaseCollect {
		cards, err := s.repo.ListCards(id)
		if err != nil {
			return nil, err
		}
		if len(cards) == 0 {
			return nil, errors.New("add at least one card before moving on from collect")
		}
	}
	from := r.Phase
	now := s.now().UTC()
	r.Phase = next
	r.UpdatedAt = now
	if next == model.RetroPhaseClosed {
		r.ClosedAt = &now
	}
	advanced, err := s.repo.AdvanceRetroPhase(r, from)
	if err != nil {
		return nil, err
	}
	if !advanced {
		return nil, model.ErrRetroWrongPhase
	}
	return r, nil
}

// requirePhase loads a retro and checks it is in one of the given phases
func (s *retroService) requirePhase(id string, phases ...model.RetroPhase) (*model.Retro, error) {
	r, err := s.repo.GetRetroByID(id)
	if err != nil {
		return nil, err
	}
	for _, p := range phases {
		if r.Phase == p {
			return r, nil
		}
	}
	return nil, model.ErrRetroWrongPhase
}

// AddCard writes a card during the collect phase
func (s *retroService) AddCard(retroID string, req model.AddRetroCardRequest) (*model.RetroCard, error) {
	author := strings.TrimSpace(req.Author)
	if author == "" {
		return nil, errors.New("author is required")
	}
	text, err := cleanRetroCardText(req.Text)
	if err != nil {
		return nil, err
	}
	r, err := s.requirePhase(retroID, model.RetroPhaseCollect)
	if err != nil {
		return nil, err
	}
	if !r.Format.HasColumn(req.Column) {
		return nil, errors.New("column must be one of: " + strings.Join(r.Columns, ", "))
	}
	now := s.now().UTC()
	c := &model.RetroCard{
		ID:        "rcard_" + uuid.New().String(),
		RetroID:   retroID,
		Column:    req.Column,
		Text:      text,
		Author:    author,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

// ownCard loads a card the editor wrote, along with its retro
func (s *retroService) ownCard(cardID, editor string) (*model.RetroCard, *model.Retro, error) {
	c, err := s.repo.GetCard(cardID)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(editor) != c.Author {
		return nil, nil, model.ErrRetroNotAuthor
	}
	r, err := s.repo.GetRetroByID(c.RetroID)
	if err != nil {
		return nil, nil, err
	}
	return c, r, nil
}

// EditCard lets an author reword a card while collecting, or move it to another column while
// collecting or grouping
func (s *retroService) EditCard(cardID string, req model.EditRetroCardRequest) (*model.RetroCard, error) {
	c, r, err := s.ownCard(cardID, req.Editor)
	if err != nil {
		return nil, err
	}
	if req.Text != nil {
		if r.Phase != model.RetroPhaseCollect {
			return nil, model.ErrRetroWrongPhase
		}
		if c.Text, err = cleanRetroCardText(*req.Text); err != nil {
			return nil, err
		}
	}
	if req.Column != nil {
		if r.Phase != model.RetroPhaseCollect && r.Phase != model.RetroPhaseGroup {
			return nil, model.ErrRetroWrongPhase
		}
		if !r.Format.HasColumn(*req.Column) {
			return nil, errors.New("column must be one of: " + strings.Join(r.Columns, ", "))
		}
		c.Column = *req.Column
	}
	c.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

// DeleteCard lets an author remove their card before voting starts
func (s *retroService) DeleteCard(cardID, editor string) error {
	_, r, err := s.ownCard(cardID, editor)
	if err != nil {
		return err
	}
	if r.Phase != model.RetroPhaseCollect && r.Phase != model.RetroPhaseGroup {
		return model.ErrRetroWrongPhase
	}
	return s.repo.DeleteCard(cardID)
}

// GroupCard merges a card into another card's theme during the group phase; anyone may group, since
// grouping is a team activity. Grouping into a card that is itself grouped joins that card's leader.
// An empty Into takes the card back out of its group.
func (s *retroService) GroupCard(cardID string, req model.GroupRetroCardRequest) (*model.RetroCard, error) {
	s.groupMu.Lock()
	defer s.groupMu.Unlock()

	c, err := s.repo.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	if _, err := s.requirePhase(c.RetroID, model.RetroPhaseGroup); err != nil {
		return nil, err
	}
	into := strings.TrimSpace(req.Into)
	if into != "" {
		target, err := s.repo.GetCard(into)
		if err != nil {
			return nil, err
		}
		if target.RetroID != c.RetroID {
			return nil, errors.New("cards can only be grouped within the same retro")
		}
		if target.GroupID != "" {
			into = target.GroupID
		}
		if into == c.ID {
			return nil, errors.New("a card cannot be grouped into itself")
		}
	}
	if err := s.repo.SetCardGroup(cardID, into); err != nil {
		return nil, err
	}
	return s.repo.GetCard(cardID)
}
