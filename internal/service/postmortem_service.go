package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// PostmortemService defines business logic for blameless incident postmortems and follow-up actions
type PostmortemService interface {
	CreatePostmortem(req model.CreatePostmortemRequest) (*model.Postmortem, error)
	GetPostmortem(id string) (*model.Postmortem, error)
	ListPostmortems(filter model.PostmortemFilter) ([]model.Postmortem, int, error)
	PublishPostmortem(id string) (*model.Postmortem, error)
	DeletePostmortem(id string) error

	CreateActionItem(req model.CreatePostmortemActionRequest) (*model.PostmortemActionItem, error)
	ListActionItems(filter model.PostmortemActionFilter) ([]model.PostmortemActionItem, int, error)
	CompleteActionItem(id string) (*model.PostmortemActionItem, error)
	DeleteActionItem(id string) error

	GetAnalytics(workspaceID string) (*model.PostmortemAnalytics, error)
}

type postmortemService struct {
	repo repository.PostmortemRepository
}

// NewPostmortemService creates a new PostmortemService
func NewPostmortemService(repo repository.PostmortemRepository) PostmortemService {
	return &postmortemService{repo: repo}
}

func (s *postmortemService) CreatePostmortem(req model.CreatePostmortemRequest) (*model.Postmortem, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	sev := strings.TrimSpace(req.Severity)
	if sev == "" {
		sev = "sev2"
	}

	pm := &model.Postmortem{
		ID:                    "pm_" + uuid.New().String(),
		WorkspaceID:           ws,
		Code:                  "PM-" + strings.ToUpper(uuid.New().String()[:6]),
		IncidentRef:           req.IncidentRef,
		Title:                 strings.TrimSpace(req.Title),
		Severity:              sev,
		ImpactSummary:         req.ImpactSummary,
		RootCause:             strings.TrimSpace(req.RootCause),
		ContributingFactors:   req.ContributingFactors,
		DetectionMinutes:      req.DetectionMinutes,
		MitigationMinutes:     req.MitigationMinutes,
		CustomerImpactMinutes: req.CustomerImpactMinutes,
		Status:                model.PMStatusDraft,
		Author:                req.Author,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := s.repo.CreatePostmortem(pm); err != nil {
		return nil, err
	}
	return pm, nil
}

func (s *postmortemService) GetPostmortem(id string) (*model.Postmortem, error) {
	return s.repo.GetPostmortemByID(id)
}

func (s *postmortemService) ListPostmortems(filter model.PostmortemFilter) ([]model.Postmortem, int, error) {
	return s.repo.ListPostmortems(filter)
}

func (s *postmortemService) PublishPostmortem(id string) (*model.Postmortem, error) {
	pm, err := s.repo.GetPostmortemByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	pm.Status = model.PMStatusPublished
	pm.PublishedAt = &now
	if err := s.repo.UpdatePostmortem(pm); err != nil {
		return nil, err
	}
	return pm, nil
}

func (s *postmortemService) DeletePostmortem(id string) error {
	return s.repo.DeletePostmortem(id)
}

func (s *postmortemService) CreateActionItem(req model.CreatePostmortemActionRequest) (*model.PostmortemActionItem, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	pm, err := s.repo.GetPostmortemByID(req.PostmortemID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = pm.WorkspaceID
	}
	cat := req.Category
	if cat == "" {
		cat = model.PMActionPrevention
	}
	prio := strings.TrimSpace(req.Priority)
	if prio == "" {
		prio = "p1"
	}
	var due *time.Time
	if req.DueInDays > 0 {
		t := now.AddDate(0, 0, req.DueInDays)
		due = &t
	}

	item := &model.PostmortemActionItem{
		ID:           "pma_" + uuid.New().String(),
		WorkspaceID:  ws,
		PostmortemID: pm.ID,
		Title:        strings.TrimSpace(req.Title),
		Category:     cat,
		Priority:     prio,
		Owner:        req.Owner,
		Status:       "open",
		DueDate:      due,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateActionItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *postmortemService) ListActionItems(filter model.PostmortemActionFilter) ([]model.PostmortemActionItem, int, error) {
	return s.repo.ListActionItems(filter)
}

func (s *postmortemService) CompleteActionItem(id string) (*model.PostmortemActionItem, error) {
	if err := s.repo.CompleteActionItem(id, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.GetActionItemByID(id)
}

func (s *postmortemService) DeleteActionItem(id string) error {
	return s.repo.DeleteActionItem(id)
}

func (s *postmortemService) GetAnalytics(workspaceID string) (*model.PostmortemAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetPostmortemAnalytics(workspaceID)
}
