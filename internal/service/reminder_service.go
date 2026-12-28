package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// ReminderService defines business logic for task reminders, snoozing, dispatch, and task watchers
type ReminderService interface {
	CreateReminder(req model.CreateReminderRequest) (*model.TaskReminder, error)
	GetReminder(id string) (*model.TaskReminder, error)
	ListReminders(filter model.ReminderFilter) ([]model.TaskReminder, int, error)
	UpdateReminder(id string, req model.UpdateReminderRequest) (*model.TaskReminder, error)
	DeleteReminder(id string) error
}

type reminderService struct {
	repo repository.ReminderRepository
}

// NewReminderService creates a new ReminderService
func NewReminderService(repo repository.ReminderRepository) ReminderService {
	return &reminderService{repo: repo}
}

// normalizeRemindAt stores reminder times in UTC at whole-second precision, matching due_unix
func normalizeRemindAt(t time.Time) time.Time {
	return t.UTC().Truncate(time.Second)
}

func (s *reminderService) CreateReminder(req model.CreateReminderRequest) (*model.TaskReminder, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	channel := req.Channel
	if channel == "" {
		channel = model.ReminderChannelInApp
	}
	recurrence := req.Recurrence
	if recurrence == "" {
		recurrence = model.ReminderRecurNone
	}
	now := time.Now().UTC()

	r := &model.TaskReminder{
		ID:             "rem_" + uuid.New().String(),
		WorkspaceID:    ws,
		TaskID:         strings.TrimSpace(req.TaskID),
		Recipient:      strings.TrimSpace(req.Recipient),
		Note:           strings.TrimSpace(req.Note),
		Channel:        channel,
		Recurrence:     recurrence,
		NotifyWatchers: req.NotifyWatchers,
		RemindAt:       normalizeRemindAt(req.RemindAt),
		Status:         model.ReminderStatusPending,
		CreatedBy:      strings.TrimSpace(req.CreatedBy),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.CreateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *reminderService) GetReminder(id string) (*model.TaskReminder, error) {
	return s.repo.GetReminderByID(id)
}

func (s *reminderService) ListReminders(filter model.ReminderFilter) ([]model.TaskReminder, int, error) {
	return s.repo.ListReminders(filter)
}

// openReminder loads a reminder and rejects changes to sent or cancelled ones
func (s *reminderService) openReminder(id string) (*model.TaskReminder, error) {
	r, err := s.repo.GetReminderByID(id)
	if err != nil {
		return nil, err
	}
	if !r.Status.IsOpen() {
		return nil, fmt.Errorf("%w: %s is %s", model.ErrReminderClosed, r.ID, r.Status)
	}
	return r, nil
}

func (s *reminderService) UpdateReminder(id string, req model.UpdateReminderRequest) (*model.TaskReminder, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	r, err := s.openReminder(id)
	if err != nil {
		return nil, err
	}
	if req.Note != nil {
		r.Note = strings.TrimSpace(*req.Note)
	}
	if req.Channel != nil {
		r.Channel = *req.Channel
	}
	if req.Recurrence != nil {
		r.Recurrence = *req.Recurrence
	}
	if req.NotifyWatchers != nil {
		r.NotifyWatchers = *req.NotifyWatchers
	}
	if req.RemindAt != nil {
		r.RemindAt = normalizeRemindAt(*req.RemindAt)
		r.Status = model.ReminderStatusPending
	}
	r.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *reminderService) DeleteReminder(id string) error {
	return s.repo.DeleteReminder(id)
}
